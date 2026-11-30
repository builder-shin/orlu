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
	"strings"

	"github.com/builder-shin/orlu/platform/server/channels/store"
	"github.com/builder-shin/orlu/platform/server/public/model"
	"github.com/builder-shin/orlu/platform/server/public/shared/request"
	"github.com/jmoiron/sqlx"
)

type SqlAccountFileWriteStore struct{ *SqlStore }

const fileWriteFields = "id, ownerid, fileid, storageid, objectkey, state, uploadid, generation, size, parts"
const renewWriteLease = "clock_timestamp() + interval '15 minutes'"

func scanFileWrite(row interface{ Scan(...any) error }) (*model.AccountFileWrite, error) {
	op := new(model.AccountFileWrite)
	var parts []byte
	err := row.Scan(&op.ID, &op.OwnerID, &op.FileID, &op.StorageID, &op.Key, &op.State, &op.UploadID, &op.Generation, &op.Size, &parts)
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
func lockFileWriteOwner(ctx context.Context, tx *sqlx.Tx, owner string) (bool, error) {
	var active bool
	err := tx.QueryRowContext(ctx, `
    SELECT u.DeleteAt = 0 AND NOT EXISTS (
        SELECT 1 FROM Bots b WHERE b.UserId = u.Id AND b.DeleteAt IS DISTINCT FROM 0
    )
    FROM Users u WHERE u.Id = $1 FOR UPDATE OF u`, owner).Scan(&active)
	if errors.Is(err, sql.ErrNoRows) {
		return false, nil
	}
	if err == nil && active {
		err = tx.GetContext(ctx, &active, "SELECT NOT EXISTS(SELECT FROM jobs WHERE "+deletionJobType+" AND data->>'user_id'=$1)", owner)
	}
	return active, err
}

func (s *SqlAccountFileWriteStore) withOwner(rctx request.CTX, owner string, fn func(context.Context, *sqlx.Tx, bool) error) error {
	db := s.GetMaster()
	ctx, cancel := context.WithTimeout(rctx.Context(), db.queryTimeout)
	defer cancel()
	tx, err := db.DB().BeginTxx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	active, err := lockFileWriteOwner(ctx, tx, owner)
	if err != nil {
		return err
	}
	if err = fn(ctx, tx, active); err != nil {
		return err
	}
	return tx.Commit()
}

func (s *SqlAccountFileWriteStore) Reserve(rctx request.CTX, ownerID, fileID, storageID string) (*model.AccountFileWrite, error) {
	if !model.IsValidId(ownerID) || !model.IsValidId(fileID) || len(storageID) != 64 {
		return nil, store.ErrFileWriteFenced
	}
	var op *model.AccountFileWrite
	err := s.withOwner(rctx, ownerID, func(ctx context.Context, tx *sqlx.Tx, active bool) error {
		if !active {
			return store.ErrFileWriteFenced
		}
		var err error
		op, err = scanFileWrite(tx.QueryRowContext(ctx, "INSERT INTO AccountFileWrites (id,ownerid,fileid,storageid,state) VALUES ($1,$2,$3,$4,'reserved') RETURNING "+fileWriteFields, model.NewId(), ownerID, fileID, storageID))
		return err
	})
	if err != nil {
		return nil, err
	}
	return op, nil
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
	rows, err := db.DB().QueryContext(ctx, "SELECT "+fileWriteFields+" FROM AccountFileWrites WHERE ($1='' OR ownerid=$1) AND id>$2 ORDER BY id LIMIT $3", ownerID, afterID, limit)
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
	return s.withOwner(rctx, op.OwnerID, func(ctx context.Context, tx *sqlx.Tx, active bool) error {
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
	if len(parts) == 0 || len(parts) > 10000 {
		return errors.New("invalid multipart manifest length")
	}
	var size int64
	for i, p := range parts {
		if p.Number != i+1 || strings.TrimSpace(p.ETag) == "" || p.Size < 0 || p.Size > 5<<30 || (i < len(parts)-1 && p.Size < 5<<20) || p.Size > math.MaxInt64-size {
			return fmt.Errorf("invalid multipart manifest at part %d", i+1)
		}
		size += p.Size
	}
	manifest, err := json.Marshal(parts)
	if err != nil {
		return err
	}
	return s.withOwner(rctx, op.OwnerID, func(ctx context.Context, tx *sqlx.Tx, active bool) error {
		if !active {
			return store.ErrFileWriteFenced
		}
		if err := lockConversationWrites(ctx, tx, []string{channelID}); err != nil {
			return err
		}
		return changedOne(tx.ExecContext(ctx, `UPDATE AccountFileWrites SET state='sealed',parts=$4,size=$5,leaseuntil=`+renewWriteLease+`
			WHERE state='uploading' AND id=$1 AND generation=$2 AND ownerid=$3 AND leaseuntil>clock_timestamp()`, op.ID, op.Generation, op.OwnerID, string(manifest), size))
	})
}

func (s *SqlAccountFileWriteStore) MarkStored(rctx request.CTX, op *model.AccountFileWrite) error {
	return changedOne(s.GetMaster().ExecContext(rctx.Context(), "UPDATE AccountFileWrites SET state='stored' WHERE id=$1 AND generation=$2 AND state='sealed'", op.ID, op.Generation))
}

// ClaimCleanup fences any remaining writer. The two terminal cleanup paths cannot race
// with a committed manifest or with installation of the FileInfo that transfers ownership.
func (s *SqlAccountFileWriteStore) ClaimCleanup(rctx request.CTX, op *model.AccountFileWrite) error {
	return s.withOwner(rctx, op.OwnerID, func(ctx context.Context, tx *sqlx.Tx, active bool) error {
		return changedOne(tx.ExecContext(ctx, `UPDATE AccountFileWrites SET
    state=CASE WHEN state='stored' THEN 'discarding' ELSE 'aborting' END, generation=generation+1
    WHERE id=$1 AND generation=$2 AND ownerid=$3 AND state IN ('reserved','uploading','stored')
    AND (NOT $4 OR leaseuntil<=clock_timestamp())`, op.ID, op.Generation, op.OwnerID, active))
	})
}

func (s *SqlAccountFileWriteStore) FinishCleanup(rctx request.CTX, op *model.AccountFileWrite) error {
	return changedOne(s.GetMaster().ExecContext(rctx.Context(), "DELETE FROM AccountFileWrites WHERE id=$1 AND generation=$2 AND state=$3 AND state IN ('aborting','discarding')", op.ID, op.Generation, op.State))
}

func (s *SqlAccountFileWriteStore) CommitFileInfo(rctx request.CTX, op *model.AccountFileWrite, info *model.FileInfo) error {
	info.PreSave()
	if err := info.IsValid(); err != nil {
		return err
	}
	return s.withOwner(rctx, info.CreatorId, func(ctx context.Context, tx *sqlx.Tx, active bool) error {
		if !active {
			return store.ErrFileWriteFenced
		}
		admissionErr := lockFileConversations(ctx, tx, info.Id, info.PostId, info.ChannelId)
		if admissionErr != nil && !errors.Is(admissionErr, store.ErrConversationReadOnly) {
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
		_, err := tx.NamedExecContext(ctx, namedParamRegex.ReplaceAllStringFunc(insertFileInfo, strings.ToLower), info)
		return err
	})
}
