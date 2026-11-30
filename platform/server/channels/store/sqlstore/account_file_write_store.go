// Copyright (c) 2015-present Mattermost, Inc. All Rights Reserved.
// See LICENSE.txt for license information.

package sqlstore

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"slices"
	"strings"

	"github.com/builder-shin/orlu/platform/server/channels/store"
	"github.com/builder-shin/orlu/platform/server/public/model"
	"github.com/builder-shin/orlu/platform/server/public/shared/request"
	"github.com/jmoiron/sqlx"
)

type SqlAccountFileWriteStore struct{ *SqlStore }

const fileWriteFields = "id, ownerid, fileid, storageid, objectkey, state, uploadid, generation, size, parts, purpose, actorid, channelid, sourcefileid, sourceownerid, COALESCE(repairpostid,''),previouslylinked"
const renewWriteLease = "clock_timestamp() + interval '15 minutes'"

func scanFileWrite(row interface{ Scan(...any) error }) (*model.AccountFileWrite, error) {
	op := new(model.AccountFileWrite)
	var parts []byte
	err := row.Scan(&op.ID, &op.OwnerID, &op.FileID, &op.StorageID, &op.Key, &op.State, &op.UploadID, &op.Generation, &op.Size, &parts, &op.Purpose, &op.ActorID, &op.ChannelID, &op.SourceFileID, &op.SourceOwnerID, &op.RepairPostID, &op.PreviouslyLinked)
	if err != nil {
		return nil, err
	}
	if err = json.Unmarshal(parts, &op.Parts); err != nil {
		return nil, err
	}
	return op, nil
}

// Every admission transaction locks Users first. Freeze must lock the same row before
// fencing journal entries. The owner ID survives bot-to-user conversion.
func lockFileWriteAccounts(ctx context.Context, tx *sqlx.Tx, op *model.AccountFileWrite, requestActor string) (bool, error) {
	ids := []string{op.OwnerID, op.ActorID, op.SourceOwnerID, requestActor}
	slices.Sort(ids)
	for _, id := range slices.Compact(ids) {
		if id == "" || id == model.UploadNoUserID {
			continue
		}
		var active, disabledBot bool
		err := tx.QueryRowContext(ctx, `SELECT u.deleteat=0,EXISTS(SELECT FROM bots WHERE userid=u.id AND deleteat IS DISTINCT FROM 0)
          FROM users u WHERE u.id=$1 FOR UPDATE OF u`, id).Scan(&active, &disabledBot)
		if errors.Is(err, sql.ErrNoRows) {
			return false, nil
		}
		if err != nil {
			return false, err
		}
		historical := id == op.OwnerID && (op.Purpose == model.FilePurposeImport || op.Purpose == model.FilePurposeImportedProfile)
		if ((!active && !historical) || disabledBot) && (id == op.OwnerID || id == op.ActorID || id == requestActor) {
			return false, nil
		}
		var bound bool
		if err := tx.GetContext(ctx, &bound, "SELECT EXISTS(SELECT FROM jobs WHERE "+deletionJobType+" AND data->>'user_id'=$1)", id); err != nil || bound {
			return false, err
		}
	}
	return true, nil
}

func (s *SqlAccountFileWriteStore) withWrite(rctx request.CTX, op *model.AccountFileWrite, fn func(context.Context, *sqlx.Tx, bool) error) error {
	return s.withFileWriteActor(rctx, op, "", fn)
}
func (s *SqlAccountFileWriteStore) withFileWriteActor(rctx request.CTX, op *model.AccountFileWrite, requestActor string, fn func(context.Context, *sqlx.Tx, bool) error) error {
	// Only RepairFileWrite and ApplyFileCleanup admit operations owned by a deletion lease.
	if op.Purpose == model.FilePurposeAliasRepair {
		return store.ErrFileWriteFenced
	}
	db := s.GetMaster()
	ctx, cancel := context.WithTimeout(rctx.Context(), db.queryTimeout)
	defer cancel()
	tx, err := db.DB().BeginTxx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if op.ID != "" {
		persisted, err := scanFileWrite(tx.QueryRowContext(ctx, "SELECT "+fileWriteFields+" FROM accountfilewrites WHERE id=$1", op.ID))
		if err != nil && !errors.Is(err, sql.ErrNoRows) {
			return err
		}
		if persisted != nil && (persisted.OwnerID != op.OwnerID || persisted.FileID != op.FileID || persisted.Key != op.Key || persisted.AccountFileWriteBinding != op.AccountFileWriteBinding || persisted.StorageID != op.StorageID) {
			return store.ErrFileWriteFenced
		}
	}
	active, err := lockFileWriteAccounts(ctx, tx, op, requestActor)
	if err != nil {
		return err
	}
	if err = fn(ctx, tx, active); err != nil {
		return err
	}
	if err = checkMoveBeforeCommit(ctx); err != nil {
		return err
	}
	return tx.Commit()
}

func (s *SqlAccountFileWriteStore) Reserve(rctx request.CTX, ownerID, fileID, storageID string) (*model.AccountFileWrite, error) {
	return s.ReserveFor(rctx, ownerID, fileID, storageID, model.AccountFileWriteBinding{Purpose: model.FilePurposeOriginal}, nil)
}

func (s *SqlAccountFileWriteStore) ReserveFor(rctx request.CTX, ownerID, fileID, storageID string, binding model.AccountFileWriteBinding, source *model.FileInfo) (*model.AccountFileWrite, error) {
	return s.reserve(rctx, ownerID, fileID, storageID, binding, source, nil)
}

func (s *SqlAccountFileWriteStore) ReserveUpload(rctx request.CTX, us *model.UploadSession, storageID string) (*model.AccountFileWrite, error) {
	fileID := us.ReqFileId
	if fileID == "" {
		fileID = us.Id
	}
	actor := rctx.Session().UserId
	if actor == us.UserId {
		actor = ""
	}
	binding := model.AccountFileWriteBinding{Purpose: model.FilePurposeSession, ChannelID: us.ChannelId, ActorID: actor}
	return s.reserve(rctx, us.UserId, fileID, storageID, binding, nil, us)
}

func (s *SqlAccountFileWriteStore) reserve(rctx request.CTX, ownerID, fileID, storageID string, binding model.AccountFileWriteBinding, source *model.FileInfo, us *model.UploadSession) (*model.AccountFileWrite, error) {
	if (!model.IsValidId(ownerID) && !(ownerID == model.UploadNoUserID && binding.Purpose == model.FilePurposeSession)) || !model.IsValidId(fileID) || len(storageID) != 64 {
		return nil, store.ErrFileWriteFenced
	}
	switch binding.Purpose {
	case model.FilePurposeOriginal, model.FilePurposeImport, model.FilePurposeCopy, model.FilePurposeProfile, model.FilePurposeImportedProfile, model.FilePurposeSession, model.FilePurposeReport:
	default:
		return nil, store.ErrFileWriteFenced
	}
	if (us != nil) != (binding.Purpose == model.FilePurposeSession) || (source == nil) != (binding.SourceFileID == "") || (binding.Purpose == model.FilePurposeCopy && source == nil) {
		return nil, store.ErrFileWriteFenced
	}
	var op *model.AccountFileWrite
	err := s.withWrite(rctx, &model.AccountFileWrite{OwnerID: ownerID, AccountFileWriteBinding: binding}, func(ctx context.Context, tx *sqlx.Tx, active bool) error {
		if !active {
			return store.ErrFileWriteFenced
		}
		if err := lockFileWriteScope(ctx, tx, binding, source); err != nil {
			return err
		}
		if us != nil {
			current, err := lockUploadSource(ctx, tx, us)
			if err != nil {
				return err
			}
			if current.Path != us.Path || current.FileOffset != us.FileOffset {
				return store.ErrFileWriteFenced
			}
		}
		if binding.Purpose == model.FilePurposeReport {
			var valid bool
			if err := tx.GetContext(ctx, &valid, `SELECT type=$3 AND data->>'requesting_user_id'=$2 FROM jobs WHERE id=$1 FOR SHARE`, fileID, ownerID, model.JobTypeExportUsersToCSV); err != nil {
				return err
			}
			if !valid {
				return store.ErrFileWriteFenced
			}
		}
		var err error
		op, err = scanFileWrite(tx.QueryRowContext(ctx, `INSERT INTO accountfilewrites
            (id,ownerid,fileid,storageid,state,purpose,actorid,channelid,sourcefileid,sourceownerid)
            VALUES($1,$2,$3,$4,'reserved',$5,$6,$7,$8,$9) RETURNING `+fileWriteFields,
			model.NewId(), ownerID, fileID, storageID, binding.Purpose, binding.ActorID, binding.ChannelID, binding.SourceFileID, binding.SourceOwnerID))
		return err
	})
	return op, err
}

func lockFileWriteScope(ctx context.Context, tx *sqlx.Tx, b model.AccountFileWriteBinding, source *model.FileInfo) error {
	ids := []string{b.ChannelID}
	if b.SourceFileID != "" {
		var sourceChannels []string
		if err := tx.SelectContext(ctx, &sourceChannels, `SELECT coalesce(channelid,'') FROM fileinfo WHERE id=$1
           UNION SELECT p.channelid FROM posts p JOIN fileinfo f ON p.id=f.postid WHERE f.id=$1`, b.SourceFileID); err != nil {
			return err
		}
		ids = append(ids, sourceChannels...)
	}
	if err := lockConversationWrites(ctx, tx, ids); err != nil {
		return err
	}
	if err := checkDirectPublish(ctx, tx, []string{b.ChannelID}); err != nil {
		return err
	}
	if source == nil {
		return nil
	}
	if source.Id != b.SourceFileID {
		return store.ErrFileWriteFenced
	}
	if source.PostId != "" {
		var channel string
		err := tx.GetContext(ctx, &channel, "SELECT channelid FROM posts WHERE id=$1 AND deleteat=0 FOR SHARE", source.PostId)
		if err != nil {
			return err
		}
		if channel != source.ChannelId {
			return store.ErrFileWriteFenced
		}
	}
	var match bool
	err := tx.GetContext(ctx, &match, `SELECT f.deleteat=0 AND `+filePayloadOwnerSQL+`=$2
        AND f.creatorid=$3 AND f.path=$4 AND COALESCE(f.previewpath,'')=$5 AND COALESCE(f.thumbnailpath,'')=$6
        AND COALESCE(f.postid,'')=$7 AND COALESCE(NULLIF(f.channelid,''),p.channelid,'')=$8
        AND f.createat=$9 AND f.updateat=$10 AND (p.id IS NULL OR p.deleteat=0) FROM fileinfo f LEFT JOIN posts p ON p.id=f.postid
        WHERE f.id=$1 FOR SHARE OF f`, b.SourceFileID, b.SourceOwnerID, source.CreatorId, source.Path, source.PreviewPath, source.ThumbnailPath, source.PostId, source.ChannelId, source.CreateAt, source.UpdateAt)
	if errors.Is(err, sql.ErrNoRows) || (err == nil && !match) {
		return store.ErrFileWriteFenced
	}
	return err
}

func (s *SqlAccountFileWriteStore) Get(rctx request.CTX, id string) (*model.AccountFileWrite, error) {
	return scanFileWrite(s.GetMaster().QueryRowContext(rctx.Context(), "SELECT "+fileWriteFields+" FROM AccountFileWrites WHERE id=$1", id))
}

func (s *SqlAccountFileWriteStore) List(rctx request.CTX, ownerID, afterID string, limit int) ([]*model.AccountFileWrite, error) {
	if limit < 1 || limit > 1000 {
		return nil, errors.New("invalid file write page size")
	}
	db := s.GetMaster()
	ctx, cancel := context.WithTimeout(rctx.Context(), db.queryTimeout)
	defer cancel()
	rows, err := db.DB().QueryContext(ctx, "SELECT "+fileWriteFields+" FROM AccountFileWrites WHERE ($1='' OR ownerid=$1 OR sourceownerid=$1 OR actorid=$1) AND ($1<>'' OR state<>'linked') AND repairjobid IS NULL AND id>$2 ORDER BY id LIMIT $3", ownerID, afterID, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var ops []*model.AccountFileWrite
	for rows.Next() {
		op, err := scanFileWrite(rows)
		if err != nil {
			return nil, err
		}
		ops = append(ops, op)
	}
	return ops, rows.Err()
}

func changedOne(result sql.Result, err error) error {
	if err != nil {
		return err
	}
	n, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if n != 1 {
		return store.ErrFileWriteFenced
	}
	return nil
}

func (s *SqlAccountFileWriteStore) admitTransition(rctx request.CTX, op *model.AccountFileWrite, query string, args ...any) error {
	return s.withWrite(rctx, op, func(ctx context.Context, tx *sqlx.Tx, active bool) error {
		if !active {
			return store.ErrFileWriteFenced
		}
		params := append([]any{op.ID, op.Generation, op.OwnerID}, args...)
		return changedOne(tx.ExecContext(ctx, query+" AND id=$1 AND generation=$2 AND ownerid=$3 AND leaseuntil>clock_timestamp()", params...))
	})
}

func (s *SqlAccountFileWriteStore) Bind(rctx request.CTX, op *model.AccountFileWrite, uploadID string) error {
	if uploadID == "" {
		return errors.New("missing multipart upload ID")
	}
	return s.admitTransition(rctx, op, "UPDATE AccountFileWrites SET uploadid=$4,state='uploading',leaseuntil="+renewWriteLease+" WHERE state='reserved'", uploadID)
}

func (s *SqlAccountFileWriteStore) Renew(rctx request.CTX, op *model.AccountFileWrite) error {
	return s.admitTransition(rctx, op, "UPDATE AccountFileWrites SET leaseuntil="+renewWriteLease+" WHERE state='uploading'")
}

func (s *SqlAccountFileWriteStore) Seal(rctx request.CTX, op *model.AccountFileWrite, channelID string, parts []model.AccountFilePart) error {
	manifest, size, err := fileWriteManifest(parts)
	if err != nil {
		return err
	}
	return s.withWrite(rctx, op, func(ctx context.Context, tx *sqlx.Tx, active bool) error {
		if !active {
			return store.ErrFileWriteFenced
		}
		binding := op.AccountFileWriteBinding
		if binding.ChannelID != "" && binding.ChannelID != channelID {
			return store.ErrFileWriteFenced
		}
		if binding.ChannelID == "" {
			binding.ChannelID = channelID
		}
		if err := lockFileWriteScope(ctx, tx, binding, nil); err != nil {
			return err
		}
		return changedOne(tx.ExecContext(ctx, `UPDATE AccountFileWrites SET state='sealed',parts=$4,size=$5,leaseuntil=`+renewWriteLease+`
			WHERE state='uploading' AND id=$1 AND generation=$2 AND ownerid=$3 AND leaseuntil>clock_timestamp()`, op.ID, op.Generation, op.OwnerID, string(manifest), size))
	})
}

func (s *SqlAccountFileWriteStore) MarkStored(rctx request.CTX, op *model.AccountFileWrite) error {
	return changedOne(s.GetMaster().ExecContext(rctx.Context(), "UPDATE AccountFileWrites SET state='stored' WHERE id=$1 AND generation=$2 AND state='sealed' AND repairjobid IS NULL", op.ID, op.Generation))
}

// ClaimCleanup fences any remaining writer. The two terminal cleanup paths cannot race
// with a committed manifest or with installation of the FileInfo that transfers ownership.
func (s *SqlAccountFileWriteStore) ClaimCleanup(rctx request.CTX, op *model.AccountFileWrite) error {
	return s.withWrite(rctx, op, func(ctx context.Context, tx *sqlx.Tx, active bool) error {
		return changedOne(tx.ExecContext(ctx, `UPDATE AccountFileWrites SET
    state=CASE WHEN state='stored' THEN 'discarding' ELSE 'aborting' END, generation=generation+1
    WHERE id=$1 AND generation=$2 AND ownerid=$3 AND state IN ('reserved','uploading','stored')
    AND (NOT $4 OR leaseuntil<=clock_timestamp())`, op.ID, op.Generation, op.OwnerID, active))
	})
}

func (s *SqlAccountFileWriteStore) FinishCleanup(rctx request.CTX, op *model.AccountFileWrite) error {
	return changedOne(s.GetMaster().ExecContext(rctx.Context(), "DELETE FROM AccountFileWrites WHERE id=$1 AND generation=$2 AND state=$3 AND state IN ('aborting','discarding') AND repairjobid IS NULL", op.ID, op.Generation, op.State))
}

func (s *SqlAccountFileWriteStore) CommitFileInfo(rctx request.CTX, op *model.AccountFileWrite, info *model.FileInfo) error {
	if (op.ChannelID != "" && op.ChannelID != info.ChannelId) || op.Purpose != model.FilePurposeOriginal || op.SourceFileID != "" || info.PreviewPath != "" || info.ThumbnailPath != "" || info.CreatorId != op.OwnerID {
		return store.ErrFileWriteFenced
	}
	info.PreSave()
	if err := info.IsValid(); err != nil {
		return err
	}
	return s.withWrite(rctx, op, func(ctx context.Context, tx *sqlx.Tx, active bool) error {
		if !active {
			return store.ErrFileWriteFenced
		}
		admissionErr := lockFileConversations(ctx, tx, info.Id, info.PostId, info.ChannelId)
		if admissionErr == nil {
			admissionErr = checkDirectPublish(ctx, tx, []string{info.ChannelId})
		}
		if admissionErr != nil && !errors.Is(admissionErr, store.ErrConversationReadOnly) && !errors.Is(admissionErr, store.ErrUserBlock) {
			return admissionErr
		}
		if admissionErr == nil {
			admissionErr = changedOne(tx.ExecContext(ctx, `DELETE FROM AccountFileWrites WHERE id=$1 AND generation=$2 AND
				state='stored' AND ownerid=$3 AND fileid=$4 AND objectkey=$5 AND size=$6 AND leaseuntil>clock_timestamp()`, op.ID, op.Generation, info.CreatorId, info.Id, info.Path, info.Size))
			if admissionErr != nil && !errors.Is(admissionErr, store.ErrFileWriteFenced) {
				return admissionErr
			}
		}
		if admissionErr != nil {
			// A previous commit may have succeeded before its reply was lost,
			// even if the channel has since become read-only.
			var linked bool
			if err := tx.GetContext(ctx, &linked, `SELECT EXISTS (SELECT FROM fileinfo WHERE id=$1 AND creatorid=$2
				AND path=$3 AND path=('managed-files/' || $4) AND size=$5 AND deleteat=0)`, info.Id, info.CreatorId, info.Path, op.ID, info.Size); err != nil {
				return err
			}
			if linked {
				return nil
			}
			return admissionErr
		}
		return insertManagedFileInfo(ctx, tx, info, op.StorageID)
	})
}

func fileWriteManifest(parts []model.AccountFilePart) ([]byte, int64, error) {
	if len(parts) == 0 || len(parts) > 10000 {
		return nil, 0, errors.New("invalid multipart manifest length")
	}
	var size int64
	for i, p := range parts {
		if p.Number != i+1 || strings.TrimSpace(p.ETag) == "" || p.Size < 0 || p.Size > 5<<30 || (i < len(parts)-1 && p.Size < 5<<20) || p.Size > math.MaxInt64-size {
			return nil, 0, fmt.Errorf("invalid multipart manifest at part %d", i+1)
		}
		size += p.Size
	}
	manifest, err := json.Marshal(parts)
	return manifest, size, err
}
