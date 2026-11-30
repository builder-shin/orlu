// Copyright (c) 2015-present Mattermost, Inc. All Rights Reserved.
// See LICENSE.txt for license information.

package sqlstore

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"math"
	"slices"

	"github.com/jmoiron/sqlx"
	"github.com/lib/pq"

	"github.com/builder-shin/orlu/platform/server/channels/store"
	"github.com/builder-shin/orlu/platform/server/public/model"
	"github.com/builder-shin/orlu/platform/server/public/shared/request"
)

type SqlSafetyStore struct{ *SqlStore }

const safetyReportRetention = "(closedat=0 OR closedat>" + deletionNow + "-2592000000)"

const safetyReportFields = "id,postid,reason,comment,status,outcome,result,createat,firstresponseat,closedat,pendingaction,reporterid,targetid,reviewerid,reportedupdateat"

// All participants precede report and post locks. An exclusive reporter lock also
// serializes a duplicate lookup and both submission limits across server processes.
func lockSafetyOwners(ctx context.Context, tx *sqlx.Tx, ids ...string) error {
	ids = slices.DeleteFunc(ids, func(id string) bool { return id == "" })
	slices.Sort(ids)
	ids = slices.Compact(ids)
	var locked []string
	if err := tx.SelectContext(ctx, &locked, "SELECT id FROM users WHERE id=ANY($1) ORDER BY id FOR UPDATE", pq.Array(ids)); err != nil {
		return err
	}
	if len(locked) != len(ids) {
		return store.NewErrNotFound("User", "")
	}
	return rejectBoundWriteOwners(ctx, tx, ids)
}

func (s *SqlSafetyStore) SaveReport(r request.CTX, reporterID string, input model.SafetyReportInput) (*model.SafetyReport, error) {
	if !model.IsValidId(reporterID) || !input.IsValid() || !model.IsValidId(input.ReadChannelID) {
		return nil, store.NewErrInvalidInput("SafetyReport", "input", nil)
	}
	var report model.SafetyReportRecord
	err := s.withWriteOwners(r, nil, func(ctx context.Context, tx *sqlx.Tx) error {
		const original = " FROM posts WHERE id=$1 AND channelid=$2 AND deleteat=0 AND COALESCE(originalid,'')='' AND userid<>'' AND type<>$3"
		args := []any{input.PostID, input.ReadChannelID, model.PostTypeAccountDeletedRoot}
		var author string
		if err := tx.GetContext(ctx, &author, "SELECT userid"+original, args...); err != nil {
			return safetyNotFound(err)
		}
		if err := lockSafetyOwners(ctx, tx, reporterID, author); err != nil {
			return err
		}
		var active bool
		if err := tx.GetContext(ctx, &active, "SELECT deleteat=0 FROM users WHERE id=$1", reporterID); err != nil {
			return err
		}
		if !active {
			return store.ErrInactiveSession
		}
		var version int64
		if err := tx.GetContext(ctx, &version, "SELECT updateat"+original+" AND userid=$4 FOR SHARE", append(args, author)...); err != nil {
			return safetyNotFound(err)
		}
		err := tx.GetContext(ctx, &report, "SELECT "+safetyReportFields+" FROM safetyreports WHERE reporterid=$1 AND postid=$2 AND closedat=0", reporterID, input.PostID)
		if err == nil {
			return nil
		}
		if !errors.Is(err, sql.ErrNoRows) {
			return err
		}
		var limited bool
		if err := tx.GetContext(ctx, &limited, "SELECT count(*)>=20 OR count(*) FILTER(WHERE createat>"+deletionNow+"-60000)>=5 FROM safetyreports WHERE reporterid=$1 AND createat>"+deletionNow+"-86400000", reporterID); err != nil {
			return err
		}
		if limited {
			return store.ErrSafetyRateLimited
		}
		return tx.GetContext(ctx, &report, "INSERT INTO safetyreports(id,postid,reporterid,targetid,reason,comment,reportedupdateat,createat) VALUES($1,$2,$3,$4,$5,$6,$7,"+deletionNow+") RETURNING "+safetyReportFields, model.NewId(), input.PostID, reporterID, author, input.Reason, input.Comment, version)
	})
	return &report.SafetyReport, err
}

func safetyNotFound(err error) error {
	if errors.Is(err, sql.ErrNoRows) {
		return store.NewErrNotFound("SafetyReport", "")
	}
	return err
}

const safetyReviewer = "EXISTS(SELECT FROM users WHERE id=$1 AND deleteat=0 AND 'system_admin'=ANY(regexp_split_to_array(roles COLLATE \"C\",$2)))"

func (s *SqlSafetyStore) ListReports(r request.CTX, viewerID string, review bool, page, perPage int) ([]*model.SafetyReportRecord, error) {
	if page < 0 || perPage < 1 || perPage > 100 || int64(page) > math.MaxInt64/int64(perPage) {
		return nil, store.NewErrInvalidInput("SafetyReport", "page", nil)
	}
	q := "SELECT " + safetyReportFields + " FROM safetyreports WHERE " + safetyReportRetention + " AND reporterid=$1 ORDER BY createat DESC,id LIMIT $2 OFFSET $3"
	args := []any{viewerID, perPage, int64(page) * int64(perPage)}
	if review {
		var admin bool
		if err := s.GetMaster().DB().GetContext(r.Context(), &admin, "SELECT "+safetyReviewer, viewerID, deletionRoleSeparators); err != nil {
			return nil, err
		}
		if !admin {
			return nil, store.ErrSafetyReviewForbidden
		}
		q = "SELECT " + safetyReportFields + " FROM safetyreports WHERE " + safetyReportRetention + " AND " + safetyReviewer + " ORDER BY createat DESC,id LIMIT $3 OFFSET $4"
		args = []any{viewerID, deletionRoleSeparators, perPage, int64(page) * int64(perPage)}
	}
	rows := []*model.SafetyReportRecord{}
	err := s.GetMaster().DB().SelectContext(r.Context(), &rows, q, args...)
	return rows, err
}

func (s *SqlSafetyStore) GetReport(r request.CTX, viewerID, id string) (*model.SafetyReportRecord, error) {
	var report model.SafetyReportRecord
	err := s.GetMaster().DB().GetContext(r.Context(), &report, "SELECT "+safetyReportFields+" FROM safetyreports WHERE "+safetyReportRetention+" AND id=$3 AND (reporterid=$1 OR "+safetyReviewer+")", viewerID, deletionRoleSeparators, id)
	return &report, safetyNotFound(err)
}

func (s *SqlSafetyStore) withReviewedReport(r request.CTX, reviewerID, id string, work func(context.Context, *sqlx.Tx, *model.SafetyReportRecord) error) (*model.SafetyReportRecord, error) {
	var row model.SafetyReportRecord
	err := s.withWriteOwners(r, nil, func(ctx context.Context, tx *sqlx.Tx) error {
		const q = "SELECT " + safetyReportFields + " FROM safetyreports WHERE id=$1"
		if err := tx.GetContext(ctx, &row, q, id); err != nil {
			return safetyNotFound(err)
		}
		if err := lockSafetyOwners(ctx, tx, reviewerID, row.ReporterID, row.TargetID); err != nil {
			return err
		}
		var admin bool
		if err := tx.GetContext(ctx, &admin, "SELECT "+safetyReviewer, reviewerID, deletionRoleSeparators); err != nil {
			return err
		}
		if !admin {
			return store.ErrSafetyReviewForbidden
		}
		if err := tx.GetContext(ctx, &row, q+" FOR UPDATE", id); err != nil {
			return safetyNotFound(err)
		}
		return work(ctx, tx, &row)
	})
	return &row, err
}

// The side effect may outlive an HTTP request. Reserve its action before doing
// external work so a retry can finish it and competing dispositions cannot win.
func (s *SqlSafetyStore) BeginReportAction(r request.CTX, reviewerID, id, action string) (*model.SafetyReportRecord, error) {
	if action != "suspend_user" {
		return nil, store.NewErrInvalidInput("SafetyReport", "action", nil)
	}
	return s.withReviewedReport(r, reviewerID, id, func(ctx context.Context, tx *sqlx.Tx, row *model.SafetyReportRecord) error {
		if row.TargetID == reviewerID {
			return store.ErrSafetySelfSuspension
		}
		if row.ClosedAt != 0 || row.TargetID == "" || row.PostID == "" || (row.PendingAction != "" && row.PendingAction != action) {
			return store.NewErrConflict("SafetyReport", nil, "target or action changed")
		}
		row.PendingAction = action
		_, err := tx.ExecContext(ctx, "UPDATE safetyreports SET pendingaction=$2 WHERE id=$1", id, action)
		return err
	})
}

func (s *SqlSafetyStore) ReviewReport(r request.CTX, reviewerID, id, action, result string) (*model.SafetyReportRecord, error) {
	in := model.SafetyReviewInput{Action: action, Result: result}
	if !in.IsValid() {
		return nil, store.NewErrInvalidInput("SafetyReport", "action", nil)
	}
	return s.withReviewedReport(r, reviewerID, id, func(ctx context.Context, tx *sqlx.Tx, row *model.SafetyReportRecord) error {
		if row.ClosedAt != 0 || (row.PendingAction != "" && row.PendingAction != action) {
			return store.NewErrConflict("SafetyReport", nil, "report already closed or action pending")
		}
		const firstResponse = "CASE WHEN firstresponseat=0 THEN " + deletionNow + " ELSE firstresponseat END"
		if action == "review" {
			return tx.GetContext(ctx, row, "UPDATE safetyreports SET reviewerid=$2,result=$3,status='reviewing',firstresponseat="+firstResponse+" WHERE id=$1 RETURNING "+safetyReportFields, id, reviewerID, result)
		}
		outcome := "no_action"
		switch action {
		case "suspend_user":
			var suspended bool
			if err := tx.GetContext(ctx, &suspended, "SELECT EXISTS(SELECT FROM users WHERE id=$1 AND deleteat>0) AND NOT EXISTS(SELECT FROM sessions WHERE userid=$1)", row.TargetID); err != nil {
				return err
			}
			if row.PendingAction != action || !suspended {
				return store.NewErrConflict("SafetyReport", nil, "suspension incomplete")
			}
			outcome = "account_suspended"
		case "hide_post":
			var token string
			if err := tx.GetContext(ctx, &token, "SELECT COALESCE(pendinghide->'Batch'->>'Token','') FROM safetyreports WHERE id=$1", id); err != nil {
				return err
			}
			if err := finishSafetyHide(ctx, tx, id, token); err != nil {
				return err
			}
			return tx.GetContext(ctx, row, "SELECT "+safetyReportFields+" FROM safetyreports WHERE id=$1", id)
		}
		return tx.GetContext(ctx, row, "UPDATE safetyreports SET reviewerid=$2,status='closed',outcome=$3,result=$4,pendingaction='',pendinghide=NULL,firstresponseat="+firstResponse+",closedat="+deletionNow+" WHERE id=$1 RETURNING "+safetyReportFields, id, reviewerID, outcome, result)
	})
}

func (s *SqlSafetyStore) CleanupReports(r request.CTX, limit int) (int64, error) {
	if limit < 1 {
		return 0, store.NewErrInvalidInput("SafetyReport", "limit", nil)
	}
	result, err := s.GetMaster().ExecContext(r.Context(), "DELETE FROM safetyreports WHERE id IN (SELECT id FROM safetyreports WHERE closedat>0 AND pendinghide IS NULL AND closedat<="+deletionNow+"-2592000000 ORDER BY closedat,id LIMIT $1 FOR UPDATE SKIP LOCKED)", limit)
	if err != nil {
		return 0, err
	}
	return result.RowsAffected()
}

// Only the private action or the deletion worker may acknowledge these effects.
func finishSafetyHide(ctx context.Context, tx *sqlx.Tx, id, token string) error {
	if !model.IsValidId(token) {
		return store.NewErrConflict("SafetyReport", nil, "missing hide checkpoint")
	}
	return changedOne(tx.ExecContext(ctx, `UPDATE safetyreports r SET status='closed',outcome='content_hidden',
		result=pendingresult,pendingresult='',pendingaction='',pendinghide=NULL,
		firstresponseat=CASE WHEN firstresponseat=0 THEN `+deletionNow+` ELSE firstresponseat END,closedat=`+deletionNow+`
		WHERE id=$1 AND closedat=0 AND pendingaction='hide_post' AND pendinghide->'Batch'->>'Token'=$2
		AND NOT EXISTS(SELECT FROM fileinfo f WHERE f.postid=r.postid)
		AND NOT EXISTS(SELECT FROM posts p WHERE p.id=r.postid AND (p.type<>$3 OR p.userid<>''))
		AND `+supportedFileSearchSQL, id, token, model.PostTypeAccountDeletedRoot))
}

func nextSafetyHideCheckpoint(ctx context.Context, tx *sqlx.Tx, owner string, batch *model.AccountMetadataPurgeBatch) error {
	err := tx.QueryRowContext(ctx, `SELECT id,pendinghide->'Batch'->>'Token' FROM safetyreports WHERE pendinghide IS NOT NULL
		AND (reporterid=$1 OR targetid=$1 OR reviewerid=$1) ORDER BY id LIMIT 1 FOR UPDATE`, owner).Scan(&batch.SafetyReportID, &batch.SafetyHideToken)
	if errors.Is(err, sql.ErrNoRows) {
		return nil
	}
	if err != nil {
		return err
	}
	batch.Token = model.NewId()
	return loadSafetyHideCheckpoint(ctx, tx, batch)
}

func loadSafetyHideCheckpoint(ctx context.Context, tx *sqlx.Tx, batch *model.AccountMetadataPurgeBatch) error {
	if !model.IsValidId(batch.SafetyReportID) || !model.IsValidId(batch.SafetyHideToken) {
		return store.ErrAccountDeletionConflict
	}
	var data []byte
	var closed bool
	err := tx.QueryRowContext(ctx, "SELECT pendinghide,closedat>0 AND outcome='content_hidden' FROM safetyreports WHERE id=$1 FOR UPDATE", batch.SafetyReportID).Scan(&data, &closed)
	// Another participant's worker may have delivered the same checkpoint and
	// then removed the reporter's row. Neither operation can skip delivery.
	if errors.Is(err, sql.ErrNoRows) || (err == nil && closed && data == nil) {
		return nil
	}
	if err != nil {
		return err
	}
	var work model.SafetyHideWork
	if json.Unmarshal(data, &work) != nil || work.Batch.Token != batch.SafetyHideToken {
		return store.ErrAccountDeletionConflict
	}
	batch.SafetyHide = &work
	return nil
}

func purgeSafetyReports(ctx context.Context, tx *sqlx.Tx, owner string) error {
	// Legacy normalization and participant cleanup can touch overlapping
	// report sets. Acquire their rows in the same order.
	if _, err := tx.ExecContext(ctx, "SELECT id FROM safetyreports WHERE reporterid=$1 OR targetid=$1 OR reviewerid=$1 ORDER BY id FOR UPDATE", owner); err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx, "DELETE FROM safetyreports WHERE reporterid=$1 AND pendinghide IS NULL", owner); err != nil {
		return err
	}
	// Other reporters retain their own words and disposition; target deletion
	// removes the source link and its identifying version. Clear reviewer-authored text.
	_, err := tx.ExecContext(ctx, `UPDATE safetyreports SET
        pendingresult=CASE WHEN reviewerid=$1 THEN '' ELSE pendingresult END,
        pendingaction=CASE WHEN targetid=$1 THEN '' ELSE pendingaction END,
        postid=CASE WHEN targetid=$1 THEN '' ELSE postid END,
        reportedupdateat=CASE WHEN targetid=$1 THEN 0 ELSE reportedupdateat END,
        normalizedupdateat=CASE WHEN targetid=$1 THEN 0 ELSE normalizedupdateat END,
        targetid=CASE WHEN targetid=$1 THEN '' ELSE targetid END,
        result=CASE WHEN reviewerid=$1 THEN '' ELSE result END,
        reviewerid=CASE WHEN reviewerid=$1 THEN '' ELSE reviewerid END
        WHERE (targetid=$1 OR reviewerid=$1) AND pendinghide IS NULL`, owner)
	return err
}

const reviewedPost = ` FROM safetyreports r LEFT JOIN posts p ON p.id=r.postid AND p.deleteat=0 AND p.userid=r.targetid AND r.targetid<>'' AND COALESCE(p.originalid,'')='' `
const reviewedFile = ` f.postid=p.id AND f.channelid=p.channelid AND f.deleteat=0 AND (CASE WHEN left(trim(p.fileids),1)='[' THEN p.fileids::jsonb ELSE '[]'::jsonb END) @> jsonb_build_array(f.id::text) `

func (s *SqlSafetyStore) GetReportSource(r request.CTX, reviewerID, id string) (*model.SafetyReportSource, error) {
	var source model.SafetyReportSource
	var files []byte
	err := s.GetMaster().DB().QueryRowxContext(r.Context(), `SELECT CASE WHEN p.id IS NULL THEN 'deleted' WHEN COALESCE(NULLIF(r.normalizedupdateat,0),r.reportedupdateat)<>p.updateat THEN 'edited' ELSE 'current' END,
        COALESCE(p.channelid,''),COALESCE(p.message,''),COALESCE(p.updateat,0),COALESCE(NULLIF(p.filenames,''),'[]')::jsonb<>'[]'::jsonb,
        COALESCE((SELECT jsonb_agg(jsonb_build_object('id',f.id,'name',f.name) ORDER BY f.id) FROM fileinfo f WHERE `+reviewedFile+`),'[]'::jsonb)`+reviewedPost+" WHERE "+safetyReportRetention+" AND r.id=$3 AND "+safetyReviewer, reviewerID, deletionRoleSeparators, id).Scan(&source.State, &source.ChannelID, &source.Message, &source.UpdateAt, &source.HasLegacyFiles, &files)
	if err != nil {
		return nil, safetyNotFound(err)
	}
	if err := json.Unmarshal(files, &source.Files); err != nil {
		return nil, err
	}
	return &source, nil
}

func (s *SqlSafetyStore) GetReportFile(r request.CTX, reviewerID, id, fileID string) (*model.FileInfo, error) {
	var file model.FileInfo
	err := s.GetMaster().DB().GetContext(r.Context(), &file, `SELECT f.id,f.postid,f.channelid,f.name,f.path,f.mimetype,f.size,f.updateat`+reviewedPost+" JOIN fileinfo f ON "+reviewedFile+" WHERE "+safetyReportRetention+" AND r.id=$3 AND f.id=$4 AND "+safetyReviewer, reviewerID, deletionRoleSeparators, id, fileID)
	return &file, safetyNotFound(err)
}
