// Copyright (c) 2015-present Mattermost, Inc. All Rights Reserved.
// See LICENSE.txt for license information.

package sqlstore

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"slices"
	"strings"

	"github.com/jmoiron/sqlx"
	"github.com/lib/pq"

	"github.com/builder-shin/orlu/platform/server/channels/store"
	"github.com/builder-shin/orlu/platform/server/public/model"
	"github.com/builder-shin/orlu/platform/server/public/shared/request"
)

// Domain tables below all carry the same typed userid ownership column.
// Each primary-key order stays stable across retries and concurrent jobs.
// Memberships are last: custody and conversation titles depend on them.
var deletionOwnedMetadata = []struct{ table, order string }{
	{"scheduledrecaps", "id"}, {"recaps", "id"}, {"scheduledposts", "id"},
	{"drafts", "channelid,rootid"}, {"threadmemberships", "postid"},
	{"sidebarchannels", "categoryid,channelid"}, {"sidebarcategories", "id"},
	{"preferences", "category,name"}, {"channelmemberhistory", "channelid,jointime"},
	{"groupmembers", "groupid"}, {"usertermsofservice", "userid"},
	{"recentsearches", "searchpointer"}, {"status", "userid"}, {"productnoticeviewstate", "noticeid"},
	{"notifyadmin", "requiredfeature,requiredplan"}, {"audits", "id"},
	{"channeljoinrequests", "id"}, {"sharedchannelusers", "id"},
	{"contentflaggingcommonreviewers", "userid"}, {"contentflaggingteamreviewers", "teamid"},
	{"teammembers", "teamid"},
}

func purgeOwnedMetadata(ctx context.Context, tx *sqlx.Tx, owner string) (bool, error) {
	for _, rows := range deletionOwnedMetadata {
		q := "DELETE FROM " + rows.table + " WHERE ctid IN (SELECT ctid FROM " + rows.table + " WHERE userid=$1 ORDER BY " + rows.order + " LIMIT 256 FOR UPDATE)"
		result, err := tx.ExecContext(ctx, q, owner)
		if err != nil {
			return false, err
		}
		n, err := result.RowsAffected()
		if err != nil || n > 0 {
			return n > 0, err
		}
	}
	return false, nil
}

const supportedDeletionRemote = `NOT EXISTS(SELECT FROM sharedchannels) AND NOT EXISTS(SELECT FROM sharedchannelremotes) AND NOT EXISTS(SELECT FROM remoteclusters)`

const deletionMetadataReady = `data->>'phase'='frozen' AND data->>'file_storage'=$2 AND COALESCE(data->>'file_prefix','')=$3
 AND data->>'file_clean'='true' AND data->>'post_relations_clean'='true' AND data->>'post_clean'='true'
 AND NOT data ? 'post_batch' AND ` + deletionBotDMChecked + " AND " + supportedDeletionRemote + " AND " + supportedFileSearchSQL

// Keep positive evidence even for a user who never uploaded a file: F2
// captures and verifies the fixed profile path for every accepted account.
func verifyMetadataFiles(ctx context.Context, tx *sqlx.Tx, owner, job string, ns model.AccountFileNamespace) error {
	var ready bool
	err := tx.GetContext(ctx, &ready, `SELECT EXISTS(SELECT FROM accountdeletionfileitems WHERE jobid=$1 AND resourceid=$2 AND slot='profile'
          AND objectkey='users/'||$2::text||'/profile.png' AND storageid=$3 AND done)
       AND NOT EXISTS(SELECT FROM accountdeletionfileitems WHERE jobid=$1 AND (NOT done OR storageid<>$3))
       AND NOT EXISTS(SELECT FROM fileinfo f LEFT JOIN posts p ON p.id=f.postid WHERE `+purgeFileOwnerSQL+`=$2)
       AND NOT EXISTS(SELECT FROM posts p WHERE `+deletionPostAuthor("p", "$2")+`)
       AND NOT EXISTS(SELECT FROM accountfilewrites WHERE repairjobid=$1 OR (state<>'linked' AND NOT previouslylinked AND (ownerid=$2 OR sourceownerid=$2 OR actorid=$2)))`, job, owner, ns.StorageID)
	if err != nil {
		return err
	}
	if !ready {
		return store.ErrFileWriteFenced
	}
	return verifyDeletionBotDMs(ctx, tx, owner)
}

func readMetadataBatch(ctx context.Context, tx *sqlx.Tx, job string, ns model.AccountFileNamespace) (*model.AccountMetadataPurgeBatch, error) {
	var pending string
	err := tx.GetContext(ctx, &pending, "SELECT COALESCE(data->>'metadata_batch','') FROM jobs WHERE id=$1 AND "+deletionMetadataReady, job, ns.StorageID, ns.Prefix)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, store.ErrFileWriteFenced
	}
	if err != nil {
		return nil, err
	}
	batch := &model.AccountMetadataPurgeBatch{}
	if pending != "" {
		if json.Unmarshal([]byte(pending), batch) != nil || !model.IsValidId(batch.Token) || !model.IsValidId(batch.UserID) {
			return nil, store.ErrAccountDeletionConflict
		}
		if batch.SafetyReportID != "" {
			if err := loadSafetyHideCheckpoint(ctx, tx, batch); err != nil {
				return nil, err
			}
		}
	}
	return batch, nil
}

// The SQL store has no in-process metadata cache.
func (*SqlAccountDeletionStore) FlushMetadataCaches(userID string) error { return nil }

// Identify the source whose open archive readers must exit outside database locks.
func (s *SqlAccountDeletionStore) MetadataOwner(r request.CTX, l model.AccountDeletionLease) (string, error) {
	var owner string
	err := s.withLockedJob(r, l.JobID, func(ctx context.Context, tx *sqlx.Tx) error {
		return readPurgeOwner(ctx, tx, l, &owner)
	})
	return owner, err
}

// A missing User is admitted only to replay the exact post-delete notification
// for this job. All resource mutations require the frozen User and lease.
func (s *SqlAccountDeletionStore) PurgeMetadataBatch(r request.CTX, l model.AccountDeletionLease, ns model.AccountFileNamespace, ack string) (*model.AccountMetadataPurgeBatch, error) {
	if err := s.CheckFileSearchPublication(r, false); err != nil {
		return nil, err
	}
	db := s.GetMaster()
	ctx, cancel := context.WithTimeout(r.Context(), db.queryTimeout)
	defer cancel()
	tx, err := db.DB().BeginTxx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()
	if _, err = tx.ExecContext(ctx, deletionAdminLock); err != nil {
		return nil, err
	}
	var owner string
	if err = readPurgeOwner(ctx, tx, l, &owner); err != nil {
		return nil, err
	}
	pending, err := readMetadataBatch(ctx, tx, l.JobID, ns)
	if err != nil {
		return nil, err
	}
	if pending.Token != "" {
		if _, err = lockPurgeJob(ctx, tx, l); err != nil {
			return nil, err
		}
		pending, err = readMetadataBatch(ctx, tx, l.JobID, ns)
		if err != nil {
			return nil, err
		}
		if pending.UserID != owner {
			return nil, store.ErrAccountDeletionConflict
		}
		var userExists bool
		if err := tx.GetContext(ctx, &userExists, "SELECT EXISTS(SELECT FROM users WHERE id=$1)", owner); err != nil {
			return nil, err
		}
		if pending.Final == userExists {
			return nil, store.ErrAccountDeletionConflict
		}
		if ack != "" && ack == pending.Token && !pending.Final {
			if pending.SafetyHide != nil {
				if err := finishSafetyHide(ctx, tx, pending.SafetyReportID, pending.SafetyHideToken); err != nil {
					return nil, err
				}
			}
			if _, err = tx.ExecContext(ctx, "UPDATE jobs SET data=data-'metadata_batch' WHERE id=$1", l.JobID); err != nil {
				return nil, err
			}
			pending = &model.AccountMetadataPurgeBatch{}
		}
		return pending, tx.Commit()
	}
	if ack != "" {
		return nil, store.ErrAccountDeletionConflict
	}
	var custodian string
	err = tx.GetContext(ctx, &custodian, deletionAdmins+` SELECT id FROM system_admins a WHERE id<>$2 AND NOT EXISTS(SELECT FROM jobs j WHERE j.type='account_deletion' AND j.data->>'user_id'=a.id) ORDER BY id LIMIT 1`, deletionRoleSeparators, owner)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return nil, err
	}
	if _, err = tx.ExecContext(ctx, "SELECT id FROM users WHERE id=ANY($1) ORDER BY id FOR UPDATE", pq.Array([]string{owner, custodian})); err != nil {
		return nil, err
	}
	var user model.User
	if err = tx.GetContext(ctx, &user, "SELECT id,username,email FROM users WHERE id=$1 AND deleteat>0", owner); err != nil {
		return nil, err
	}
	if err = bindFileNamespace(ctx, tx, ns); err != nil {
		return nil, err
	}
	initial, err := readMetadataBatch(ctx, tx, l.JobID, ns)
	if err != nil {
		return nil, err
	}
	if initial.Token != "" {
		return nil, store.ErrAccountDeletionConflict
	}
	if err = verifyMetadataFiles(ctx, tx, owner, l.JobID, ns); err != nil {
		return nil, err
	}
	batch := &model.AccountMetadataPurgeBatch{}
	if err = s.cleanMetadata(ctx, tx, &user, custodian, l.JobID, batch); err != nil {
		return nil, err
	}
	if _, err = lockPurgeJob(ctx, tx, l); err != nil {
		return nil, err
	}
	if batch.Token != "" {
		batch.UserID = owner
		encoded, err := json.Marshal(batch)
		if err != nil {
			return nil, err
		}
		if err = changedOne(tx.ExecContext(ctx, "UPDATE jobs SET data=data||jsonb_build_object('metadata_batch',$2::text) WHERE id=$1", l.JobID, string(encoded))); err != nil {
			return nil, err
		}
	}
	if _, err = lockPurgeJob(ctx, tx, l); err != nil {
		return nil, err
	}
	return batch, tx.Commit()
}

func (s *SqlAccountDeletionStore) FinalizeDeletion(r request.CTX, l model.AccountDeletionLease, ack string) error {
	if !model.IsValidId(ack) {
		return store.ErrAccountDeletionConflict
	}
	return s.withLockedJob(r, l.JobID, func(ctx context.Context, tx *sqlx.Tx) error {
		var owner string
		if err := readPurgeOwner(ctx, tx, l, &owner); err != nil {
			return err
		}
		// The hub has acknowledged the final batch. Reopen the independent
		// proof here, after locking the job, before discarding that replay token.
		if s.verifiedDeletionNamespaceFn == nil {
			return store.ErrAccountDeletionDenied
		}
		ns, err := s.verifiedDeletionNamespaceFn()
		if err != nil || ns == nil || !deletionReceiptHashPattern.MatchString(ns.StorageID) {
			return store.ErrAccountDeletionDenied
		}
		if err := verifyDeletionBotDMs(ctx, tx, owner); err != nil {
			return err
		}
		return changedOne(tx.ExecContext(ctx, `UPDATE jobs SET status='success',progress=100,lastactivityat=`+deletionNow+`,
          data=jsonb_build_object('receipt_hash',data->>'receipt_hash','requested_at',data->>'requested_at')
          WHERE id=$1 AND type='account_deletion' AND data->>'phase'='frozen' AND status='in_progress'
          AND NOT pg_is_in_recovery() AND data->>'accepted_storage'=$6 AND data->>'accepted_prefix'=$7
          AND (data->>'metadata_batch')::jsonb @> jsonb_build_object('Final',true,'Token',$2::text,'UserID',$3::text)
          AND data->>'lease_owner'=$4 AND data->>'lease_generation'=$5::bigint::text
          AND (data->>'lease_until')::bigint>`+deletionNow+` AND `+deletionBotDMChecked+` AND `+supportedDeletionRemote+` AND `+supportedFileSearchSQL+`
          AND NOT EXISTS(SELECT FROM (`+deletionPinnedBotPeers+`$3) dm WHERE
             EXISTS(SELECT FROM channels c WHERE c.id=dm.channel AND (c.name IS DISTINCT FROM 'deleted-'||c.id OR NOT COALESCE(c.props @> '{"account_deletion_read_only":true}',false)))
             OR EXISTS(SELECT FROM channelmembers m WHERE m.channelid=dm.channel AND m.userid IN(dm.bot,$3))
             OR EXISTS(SELECT FROM channelmemberhistory m WHERE m.channelid=dm.channel AND m.userid=dm.bot)
             OR EXISTS(SELECT FROM preferences p WHERE p.userid=dm.bot AND p.category='direct_channel_show' AND p.name=$3))
          AND NOT EXISTS(SELECT FROM preferences WHERE category='blocked_user' AND (userid=$3 OR name=$3))
          AND NOT EXISTS(SELECT FROM safetyreports WHERE reporterid=$3 OR targetid=$3 OR reviewerid=$3)
          AND NOT EXISTS(SELECT FROM outgoingwebhooks WHERE creatorid=$3) AND NOT EXISTS(SELECT FROM users WHERE id=$3) AND NOT EXISTS(SELECT FROM accountdeletionfileitems WHERE jobid=$1)`, l.JobID, ack, owner, l.Owner, l.Generation, ns.StorageID, ns.Prefix))
	})
}

func purgeRemainingInvitations(ctx context.Context, tx *sqlx.Tx, user *model.User) error {
	var invites []struct{ Type, Extra string }
	if err := tx.SelectContext(ctx, &invites, `SELECT DISTINCT type,extra FROM tokens WHERE type IN ('team_invitation','guest_invitation','guest_magic_link_invitation') AND extra IS NOT NULL`); err != nil {
		return err
	}
	for _, i := range invites {
		sender, email := invitationOwners(i.Extra)
		if email == user.Email {
			if _, err := tx.ExecContext(ctx, "DELETE FROM tokens WHERE type=$1 AND extra=$2", i.Type, i.Extra); err != nil {
				return err
			}
		} else if sender == user.Id {
			// The invitation belongs to the other recipient. Drop only
			// admission to the channels that depended on this inviter.
			slots := model.MapFromJSON(strings.NewReader(i.Extra))
			delete(slots, "senderId")
			delete(slots, "channels")
			if _, err := tx.ExecContext(ctx, "UPDATE tokens SET extra=$3 WHERE type=$1 AND extra=$2", i.Type, i.Extra, model.MapToJSON(slots)); err != nil {
				return err
			}
		}
	}
	return nil
}

func purgeMembershipChannels(ctx context.Context, tx *sqlx.Tx, user *model.User, batch *model.AccountMetadataPurgeBatch) error {
	var channels []struct{ ID, Type, DisplayName string }
	if err := tx.SelectContext(ctx, &channels, `SELECT c.id,c.type,COALESCE(c.displayname,'') displayname FROM channels c
       JOIN channelmembers m ON m.channelid=c.id WHERE m.userid=$1 ORDER BY c.id LIMIT 128 FOR NO KEY UPDATE OF c`, user.Id); err != nil {
		return err
	}
	for _, ch := range channels {
		if ch.Type == string(model.ChannelTypeGroup) {
			var members []*model.User
			if err := tx.SelectContext(ctx, &members, "SELECT u.id,u.username FROM users u JOIN channelmembers m ON m.userid=u.id WHERE m.channelid=$1 ORDER BY u.id", ch.ID); err != nil {
				return err
			}
			if ch.DisplayName == model.GetGroupDisplayNameFromUsers(members, true) {
				members = slices.DeleteFunc(members, func(m *model.User) bool { return m.Id == user.Id })
				title := model.GetGroupDisplayNameFromUsers(members, true)
				if title == "" {
					title = "Deleted user"
				}
				if _, err := tx.ExecContext(ctx, `UPDATE channels SET displayname=$2,updateat=GREATEST(updateat+1,`+deletionNow+`) WHERE id=$1`, ch.ID, title); err != nil {
					return err
				}
			}
		}
		batch.Channels = append(batch.Channels, ch.ID)
	}
	if len(batch.Channels) > 0 {
		// Keep the immutable channel ID for independent threads, but retire the
		// identifying DM name and the bot's membership in this exact pair.
		const pairs = " FROM (" + deletionPinnedBotPeers + "$1) dm WHERE dm.channel=ANY($2)"
		if _, err := tx.ExecContext(ctx, `UPDATE channels c SET name='deleted-'||c.id,
			updateat=GREATEST(c.updateat+1,`+deletionNow+`)`+pairs+` AND c.id=dm.channel AND c.type='D'
			AND c.props @> '{"account_deletion_read_only":true}'`, user.Id, pq.Array(batch.Channels)); err != nil {
			return err
		}
		const members = " USING (" + deletionPinnedBotPeers + "$1) dm WHERE dm.channel=ANY($2) AND m.channelid=dm.channel AND m.userid=dm.bot"
		for _, table := range []string{"channelmembers", "channelmemberhistory", "sidebarchannels"} {
			if _, err := tx.ExecContext(ctx, "DELETE FROM "+table+" m"+members, user.Id, pq.Array(batch.Channels)); err != nil {
				return err
			}
		}
		if _, err := tx.ExecContext(ctx, `DELETE FROM preferences p USING (`+deletionPinnedBotPeers+`$1) dm
			WHERE dm.channel=ANY($2) AND p.userid=dm.bot AND p.category='direct_channel_show' AND p.name=$1`, user.Id, pq.Array(batch.Channels)); err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx, "DELETE FROM channelmembers WHERE userid=$1 AND channelid=ANY($2)", user.Id, pq.Array(batch.Channels)); err != nil {
			return err
		}
		batch.Token = model.NewId()
	}
	return nil
}

func (s *SqlAccountDeletionStore) cleanMetadata(ctx context.Context, tx *sqlx.Tx, user *model.User, custodian, job string, batch *model.AccountMetadataPurgeBatch) error {
	owner := user.Id
	// The incoming hook and bookmark rows can also be touched by ordinary
	// channel operations. Lock every affected channel before its resources.
	if _, err := tx.ExecContext(ctx, `SELECT id FROM channels WHERE id IN(SELECT id FROM channels WHERE creatorid=$1 ORDER BY id LIMIT 128)
        OR id IN(SELECT channelid FROM incomingwebhooks WHERE userid=$1)
        OR id IN(SELECT channelid FROM channelbookmarks WHERE ownerid=$1)
        OR id IN(SELECT channelid FROM channelmembers WHERE userid=$1 ORDER BY channelid LIMIT 128)
        ORDER BY id FOR NO KEY UPDATE`, owner); err != nil {
		return err
	}
	if err := tx.SelectContext(ctx, &batch.Channels, `UPDATE channels SET creatorid='',updateat=GREATEST(updateat+1,`+deletionNow+`)
		WHERE id IN(SELECT id FROM channels WHERE creatorid=$1 ORDER BY id LIMIT 128) RETURNING id`, owner); err != nil {
		return err
	}
	if len(batch.Channels) > 0 {
		batch.Token = model.NewId()
		return nil
	}
	if err := purgeSharedMetadata(ctx, tx, user, custodian); err != nil {
		return err
	}
	if err := purgeMembershipChannels(ctx, tx, user, batch); err != nil || batch.Token != "" {
		return err
	}
	if err := tx.SelectContext(ctx, &batch.BlockOwners, `DELETE FROM preferences WHERE ctid IN (
 SELECT ctid FROM preferences WHERE category=$1 AND name=$2 ORDER BY userid LIMIT 128 FOR UPDATE) RETURNING userid`, model.PreferenceCategoryBlockedUser, owner); err != nil {
		return err
	}
	if len(batch.BlockOwners) > 0 {
		batch.Token = model.NewId()
		return nil
	}
	if changed, err := purgeOwnedMetadata(ctx, tx, owner); err != nil || changed {
		return err
	}
	if err := revokeDeletionCredentials(ctx, tx, user); err != nil {
		return err
	}
	if err := purgeRemainingInvitations(ctx, tx, user); err != nil {
		return err
	}
	if err := purgePropertyMetadata(ctx, tx, owner, custodian); err != nil {
		return err
	}
	if err := purgeFileMetadata(ctx, tx, owner, job); err != nil {
		return err
	}
	// Completed file inventory is reconciled above before replaying retirement:
	// a frozen target may already own the verified deletion of these exact keys.
	if err := nextSafetyHideCheckpoint(ctx, tx, owner, batch); err != nil || batch.Token != "" {
		return err
	}
	if err := purgeSafetyReports(ctx, tx, owner); err != nil {
		return err
	}
	if err := purgeGitHubMetadata(ctx, tx, owner, user.Username); err != nil {
		return err
	}
	var outstanding bool
	if err := tx.GetContext(ctx, &outstanding, `SELECT EXISTS(SELECT FROM accountfilewrites WHERE ownerid=$1 OR actorid=$1 OR sourceownerid=$1)
        OR EXISTS(SELECT FROM accountlegacyuploadpaths WHERE ownerid=$1 OR detachedrefs @> jsonb_build_array(jsonb_build_object('owner',$1::text)))
        OR EXISTS(SELECT FROM uploadsessions WHERE userid=$1) OR EXISTS(SELECT FROM channelmembers WHERE userid=$1)
        OR EXISTS(SELECT FROM jobs WHERE type='export_users_to_csv' AND data->>'requesting_user_id'=$1)
        OR EXISTS(SELECT FROM teams WHERE email<>'' AND lower(email)=lower($2))
        OR EXISTS(SELECT FROM preferences WHERE category='blocked_user' AND (userid=$1 OR name=$1))
        OR EXISTS(SELECT FROM safetyreports WHERE reporterid=$1 OR targetid=$1 OR reviewerid=$1)
        OR EXISTS(SELECT FROM compliances WHERE userid=$1)
        OR EXISTS(SELECT FROM oauthapps WHERE creatorid=$1) OR EXISTS(SELECT FROM outgoingoauthconnections WHERE creatorid=$1)
        OR EXISTS(SELECT FROM posts WHERE `+accountPostAttribution+`)`, owner, user.Email); err != nil {
		return err
	}
	if outstanding {
		return store.ErrAccountDeletionConflict
	}
	if _, err := tx.ExecContext(ctx, "DELETE FROM accountdeletionfileitems WHERE jobid=$1", job); err != nil {
		return err
	}
	if err := changedOne(tx.ExecContext(ctx, "DELETE FROM users WHERE id=$1 AND deleteat>0", owner)); err != nil {
		return err
	}
	batch.Token, batch.Final = model.NewId(), true
	return tx.GetContext(ctx, &batch.ChangedAt, "SELECT "+deletionNow)
}
