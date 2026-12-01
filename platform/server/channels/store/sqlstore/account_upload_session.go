// Copyright (c) 2015-present Mattermost, Inc.
// See LICENSE.txt for license information.

package sqlstore

import (
	"context"
	"database/sql"
	"path/filepath"
	"strings"

	"github.com/builder-shin/orlu/platform/server/channels/store"
	"github.com/builder-shin/orlu/platform/server/public/model"
	"github.com/builder-shin/orlu/platform/server/public/shared/request"
	"github.com/jmoiron/sqlx"
)

func (s *SqlAccountFileWriteStore) CommitUpload(rctx request.CTX, op *model.AccountFileWrite, us *model.UploadSession, info *model.FileInfo) error {
	if op.Purpose != model.FilePurposeSession || op.OwnerID != us.UserId || op.ChannelID != us.ChannelId {
		return store.ErrFileWriteFenced
	}
	return s.withFileWriteActor(rctx, op, rctx.Session().UserId, func(ctx context.Context, tx *sqlx.Tx, active bool) error {
		if !active {
			return store.ErrFileWriteFenced
		}
		if err := lockConversationWrites(ctx, tx, []string{op.ChannelID}); err != nil {
			return err
		}
		if err := checkDirectPublish(ctx, tx, []string{op.ChannelID}); err != nil {
			return err
		}
		if err := guardFilePublications(ctx, tx, []string{op.Key}); err != nil {
			return err
		}
		current, err := lockUploadSource(ctx, tx, us)
		if err != nil {
			return err
		}
		if current.Path != us.Path || current.FileOffset != us.FileOffset {
			if info == nil && current.Path == op.Key && current.FileOffset == op.Size {
				return nil
			}
			return store.ErrFileWriteFenced
		}
		if info != nil {
			return s.finishUpload(ctx, tx, op, current, info)
		}
		if op.Size < us.FileOffset || op.Size > us.FileSize {
			return store.ErrFileWriteFenced
		}
		if err := changedOne(tx.ExecContext(ctx, `UPDATE accountfilewrites SET state='linked',actorid='' WHERE id=$1 AND generation=$2
            AND fileid=$3 AND ownerid=$4 AND state='stored' AND leaseuntil>clock_timestamp()`, op.ID, op.Generation, op.FileID, op.OwnerID)); err != nil {
			return err
		}
		if strings.HasPrefix(current.Path, "managed-files/") {
			if err := changedOne(tx.ExecContext(ctx, `UPDATE accountfilewrites SET state='discarding',previouslylinked=true,generation=generation+1
                WHERE objectkey=$1 AND ownerid=$2 AND state='linked' AND purpose='session'`, current.Path, op.OwnerID)); err != nil {
				return err
			}
		} else if current.FileOffset > 0 {
			legacy := current.Path
			if us.Type == model.UploadTypeImport {
				legacy += model.IncompleteUploadSuffix
			}
			for _, key := range []string{legacy, legacy + ".part"} {
				if _, err := tx.ExecContext(ctx, "INSERT INTO accountlegacyuploadpaths(objectkey,ownerid,storageid) VALUES ($1,$2,$3) ON CONFLICT DO NOTHING", key, op.OwnerID, op.StorageID); err != nil {
					return err
				}
			}
		}
		_, err = tx.ExecContext(ctx, "UPDATE uploadsessions SET path=$2,fileoffset=$3 WHERE id=$1", us.Id, op.Key, op.Size)
		return err
	})
}

// Both reservation and publication hold the expected Users and Channels before
// locking the primary session. An old remote session must pass origin validation
// even if it was created before the receiver began enforcing that condition.
func lockUploadSource(ctx context.Context, tx *sqlx.Tx, us *model.UploadSession) (*model.UploadSession, error) {
	var current model.UploadSession
	if err := tx.GetContext(ctx, &current, `SELECT id,type,userid,COALESCE(channelid,'') AS channelid,filename,path,filesize,fileoffset,
        COALESCE(reqfileid,'') AS reqfileid,COALESCE(remoteid,'') AS remoteid FROM uploadsessions WHERE id=$1 FOR UPDATE`, us.Id); err != nil {
		return nil, err
	}
	if current.UserId != us.UserId || current.ChannelId != us.ChannelId || current.Type != us.Type || current.ReqFileId != us.ReqFileId || current.RemoteId != us.RemoteId || current.FileSize != us.FileSize || current.Filename != us.Filename {
		return nil, store.ErrFileWriteFenced
	}
	if current.RemoteId != "" {
		var matches bool
		if err := tx.GetContext(ctx, &matches, "SELECT EXISTS(SELECT FROM users WHERE id=$1 AND remoteid=$2)", current.UserId, current.RemoteId); err != nil {
			return nil, err
		}
		if !matches {
			return nil, store.ErrFileWriteFenced
		}
	}
	return &current, nil
}

func (s *SqlAccountFileWriteStore) finishUpload(ctx context.Context, tx *sqlx.Tx, op *model.AccountFileWrite, us *model.UploadSession, info *model.FileInfo) error {
	id := us.ReqFileId
	if id == "" {
		id = us.Id
	}
	info.PreSave()
	if err := info.IsValid(); err != nil {
		return err
	}
	if info.Id != id || info.CreatorId != us.UserId || info.ChannelId != us.ChannelId || info.Size != us.FileSize || us.FileOffset != us.FileSize ||
		info.Path != us.Path || us.Path != op.Key || op.FileID != id || op.Size != info.Size || info.Name != model.SanitizeFilename(us.Filename) {
		return store.ErrFileWriteFenced
	}
	for _, key := range []string{info.PreviewPath, info.ThumbnailPath} {
		if key != "" {
			if err := changedOne(tx.ExecContext(ctx, `DELETE FROM accountfilewrites WHERE objectkey=$1 AND ownerid=$2 AND fileid=$3 AND
                purpose='session' AND state='stored' AND storageid=$4 AND leaseuntil>clock_timestamp()`, key, us.UserId, id, op.StorageID)); err != nil {
				return err
			}
		}
	}
	if us.Type != model.UploadTypeImport {
		if err := changedOne(tx.ExecContext(ctx, `DELETE FROM accountfilewrites WHERE id=$1 AND generation=$2 AND state='linked'
        AND purpose='session' AND ownerid=$3 AND fileid=$4`, op.ID, op.Generation, us.UserId, id)); err != nil {
			return err
		}
	}
	if err := insertManagedFileInfo(ctx, tx, info, op.StorageID); err != nil {
		return err
	}
	if us.Type == model.UploadTypeImport {
		if err := changedOne(tx.ExecContext(ctx, `UPDATE fileinfo SET importuploadid=$2 WHERE id=$1 AND EXISTS
           (SELECT FROM accountfilewrites WHERE id=$3 AND ownerid=$4 AND state='linked' AND purpose='session')`, id, us.Id, op.ID, op.OwnerID)); err != nil {
			return err
		}
	}
	return changedOne(tx.ExecContext(ctx, "DELETE FROM uploadsessions WHERE id=$1", us.Id))
}

func (s *SqlAccountFileWriteStore) ManagedImports(rctx request.CTX, id string) (map[string]string, error) {
	rows, err := s.GetMaster().QueryContext(rctx.Context(), `SELECT importuploadid || '_' || name,path FROM fileinfo
      WHERE importuploadid IS NOT NULL AND deleteat=0 AND ($1='' OR importuploadid=$1)`, id)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	files := map[string]string{}
	for rows.Next() {
		var name, path string
		if err := rows.Scan(&name, &path); err != nil {
			return nil, err
		}
		files[name] = path
	}
	return files, rows.Err()
}

func (s *SqlAccountFileWriteStore) RetireImport(rctx request.CTX, name string) (*model.AccountFileWrite, error) {
	id, _, _ := strings.Cut(name, "_")
	if !model.IsValidId(id) || filepath.Base(name) != name {
		return nil, sql.ErrNoRows
	}
	op, err := scanFileWrite(s.GetMaster().QueryRowContext(rctx.Context(), "SELECT "+fileWriteFields+" FROM accountfilewrites WHERE objectkey=(SELECT path FROM fileinfo WHERE importuploadid=$1 AND importuploadid || '_' || name=$2)", id, name))
	if err != nil {
		return nil, err
	}
	if err := s.CheckFileSearchPublication(rctx, false); err != nil {
		return nil, err
	}
	err = s.withWrite(rctx, op, func(ctx context.Context, tx *sqlx.Tx, _ bool) error {
		if err := rejectBoundWriteOwners(ctx, tx, []string{op.OwnerID}); err != nil {
			return err
		}
		if s.fileNamespaceFn == nil {
			return store.ErrFileWriteFenced
		}
		ns, err := s.fileNamespaceFn()
		if err != nil {
			return err
		}
		if ns == nil || ns.StorageID != op.StorageID {
			return store.ErrFileWriteFenced
		}
		if err = bindFileNamespace(ctx, tx, *ns); err != nil {
			return err
		}
		if err = lockFileConversations(ctx, tx, op.FileID, "", op.ChannelID); err != nil {
			return err
		}
		var f model.FileInfo
		if err = tx.GetContext(ctx, &f, `SELECT id,creatorid,COALESCE(postid,'') AS postid,COALESCE(channelid,'') AS channelid,path,
			COALESCE(previewpath,'') AS previewpath,COALESCE(thumbnailpath,'') AS thumbnailpath,size FROM fileinfo WHERE id=$1 AND importuploadid=$2
			AND path=$3 AND creatorid=$4 AND COALESCE(storageid,$5)=$5 AND importuploadid||'_'||name=$6 FOR UPDATE`, op.FileID, id, op.Key, op.OwnerID, op.StorageID, name); err != nil {
			return err
		}
		if err = guardFilePublications(ctx, tx, fileSlotKeys(&f)); err != nil {
			return err
		}
		for i, key := range fileSlotKeys(&f) {
			if key == "" {
				continue
			}
			relative, err := fileKeyForNamespace(ns.Prefix, key)
			if err != nil {
				return err
			}
			ref := detachedFileSlot{f.Id, f.CreatorId, []string{"original", "preview", "thumbnail"}[i], key, f.PostId, f.ChannelId}
			if err = recordFileRetirement(ctx, tx, *ns, relative, f.CreatorId, id, []detachedFileSlot{ref}); err != nil {
				return err
			}
		}
		if err := changedOne(tx.ExecContext(ctx, "UPDATE accountfilewrites SET state='discarding',previouslylinked=true,generation=generation+1 WHERE id=$1 AND generation=$2 AND state='linked' AND purpose='session'", op.ID, op.Generation)); err != nil {
			return err
		}
		return changedOne(tx.ExecContext(ctx, "DELETE FROM fileinfo WHERE importuploadid=$1 AND path=$2 AND importuploadid || '_' || name=$3", id, op.Key, name))
	})
	return op, err
}

func (s *SqlAccountFileWriteStore) LegacyUploadPaths(rctx request.CTX, ns model.AccountFileNamespace, after string) ([]string, error) {
	var keys []string
	err := s.GetMaster().DB().SelectContext(rctx.Context(), &keys, `SELECT objectkey FROM accountlegacyuploadpaths l WHERE storageid=$1 AND objectkey>$2
		AND (storageprefix IS NULL OR storageprefix=$3)
		AND (deletedecided OR detachedrefs<>'[]'::jsonb OR NOT EXISTS(SELECT FROM fileinfo f WHERE account_file_key(l.objectkey,$3)
			IN(account_file_key(f.path,$3),account_file_key(f.previewpath,$3),account_file_key(f.thumbnailpath,$3))))
		AND NOT EXISTS(SELECT FROM jobs WHERE type='account_deletion' AND data->>'user_id'=l.ownerid)
		ORDER BY objectkey LIMIT 100`, ns.StorageID, after, ns.Prefix)
	return keys, err
}

func (s *SqlAccountFileWriteStore) ExpireImportPrefixes(rctx request.CTX, beforeMillis int64) error {
	const expired = `u.type='import' AND u.path=w.objectkey AND u.userid=w.ownerid
		AND w.purpose='session' AND w.state='linked'
		AND NOT EXISTS(SELECT FROM jobs WHERE type='account_deletion' AND data->>'user_id'=u.userid)
		AND w.leaseuntil - interval '15 minutes' < to_timestamp($1::double precision / 1000)`
	var present bool
	if err := s.GetMaster().QueryRowContext(rctx.Context(), "SELECT EXISTS(SELECT FROM uploadsessions u, accountfilewrites w WHERE "+expired+")", beforeMillis).Scan(&present); err != nil || !present {
		return err
	}
	if err := s.CheckFileSearchPublication(rctx, false); err != nil {
		return err
	}
	_, err := s.GetMaster().ExecContext(rctx.Context(), `WITH expired AS (
        DELETE FROM uploadsessions u USING accountfilewrites w WHERE `+expired+` RETURNING u.path,u.userid)
        UPDATE accountfilewrites w SET state='discarding',previouslylinked=true,generation=generation+1 FROM expired e
        WHERE w.objectkey=e.path AND w.ownerid=e.userid AND w.state='linked'`, beforeMillis)
	return err
}

func (s *SqlAccountFileWriteStore) ImportSourceIDs(rctx request.CTX, key string, forRetirement bool) ([]string, error) {
	var ids []string
	if forRetirement {
		// A copy can retain its legacy source's exact path after the original
		// FI and upload session disappear. Only the publication binds an FI.
		name := filepath.Base(key)
		uploadID, filename, ok := strings.Cut(name, "_")
		if !ok || !model.IsValidId(uploadID) {
			return nil, store.ErrFileWriteFenced
		}
		err := s.GetMaster().DB().SelectContext(rctx.Context(), &ids, "SELECT id FROM fileinfo WHERE importuploadid=$1 AND name=$2 AND path IN ($3,$4) LIMIT 2", uploadID, model.SanitizeFilename(filename), filepath.Clean(key), "./"+filepath.Clean(key))
		return ids, err
	}
	err := s.GetMaster().DB().SelectContext(rctx.Context(), &ids, "SELECT id FROM fileinfo WHERE path=$1 AND deleteat=0 LIMIT 2", key)
	return ids, err
}
