// Copyright (c) 2015-present Mattermost, Inc. All Rights Reserved.
// See LICENSE.txt for license information.

package sqlstore

import (
	"context"
	"database/sql"
	"errors"
	"regexp"
	"time"

	"github.com/jmoiron/sqlx"

	"github.com/builder-shin/orlu/platform/server/channels/store"
	"github.com/builder-shin/orlu/platform/server/public/model"
	"github.com/builder-shin/orlu/platform/server/public/shared/request"
)

// strings.Fields uses Unicode White_Space. Use the same separators under the
// C collation regardless of the database locale.
const deletionRoleSeparators = "[\t\n\v\f\r \u0085\u00a0\u1680\u2000-\u200a\u2028\u2029\u202f\u205f\u3000]+"

const deletionAdmins = `WITH active_humans AS NOT MATERIALIZED (
    SELECT u.id, u.roles FROM users u
    WHERE u.deleteat=0 AND COALESCE(u.remoteid,'')=''
    AND NOT EXISTS (SELECT 1 FROM bots b WHERE b.userid=u.id)
), system_admins AS NOT MATERIALIZED (
    SELECT id FROM active_humans WHERE 'system_admin'=ANY(regexp_split_to_array(roles COLLATE "C",$1))
), admin_memberships AS NOT MATERIALIZED (
    SELECT tm.teamid,tm.userid FROM teammembers tm
    JOIN teams t ON t.id=tm.teamid AND t.deleteat=0
    WHERE tm.deleteat=0 AND (tm.schemeadmin OR 'team_admin'=ANY(regexp_split_to_array(tm.roles COLLATE "C",$1)))
), team_admins AS NOT MATERIALIZED (
    SELECT m.* FROM admin_memberships m JOIN active_humans h ON h.id=m.userid
)`

// u is the owner being checked, including when the owner is already frozen.
const deletionNeedsCustodian = `NOT EXISTS (SELECT 1 FROM system_admins a WHERE a.id<>u.id)
    AND (EXISTS (SELECT 1 FROM bots WHERE ownerid=u.id)
       OR EXISTS (SELECT 1 FROM incomingwebhooks WHERE userid=u.id AND deleteat=0)
       OR EXISTS (SELECT 1 FROM outgoingwebhooks WHERE creatorid=u.id)
       OR EXISTS (SELECT 1 FROM commands WHERE creatorid=u.id AND deleteat=0)
       OR EXISTS (SELECT 1 FROM channelbookmarks WHERE ownerid=u.id AND deleteat=0))`

// An active callback would execute as its new creator.
const deletionOutgoingHookOwners = "SELECT creatorid FROM outgoingwebhooks WHERE creatorid IS NOT NULL AND COALESCE(deleteat,0)=0"

func (s *SqlUserStore) GetAccountDeletionBlockers(rctx request.CTX, userID string, mfaEnabled bool) ([]string, error) {
	db := s.GetMaster()
	ctx, cancel := context.WithTimeout(rctx.Context(), db.queryTimeout)
	defer cancel()
	return accountDeletionBlockers(ctx, db.DB(), userID, mfaEnabled)
}

// Accept must use the same primary transaction that locked the administrator
// boundary and the target user. The public preview uses a single primary read.
func accountDeletionBlockers(ctx context.Context, q sqlx.QueryerContext, userID string, mfaEnabled bool) ([]string, error) {
	const query = deletionAdmins + `
        SELECT 'system_admin'=ANY(regexp_split_to_array(COALESCE(u.roles,'') COLLATE "C",$1)),
            EXISTS (SELECT FROM team_admins mine WHERE mine.userid=u.id
                AND NOT EXISTS (SELECT FROM team_admins other WHERE other.teamid=mine.teamid AND other.userid<>u.id)),
            COALESCE(u.authservice,'') NOT IN ('','email') OR COALESCE(u.password,'')=''
                OR NOT EXISTS (SELECT FROM active_humans h WHERE h.id=u.id)
                OR (COALESCE(u.mfaactive,false) AND NOT $3),
            ` + deletionNeedsCustodian + ", u.id IN (" + deletionOutgoingHookOwners + `)
        FROM users u WHERE u.id=$2 AND u.deleteat=0`
	var systemAdmin, lastTeamAdmin, unsupportedAuth, noCustodian, outgoingHook bool
	err := q.QueryRowxContext(ctx, query, deletionRoleSeparators, userID, mfaEnabled).Scan(&systemAdmin, &lastTeamAdmin, &unsupportedAuth, &noCustodian, &outgoingHook)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, store.NewErrNotFound("User", userID)
	}
	if err != nil {
		return nil, err
	}

	blockers := []string{}
	if systemAdmin {
		blockers = append(blockers, model.AccountDeletionSystemAdmin)
	}
	if lastTeamAdmin {
		blockers = append(blockers, model.AccountDeletionLastTeamAdmin)
	}
	if unsupportedAuth {
		blockers = append(blockers, model.AccountDeletionUnsupportedAuth)
	}
	if noCustodian {
		blockers = append(blockers, model.AccountDeletionNoResourceCustodian)
	}
	if outgoingHook {
		blockers = append(blockers, model.AccountDeletionOutgoingWebhook)
	}
	extra, err := deletionResourceBlockers(ctx, q, userID)
	return append(blockers, extra...), err
}

type SqlAccountDeletionStore struct{ *SqlStore }

// Jobs.Data uses the existing string-valued job representation. Always filter
// by the reserved type before interpreting its private fields as timestamps.
const deletionJobType = "type='" + model.JobTypeAccountDeletion + "'"
const deletionNow = "floor(extract(epoch FROM statement_timestamp()) * 1000)::bigint"
const deletionStatus = `CASE WHEN status='in_progress' THEN 'processing'
			WHEN status='success' THEN 'completed'
			WHEN data->>'fixed_error_code' IS NOT NULL THEN 'retrying' ELSE 'pending' END`
const deletionDue = `data->>'phase'='` + model.AccountDeletionPhaseFrozen + `' AND CASE
	WHEN ` + deletionJobType + ` AND status='pending' THEN (data->>'next_attempt_at')::bigint <= ` + deletionNow + `
	WHEN ` + deletionJobType + ` AND status='in_progress' THEN (data->>'lease_until')::bigint <= ` + deletionNow + `
	ELSE false END`

var deletionReceiptHashPattern = regexp.MustCompile(`^[0-9a-f]{64}$`)

func (s *SqlAccountDeletionStore) ListRunnable(rctx request.CTX, limit int) ([]string, error) {
	if limit < 1 || limit > 1000 {
		return nil, store.NewErrInvalidInput("AccountDeletion", "limit", limit)
	}
	var ids []string
	err := s.GetMaster().SelectContext(rctx.Context(), &ids, "SELECT id FROM jobs WHERE "+deletionJobType+" AND "+deletionDue+" ORDER BY createat, id LIMIT $1", limit)
	return ids, err
}

// Take the lock before evaluating the clock in the next statement. A writer
// may wait behind a plain SELECT FOR UPDATE until its lease has expired, even
// when the blocker never changes the row.
func (s *SqlAccountDeletionStore) withLockedJob(rctx request.CTX, jobID string, update func(context.Context, *sqlx.Tx) error) error {
	db := s.GetMaster()
	ctx, cancel := context.WithTimeout(rctx.Context(), db.queryTimeout)
	defer cancel()
	tx, err := db.DB().BeginTxx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	var lock int
	err = tx.QueryRowContext(ctx, "SELECT 1 FROM jobs WHERE id=$1 AND "+deletionJobType+" FOR UPDATE", jobID).Scan(&lock)
	if err == nil {
		err = update(ctx, tx)
	}
	if errors.Is(err, sql.ErrNoRows) {
		return store.ErrAccountDeletionLeaseLost
	}
	if err != nil {
		return err
	}
	return tx.Commit()
}

func (s *SqlAccountDeletionStore) Claim(rctx request.CTX, jobID, workerNonce string, leaseDuration time.Duration) (*model.AccountDeletionProgress, error) {
	if !model.IsValidId(jobID) || !model.IsValidId(workerNonce) || leaseDuration < time.Millisecond || leaseDuration > 24*time.Hour {
		return nil, store.NewErrInvalidInput("AccountDeletion", "claim", nil)
	}
	op := model.AccountDeletionProgress{Status: model.AccountDeletionProcessing}
	err := s.withLockedJob(rctx, jobID, func(ctx context.Context, tx *sqlx.Tx) error {
		const claim = `UPDATE jobs SET status='in_progress',
			startat=COALESCE(NULLIF(startat,0),` + deletionNow + `), lastactivityat=` + deletionNow + `,
			data=(data-'fixed_error_code'-'next_attempt_at') || jsonb_build_object(
				'lease_generation', ((data->>'lease_generation')::bigint+1)::text,
				'lease_owner', $2::text, 'lease_until', (` + deletionNow + `+$3::bigint)::text)
			WHERE id=$1 AND ` + deletionDue + ` AND (data->>'lease_owner') IS DISTINCT FROM $2
			RETURNING id, data->>'lease_owner', (data->>'lease_generation')::bigint, (data->>'lease_until')::bigint,
				data->>'user_id', data->>'phase', data->>'cursor'`
		return tx.QueryRowContext(ctx, claim, jobID, workerNonce, leaseDuration.Milliseconds()).Scan(
			&op.Lease.JobID, &op.Lease.Owner, &op.Lease.Generation, &op.Lease.Until, &op.UserID, &op.Phase, &op.Cursor)
	})
	if err != nil {
		return nil, err
	}
	return &op, nil
}

// Call only with the target job locked. The expiry comes from persistent state,
// so changing Until on the caller's copy cannot extend its authority.
const deletionLeasePredicate = `id=$1 AND status='in_progress' AND data->>'lease_owner'=$2
	AND data->>'lease_generation'=$3::bigint::text AND (data->>'lease_until')::bigint > ` + deletionNow
const deletionOwnsLease = " WHERE " + deletionLeasePredicate + " RETURNING 1"

func (s *SqlAccountDeletionStore) Checkpoint(rctx request.CTX, lease model.AccountDeletionLease, phase, cursor string) error {
	if phase != model.AccountDeletionPhaseFrozen || (cursor != "" && !model.IsValidId(cursor)) {
		return store.NewErrInvalidInput("AccountDeletion", "checkpoint", nil)
	}
	return s.withLockedJob(rctx, lease.JobID, func(ctx context.Context, tx *sqlx.Tx) error {
		var changed int
		return tx.QueryRowContext(ctx, `UPDATE jobs SET lastactivityat=`+deletionNow+`,
			data=data || jsonb_build_object('phase',$4::text,'cursor',$5::text)`+deletionOwnsLease,
			lease.JobID, lease.Owner, lease.Generation, phase, cursor).Scan(&changed)
	})
}

func (s *SqlAccountDeletionStore) ScheduleRetry(rctx request.CTX, lease model.AccountDeletionLease, errorCode string, retryAfter time.Duration) error {
	if errorCode != model.AccountDeletionErrorTransient || retryAfter < 0 || retryAfter > 24*time.Hour {
		return store.NewErrInvalidInput("AccountDeletion", "retry", nil)
	}
	return s.withLockedJob(rctx, lease.JobID, func(ctx context.Context, tx *sqlx.Tx) error {
		var changed int
		return tx.QueryRowContext(ctx, `UPDATE jobs SET status='pending', lastactivityat=`+deletionNow+`,
			data=(data-'lease_owner'-'lease_until') || jsonb_build_object(
				'fixed_error_code',$4::text,'next_attempt_at',(`+deletionNow+`+$5::bigint)::text)`+deletionOwnsLease,
			lease.JobID, lease.Owner, lease.Generation, errorCode, retryAfter.Milliseconds()).Scan(&changed)
	})
}

const retentionMillis = (30 * 24 * time.Hour) / time.Millisecond

// The private worker removes only anonymous, terminal receipts. Expiry is
// independent of generic job retention and the original request time.
func (s *SqlAccountDeletionStore) PruneExpiredReceipts(r request.CTX) (int64, error) {
	result, err := s.GetMaster().DB().ExecContext(r.Context(), `DELETE FROM jobs WHERE id IN (
		SELECT id FROM jobs WHERE `+deletionJobType+` AND status='success' AND data ? 'receipt_hash' AND data ? 'requested_at'
		AND data-'receipt_hash'-'requested_at'='{}'::jsonb AND lastactivityat <= `+deletionNow+`-$1::bigint
		ORDER BY lastactivityat,id LIMIT 256 FOR UPDATE SKIP LOCKED)`, int64(retentionMillis))
	if err != nil {
		return 0, err
	}
	return result.RowsAffected()
}

func (s *SqlAccountDeletionStore) LookupReceipt(rctx request.CTX, receiptHash string) (*model.AccountDeletionStatusResponse, error) {
	if !deletionReceiptHashPattern.MatchString(receiptHash) {
		return nil, store.NewErrInvalidInput("AccountDeletion", "receipt_hash", nil)
	}
	// Only a scrubbed success row may expose completion. Finalize will set
	// LastActivityAt to its commit-time completion timestamp and remove the
	// identity, cursor, and lease fields together.

	const lookup = `SELECT ` + deletionStatus + `,
		(data->>'requested_at')::bigint, CASE WHEN status='success' THEN lastactivityat ELSE 0 END
		FROM jobs WHERE ` + deletionJobType + ` AND data->>'receipt_hash'=$1 AND (
			status IN ('pending','in_progress') OR (status='success'
				AND data-'receipt_hash'-'requested_at'='{}'::jsonb
				AND lastactivityat >= (data->>'requested_at')::bigint
				AND lastactivityat <= ` + deletionNow + ` AND lastactivityat > ` + deletionNow + `-$2::bigint))`
	// The ordinary SQL trace wrapper logs bound arguments. Use the primary
	// handle directly so the receipt hash never reaches that logger.
	db := s.GetMaster()
	ctx, cancel := context.WithTimeout(rctx.Context(), db.queryTimeout)
	defer cancel()
	var result model.AccountDeletionStatusResponse
	err := db.DB().QueryRowContext(ctx, lookup, receiptHash, int64(retentionMillis)).Scan(&result.Status, &result.RequestedAt, &result.CompletedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, store.NewErrNotFound("AccountDeletion", "")
	}
	if err != nil {
		return nil, err
	}
	if result.Status == model.AccountDeletionCompleted {
		result.ExpiresAt = result.CompletedAt + int64(retentionMillis)
	}
	return &result, nil
}

// A renewal cannot resurrect an expired worker. Read the next durable step after
// acquiring the job lock, including when the final notification outlives the User.
func (s *SqlAccountDeletionStore) RefreshWorkerLease(r request.CTX, l model.AccountDeletionLease, duration time.Duration, ns model.AccountFileNamespace, freezeNotified bool) (string, error) {
	if duration < time.Millisecond || duration > 24*time.Hour {
		return "", store.ErrAccountDeletionLeaseLost
	}
	var step string
	err := s.withLockedJob(r, l.JobID, func(ctx context.Context, tx *sqlx.Tx) error {
		return tx.QueryRowContext(ctx, `UPDATE jobs SET data=data || jsonb_build_object('lease_until',(`+deletionNow+`+$4::bigint)::text)
			|| CASE WHEN $7 THEN '{"freeze_notified":"true"}'::jsonb ELSE '{}'::jsonb END
			WHERE data->>'accepted_storage'=$5 AND data->>'accepted_prefix'=$6 AND `+supportedFileSearchSQL+` AND `+supportedDeletionRemote+` AND `+deletionLeasePredicate+`
			RETURNING CASE WHEN data->>'freeze_notified' IS DISTINCT FROM 'true' THEN 'freeze'
			WHEN data->>'file_clean' IS DISTINCT FROM 'true' THEN 'files'
			WHEN data->>'post_clean' IS DISTINCT FROM 'true' THEN 'posts' ELSE 'metadata' END`,
			l.JobID, l.Owner, l.Generation, duration.Milliseconds(), ns.StorageID, ns.Prefix, freezeNotified).Scan(&step)
	})
	return step, err
}

func (s *SqlAccountDeletionStore) ReleaseWorkerLease(r request.CTX, l model.AccountDeletionLease) error {
	return s.withLockedJob(r, l.JobID, func(ctx context.Context, tx *sqlx.Tx) error {
		var changed int
		return tx.QueryRowContext(ctx, `UPDATE jobs SET status='pending',data=(data-'lease_owner'-'lease_until')||jsonb_build_object('next_attempt_at',(`+deletionNow+`)::text)`+deletionOwnsLease, l.JobID, l.Owner, l.Generation).Scan(&changed)
	})
}

func deletionResourceBlockers(ctx context.Context, q sqlx.QueryerContext, owner string) ([]string, error) {
	var username string
	var contact, oauth, outgoing, compliance, remote, recap bool
	err := q.QueryRowxContext(ctx, `SELECT COALESCE(username,''),
      EXISTS(SELECT FROM teams WHERE email<>'' AND lower(email)=lower(u.email)),
      EXISTS(SELECT FROM oauthapps WHERE creatorid=$1),EXISTS(SELECT FROM outgoingoauthconnections WHERE creatorid=$1),
      EXISTS(SELECT FROM compliances WHERE userid=$1), NOT (`+supportedDeletionRemote+`),(`+unclassifiedDeletionRecap+`)
      FROM users u WHERE id=$1`, owner).Scan(&username, &contact, &oauth, &outgoing, &compliance, &remote, &recap)
	if err != nil {
		return nil, err
	}
	var blockers []string
	for _, v := range []struct {
		blocked bool
		id      string
	}{
		{contact, "shared_team_contact"}, {oauth, "personal_oauth_client"}, {outgoing, "outgoing_oauth"}, {compliance, "compliance_record"}, {remote, "remote_integration"}, {recap, "unclassified_recap"},
	} {
		if v.blocked {
			blockers = append(blockers, v.id)
		}
	}
	if err := checkDeletionBotDMs(ctx, q, owner); errors.Is(err, store.ErrAccountDeletionConflict) {
		blockers = append(blockers, "unclassified_bot_dm")
	} else if err != nil {
		return nil, err
	}
	if err := classifyGitHubMetadata(ctx, q, nil, owner, username); errors.Is(err, errUnknownGitHubMetadata) {
		blockers = append(blockers, "unclassified_github")
	} else if err != nil {
		return nil, err
	}
	return blockers, nil
}
