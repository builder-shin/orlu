// Copyright (c) 2015-present Mattermost, Inc.
// See LICENSE.txt for license information.

package sqlstore

import (
	"context"
	"strings"

	"github.com/jmoiron/sqlx"

	"github.com/builder-shin/orlu/platform/server/channels/store"
	"github.com/builder-shin/orlu/platform/server/public/model"
	"github.com/builder-shin/orlu/platform/server/public/shared/request"
)

// Historical server uploads may derive their owner from an attached post. A mutable
// bookmark owner is not evidence of the original uploader.
const filePayloadOwnerSQL = `COALESCE(f.payloadownerid, (SELECT w.ownerid FROM accountfilewrites w
    WHERE w.fileid=f.id AND w.reportpart=-1 AND w.purpose='report' AND w.state='linked' AND w.objectkey=f.path),
    CASE WHEN f.creatorid='nouser' THEN COALESCE(p.userid,f.creatorid) ELSE f.creatorid END)`

func (s *SqlAccountFileWriteStore) FilePayloadOwner(rctx request.CTX, fileID string) (string, error) {
	var owner string
	err := s.GetMaster().DB().GetContext(rctx.Context(), &owner, "SELECT "+filePayloadOwnerSQL+" FROM fileinfo f LEFT JOIN posts p ON p.id=f.postid WHERE f.id=$1 AND f.deleteat=0", fileID)
	return owner, err
}

// Installing the references and consuming every immutable upload are one decision.
// A competing recovery which claimed any part of the set forces the transaction to roll back.
func (s *SqlAccountFileWriteStore) CommitFileSet(rctx request.CTX, op *model.AccountFileWrite, info, source *model.FileInfo) error {
	switch op.Purpose {
	case model.FilePurposeOriginal, model.FilePurposeImport, model.FilePurposeCopy:
	default:
		return store.ErrFileWriteFenced
	}
	info.PreSave()
	if err := info.IsValid(); err != nil {
		return err
	}
	if info.Id != op.FileID || info.Path != op.Key || info.Size != op.Size || info.ChannelId != op.ChannelID ||
		(info.CreatorId != op.OwnerID && info.CreatorId != model.BookmarkFileOwner && info.CreatorId != model.UploadNoUserID) ||
		(source == nil) != (op.SourceFileID == "") {
		return store.ErrFileWriteFenced
	}
	return s.withWrite(rctx, op, func(ctx context.Context, tx *sqlx.Tx, active bool) error {
		if !active {
			return store.ErrFileWriteFenced
		}
		if err := lockFileWriteScope(ctx, tx, op.AccountFileWriteBinding, source); err != nil {
			return err
		}
		if err := lockFileConversations(ctx, tx, info.Id, info.PostId, info.ChannelId); err != nil {
			return err
		}
		for _, key := range []string{info.Path, info.PreviewPath, info.ThumbnailPath} {
			if key == "" {
				continue
			}
			if err := changedOne(tx.ExecContext(ctx, `DELETE FROM accountfilewrites WHERE objectkey=$1 AND fileid=$2 AND ownerid=$3
                AND sourcefileid=$4 AND sourceownerid=$5 AND actorid=$6 AND purpose=$7 AND channelid=$8
                AND generation=$9 AND storageid=$10 AND state='stored' AND leaseuntil>clock_timestamp()`, key, info.Id, op.OwnerID, op.SourceFileID, op.SourceOwnerID, op.ActorID, op.Purpose, op.ChannelID, op.Generation, op.StorageID)); err != nil {
				return err
			}
		}
		err := insertManagedFileInfo(ctx, tx, info, op.StorageID)
		if err == nil && info.CreatorId != op.OwnerID {
			_, err = tx.ExecContext(ctx, "UPDATE fileinfo SET payloadownerid=$1 WHERE id=$2", op.OwnerID, info.Id)
		}
		return err
	})
}

func (s *SqlAccountFileWriteStore) ProfilePointer(rctx request.CTX, ownerID string) (string, error) {
	var id string
	err := s.GetMaster().DB().GetContext(rctx.Context(), &id, `SELECT COALESCE(u.profilewriteid,'') FROM users u
        WHERE u.id=$1 AND NOT EXISTS (SELECT FROM jobs WHERE `+deletionJobType+` AND data->>'user_id'=u.id)`, ownerID)
	return id, err
}

func (s *SqlAccountFileWriteStore) CommitProfile(rctx request.CTX, op *model.AccountFileWrite, previous string, pictureUpdate int64, source *model.FileInfo) error {
	if op.FileID != op.OwnerID || (op.Purpose != model.FilePurposeProfile && op.Purpose != model.FilePurposeImportedProfile) {
		return store.ErrFileWriteFenced
	}
	return s.withWrite(rctx, op, func(ctx context.Context, tx *sqlx.Tx, active bool) error {
		if !active {
			return store.ErrFileWriteFenced
		}
		if (source == nil) != (op.SourceFileID == "") {
			return store.ErrFileWriteFenced
		}
		if err := lockFileWriteScope(ctx, tx, op.AccountFileWriteBinding, source); err != nil {
			return err
		}
		if err := guardFilePublications(ctx, tx, []string{op.Key}); err != nil {
			return err
		}
		var installed string
		var last int64
		if err := tx.QueryRowContext(ctx, "SELECT COALESCE(profilewriteid,''), COALESCE(lastpictureupdate,0) FROM users WHERE id=$1", op.OwnerID).Scan(&installed, &last); err != nil {
			return err
		}
		if installed == op.ID {
			return nil
		}
		if installed != previous || (pictureUpdate == 0 && (last != 0 || installed != "")) {
			return store.ErrFileWriteFenced
		}
		if err := changedOne(tx.ExecContext(ctx, `UPDATE accountfilewrites SET state='linked',actorid='',sourcefileid='',sourceownerid='' WHERE id=$1 AND generation=$2
            AND ownerid=$3 AND state='stored' AND leaseuntil>clock_timestamp()`, op.ID, op.Generation, op.OwnerID)); err != nil {
			return err
		}
		if previous != "" {
			if err := changedOne(tx.ExecContext(ctx, "UPDATE accountfilewrites SET state='discarding',previouslylinked=true, generation=generation+1 WHERE id=$1 AND ownerid=$2 AND state='linked'", previous, op.OwnerID)); err != nil {
				return err
			}
		}
		_, err := tx.ExecContext(ctx, `UPDATE users SET profilewriteid=$2,lastpictureupdate=$3,
            updateat=CASE WHEN $3::bigint=0 THEN updateat ELSE abs($3::bigint) END WHERE id=$1`, op.OwnerID, op.ID, pictureUpdate)
		return err
	})
}

func insertManagedFileInfo(ctx context.Context, tx *sqlx.Tx, info *model.FileInfo, storageID string) error {
	if info.PostId != "" {
		if err := lockLivePostTargetsTx(ctx, tx, []string{info.PostId}, info.ChannelId); err != nil {
			return err
		}
	}
	if err := guardFilePublications(ctx, tx, fileSlotKeys(info)); err != nil {
		return err
	}
	return insertFileInfoWithStorage(ctx, tx, info, storageID)
}

func insertFileInfoWithStorage(ctx context.Context, tx *sqlx.Tx, info *model.FileInfo, storageID string) error {
	if _, err := tx.NamedExecContext(ctx, namedParamRegex.ReplaceAllStringFunc(insertFileInfo, strings.ToLower), info); err != nil {
		return err
	}
	return changedOne(tx.ExecContext(ctx, "UPDATE fileinfo SET storageid=$2 WHERE id=$1", info.Id, storageID))
}
