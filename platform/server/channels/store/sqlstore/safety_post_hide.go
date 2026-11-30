// Copyright (c) 2015-present Mattermost, Inc. All Rights Reserved.
// See LICENSE.txt for license information.

package sqlstore

import (
	"context"
	"encoding/json"
	"slices"
	"strings"

	"github.com/jmoiron/sqlx"
	"github.com/lib/pq"

	"github.com/builder-shin/orlu/platform/server/channels/store"
	"github.com/builder-shin/orlu/platform/server/public/model"
	"github.com/builder-shin/orlu/platform/server/public/shared/request"
)

type safetyHidePostRow struct {
	ID, UserID, ChannelID, RootID, OriginalID string
}

type safetyFileReference struct{ OwnerID, ChannelID string }

type safetyPostHide struct {
	references                   []safetyFileReference
	report                       *model.SafetyReportRecord
	reviewer, publicResult       string
	work                         model.SafetyHideWork
	rows                         []safetyHidePostRow
	owners, ids, channels, roots []string
}

// The only related posts are edit history, a typed permalink preview, and
// references to retiring FIDs. Shared free text and independent FIDs survive.
const safetyFileIDs = "CASE WHEN left(trim(fileids),1)='[' THEN fileids::jsonb ELSE '[]'::jsonb END"
const safetyFileMatch = "(" + safetyFileIDs + ") ?| $2::text[]"

func (h *safetyPostHide) candidates(ctx context.Context, tx *sqlx.Tx, fids []string) ([]safetyHidePostRow, error) {
	var rows []safetyHidePostRow
	err := tx.SelectContext(ctx, &rows, `SELECT id,COALESCE(userid,'') userid,channelid,COALESCE(rootid,'') rootid,COALESCE(originalid,'') originalid FROM posts p
        WHERE id=$1 OR originalid=$1 OR props->>'previewed_post'=$1 OR `+safetyFileMatch+` OR EXISTS(SELECT FROM temporaryposts t WHERE t.postid=p.id AND `+safetyFileMatch+`) ORDER BY id`, h.report.PostID, pq.Array(fids))
	return rows, err
}

func safetyFileReferences(ctx context.Context, tx *sqlx.Tx, fids []string) ([]safetyFileReference, error) {
	if len(fids) == 0 {
		return nil, nil
	}
	const matches = "(" + safetyFileIDs + ") ?| $1::text[]"
	var refs []safetyFileReference
	err := tx.SelectContext(ctx, &refs, `SELECT userid AS ownerid,channelid FROM drafts WHERE `+matches+`
        UNION SELECT userid,channelid FROM scheduledposts WHERE `+matches+`
        UNION SELECT coalesce(ownerid,''),channelid FROM channelbookmarks WHERE fileinfoid=ANY($1)
        ORDER BY 1,2`, pq.Array(fids))
	return refs, err
}

func (h *safetyPostHide) collect(ctx context.Context, tx *sqlx.Tx, fids []string) error {
	rows, err := h.candidates(ctx, tx, fids)
	if err != nil {
		return err
	}
	refs, err := safetyFileReferences(ctx, tx, fids)
	if err != nil {
		return err
	}
	h.references = refs
	h.rows = rows
	h.owners = []string{h.reviewer, h.report.ReporterID, h.report.TargetID}
	for _, ref := range refs {
		if ref.OwnerID != "" {
			h.owners = append(h.owners, ref.OwnerID)
		}
		h.channels = append(h.channels, ref.ChannelID)
	}
	for _, p := range rows {
		if p.UserID != "" {
			h.owners = append(h.owners, p.UserID)
		}
		h.ids = append(h.ids, p.ID)
		h.channels = append(h.channels, p.ChannelID)
		root := p.RootID
		if root == "" {
			root = p.ID
		}
		h.roots = append(h.roots, root)
	}
	return nil
}

func (h *safetyPostHide) apply(ctx context.Context, tx *sqlx.Tx, fids []string, retired *model.AccountFileRetirement) error {
	r := h.report
	var current bool
	if err := tx.GetContext(ctx, &current, `SELECT EXISTS(SELECT FROM safetyreports WHERE id=$3 AND postid=$4 AND targetid=$5 AND closedat=0 AND pendingaction='' AND `+safetyReviewer+` FOR UPDATE)`, h.reviewer, deletionRoleSeparators, r.ID, r.PostID, r.TargetID); err != nil {
		return err
	}
	if !current {
		return store.NewErrConflict("SafetyReport", nil, "report changed")
	}
	rows, err := h.candidates(ctx, tx, fids)
	if err != nil {
		return err
	}
	refs, err := safetyFileReferences(ctx, tx, fids)
	if err != nil {
		return err
	}
	if !slices.Equal(h.rows, rows) || !slices.Equal(h.references, refs) {
		return store.NewErrConflict("Post", nil, "related posts changed")
	}
	var supported bool
	if err := tx.GetContext(ctx, &supported, `SELECT `+supportedDeletionRemote+` AND `+supportedFileSearchSQL+` AND EXISTS(SELECT FROM posts p WHERE p.id=$1 AND userid=$2 AND deleteat=0 AND COALESCE(originalid,'')='' AND COALESCE(NULLIF(filenames,''),'[]')::jsonb='[]'::jsonb AND NOT EXISTS(SELECT FROM recapchannels c WHERE c.channelid=p.channelid)
           AND NOT EXISTS(SELECT FROM posts v WHERE v.originalid=p.id AND (
             COALESCE(NULLIF(v.filenames,''),'[]')::jsonb<>'[]'::jsonb OR EXISTS(SELECT FROM fileinfo f WHERE f.postid=v.id))))`, r.PostID, r.TargetID); err != nil {
		return err
	}
	if !supported {
		return store.NewErrConflict("Post", nil, "source or publication changed")
	}
	var selected, anchors, changed []string
	for _, p := range rows {
		switch {
		case p.ID == r.PostID:
			selected = append(selected, p.ID)
			if p.RootID == "" {
				anchors = append(anchors, p.ID)
			}
		case p.OriginalID == r.PostID:
			selected = append(selected, p.ID)
		default:
			changed = append(changed, p.ID)
		}
	}
	batch := &h.work.Batch
	args := []any{r.PostID, pq.Array(fids), pq.Array(changed)}
	const keepFiles = "(SELECT COALESCE(jsonb_agg(x.id ORDER BY x.ord),'[]')::text FROM jsonb_array_elements_text(" + safetyFileIDs + ") WITH ORDINALITY x(id,ord) WHERE x.id<>ALL($2::text[]))"

	if len(fids) > 0 {
		for _, table := range []string{"temporaryposts", "drafts", "scheduledposts"} {
			// The file set is post-scoped. A referenced document can survive with other attachments.
			updated := ""
			if table != "temporaryposts" {
				updated = "updateat=GREATEST(updateat+1," + deletionNow + "),"
			}
			q := "UPDATE " + table + " SET " + updated + "fileids=" + strings.ReplaceAll(keepFiles, "$2", "$1") + " WHERE " + strings.ReplaceAll(safetyFileMatch, "$2", "$1")
			if _, err := tx.ExecContext(ctx, q, pq.Array(fids)); err != nil {
				return err
			}
		}
		if _, err := tx.ExecContext(ctx, "UPDATE channelbookmarks SET fileinfoid=NULL,updateat=GREATEST(updateat+1,"+deletionNow+") WHERE fileinfoid=ANY($1)", pq.Array(fids)); err != nil {
			return err
		}
	}
	if err := purgeSelectedPostRows(ctx, tx, selected, h.channels, h.roots, anchors, batch); err != nil {
		return err
	}
	if len(changed) > 0 {
		var refreshed []model.AccountPostPurgeEvent
		if err := tx.SelectContext(ctx, &refreshed, `UPDATE posts SET props=CASE WHEN props->>'previewed_post'=$1 THEN props-'previewed_post' ELSE props END,
            fileids=`+keepFiles+`,updateat=`+purgePostUpdateAt+` WHERE id=ANY($3)
            RETURNING id,channelid,COALESCE(rootid,'') rootid,createat,updateat,deleteat,'refresh' AS kind`, args...); err != nil {
			return err
		}
		batch.Posts = append(batch.Posts, refreshed...)
	}
	for _, p := range rows {
		if p.ID == r.PostID {
			root := p.RootID
			if root == "" {
				root = p.ID
			}
			batch.Threads = []model.AccountPostPurgeThread{{ID: root, ChannelID: p.ChannelID}}
			break
		}
	}
	for _, file := range retired.Files {
		batch.Files = append(batch.Files, model.AccountPostPurgeFile{ID: file.ID, PostID: file.PostID})
	}
	h.work.Keys = retired.Keys
	batch.Token = model.NewId()
	data, err := json.Marshal(h.work)
	if err != nil {
		return err
	}
	return changedOne(tx.ExecContext(ctx, "UPDATE safetyreports SET pendingaction='hide_post',pendinghide=$2::jsonb,reviewerid=$3,result='',pendingresult=$4 WHERE id=$1", r.ID, string(data), h.reviewer, h.publicResult))
}

func (s *SqlSafetyStore) HideReportPost(r request.CTX, reviewerID, id, publicResult string, ns model.AccountFileNamespace, files []*model.FileInfo) (*model.SafetyHideWork, error) {
	var report model.SafetyReportRecord
	var pending []byte
	db := s.GetMaster().DB()
	if err := db.GetContext(r.Context(), &report, "SELECT "+safetyReportFields+" FROM safetyreports WHERE id=$3 AND closedat=0 AND "+safetyReviewer, reviewerID, deletionRoleSeparators, id); err != nil {
		return nil, safetyNotFound(err)
	}
	if report.PendingAction == "hide_post" {
		if err := db.GetContext(r.Context(), &pending, "SELECT pendinghide FROM safetyreports WHERE id=$3 AND pendingaction='hide_post' AND "+safetyReviewer, reviewerID, deletionRoleSeparators, id); err != nil {
			return nil, safetyNotFound(err)
		}
		var saved model.SafetyHideWork
		if err := json.Unmarshal(pending, &saved); err != nil {
			return nil, err
		}
		if saved.Namespace != ns {
			return nil, store.ErrFileWriteFenced
		}
		return &saved, nil
	}
	if report.PostID == "" || report.TargetID == "" || report.PendingAction != "" {
		return nil, store.NewErrConflict("SafetyReport", nil, "target changed")
	}
	h := &safetyPostHide{report: &report, reviewer: reviewerID, publicResult: publicResult, work: model.SafetyHideWork{Namespace: ns}}
	fs := SqlFileInfoStore{SqlStore: s.SqlStore}
	_, err := fs.retireFiles(r, model.AccountFileRemoval{PostID: report.PostID, AccountFileNamespace: ns}, files, h)
	return &h.work, err
}
