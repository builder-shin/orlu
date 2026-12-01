// Copyright (c) 2015-present Mattermost, Inc.
// See LICENSE.txt for license information.

package sqlstore

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"path"
	"slices"
	"strings"

	"github.com/jmoiron/sqlx"
	"github.com/lib/pq"

	"github.com/builder-shin/orlu/platform/server/channels/store"
	"github.com/builder-shin/orlu/platform/server/public/model"
	"github.com/builder-shin/orlu/platform/server/public/shared/request"
)

const (
	externalFileIndexMarker = "AccountFileExternalIndexObserved"
	supportedFileSearchSQL  = "NOT EXISTS(SELECT FROM systems WHERE name='" + externalFileIndexMarker + "')"
)

// A configuration flip cannot resolve a previously observed external index.
// This installation marker contains no user or file data and is independent
// of the transaction that returns the unsupported-publication error.
func (s *SqlStore) CheckFileSearchPublication(rctx request.CTX, observedExternal bool) error {
	if observedExternal || (s.externalFileIndexingFn != nil && s.externalFileIndexingFn()) {
		if _, err := s.GetMaster().ExecContext(rctx.Context(), "INSERT INTO systems(name,value) VALUES($1,'true') ON CONFLICT(name) DO NOTHING", externalFileIndexMarker); err != nil {
			return err
		}
		return store.ErrFileSearchPublication
	}
	var observed bool
	if err := s.GetMaster().QueryRowContext(rctx.Context(), "SELECT EXISTS(SELECT FROM systems WHERE name=$1)", externalFileIndexMarker).Scan(&observed); err != nil {
		return err
	}
	if observed {
		return store.ErrFileSearchPublication
	}
	return nil
}

// The basename of an admitted non-root key is independent of its namespace.
// Sharing the lock across storage IDs also covers old FI rows without a storage ID.
func lockFileKeys(ctx context.Context, tx *sqlx.Tx, keys []string) error {
	names := make([]string, 0, len(keys))
	for _, key := range keys {
		if key != "" {
			names = append(names, path.Base(path.Clean(key)))
		}
	}
	slices.Sort(names)
	if len(names) == 0 {
		return nil
	}
	_, err := tx.ExecContext(ctx, "SELECT pg_advisory_xact_lock(782103,hashtext(name)) FROM unnest($1::text[]) WITH ORDINALITY x(name,n) ORDER BY n", pq.Array(slices.Compact(names)))
	return err
}

// Each remote delete has a short durable admission transaction and one execution
// slot. Private takeover cannot overtake an ordinary request still in flight.
func tryFileExecution(ctx context.Context, tx *sqlx.Tx, storageID, key string) error {
	var ok bool
	if err := tx.GetContext(ctx, &ok, "SELECT pg_try_advisory_xact_lock(782104,hashtext($1))", storageID+":"+key); err != nil {
		return err
	}
	if !ok {
		return store.ErrFileWriteFenced
	}
	return nil
}

func bindFileNamespace(ctx context.Context, tx *sqlx.Tx, ns model.AccountFileNamespace) error {
	if len(ns.StorageID) != 64 {
		return store.ErrFileWriteFenced
	}
	_, err := tx.ExecContext(ctx, "SELECT set_config('orlu.file_prefix',$1,true),set_config('orlu.file_storage',$2,true)", ns.Prefix, ns.StorageID)
	return err
}

func fileSlotKeys(f *model.FileInfo) []string {
	return []string{f.Path, f.PreviewPath, f.ThumbnailPath}
}

func fileKeyForNamespace(prefix, key string) (string, error) {
	physical := path.Join(prefix, key)
	if prefix != "" && prefix != "." {
		var ok bool
		physical, ok = strings.CutPrefix(physical, prefix+"/")
		if !ok {
			return "", store.ErrFileWriteFenced
		}
	}
	if physical == "." || physical == ".." || strings.HasPrefix(physical, "../") || path.IsAbs(physical) || key == "" {
		return "", store.ErrFileWriteFenced
	}
	return physical, nil
}

// Read all legitimate consumers before releasing any raw payload. Every object is
// compared according to the namespace of the deleting backend, including old rows.
func fileKeyOwners(ctx context.Context, tx *sqlx.Tx, key string) ([]string, error) {
	return fileOwnersForKeys(ctx, tx, []string{key})
}

func fileOwnersForKeys(ctx context.Context, tx *sqlx.Tx, keys []string) ([]string, error) {
	if len(keys) == 0 {
		return nil, nil
	}
	var owners []string
	err := tx.SelectContext(ctx, &owners, `WITH ledger AS MATERIALIZED (
		SELECT ownerid,detachedrefs FROM accountlegacyuploadpaths WHERE storageid=current_setting('orlu.file_storage',true)
		AND (account_file_key(objectkey)=ANY($1) OR account_file_key(objectkey) IS NULL) AND account_file_ref(objectkey)=ANY($1))
		SELECT DISTINCT owner FROM (
		SELECT `+purgeFileOwnerSQL+` AS owner FROM fileinfo f LEFT JOIN posts p ON p.id=f.postid
		WHERE (account_file_key(f.path)=ANY($1) OR account_file_key(f.previewpath)=ANY($1) OR account_file_key(f.thumbnailpath)=ANY($1)
		  OR (f.path<>'' AND account_file_key(f.path) IS NULL) OR (f.previewpath<>'' AND account_file_key(f.previewpath) IS NULL)
		  OR (f.thumbnailpath<>'' AND account_file_key(f.thumbnailpath) IS NULL))
		AND (account_file_ref(f.path)=ANY($1) OR account_file_ref(f.previewpath)=ANY($1) OR account_file_ref(f.thumbnailpath)=ANY($1))
		UNION ALL SELECT userid FROM uploadsessions WHERE account_file_ref(path)=ANY($1) OR account_file_ref(path||'.part')=ANY($1)
		  OR account_file_ref(path||'.tmp')=ANY($1) OR account_file_ref(path||'.tmp.part')=ANY($1)
		UNION ALL SELECT id FROM users WHERE ('users/'||id||'/profile.png')=ANY($1) OR ('managed-files/'||profilewriteid)=ANY($1)
		UNION ALL SELECT ownerid FROM accountfilewrites WHERE objectkey=ANY($1) AND state='linked'
		UNION ALL SELECT ownerid FROM ledger
		UNION ALL SELECT f->>'owner' FROM ledger CROSS JOIN LATERAL jsonb_array_elements(detachedrefs) f
	) refs WHERE owner IN(SELECT id FROM users) ORDER BY owner`, pq.Array(keys))
	if err != nil {
		return nil, err
	}
	// Legacy post rows are rare. Collect all matching channel/user pairs once.
	posted, err := postedKeyOwners(ctx, tx, keys)
	return append(owners, posted...), err
}

func postedKeyOwners(ctx context.Context, tx *sqlx.Tx, keys []string) ([]string, error) {
	teams := map[string]map[string]bool{}
	paths := map[string]bool{}
	var channels []string
	for _, k := range keys {
		if !strings.HasPrefix(k, "teams/") {
			continue
		}
		p := strings.Split(k, "/")
		if len(p) != 8 || p[2] != "channels" || p[4] != "users" {
			continue
		}
		pair := p[3] + ":" + p[5]
		if teams[pair] == nil {
			teams[pair] = map[string]bool{}
			channels = append(channels, p[3])
		}
		teams[pair][p[1]] = true
		paths[k] = true
	}
	if len(channels) == 0 {
		return nil, nil
	}
	var rows []struct{ ChannelID, UserID, TeamID, Filenames string }
	err := tx.SelectContext(ctx, &rows, `SELECT p.channelid,p.userid,c.teamid,p.filenames FROM posts p JOIN channels c ON c.id=p.channelid
		WHERE p.channelid=ANY($1) AND (c.teamid<>'' OR c.type IN ('D','G')) AND COALESCE(p.filenames,'') NOT IN('','[]','null')`, pq.Array(channels))
	if err != nil {
		return nil, err
	}
	var owners []string
	for _, r := range rows {
		for team := range teams[r.ChannelID+":"+r.UserID] {
			if r.TeamID != "" && r.TeamID != team {
				continue
			}
			actual, err := legacyPostedKeys(r.ChannelID, r.UserID, team, r.Filenames)
			if err != nil {
				return nil, err
			}
			for _, k := range actual {
				if paths[k] {
					owners = append(owners, r.UserID)
					break
				}
			}
		}
	}
	return owners, nil
}

func isSharedFileKey(ctx context.Context, tx *sqlx.Tx, key string, excludeIDs []string, ownProfile string) (bool, error) {
	var shared, transitioning bool
	err := tx.QueryRowContext(ctx, `SELECT EXISTS(SELECT FROM fileinfo WHERE NOT(id=ANY($2))
		AND (account_file_key(path)=$1 OR account_file_key(previewpath)=$1 OR account_file_key(thumbnailpath)=$1
		  OR (path<>'' AND account_file_key(path) IS NULL) OR (previewpath<>'' AND account_file_key(previewpath) IS NULL)
		  OR (thumbnailpath<>'' AND account_file_key(thumbnailpath) IS NULL))
		AND $1 IN(account_file_ref(path),account_file_ref(previewpath),account_file_ref(thumbnailpath)))
		OR EXISTS(SELECT FROM uploadsessions WHERE $1 IN(account_file_ref(path),account_file_ref(path||'.tmp'),account_file_ref(path||'.part'),account_file_ref(path||'.tmp.part')))
		OR EXISTS(SELECT FROM users WHERE $1='managed-files/'||profilewriteid OR (id<>$3 AND $1='users/'||id||'/profile.png'))
		OR EXISTS(SELECT FROM accountfilewrites WHERE objectkey=$1 AND state='linked'),
		EXISTS(SELECT FROM accountfilewrites WHERE objectkey=$1 AND state<>'linked')`, key, pq.Array(append([]string{}, excludeIDs...)), ownProfile).Scan(&shared, &transitioning)
	if err == nil && transitioning {
		return false, store.ErrFileWriteFenced
	}
	if err != nil || shared {
		return shared, err
	}
	return survivingPostedFile(ctx, tx, "", key)
}

func (fs SqlFileInfoStore) GetForUserRemoval(r request.CTX, userID string) ([]*model.FileInfo, error) {
	query := fs.getQueryBuilder().Select(fs.queryFields...).From("FileInfo").Where("CreatorId=?", userID).OrderBy("Id")
	sql, args, err := query.ToSql()
	if err != nil {
		return nil, err
	}
	var files []*model.FileInfo
	err = fs.GetMaster().DB().SelectContext(r.Context(), &files, sql, args...)
	return files, err
}

type detachedFileSlot struct {
	ID      string `json:"id"`
	Owner   string `json:"owner"`
	Slot    string `json:"slot"`
	Key     string `json:"key"`
	Post    string `json:"post,omitempty"`
	Channel string `json:"channel,omitempty"`
}

func recordFileRetirement(ctx context.Context, tx *sqlx.Tx, ns model.AccountFileNamespace, key, owner, scope string, refs []detachedFileSlot) error {
	if refs == nil {
		refs = []detachedFileSlot{}
	}
	encoded, err := json.Marshal(refs)
	if err != nil {
		return err
	}
	// A retry may have found a previously retired prefix. Preserve both sets of
	// identities and never replace an outstanding decision or its namespace.
	return changedOne(tx.ExecContext(ctx, `INSERT INTO accountlegacyuploadpaths(storageid,storageprefix,objectkey,ownerid,scopeid,detachedrefs)
		VALUES($1,$2,$3,$4,$5,$6::jsonb)
		ON CONFLICT(storageid,objectkey) DO UPDATE SET storageprefix=excluded.storageprefix,
		scopeid=CASE WHEN accountlegacyuploadpaths.scopeid='' THEN excluded.scopeid ELSE accountlegacyuploadpaths.scopeid END,
		detachedrefs=CASE WHEN accountlegacyuploadpaths.detachedrefs @> excluded.detachedrefs THEN accountlegacyuploadpaths.detachedrefs ELSE accountlegacyuploadpaths.detachedrefs||excluded.detachedrefs END
		WHERE (NOT accountlegacyuploadpaths.deletedecided OR (accountlegacyuploadpaths.scopeid=excluded.scopeid AND accountlegacyuploadpaths.ownerid=excluded.ownerid AND accountlegacyuploadpaths.detachedrefs @> excluded.detachedrefs)) AND (accountlegacyuploadpaths.storageprefix IS NULL OR accountlegacyuploadpaths.storageprefix=excluded.storageprefix)`,
		ns.StorageID, ns.Prefix, key, owner, scope, string(encoded)))
}

func sameFileRemovalSnapshot(a, b *model.FileInfo) bool {
	return a != nil && a.Id == b.Id && a.CreatorId == b.CreatorId && a.PostId == b.PostId && a.ChannelId == b.ChannelId && a.CreateAt == b.CreateAt && a.UpdateAt == b.UpdateAt && a.Size == b.Size && a.DeleteAt == b.DeleteAt && a.Path == b.Path && a.PreviewPath == b.PreviewPath && a.ThumbnailPath == b.ThumbnailPath
}

// RetireFiles commits metadata removal and the exact durable remote work together.
// Uncached primary snapshots include soft-deleted attachments and all three slots.
func (fs SqlFileInfoStore) RetireFiles(r request.CTX, scope model.AccountFileRemoval, observed []*model.FileInfo) (*model.AccountFileRetirement, error) {
	return fs.retireFiles(r, scope, observed, nil)
}

// A report hide owns the same retirement transaction, including its owner
// locks. This lets it erase the message and journal the exact files together.
func (fs SqlFileInfoStore) retireFiles(r request.CTX, scope model.AccountFileRemoval, observed []*model.FileInfo, hide *safetyPostHide) (*model.AccountFileRetirement, error) {
	if err := fs.CheckFileSearchPublication(r, false); err != nil {
		return nil, err
	}
	var field, scopeID string
	for _, candidate := range []struct{ field, id string }{{"postid", scope.PostID}, {"creatorid", scope.UserID}, {"id", scope.FileID}} {
		if candidate.id != "" {
			if scopeID != "" || !model.IsValidId(candidate.id) {
				return nil, store.ErrFileWriteFenced
			}
			field, scopeID = candidate.field, candidate.id
		}
	}
	if scopeID == "" {
		return nil, store.ErrFileWriteFenced
	}
	receiptScope := scopeID
	if scope.ImportPath != "" {
		uploadID, _, ok := strings.Cut(path.Base(scope.ImportPath), "_")
		if !ok || !model.IsValidId(uploadID) || scope.FileID == "" {
			return nil, store.ErrFileWriteFenced
		}
		// A completed legacy upload can have a different FileInfo ID. A lost
		// response is retried by upload name after the source FI is gone.
		receiptScope = uploadID
	}
	expected := map[string]*model.FileInfo{}
	var keys, ids, owners, channels []string
	for _, f := range observed {
		expected[f.Id] = f
		ids = append(ids, f.Id)
		channels = append(channels, f.ChannelId)
		for _, raw := range fileSlotKeys(f) {
			if raw != "" {
				key, err := fileKeyForNamespace(scope.Prefix, raw)
				if err != nil {
					return nil, err
				}
				keys = append(keys, key)
			}
		}
	}
	slices.Sort(keys)
	keys = slices.Compact(keys)
	work := &model.AccountFileRetirement{}
	err := fs.withWriteOwners(r, nil, func(ctx context.Context, tx *sqlx.Tx) error {
		if hide == nil || scope.StorageID != "" {
			if err := bindFileNamespace(ctx, tx, scope.AccountFileNamespace); err != nil {
				return err
			}
		} else if len(observed) != 0 {
			return store.ErrFileWriteFenced
		}
		var err error
		owners, err = fileOwnersForKeys(ctx, tx, keys)
		if err != nil {
			return err
		}
		if scope.UserID != "" {
			owners = append(owners, scope.UserID)
		}
		if hide != nil {
			if err = hide.collect(ctx, tx, ids); err != nil {
				return err
			}
			owners = append(owners, hide.owners...)
			channels = append(channels, hide.channels...)
		}
		slices.Sort(owners)
		owners = slices.Compact(owners)
		var locked []string
		if err := tx.SelectContext(ctx, &locked, "SELECT id FROM users WHERE id=ANY($1) ORDER BY id FOR UPDATE", pq.Array(owners)); err != nil {
			return err
		}
		if len(locked) != len(owners) {
			return store.ErrFileWriteFenced
		}
		if err := rejectBoundWriteOwners(ctx, tx, owners); err != nil {
			return err
		}
		if hide != nil {
			// A moderator can remove an item in an archived conversation without
			// reopening it. Take its ordinary locks and all affected post roots.
			if err := lockPurgePosts(ctx, tx, channels, hide.roots, hide.ids); err != nil {
				return err
			}
		} else {
			if err := lockConversationWrites(ctx, tx, channels); err != nil {
				return err
			}
			if scope.PostID != "" {
				if err := lockAttachmentPost(ctx, tx, scope.PostID); err != nil {
					return err
				}
				if _, err := tx.ExecContext(ctx, "SELECT id FROM posts WHERE id=$1 FOR UPDATE", scope.PostID); err != nil {
					return err
				}
			}
		}
		if err := guardFilePublications(ctx, tx, keys); err != nil {
			return err
		}
		after, err := fileOwnersForKeys(ctx, tx, keys)
		if err != nil {
			return err
		}
		for _, id := range after {
			if !slices.Contains(locked, id) {
				return store.ErrFileWriteFenced
			}
		}
		if scope.ImportPath != "" {
			var bound bool
			_, filename, _ := strings.Cut(path.Base(scope.ImportPath), "_")
			if err := tx.GetContext(ctx, &bound, "SELECT EXISTS(SELECT FROM fileinfo WHERE id=$1 AND path=$2 AND importuploadid=$3 AND name=$4 AND COALESCE(postid,'')='' AND COALESCE(channelid,'')='' FOR UPDATE)", scope.FileID, scope.ImportPath, receiptScope, model.SanitizeFilename(filename)); err != nil {
				return err
			}
			if !bound {
				return store.ErrFileWriteFenced
			}
		}
		var current []struct {
			model.FileInfo
			Owner       string
			SameStorage bool
		}
		err = tx.SelectContext(ctx, &current, `SELECT f.id,f.creatorid,COALESCE(f.postid,'') AS postid,COALESCE(f.channelid,'') AS channelid,f.path,
			COALESCE(f.previewpath,'') AS previewpath,COALESCE(f.thumbnailpath,'') AS thumbnailpath,f.createat,f.updateat,f.deleteat,f.size,
			`+purgeFileOwnerSQL+` AS owner, COALESCE(f.storageid,$2)=$2 AS samestorage FROM fileinfo f LEFT JOIN posts p ON p.id=f.postid WHERE f.`+field+"=$1 ORDER BY f.id FOR UPDATE OF f", scopeID, scope.StorageID)
		if err != nil {
			return err
		}
		if len(current) != len(observed) {
			return store.ErrFileWriteFenced
		}
		refByKey := map[string][]detachedFileSlot{}
		sizes := map[string]int64{}
		for _, f := range current {
			if !sameFileRemovalSnapshot(expected[f.Id], &f.FileInfo) || !f.SameStorage {
				return store.ErrFileWriteFenced
			}
			owner := f.Owner
			if !model.IsValidId(owner) || !slices.Contains(locked, owner) {
				return store.ErrFileWriteFenced
			}
			for i, raw := range fileSlotKeys(&f.FileInfo) {
				if raw != "" {
					key, _ := fileKeyForNamespace(scope.Prefix, raw)
					if i == 0 && f.Size >= 0 {
						if size, known := sizes[key]; known && size != f.Size {
							return store.ErrFileWriteFenced
						}
						sizes[key] = f.Size
					}
					refByKey[key] = append(refByKey[key], detachedFileSlot{f.Id, owner, []string{"original", "preview", "thumbnail"}[i], raw, f.PostId, f.ChannelId})
				}
			}
		}
		if err := rejectInventoryFileChange(ctx, tx, ids, nil); err != nil {
			return err
		}
		type retirement struct {
			Key   string             `json:"key"`
			Owner string             `json:"owner"`
			Refs  []detachedFileSlot `json:"refs"`
			Size  *int64             `json:"size"`
		}
		rows := make([]retirement, 0, len(keys))
		for _, key := range keys {
			refs := refByKey[key]
			row := retirement{Key: key, Owner: refs[0].Owner, Refs: refs}
			if n, known := sizes[key]; known {
				row.Size = &n
			}
			rows = append(rows, row)
		}
		payload, err := json.Marshal(rows)
		if err != nil {
			return err
		}
		result, err := tx.ExecContext(ctx, `INSERT INTO accountlegacyuploadpaths(storageid,storageprefix,objectkey,ownerid,scopeid,detachedrefs,expectedsize)
			SELECT $1,$2,key,owner,$3,refs,size FROM jsonb_to_recordset($4::jsonb) r(key text,owner text,refs jsonb,size bigint)
			ON CONFLICT(storageid,objectkey) DO UPDATE SET storageprefix=excluded.storageprefix,
			scopeid=CASE WHEN accountlegacyuploadpaths.scopeid='' THEN excluded.scopeid ELSE accountlegacyuploadpaths.scopeid END,
			detachedrefs=CASE WHEN accountlegacyuploadpaths.detachedrefs @> excluded.detachedrefs THEN accountlegacyuploadpaths.detachedrefs ELSE accountlegacyuploadpaths.detachedrefs||excluded.detachedrefs END,
			expectedsize=COALESCE(accountlegacyuploadpaths.expectedsize,excluded.expectedsize)
			WHERE NOT accountlegacyuploadpaths.deletedecided AND (accountlegacyuploadpaths.storageprefix IS NULL OR accountlegacyuploadpaths.storageprefix=excluded.storageprefix)
			AND (accountlegacyuploadpaths.expectedsize IS NULL OR excluded.expectedsize IS NULL OR accountlegacyuploadpaths.expectedsize=excluded.expectedsize)`,
			scope.StorageID, scope.Prefix, receiptScope, string(payload))
		if err != nil {
			return err
		}
		n, err := result.RowsAffected()
		if err != nil {
			return err
		}
		if n != int64(len(rows)) {
			return store.ErrFileWriteFenced
		}
		if _, err := tx.ExecContext(ctx, "DELETE FROM fileinfo WHERE id=ANY($1)", pq.Array(ids)); err != nil {
			return err
		}
		if scope.UserID != "" {
			// The ordinary final delete also owns its earlier interrupted work.
			_, err = tx.ExecContext(ctx, `UPDATE accountlegacyuploadpaths SET scopeid=$1,detachedrefs=jsonb_build_array(jsonb_build_object('id',$1::text,'owner',$1::text,'slot','previous-prefix','key',objectkey))
				WHERE ownerid=$1 AND storageid=$2 AND NOT deletedecided AND detachedrefs='[]'::jsonb`, scopeID, scope.StorageID)
			if err != nil {
				return err
			}
		}
		const sameScope = `storageid=$2 AND (scopeid=$1 OR ($3 AND (ownerid=$1 OR detachedrefs @> jsonb_build_array(jsonb_build_object('owner',$1::text)))) OR detachedrefs @> jsonb_build_array(jsonb_build_object('post',$1::text)) OR detachedrefs @> jsonb_build_array(jsonb_build_object('id',$1::text)))`
		if err = tx.SelectContext(ctx, &work.Keys, "SELECT objectkey FROM accountlegacyuploadpaths WHERE "+sameScope+" ORDER BY objectkey", scopeID, scope.StorageID, scope.UserID != ""); err != nil {
			return err
		}
		if err := tx.SelectContext(ctx, &work.Files, "SELECT DISTINCT f->>'id' AS id,COALESCE(f->>'post','') AS postid FROM accountlegacyuploadpaths CROSS JOIN LATERAL jsonb_array_elements(detachedrefs) f WHERE "+sameScope+" AND f->>'slot' IN('original','preview','thumbnail')", scopeID, scope.StorageID, scope.UserID != ""); err != nil {
			return err
		}
		if hide != nil {
			return hide.apply(ctx, tx, ids, work)
		}
		return nil

	})
	return work, err
}

func (s *SqlAccountFileWriteStore) TransferPublishedFile(r request.CTX, op *model.AccountFileWrite) error {
	return s.withWriteOwners(r, []string{op.OwnerID}, func(ctx context.Context, tx *sqlx.Tx) error {
		return changedOne(tx.ExecContext(ctx, `WITH retired AS (DELETE FROM accountfilewrites WHERE id=$1 AND generation=$2 AND storageid=$3 AND state='discarding' AND previouslylinked RETURNING ownerid,objectkey,storageid,size,CASE WHEN purpose IN('session','report') THEN fileid ELSE '' END scopeid)
			INSERT INTO accountlegacyuploadpaths(ownerid,objectkey,storageid,expectedsize,scopeid) SELECT ownerid,objectkey,storageid,size,scopeid FROM retired
			ON CONFLICT(storageid,objectkey) DO UPDATE SET expectedsize=excluded.expectedsize WHERE accountlegacyuploadpaths.ownerid=excluded.ownerid`, op.ID, op.Generation, op.StorageID))
	})
}

// Only detached FI slots require search/cache dispatch. Leave the original IDs
// in the ledger until every callback returns successfully; a retry is idempotent.
func retiredFileNotifications(ctx context.Context, tx *sqlx.Tx, storageID, key, owner string) ([]struct{ ID, PostID string }, error) {
	var files []struct{ ID, PostID string }
	err := tx.SelectContext(ctx, &files, `SELECT DISTINCT f->>'id' AS id,COALESCE(f->>'post','') AS postid FROM accountlegacyuploadpaths l
		CROSS JOIN LATERAL jsonb_array_elements(l.detachedrefs) f WHERE l.storageid=$1 AND ($2='' OR l.objectkey=$2) AND ($3='' OR f->>'owner'=$3)
		AND f->>'slot' IN('original','preview','thumbnail') AND NOT EXISTS(SELECT FROM fileinfo WHERE id=f->>'id')`, storageID, key, owner)
	return files, err
}

func dispatchRetiredFiles(files []struct{ ID, PostID string }, notify []model.AccountFileRetirementHook) error {
	for _, f := range files {
		if len(notify) != 1 || notify[0] == nil {
			return store.ErrFileWriteFenced
		}
		if err := notify[0](f.ID, f.PostID); err != nil {
			return err
		}
	}
	return nil
}

func notifyRetiredFiles(ctx context.Context, tx *sqlx.Tx, storageID, key string, notify []model.AccountFileRetirementHook) error {
	files, err := retiredFileNotifications(ctx, tx, storageID, key, "")
	if err != nil {
		return err
	}
	return dispatchRetiredFiles(files, notify)
}

func (s *SqlAccountFileWriteStore) RemoveLegacyUploadPath(r request.CTX, ns model.AccountFileNamespace, raw string, remove model.AccountFileRemove, notify ...model.AccountFileRetirementHook) error {
	if err := s.CheckFileSearchPublication(r, false); err != nil {
		return err
	}
	key, err := fileKeyForNamespace(ns.Prefix, raw)
	if err != nil {
		return err
	}
	var decided bool
	err = s.withWriteOwners(r, nil, func(ctx context.Context, tx *sqlx.Tx) error {
		if err := bindFileNamespace(ctx, tx, ns); err != nil {
			return err
		}
		var owner string
		if err := tx.GetContext(ctx, &owner, "SELECT ownerid FROM accountlegacyuploadpaths WHERE storageid=$1 AND objectkey=$2", ns.StorageID, raw); err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				return nil
			}
			return err
		}
		owners, err := fileKeyOwners(ctx, tx, key)
		if err != nil {
			return err
		}
		if owner != "" {
			owners = append(owners, owner)
		}
		if err = lockWriteOwners(ctx, tx, owners); err != nil {
			return err
		}
		if err = lockFileKeys(ctx, tx, []string{key}); err != nil {
			return err
		}
		after, err := fileKeyOwners(ctx, tx, key)
		if err != nil {
			return err
		}
		for _, id := range after {
			if !slices.Contains(owners, id) {
				return store.ErrFileWriteFenced
			}
		}
		var mismatch bool
		err = tx.QueryRowContext(ctx, "SELECT deletedecided,storageprefix IS NOT NULL AND storageprefix<>$3 FROM accountlegacyuploadpaths WHERE storageid=$1 AND objectkey=$2 FOR UPDATE", ns.StorageID, raw, ns.Prefix).Scan(&decided, &mismatch)
		if errors.Is(err, sql.ErrNoRows) {
			return nil
		}
		if err != nil {
			return err
		}
		if mismatch {
			return store.ErrFileWriteFenced
		}
		var pending bool
		if err = tx.GetContext(ctx, &pending, `SELECT EXISTS(SELECT FROM accountdeletionfileitems WHERE storageid=$1 AND account_file_ref(objectkey)=$2)
			OR EXISTS(SELECT FROM accountlegacyuploadpaths l CROSS JOIN LATERAL jsonb_array_elements(l.detachedrefs) f JOIN jobs j ON j.type='account_deletion' AND j.data->>'user_id'=f->>'owner' WHERE l.storageid=$1 AND l.objectkey=$3)`, ns.StorageID, key, raw); err != nil {
			return err
		}
		if pending {
			return store.ErrAccountDeletionPending
		}
		var excluded []string
		if err = tx.SelectContext(ctx, &excluded, `SELECT DISTINCT f->>'id' FROM accountlegacyuploadpaths l CROSS JOIN LATERAL jsonb_array_elements(detachedrefs) f WHERE l.storageid=$1 AND l.objectkey=$2 AND f->>'slot' LIKE 'raw-%'`, ns.StorageID, raw); err != nil {
			return err
		}
		var ownProfile string
		if err = tx.GetContext(ctx, &ownProfile, `SELECT COALESCE(max(f->>'owner'),'') FROM accountlegacyuploadpaths l CROSS JOIN LATERAL jsonb_array_elements(detachedrefs) f WHERE l.storageid=$1 AND l.objectkey=$2 AND f->>'slot'='profile'`, ns.StorageID, raw); err != nil {
			return err
		}
		shared, err := isSharedFileKey(ctx, tx, key, excluded, ownProfile)
		if err != nil {
			return err
		}
		if shared {
			if decided {
				return store.ErrFileWriteFenced
			}
			// The ordinary removal detached these exact rows and the surviving
			// primary reference now owns the bytes. A predecessor with no
			// detached rows stays in its original owner ledger for private purge.
			if err = notifyRetiredFiles(ctx, tx, ns.StorageID, raw, notify); err != nil {
				return err
			}
			var blocked bool
			if err = tx.GetContext(ctx, &blocked, "SELECT NOT "+supportedFileSearchSQL); err != nil {
				return err
			}
			if blocked {
				return store.ErrFileSearchPublication
			}
			_, err = tx.ExecContext(ctx, "DELETE FROM accountlegacyuploadpaths WHERE storageid=$1 AND objectkey=$2 AND NOT deletedecided AND detachedrefs<>'[]'::jsonb", ns.StorageID, raw)
			return err
		}
		decided = true
		return changedOne(tx.ExecContext(ctx, "UPDATE accountlegacyuploadpaths SET deletedecided=true,storageprefix=$3 WHERE storageid=$1 AND objectkey=$2", ns.StorageID, raw, ns.Prefix))
	})
	if err != nil || !decided {
		return err
	}
	// This connection holds only the physical key's execution lock. The durable
	// decision above remains visible if the requesting connection disappears.
	tx, err := s.GetMaster().DB().BeginTxx(r.Context(), nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if err = tryFileExecution(r.Context(), tx, ns.StorageID, key); err != nil {
		return err
	}
	var expected *int64
	if err = tx.QueryRowContext(r.Context(), "SELECT expectedsize FROM accountlegacyuploadpaths WHERE storageid=$1 AND objectkey=$2 AND storageprefix=$3 AND deletedecided", ns.StorageID, raw, ns.Prefix).Scan(&expected); errors.Is(err, sql.ErrNoRows) {
		return nil
	} else if err != nil {
		return err
	}
	if err = remove(key, expected); err != nil {
		return err
	}
	// Accept may have committed while the request was in flight. Leave all
	// provenance with the pending account until its private inventory adopts it.
	var owners []string
	if err = tx.SelectContext(r.Context(), &owners, `SELECT ownerid FROM accountlegacyuploadpaths WHERE storageid=$1 AND objectkey=$2 AND ownerid<>''
		UNION SELECT f->>'owner' FROM accountlegacyuploadpaths l CROSS JOIN LATERAL jsonb_array_elements(l.detachedrefs) f WHERE l.storageid=$1 AND l.objectkey=$2 AND f->>'owner'<>''`, ns.StorageID, raw); err != nil {
		return err
	}
	if err = lockWriteOwners(r.Context(), tx, owners); errors.Is(err, store.ErrAccountDeletionPending) {
		return nil
	} else if err != nil {
		return err
	}
	if err = notifyRetiredFiles(r.Context(), tx, ns.StorageID, raw, notify); err != nil {
		return err
	}
	err = changedOne(tx.ExecContext(r.Context(), "DELETE FROM accountlegacyuploadpaths WHERE storageid=$1 AND objectkey=$2 AND storageprefix=$3 AND deletedecided AND "+supportedFileSearchSQL, ns.StorageID, raw, ns.Prefix))
	if err != nil {
		return err
	}
	return tx.Commit()
}

// A legacy import may have a session, a finished FileInfo, or only the object
// listed by the import subsystem. Never derive the payload owner from its name.
func (s *SqlAccountFileWriteStore) RetireLegacyImport(r request.CTX, ns model.AccountFileNamespace, raw, uploadID string) ([]string, error) {
	if err := s.CheckFileSearchPublication(r, false); err != nil {
		return nil, err
	}
	key, err := fileKeyForNamespace(ns.Prefix, raw)
	if err != nil {
		return nil, err
	}
	var keys []string
	err = s.withWriteOwners(r, nil, func(ctx context.Context, tx *sqlx.Tx) error {
		if err := bindFileNamespace(ctx, tx, ns); err != nil {
			return err
		}
		var owner, sessionPath, channelID string
		if uploadID != "" {
			err := tx.QueryRowContext(ctx, "SELECT userid,path,COALESCE(channelid,'') FROM uploadsessions WHERE id=$1 AND type='import' AND account_file_ref(path||'.tmp')=$2", uploadID, key).Scan(&owner, &sessionPath, &channelID)
			if err != nil && !errors.Is(err, sql.ErrNoRows) {
				return err
			}
		}
		if owner == "" {
			// A managed append may already have moved the session. Never remove
			// a completed FI merely because an import directory entry has its key.
			if uploadID != "" {
				if err := tx.SelectContext(ctx, &keys, "SELECT objectkey FROM accountlegacyuploadpaths WHERE storageid=$1 AND scopeid=$2 ORDER BY objectkey", ns.StorageID, uploadID); err != nil {
					return err
				}
				if len(keys) > 0 {
					return nil
				}
			}
			if err := lockFileKeys(ctx, tx, []string{key}); err != nil {
				return err
			}
			if uploadID != "" && !strings.HasSuffix(raw, model.IncompleteUploadSuffix) {
				var referenced bool
				err := tx.GetContext(ctx, &referenced, `SELECT EXISTS(SELECT FROM fileinfo WHERE $1 IN(account_file_ref(path),account_file_ref(previewpath),account_file_ref(thumbnailpath)))`, key)
				if err != nil {
					return err
				}
				if referenced {
					return store.ErrFileWriteFenced
				}
			}
			return recordFileRetirement(ctx, tx, ns, key, "", "", nil)
		}
		ledgerOwner := owner
		if owner == model.UploadNoUserID {
			// The CLI import belongs to the installation. The exact persisted
			// type, session ID and path above are the admission for this case.
			ledgerOwner = ""
		} else if err := lockWriteOwners(ctx, tx, []string{owner}); err != nil {
			return err
		}
		if err := lockConversationWrites(ctx, tx, []string{channelID}); err != nil {
			return err
		}
		for _, suffix := range []string{"", ".part", ".tmp", ".tmp.part"} {
			k, err := fileKeyForNamespace(ns.Prefix, sessionPath+suffix)
			if err != nil {
				return err
			}
			keys = append(keys, k)
		}
		if err := lockFileKeys(ctx, tx, keys); err != nil {
			return err
		}
		if err := guardFilePublications(ctx, tx, keys); err != nil {
			return err
		}
		if err := changedOne(tx.ExecContext(ctx, "DELETE FROM uploadsessions WHERE id=$1 AND type='import' AND userid=$2 AND path=$3", uploadID, owner, sessionPath)); err != nil {
			return err
		}
		for i, k := range keys {
			ref := detachedFileSlot{uploadID, ledgerOwner, []string{"session", "session-part", "import-tmp", "import-part"}[i], k, "", ""}
			if err := recordFileRetirement(ctx, tx, ns, k, ledgerOwner, uploadID, []detachedFileSlot{ref}); err != nil {
				return err
			}
		}
		return nil
	})
	if err == nil && len(keys) == 0 {
		keys = []string{key}
	}
	return keys, err
}

func guardFilePublications(ctx context.Context, tx *sqlx.Tx, keys []string) error {
	if len(keys) == 0 {
		return nil
	}
	if err := lockFileKeys(ctx, tx, keys); err != nil {
		return err
	}
	var blocked bool
	err := tx.GetContext(ctx, &blocked, `WITH prefixes AS MATERIALIZED (
		 SELECT storageprefix AS prefix FROM accountlegacyuploadpaths WHERE deletedecided
		 UNION SELECT data->>'file_prefix' FROM jobs WHERE type='account_deletion' AND data ? 'file_prefix'
		), wanted AS MATERIALIZED (
		 SELECT DISTINCT prefix,account_file_key(raw,prefix) AS key FROM prefixes CROSS JOIN unnest($1::text[]) raw
		) SELECT EXISTS(SELECT FROM accountlegacyuploadpaths l JOIN wanted k ON k.prefix=l.storageprefix
		 AND k.key=account_file_key(l.objectkey,l.storageprefix) WHERE l.deletedecided)
		 OR EXISTS(SELECT FROM accountdeletionfileitems i JOIN jobs j ON j.id=i.jobid JOIN wanted k
		 ON k.prefix=j.data->>'file_prefix' AND k.key=account_file_key(i.objectkey,k.prefix))`, pq.Array(keys))
	if err != nil {
		return err
	}
	if blocked {
		return store.ErrFileWriteFenced
	}
	return nil
}

func (s *SqlAccountDeletionStore) RemoveFilePayloads(r request.CTX, files []*model.FileInfo, ns model.AccountFileNamespace, remove model.AccountFileRemove) error {
	if err := s.CheckFileSearchPublication(r, false); err != nil {
		return err
	}
	grouped := map[string][]detachedFileSlot{}
	var keys, ids, channels []string
	for _, f := range files {
		ids = append(ids, f.Id)
		channels = append(channels, f.ChannelId)
		for i, raw := range fileSlotKeys(f) {
			if raw != "" {
				key, err := fileKeyForNamespace(ns.Prefix, raw)
				if err != nil {
					return err
				}
				keys = append(keys, key)
				grouped[key] = append(grouped[key], detachedFileSlot{f.Id, "", []string{"raw-original", "raw-preview", "raw-thumbnail"}[i], raw, f.PostId, f.ChannelId})
			}
		}
	}
	slices.Sort(keys)
	keys = slices.Compact(keys)
	var work []string
	err := s.withWriteOwners(r, nil, func(ctx context.Context, tx *sqlx.Tx) error {
		if err := bindFileNamespace(ctx, tx, ns); err != nil {
			return err
		}
		owners := []string{}
		for _, key := range keys {
			found, err := fileKeyOwners(ctx, tx, key)
			if err != nil {
				return err
			}
			owners = append(owners, found...)
		}
		if err := lockWriteOwners(ctx, tx, owners); err != nil {
			return err
		}
		if err := lockConversationWrites(ctx, tx, channels); err != nil {
			return err
		}
		for _, f := range files {
			if err := lockAttachmentPost(ctx, tx, f.PostId); err != nil {
				return err
			}
		}
		if err := lockFileKeys(ctx, tx, keys); err != nil {
			return err
		}
		byID := map[string]string{}
		for _, f := range files {
			var owner string
			err := tx.GetContext(ctx, &owner, "SELECT "+purgeFileOwnerSQL+` FROM fileinfo f LEFT JOIN posts p ON p.id=f.postid
				WHERE f.id=$1 AND COALESCE(f.storageid,$2)=$2 AND f.path=$3 AND COALESCE(f.previewpath,'')=$4 AND COALESCE(f.thumbnailpath,'')=$5
				AND f.creatorid=$6 AND COALESCE(f.postid,'')=$7 AND COALESCE(f.channelid,'')=$8 AND f.createat=$9 AND f.updateat=$10 AND f.deleteat=$11 FOR SHARE OF f`, f.Id, ns.StorageID, f.Path, f.PreviewPath, f.ThumbnailPath, f.CreatorId, f.PostId, f.ChannelId, f.CreateAt, f.UpdateAt, f.DeleteAt)
			if err != nil {
				return err
			}
			if !slices.Contains(owners, owner) {
				return store.ErrFileWriteFenced
			}
			byID[f.Id] = owner
		}
		for _, key := range keys {
			if err := guardFilePublications(ctx, tx, []string{key}); err != nil {
				return err
			}
			found, err := fileKeyOwners(ctx, tx, key)
			if err != nil {
				return err
			}
			for _, id := range found {
				if !slices.Contains(owners, id) {
					return store.ErrFileWriteFenced
				}
			}
			shared, err := isSharedFileKey(ctx, tx, key, ids, "")
			if err != nil {
				return err
			}
			if shared {
				continue
			}
			refs := grouped[key]
			for i := range refs {
				refs[i].Owner = byID[refs[i].ID]
			}
			if err := recordFileRetirement(ctx, tx, ns, key, refs[0].Owner, "", refs); err != nil {
				return err
			}
			work = append(work, key)
		}
		return nil
	})
	if err != nil {
		return err
	}
	w := SqlAccountFileWriteStore{s.SqlStore}
	for _, key := range work {
		if err = w.RemoveLegacyUploadPath(r, ns, key, remove); err != nil {
			return err
		}
	}
	return nil
}
func (s *SqlAccountDeletionStore) RemoveLegacyProfile(r request.CTX, userID string, ns model.AccountFileNamespace, remove model.AccountFileRemove) error {
	if !model.IsValidId(userID) {
		return store.ErrFileWriteFenced
	}
	key := "users/" + userID + "/profile.png"
	err := s.withWriteOwners(r, []string{userID}, func(ctx context.Context, tx *sqlx.Tx) error {
		if err := bindFileNamespace(ctx, tx, ns); err != nil {
			return err
		}
		if err := guardFilePublications(ctx, tx, []string{key}); err != nil {
			return err
		}
		return recordFileRetirement(ctx, tx, ns, key, userID, userID, []detachedFileSlot{{userID, userID, "profile", key, "", ""}})
	})
	if err != nil {
		return err
	}
	return (&SqlAccountFileWriteStore{s.SqlStore}).RemoveLegacyUploadPath(r, ns, key, remove)
}
