// Copyright (c) 2015-present Mattermost, Inc.
// See LICENSE.txt for license information.

package sqlstore

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"net/url"
	"path"
	"regexp"
	"slices"
	"strings"

	"github.com/jmoiron/sqlx"
	"github.com/lib/pq"

	"github.com/builder-shin/orlu/platform/server/channels/store"
	"github.com/builder-shin/orlu/platform/server/public/model"
	"github.com/builder-shin/orlu/platform/server/public/shared/request"
)

// lockPurgeJob is called after locking the ordered users and affected resources.
// Taking the row lock separately makes expiry reflect time spent waiting.
func lockPurgeJob(ctx context.Context, tx *sqlx.Tx, lease model.AccountDeletionLease) (string, error) {
	var id, owner string
	if err := tx.GetContext(ctx, &id, "SELECT id FROM jobs WHERE id=$1 AND "+deletionJobType+" FOR UPDATE", lease.JobID); err != nil {
		return "", purgeLeaseError(err)
	}
	err := readPurgeOwner(ctx, tx, lease, &owner)
	return owner, err
}

func purgeLeaseError(err error) error {
	if errors.Is(err, sql.ErrNoRows) {
		return store.ErrAccountDeletionLeaseLost
	}
	return err
}

func readPurgeOwner(ctx context.Context, tx *sqlx.Tx, l model.AccountDeletionLease, owner *string) error {
	return purgeLeaseError(tx.GetContext(ctx, owner, `SELECT data->>'user_id' FROM jobs WHERE id=$1 AND `+deletionJobType+` AND status='in_progress'
        AND data->>'lease_owner'=$2 AND data->>'lease_generation'=$3::bigint::text AND (data->>'lease_until')::bigint>`+deletionNow, l.JobID, l.Owner, l.Generation))
}

// The pre-purge bot DM classification depends on memberships and post authors
// that later stages consume. Its proof is issued together with the inventory.
const deletionBotDMChecked = `data->>'bot_dm_checked'='true'`

func checkDeletionBotDMs(ctx context.Context, q sqlx.QueryerContext, owner string) error {
	var unsupported bool
	err := sqlx.GetContext(ctx, q, &unsupported, `SELECT EXISTS(
		SELECT FROM channelmembers a JOIN channels c ON c.id=a.channelid AND c.type='D'
		JOIN channelmembers peer ON peer.channelid=c.id AND peer.userid<>a.userid
		JOIN bots b ON b.userid=peer.userid
		WHERE a.userid=$1 AND NOT EXISTS(SELECT FROM channelmembers m WHERE m.channelid=c.id AND m.userid NOT IN (a.userid,peer.userid))
		AND (EXISTS(SELECT FROM posts p WHERE p.channelid=c.id AND p.userid=b.userid)
          OR EXISTS(SELECT FROM accountfilewrites w WHERE w.channelid=c.id AND w.ownerid=b.userid AND w.state<>'linked')
          OR EXISTS(SELECT FROM uploadsessions us WHERE us.channelid=c.id AND us.userid=b.userid)
		  OR EXISTS(SELECT FROM (
		     SELECT id FROM fileinfo WHERE channelid=c.id
		     UNION ALL SELECT f.id FROM posts link JOIN fileinfo f ON f.postid=link.id WHERE link.channelid=c.id
		     UNION ALL SELECT jsonb_array_elements_text(CASE WHEN left(trim(link.fileids),1)='[' THEN link.fileids::jsonb ELSE '[]'::jsonb END)
		       FROM posts link WHERE link.channelid=c.id
		   ) linked JOIN fileinfo f ON f.id=linked.id LEFT JOIN posts p ON p.id=f.postid
		   WHERE `+purgeFileOwnerSQL+`=b.userid)))`, owner)
	if err != nil {
		return err
	}
	if unsupported {
		return store.ErrAccountDeletionConflict
	}
	return nil
}

func (s *SqlAccountDeletionStore) withPurge(rctx request.CTX, l model.AccountDeletionLease, others []string, work func(context.Context, *sqlx.Tx, string) error) error {
	return s.withPurgeOwner(rctx, l, others, func(ctx context.Context, tx *sqlx.Tx, owner string) error {
		var checked bool
		if err := tx.GetContext(ctx, &checked, "SELECT EXISTS(SELECT FROM jobs WHERE id=$1 AND "+deletionBotDMChecked+")", l.JobID); err != nil {
			return err
		}
		if !checked {
			return store.ErrAccountDeletionConflict
		}
		return work(ctx, tx, owner)
	})
}

func (s *SqlAccountDeletionStore) withPurgeOwner(rctx request.CTX, l model.AccountDeletionLease, others []string, work func(context.Context, *sqlx.Tx, string) error) error {
	db := s.GetMaster()
	ctx, cancel := context.WithTimeout(rctx.Context(), db.queryTimeout)
	defer cancel()
	tx, err := db.DB().BeginTxx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	var owner string
	if err = readPurgeOwner(ctx, tx, l, &owner); err != nil {
		return err
	}
	var locked []string
	if err = tx.SelectContext(ctx, &locked, "SELECT id FROM users WHERE id=ANY($1) ORDER BY id FOR UPDATE", pq.Array(append(slices.Clone(others), owner))); err != nil {
		return err
	}
	if !slices.Contains(locked, owner) {
		return store.ErrFileWriteFenced
	}
	if _, err = tx.ExecContext(ctx, "SELECT set_config('orlu.file_prefix',COALESCE(data->>'file_prefix',''),true) FROM jobs WHERE id=$1", l.JobID); err != nil {
		return err
	}
	if err = work(ctx, tx, owner); err != nil {
		return err
	}
	if _, err = lockPurgeJob(ctx, tx, l); err != nil {
		return err
	}
	return tx.Commit()
}

// Freeze prevents new account payload publications. Capture all identities in a single
// primary transaction before consuming linked journals or removing any resource.
func (s *SqlAccountDeletionStore) PrepareFilePurge(rctx request.CTX, l model.AccountDeletionLease, actual, verified model.AccountFileNamespace) (string, error) {
	if err := s.CheckFileSearchPublication(rctx, false); err != nil {
		return "", err
	}
	storageID, prefix := actual.StorageID, actual.Prefix
	if len(storageID) != 64 || actual != verified {
		return "", store.ErrFileWriteFenced
	}
	var user string
	err := s.withPurgeOwner(rctx, l, nil, func(ctx context.Context, tx *sqlx.Tx, owner string) error {
		if err := checkDeletionOutgoingHooks(ctx, tx, owner); err != nil {
			return err
		}
		var supported bool
		if err := tx.GetContext(ctx, &supported, "SELECT "+supportedDeletionRemote); err != nil {
			return err
		}
		if !supported {
			return store.ErrAccountDeletionConflict
		}
		user = owner
		var checked bool
		var bound, priorPrefix string
		if err := tx.QueryRowContext(ctx, "SELECT COALESCE(data->>'file_storage',''),COALESCE(data->>'file_prefix',''), COALESCE("+deletionBotDMChecked+",false) FROM jobs WHERE id=$1", l.JobID).Scan(&bound, &priorPrefix, &checked); err != nil {
			return err
		}
		if bound != "" {
			if !checked {
				return store.ErrAccountDeletionConflict
			}
			if bound != storageID || priorPrefix != prefix {
				return store.ErrFileWriteFenced
			}
			return nil
		}
		if err := checkDeletionBotDMs(ctx, tx, owner); err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx, "SELECT set_config('orlu.file_prefix',$1,true)", prefix); err != nil {
			return err
		}
		const insert = `INSERT INTO accountdeletionfileitems(jobid,resourceid,slot,objectkey,storageid)
            SELECT $1,id,slot,key,storeid FROM (`
		const end = `) items WHERE COALESCE(key,'')<>'' ON CONFLICT DO NOTHING`
		_, err := tx.ExecContext(ctx, insert+`
            SELECT f.id,r.slot,r.key,COALESCE(f.storageid,$3) AS storeid FROM fileinfo f LEFT JOIN posts p ON p.id=f.postid
            CROSS JOIN LATERAL (VALUES ('original',f.path),('preview',f.previewpath),('thumbnail',f.thumbnailpath)) r(slot,key)
            WHERE `+purgeFileOwnerSQL+`=$2
            UNION ALL SELECT $2,'profile','users/'||$2||'/profile.png',$3
            UNION ALL SELECT u.id,r.slot,r.key,$3 FROM uploadsessions u CROSS JOIN LATERAL
            (VALUES ('session',u.path),('session-part',u.path||'.part'),('import-tmp',CASE WHEN u.type='import' THEN u.path||'.tmp' END),
              ('import-part',CASE WHEN u.type='import' THEN u.path||'.tmp.part' END)) r(slot,key) WHERE u.userid=$2
            AND (u.path NOT LIKE 'managed-files/%' OR r.slot='session')
            UNION ALL SELECT $2,'previous-prefix',objectkey,storageid FROM accountlegacyuploadpaths WHERE ownerid=$2
            UNION ALL SELECT r->>'id',r->>'slot',r->>'key',storageid FROM accountlegacyuploadpaths l CROSS JOIN LATERAL jsonb_array_elements(l.detachedrefs) r WHERE r->>'owner'=$2
            UNION ALL SELECT w.id,'linked',w.objectkey,w.storageid FROM accountfilewrites w WHERE w.ownerid=$2 AND (w.state='linked' OR w.previouslylinked)
            UNION ALL SELECT w.fileid,'report','admin_reports/batch_report_'||w.fileid||'.csv',w.storageid FROM accountfilewrites w
            WHERE w.ownerid=$2 AND w.purpose='report' AND w.state='linked' AND w.reportpart=-1
            UNION ALL SELECT w.fileid,'report-chunk','admin_reports/batch_report_'||w.fileid||'__'||w.reportpart::text||'.csv',w.storageid FROM accountfilewrites w
            WHERE w.ownerid=$2 AND w.purpose='report' AND w.state='linked' AND w.reportpart>=0
            UNION ALL SELECT j.id,'report','admin_reports/batch_report_'||j.id||'.csv',$3 FROM jobs j
            WHERE j.type=$4 AND j.data->>'requesting_user_id'=$2
            UNION ALL SELECT j.id,'report-chunk','admin_reports/batch_report_'||j.id||'__'||n::text||'.csv',$3 FROM jobs j
            CROSS JOIN LATERAL generate_series(0,COALESCE(NULLIF(j.data->>'file_count',''),'0')::integer) n
            WHERE j.type=$4 AND j.data->>'requesting_user_id'=$2
        `+end, l.JobID, owner, storageID, model.JobTypeExportUsersToCSV)
		if err != nil {
			return err
		}
		if _, err = tx.ExecContext(ctx, `UPDATE accountdeletionfileitems i SET expectedsize=f.size FROM fileinfo f WHERE i.jobid=$1 AND i.resourceid=f.id AND i.slot='original' AND f.size>=0`, l.JobID); err != nil {
			return err
		}
		if _, err = tx.ExecContext(ctx, `UPDATE accountdeletionfileitems i SET expectedsize=w.size FROM accountfilewrites w WHERE i.jobid=$1 AND i.resourceid=w.id AND i.slot='linked'`, l.JobID); err != nil {
			return err
		}
		if _, err = tx.ExecContext(ctx, `UPDATE accountdeletionfileitems i SET expectedsize=l.expectedsize FROM accountlegacyuploadpaths l
			WHERE i.jobid=$1 AND i.slot='previous-prefix' AND i.objectkey=l.objectkey AND i.storageid=l.storageid AND l.expectedsize IS NOT NULL`, l.JobID); err != nil {
			return err
		}
		var conflict bool
		if err = tx.GetContext(ctx, &conflict, `SELECT EXISTS(SELECT FROM accountdeletionfileitems WHERE jobid=$1 AND expectedsize IS NOT NULL GROUP BY account_file_ref(objectkey),storageid HAVING min(expectedsize)<>max(expectedsize))`, l.JobID); err != nil {
			return err
		}
		if conflict {
			return store.ErrFileWriteFenced
		}
		if _, err = tx.ExecContext(ctx, `WITH sizes AS (SELECT account_file_ref(objectkey) AS key,storageid,max(expectedsize) AS expected
			FROM accountdeletionfileitems WHERE jobid=$1 AND expectedsize IS NOT NULL GROUP BY 1,2)
			UPDATE accountdeletionfileitems i SET expectedsize=s.expected FROM sizes s
			WHERE i.jobid=$1 AND i.expectedsize IS NULL AND account_file_ref(i.objectkey)=s.key AND i.storageid=s.storageid`, l.JobID); err != nil {
			return err
		}
		if err = capturePostedFiles(ctx, tx, l, owner, storageID); err != nil {
			return err
		}
		var mismatch bool
		if err = tx.GetContext(ctx, &mismatch, `SELECT EXISTS(SELECT FROM accountdeletionfileitems WHERE jobid=$1 AND storageid<>$2)
            OR EXISTS(SELECT FROM accountfilewrites WHERE (ownerid=$3 OR sourceownerid=$3 OR actorid=$3) AND storageid<>$2)`, l.JobID, storageID, owner); err != nil {
			return err
		}
		var broken bool
		if err = tx.GetContext(ctx, &broken, `SELECT EXISTS(SELECT FROM users u WHERE u.id=$1 AND u.profilewriteid IS NOT NULL AND NOT EXISTS(
            SELECT FROM accountfilewrites w WHERE w.id=u.profilewriteid AND w.ownerid=u.id AND w.state='linked' AND w.purpose IN('profile','archive-profile') AND w.storageid=$2))
            OR EXISTS(SELECT FROM uploadsessions u WHERE u.userid=$1 AND u.path LIKE 'managed-files/%' AND NOT EXISTS(
            SELECT FROM accountfilewrites w WHERE w.objectkey=u.path AND w.ownerid=u.userid AND w.purpose='session' AND w.state='linked' AND w.storageid=$2))
            OR EXISTS(SELECT FROM fileinfo f WHERE f.importuploadid IS NOT NULL AND f.creatorid=$1 AND NOT EXISTS(
            SELECT FROM accountfilewrites w WHERE w.objectkey=f.path AND w.ownerid=$1 AND w.purpose='session' AND w.state='linked' AND w.storageid=$2))`, owner, storageID); err != nil {
			return err
		}
		if broken {
			return store.ErrFileWriteFenced
		}
		if mismatch {
			return store.ErrFileWriteFenced
		}
		if _, err = lockPurgeJob(ctx, tx, l); err != nil {
			return err
		}
		_, err = tx.ExecContext(ctx, `UPDATE jobs SET data=data||jsonb_build_object('file_storage',$2::text,'file_prefix',$3::text,'bot_dm_checked','true') WHERE id=$1`, l.JobID, storageID, prefix)
		return err
	})
	return user, err
}

func (s *SqlAccountDeletionStore) NextFilePurge(rctx request.CTX, l model.AccountDeletionLease) (*model.AccountFilePurgeItem, error) {
	var result *model.AccountFilePurgeItem
	err := s.withPurge(rctx, l, nil, func(ctx context.Context, tx *sqlx.Tx, owner string) error {
		var item model.AccountFilePurgeItem
		err := tx.GetContext(ctx, &item, `SELECT resourceid,slot,objectkey,storageid,expectedsize FROM accountdeletionfileitems
			WHERE jobid=$1 AND NOT done ORDER BY resourceid,slot,objectkey LIMIT 1`, l.JobID)
		if errors.Is(err, sql.ErrNoRows) {
			return nil
		}
		result = &item
		return err
	})
	return result, err
}

func checkPurgeItem(ctx context.Context, tx *sqlx.Tx, l model.AccountDeletionLease, item model.AccountFilePurgeItem) error {
	var valid bool
	err := tx.GetContext(ctx, &valid, `SELECT EXISTS(SELECT FROM accountdeletionfileitems WHERE jobid=$1 AND resourceid=$2 AND slot=$3 AND objectkey=$4 AND storageid=$5 AND NOT done)`, l.JobID, item.ResourceID, item.Slot, item.ObjectKey, item.StorageID)
	if err != nil {
		return err
	}
	if !valid {
		return store.ErrFileWriteFenced
	}
	return nil
}

// An independent surviving original can retain its legacy key. Verify the ID
// in the exact writer format against the actual row, never derive the owner
// from a path segment. Ambiguous provenance falls back to copying survivors.
var originalUploadKey = regexp.MustCompile(`^(?:[0-9]{8}/teams/[^/]*/channels/[^/]*/users/[^/]+/|bookmark/teams/[^/]*/channels/[^/]*/)([a-z0-9]{26})/[^/]+$`)

func purgeAlias(ctx context.Context, tx *sqlx.Tx, owner string, item model.AccountFilePurgeItem) (*model.AccountFileAlias, bool, error) {
	if err := lockFileKeys(ctx, tx, []string{item.ObjectKey}); err != nil {
		return nil, false, err
	}
	var canonical sql.NullString
	if err := tx.GetContext(ctx, &canonical, "SELECT account_file_ref($1)", item.ObjectKey); err != nil {
		return nil, false, err
	}
	if !canonical.Valid {
		return nil, false, store.ErrFileWriteFenced
	}
	item.ObjectKey = canonical.String
	if err := tryFileExecution(ctx, tx, item.StorageID, item.ObjectKey); err != nil {
		return nil, false, err
	}
	var uncommitted bool
	if err := tx.GetContext(ctx, &uncommitted, "SELECT EXISTS(SELECT FROM accountfilewrites WHERE objectkey=account_file_ref($1) AND state<>'linked' AND NOT previouslylinked)", item.ObjectKey); err != nil {
		return nil, false, err
	}
	if uncommitted {
		return nil, false, store.ErrFileWriteFenced
	}
	var refs []struct {
		model.AccountFileAlias
		StorageID string
		Pending   bool
	}
	err := tx.SelectContext(ctx, &refs, `SELECT f.id,COALESCE(f.path,'') AS path,COALESCE(f.previewpath,'') AS previewpath,COALESCE(f.thumbnailpath,'') AS thumbnailpath,
        COALESCE(f.mimetype,'') AS mimetype,COALESCE(f.channelid,'') AS channelid,COALESCE(f.postid,'') AS postid,f.updateat,f.createat,f.deleteat,
        `+purgeFileOwnerSQL+` AS ownerid,COALESCE(f.storageid,$2) AS storageid,
        EXISTS(SELECT FROM jobs j WHERE j.type='account_deletion' AND j.data->>'user_id'=`+purgeFileOwnerSQL+`) AS pending
        FROM fileinfo f LEFT JOIN posts p ON p.id=f.postid WHERE (account_file_key(f.path)=$1 OR account_file_key(f.previewpath)=$1 OR account_file_key(f.thumbnailpath)=$1
			OR (f.path<>'' AND account_file_key(f.path) IS NULL) OR (f.previewpath<>'' AND account_file_key(f.previewpath) IS NULL)
			OR (f.thumbnailpath<>'' AND account_file_key(f.thumbnailpath) IS NULL))
			AND $1 IN(account_file_ref(f.path),account_file_ref(f.previewpath),account_file_ref(f.thumbnailpath)) ORDER BY f.id`, item.ObjectKey, item.StorageID)
	if err != nil {
		return nil, false, err
	}
	match := originalUploadKey.FindStringSubmatch(path.Clean(item.ObjectKey))
	var first *model.AccountFileAlias
	for i := range refs {
		ref := &refs[i]
		if ref.StorageID != item.StorageID {
			return nil, false, store.ErrFileWriteFenced
		}
		if ref.OwnerID == owner || ref.Pending {
			continue
		}
		if !model.IsValidId(ref.OwnerID) {
			return nil, false, store.ErrFileWriteFenced
		}
		if len(match) > 0 && match[1] == ref.ID {
			return nil, true, nil
		}
		if first == nil {
			first = &ref.AccountFileAlias
		}
	}
	legacy, err := survivingPostedFile(ctx, tx, owner, item.ObjectKey)
	if err != nil || legacy {
		return nil, legacy, err
	}
	var retained bool
	err = tx.GetContext(ctx, &retained, `SELECT EXISTS(SELECT FROM uploadsessions u WHERE u.userid<>$2 AND account_file_ref($1) IN(account_file_ref(u.path),account_file_ref(u.path||'.part'),account_file_ref(u.path||'.tmp'),account_file_ref(u.path||'.tmp.part'))
          AND NOT EXISTS(SELECT FROM jobs WHERE type='account_deletion' AND data->>'user_id'=u.userid))
        OR EXISTS(SELECT FROM users u WHERE u.id<>$2 AND account_file_ref($1) IN('managed-files/'||u.profilewriteid,'users/'||u.id||'/profile.png')
          AND NOT EXISTS(SELECT FROM jobs WHERE type='account_deletion' AND data->>'user_id'=u.id))
        OR EXISTS(SELECT FROM accountfilewrites w WHERE w.ownerid<>$2 AND w.objectkey=$1 AND w.state='linked'
          AND NOT EXISTS(SELECT FROM jobs WHERE type='account_deletion' AND data->>'user_id'=w.ownerid))`, item.ObjectKey, owner)
	if err != nil || retained {
		return nil, retained, err
	}
	return first, false, nil
}

func (s *SqlAccountDeletionStore) FilePurgeAlias(rctx request.CTX, l model.AccountDeletionLease, item model.AccountFilePurgeItem) (*model.AccountFileAlias, bool, error) {
	var alias *model.AccountFileAlias
	var retained bool
	err := s.withPurge(rctx, l, nil, func(ctx context.Context, tx *sqlx.Tx, owner string) error {
		if err := checkPurgeItem(ctx, tx, l, item); err != nil {
			return err
		}
		var err error
		alias, retained, err = purgeAlias(ctx, tx, owner, item)
		return err
	})
	return alias, retained, err
}

func (s *SqlAccountDeletionStore) FinishFilePurgeItem(rctx request.CTX, l model.AccountDeletionLease, item model.AccountFilePurgeItem, retained bool) error {
	return s.withPurge(rctx, l, nil, func(ctx context.Context, tx *sqlx.Tx, owner string) error {
		if err := checkPurgeItem(ctx, tx, l, item); err != nil {
			return err
		}
		alias, keep, err := purgeAlias(ctx, tx, owner, item)
		if err != nil {
			return err
		}
		if alias != nil || retained != keep {
			return store.ErrFileWriteFenced
		}
		_, err = tx.ExecContext(ctx, "UPDATE accountdeletionfileitems SET done=true WHERE jobid=$1 AND objectkey=$2 AND storageid=$3", l.JobID, item.ObjectKey, item.StorageID)
		return err
	})
}

func (s *SqlAccountDeletionStore) RepairFileWrite(rctx request.CTX, l model.AccountDeletionLease, item model.AccountFilePurgeItem, alias model.AccountFileAlias, opID, transition, uploadID string, parts []model.AccountFilePart) (*model.AccountFileWrite, error) {
	var op *model.AccountFileWrite
	err := s.withPurge(rctx, l, []string{alias.OwnerID}, func(ctx context.Context, tx *sqlx.Tx, owner string) error {
		if err := checkPurgeItem(ctx, tx, l, item); err != nil {
			return err
		}
		if _, err := lockedReadOnlyConversations(ctx, tx, []string{alias.ChannelID}); err != nil {
			return err
		}
		var locked string
		if err := tx.GetContext(ctx, &locked, "SELECT id FROM fileinfo WHERE id=$1 FOR UPDATE", alias.ID); err != nil {
			return err
		}
		current, retained, err := purgeAlias(ctx, tx, owner, item)
		if err != nil {
			return err
		}
		if retained || current == nil || *current != alias {
			return store.ErrFileWriteFenced
		}
		if transition == "reserve" {
			op, err = scanFileWrite(tx.QueryRowContext(ctx, `INSERT INTO accountfilewrites
              (id,ownerid,fileid,sourcefileid,sourceownerid,channelid,purpose,storageid,state,generation,repairjobid,repairkey)
              VALUES($1,$2,$3,$3,$2,$4,'alias-repair',$5,'reserved',$6,$7,$8) RETURNING `+fileWriteFields,
				model.NewId(), alias.OwnerID, alias.ID, alias.ChannelID, item.StorageID, l.Generation, l.JobID, item.ObjectKey))
			return err
		}
		op, err = scanFileWrite(tx.QueryRowContext(ctx, `SELECT `+fileWriteFields+` FROM accountfilewrites WHERE id=$1 AND repairjobid=$2 AND repairkey=$3
            AND fileid=$4 AND ownerid=$5 AND generation=$6 AND storageid=$7 FOR UPDATE`, opID, l.JobID, item.ObjectKey, alias.ID, alias.OwnerID, l.Generation, item.StorageID))
		if err != nil {
			return err
		}
		switch transition {
		case "bind":
			if uploadID == "" {
				return store.ErrFileWriteFenced
			}
			return changedOne(tx.ExecContext(ctx, "UPDATE accountfilewrites SET state='uploading',uploadid=$2 WHERE id=$1 AND state='reserved'", opID, uploadID))
		case "renew":
			if op.State != model.FileWriteUploading {
				return store.ErrFileWriteFenced
			}
			return nil
		case "seal":
			manifest, size, err := fileWriteManifest(parts)
			if err != nil {
				return err
			}
			return changedOne(tx.ExecContext(ctx, "UPDATE accountfilewrites SET state='sealed',parts=$2,size=$3 WHERE id=$1 AND state='uploading'", opID, string(manifest), size))
		case "stored":
			return changedOne(tx.ExecContext(ctx, "UPDATE accountfilewrites SET state='stored' WHERE id=$1 AND state='sealed'", opID))
		case "commit":
			if op.State != model.FileWriteStored {
				return store.ErrFileWriteFenced
			}
			if err := changedOne(tx.ExecContext(ctx, `UPDATE fileinfo SET path=CASE WHEN account_file_ref(path)=account_file_ref($2) THEN $3 ELSE path END,
              previewpath=CASE WHEN account_file_ref(previewpath)=account_file_ref($2) THEN $3 ELSE previewpath END,thumbnailpath=CASE WHEN account_file_ref(thumbnailpath)=account_file_ref($2) THEN $3 ELSE thumbnailpath END,
              storageid=$4,updateat=GREATEST(updateat+1,`+deletionNow+`) WHERE id=$1`, alias.ID, item.ObjectKey, op.Key, item.StorageID)); err != nil {
				return err
			}
			return changedOne(tx.ExecContext(ctx, "UPDATE accountfilewrites SET state='linked',repairpostid=$2 WHERE id=$1", op.ID, alias.PostID))
		default:
			return store.ErrFileWriteFenced
		}
	})
	return op, err
}

const purgeUnpublished = `(repairjobid=$2 OR (state<>'linked' AND NOT previouslylinked AND (ownerid=$1 OR sourceownerid=$1 OR actorid=$1)))`

func (s *SqlAccountDeletionStore) NextFileCleanup(r request.CTX, l model.AccountDeletionLease, storageID string) (*model.AccountFileWrite, error) {
	var op *model.AccountFileWrite
	err := s.withPurge(r, l, nil, func(ctx context.Context, tx *sqlx.Tx, owner string) error {
		var err error
		op, err = scanFileWrite(tx.QueryRowContext(ctx, "SELECT "+fileWriteFields+" FROM accountfilewrites WHERE "+purgeUnpublished+" ORDER BY id LIMIT 1", owner, l.JobID))
		if errors.Is(err, sql.ErrNoRows) {
			return nil
		}
		if err != nil {
			return err
		}
		if op.StorageID != storageID {
			return store.ErrFileWriteFenced
		}
		return nil
	})
	return op, err
}

func (s *SqlAccountDeletionStore) ApplyFileCleanup(r request.CTX, l model.AccountDeletionLease, op *model.AccountFileWrite, step string) error {
	return s.withPurge(r, l, []string{op.OwnerID, op.SourceOwnerID, op.ActorID}, func(ctx context.Context, tx *sqlx.Tx, owner string) error {
		args := []any{owner, l.JobID, op.ID, op.Generation, op.StorageID}
		const where = " WHERE " + purgeUnpublished + " AND id=$3 AND generation=$4 AND storageid=$5"
		switch step {
		case "ack":
			return changedOne(tx.ExecContext(ctx, "DELETE FROM accountfilewrites"+where+" AND repairjobid=$2 AND state='linked' AND purpose='alias-repair'", args...))
		case "claim":
			return changedOne(tx.ExecContext(ctx, `UPDATE accountfilewrites SET state=CASE WHEN state='stored' THEN 'discarding' ELSE 'aborting' END,generation=generation+1`+where+" AND state IN('stored','reserved','uploading')", args...))
		case "stored":
			return changedOne(tx.ExecContext(ctx, "UPDATE accountfilewrites SET state='stored'"+where+" AND state='sealed'", args...))
		case "finish":
			return changedOne(tx.ExecContext(ctx, "DELETE FROM accountfilewrites"+where+" AND state=$6 AND state IN('aborting','discarding')", append(args, op.State)...))
		default:
			return store.ErrFileWriteFenced
		}
	})
}

func (s *SqlAccountDeletionStore) FinishFilePurge(r request.CTX, l model.AccountDeletionLease, storageID string, notify ...model.AccountFileRetirementHook) error {
	if err := s.CheckFileSearchPublication(r, false); err != nil {
		return err
	}
	// Accept fences new detached rows for this owner. Release the database
	// locks before dispatching external search/cache work, then recheck the
	// private lease at the final file-clean checkpoint.
	var files []struct{ ID, PostID string }
	err := s.withPurge(r, l, nil, func(ctx context.Context, tx *sqlx.Tx, owner string) error {
		if _, err := lockPurgeJob(ctx, tx, l); err != nil {
			return err
		}
		var err error
		files, err = retiredFileNotifications(ctx, tx, storageID, "", owner)
		return err
	})
	if err != nil {
		return err
	}
	if err = dispatchRetiredFiles(files, notify); err != nil {
		return err
	}
	return s.withPurge(r, l, nil, func(ctx context.Context, tx *sqlx.Tx, owner string) error {
		if _, err := lockPurgeJob(ctx, tx, l); err != nil {
			return err
		}
		return changedOne(tx.ExecContext(ctx, `UPDATE jobs SET data=data||jsonb_build_object('file_clean','true') WHERE id=$2 AND data->>'file_storage'=$3
          AND NOT EXISTS(SELECT FROM accountdeletionfileitems WHERE jobid=$2 AND NOT done)
          AND NOT EXISTS(SELECT FROM accountfilewrites WHERE `+purgeUnpublished+`) AND `+supportedFileSearchSQL, owner, l.JobID, storageID))
	})
}

// A legacy metadata writer may supply a new row ID for bytes still referenced
// by another user. Serialize admission against the owners of the actual keys.
func lockLegacyFileChange(ctx context.Context, tx *sqlx.Tx, ids, keys, extraOwners []string) error {
	owners, err := legacyFileChangeOwners(ctx, tx, ids, keys)
	if err != nil {
		return err
	}
	if err = lockWriteOwners(ctx, tx, append(owners, extraOwners...)); err != nil {
		return err
	}
	return rejectInventoryFileChange(ctx, tx, ids, keys)
}

func legacyFileChangeOwners(ctx context.Context, tx *sqlx.Tx, ids, keys []string) ([]string, error) {
	var owners []string
	err := tx.SelectContext(ctx, &owners, "SELECT DISTINCT account FROM (SELECT "+purgeFileOwnerSQL+` AS account
		FROM fileinfo f LEFT JOIN posts p ON p.id=f.postid WHERE f.id=ANY($1) OR account_file_ref(f.path)=ANY($2)
		OR account_file_ref(f.previewpath)=ANY($2) OR account_file_ref(f.thumbnailpath)=ANY($2)) r
		JOIN users u ON u.id=r.account`, pq.Array(ids), pq.Array(keys))
	if err != nil {
		return nil, err
	}
	for _, key := range keys {
		related, err := fileKeyOwners(ctx, tx, key)
		if err != nil {
			return nil, err
		}
		owners = append(owners, related...)
	}
	return owners, nil
}

func rejectInventoryFileChange(ctx context.Context, tx *sqlx.Tx, ids, keys []string) error {
	var bound bool
	if err := tx.GetContext(ctx, &bound, "SELECT EXISTS(SELECT FROM accountdeletionfileitems WHERE resourceid=ANY($1) OR account_file_ref(objectkey)=ANY($2))", pq.Array(ids), pq.Array(keys)); err != nil {
		return err
	}
	if bound {
		return store.ErrAccountDeletionPending
	}
	return nil
}

// Old delivered CSVs used the system bot's ID and a fixed job-derived filename.
// Confirm the requesting job and bot DM before attributing such an attachment.
const purgeFileOwnerSQL = `COALESCE(f.payloadownerid,CASE WHEN f.path LIKE 'admin_reports/batch_report_%' THEN
    (SELECT j.data->>'requesting_user_id' FROM jobs j JOIN users bot ON bot.id=f.creatorid AND bot.username='` + model.BotSystemBotUsername + `'
       JOIN bots b ON b.userid=bot.id
       WHERE j.type='` + model.JobTypeExportUsersToCSV + `' AND j.id=substring(f.path FROM '^admin_reports/batch_report_([a-z0-9]{26})[.]csv$')
       AND ((COALESCE(f.postid,'')='' AND COALESCE(f.channelid,'')='') OR EXISTS(
         SELECT FROM channels c WHERE c.id=COALESCE(NULLIF(f.channelid,''),p.channelid) AND c.type='D'
          AND c.name=LEAST(bot.id,j.data->>'requesting_user_id')||'__'||GREATEST(bot.id,j.data->>'requesting_user_id')))) END,` + filePayloadOwnerSQL + `)`

var legacyPostedName = regexp.MustCompile(`^/([a-z0-9]{26})/([a-z0-9]{26})/([a-z0-9]{26})/([^/]+)$`)

// Preserve the old post ID as the resource identity when no FileInfo ever existed.
func capturePostedFiles(ctx context.Context, tx *sqlx.Tx, l model.AccountDeletionLease, owner, storageID string) error {
	var posts []struct{ ID, ChannelID, TeamID, Filenames string }
	err := tx.SelectContext(ctx, &posts, `SELECT p.id,p.channelid,COALESCE(c.teamid,'') AS teamid,p.filenames
        FROM posts p LEFT JOIN channels c ON c.id=p.channelid WHERE p.userid=$1 AND COALESCE(p.filenames,'') NOT IN ('','[]','null')`, owner)
	if err != nil {
		return err
	}
	for _, post := range posts {
		keys, err := legacyPostedKeys(post.ChannelID, owner, post.TeamID, post.Filenames)
		if err != nil {
			return err
		}
		slot := "posted"
		if post.TeamID == "" {
			slot = "posted-dm"
		}
		for _, key := range keys {
			if _, err = tx.ExecContext(ctx, `INSERT INTO accountdeletionfileitems(jobid,resourceid,slot,objectkey,storageid) VALUES($1,$2,$3,$4,$5) ON CONFLICT DO NOTHING`, l.JobID, post.ID, slot, key, storageID); err != nil {
				return err
			}
		}
	}
	return nil
}

func legacyPostedKeys(channel, owner, team, encodedNames string) ([]string, error) {
	var keys, names []string
	if err := json.Unmarshal([]byte(encodedNames), &names); err != nil {
		return nil, err
	}
	for _, name := range names {
		f := legacyPostedName.FindStringSubmatch(name)
		if len(f) != 5 || f[1] != channel || f[2] != owner {
			return nil, store.ErrFileWriteFenced
		}
		decoded, err := url.QueryUnescape(f[4])
		if err != nil || decoded == "" || decoded == "." || decoded == ".." || path.Base(decoded) != decoded {
			return nil, store.ErrFileWriteFenced
		}
		prefix := path.Join("channels", channel, "users", owner, f[3])
		if team != "" {
			if !model.IsValidId(team) {
				return nil, store.ErrFileWriteFenced
			}
			prefix = path.Join("teams", team, prefix)
		}
		keys = append(keys, path.Join(prefix, decoded))
		info := model.NewInfo(decoded)
		if info.IsImage() && !info.IsSvg() {
			ext := ".jpg"
			if info.MimeType == "image/png" {
				ext = ".png"
			}
			stem := strings.TrimSuffix(decoded, path.Ext(decoded))
			keys = append(keys, path.Join(prefix, stem+"_preview"+ext), path.Join(prefix, stem+"_thumb"+ext))
		}
	}
	return keys, nil
}
func (s *SqlAccountDeletionStore) ExpandPostedDMFile(r request.CTX, l model.AccountDeletionLease, item model.AccountFilePurgeItem, storageTeams []string) error {
	if item.Slot != "posted-dm" {
		return store.ErrFileWriteFenced
	}
	return s.withPurge(r, l, nil, func(ctx context.Context, tx *sqlx.Tx, owner string) error {
		if err := checkPurgeItem(ctx, tx, l, item); err != nil {
			return err
		}
		for _, id := range storageTeams {
			if !model.IsValidId(id) {
				return store.ErrFileWriteFenced
			}
		}
		// Include known teams even on a provider whose parent-prefix MPU
		// listing is incomplete. Each resulting key is checked individually.
		_, err := tx.ExecContext(ctx, `INSERT INTO accountdeletionfileitems(jobid,resourceid,slot,objectkey,storageid)
            SELECT $1,$2,'posted','teams/'||id||'/'||$3,$4 FROM (SELECT id FROM teams UNION SELECT teamid FROM teammembers
            UNION SELECT unnest($5::text[])) t WHERE id IS NOT NULL AND id<>'' ON CONFLICT DO NOTHING`, l.JobID, item.ResourceID, item.ObjectKey, item.StorageID, pq.Array(storageTeams))
		if err != nil {
			return err
		}
		return changedOne(tx.ExecContext(ctx, "UPDATE accountdeletionfileitems SET done=true WHERE jobid=$1 AND resourceid=$2 AND slot='posted-dm' AND objectkey=$3", l.JobID, item.ResourceID, item.ObjectKey))
	})
}

func survivingPostedFile(ctx context.Context, tx *sqlx.Tx, deleting, key string, onlyPost ...string) (bool, error) {
	key = path.Clean(key)
	parts := strings.Split(key, "/")
	if len(parts) != 8 || parts[0] != "teams" || parts[2] != "channels" || parts[4] != "users" || parts[5] == deleting {
		return false, nil
	}
	postID := ""
	if len(onlyPost) > 0 {
		postID = onlyPost[0]
		if !model.IsValidId(postID) {
			return false, store.ErrFileWriteFenced
		}
	}
	var posts []struct {
		ChannelID, UserID, Filenames string
	}
	if err := tx.SelectContext(ctx, &posts, `SELECT p.channelid,p.userid,p.filenames
        FROM posts p JOIN channels c ON c.id=p.channelid WHERE ($4='' OR p.id=$4) AND p.channelid=$1 AND p.userid=$2
        AND (c.teamid=$3 OR (c.type IN('D','G') AND COALESCE(c.teamid,'')=''))
        AND COALESCE(p.filenames,'') NOT IN('','[]','null') AND ($5 OR NOT EXISTS(
        SELECT FROM jobs j WHERE j.type='account_deletion' AND j.data->>'user_id'=p.userid))`, parts[3], parts[5], parts[1], postID, deleting == ""); err != nil {
		return false, err
	}
	for _, post := range posts {
		keys, err := legacyPostedKeys(post.ChannelID, post.UserID, parts[1], post.Filenames)
		if err != nil {
			return false, err
		}
		if slices.Contains(keys, key) {
			return true, nil
		}
	}
	return false, nil
}
