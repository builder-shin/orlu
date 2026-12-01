// Copyright (c) 2015-present Mattermost, Inc. All Rights Reserved.
// See LICENSE.txt for license information.

package sqlstore

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"github.com/jmoiron/sqlx"
	"github.com/lib/pq"

	"github.com/builder-shin/orlu/platform/server/channels/store"
	"github.com/builder-shin/orlu/platform/server/public/model"
	"github.com/builder-shin/orlu/platform/server/public/shared/request"
)

// Private bindings and credential inputs bypass the tracing wrapper. Read
// progress without returning a live worker's lease nonce to the submitter.
func acceptedDeletion(ctx context.Context, tx *sqlx.Tx, owner, hash string) (*model.AccountDeletionProgress, error) {
	const query = `SELECT id,` + deletionStatus + `,COALESCE(data->>'user_id',''),COALESCE(data->>'phase',''),
        COALESCE(data->>'cursor',''),(data->>'receipt_hash') IS NOT DISTINCT FROM $2
        FROM jobs WHERE ` + deletionJobType + ` AND (data->>'user_id'=$1 OR data->>'receipt_hash'=$2) LIMIT 1`
	var op model.AccountDeletionProgress
	var sameReceipt bool
	err := tx.QueryRowContext(ctx, query, owner, hash).Scan(&op.Lease.JobID, &op.Status, &op.UserID, &op.Phase, &op.Cursor, &sameReceipt)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, store.ErrAccountDeletionFailed
	}
	if !sameReceipt || op.UserID != owner {
		return nil, store.ErrAccountDeletionConflict
	}
	return &op, nil
}

func (s *SqlAccountDeletionStore) Accept(rctx request.CTX, authorization model.AccountDeletionAuthorization, receiptHash string) (*model.AccountDeletionProgress, error) {
	if s.tryLockDeletionConfig == nil {
		return nil, store.ErrAccountDeletionDenied
	}

	owner := authorization.UserID()
	if !deletionReceiptHashPattern.MatchString(receiptHash) {
		return nil, store.NewErrInvalidInput("AccountDeletion", "receipt_hash", nil)
	}
	if !model.IsValidId(owner) || !model.IsValidId(authorization.SessionID()) {
		return nil, store.ErrAccountDeletionDenied
	}
	// A move's own child writes may need Users, channels, or the admin lock.
	// Wait without any of those locks, then repeat the authenticated admission.
	ctx, cancel := context.WithTimeout(rctx.Context(), s.GetMaster().queryTimeout)
	defer cancel()
	for {
		op, err := s.acceptOnce(rctx.WithContext(ctx), authorization, receiptHash)
		if errors.Is(err, errDeletionConfigBusy) || errors.Is(err, errDeletionBotWriterBusy) {
			// acceptOnce has rolled back. Let the configuration writer and any
			// metadata transaction in front of it finish before reacquiring rows.
			select {
			case <-ctx.Done():
				return nil, store.ErrAccountDeletionFailed
			case <-time.After(25 * time.Millisecond):
				continue
			}
		}
		var busy busyThreadMove
		if !errors.As(err, &busy) {
			return op, err
		}
		if err := s.waitForThreadMove(ctx, int64(busy)); err != nil {
			return nil, store.ErrAccountDeletionFailed
		}
	}
}

var errDeletionBotWriterBusy = errors.New("bot attachment writer is active")
var errDeletionConfigBusy = errors.New("account deletion configuration is changing")

type busyThreadMove int64

func (busyThreadMove) Error() string { return "thread move in progress" }

func (s *SqlStore) waitForThreadMove(ctx context.Context, key int64) error {
	// Each probe releases its connection immediately. Concurrent accepts leave
	// pool capacity for the move's child writes while waiting.
	ticker := time.NewTicker(25 * time.Millisecond)
	defer ticker.Stop()
	for {
		var free bool
		if err := s.GetMaster().DB().GetContext(ctx, &free, "SELECT pg_try_advisory_xact_lock($1::bigint)", key); err != nil {
			return err
		}
		if free {
			return nil
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-ticker.C:
		}
	}
}

func (s *SqlAccountDeletionStore) acceptOnce(rctx request.CTX, authorization model.AccountDeletionAuthorization, receiptHash string) (*model.AccountDeletionProgress, error) {
	owner := authorization.UserID()
	tx, err := s.beginAdminChange()
	if err != nil {
		return nil, store.ErrAccountDeletionFailed
	}
	defer tx.Rollback()
	ctx, cancel := context.WithTimeout(rctx.Context(), tx.queryTimeout)
	defer cancel()
	var user model.User
	// The bot and remote markers are part of the authoritative identity.
	err = tx.tx.GetContext(ctx, &user, `SELECT id,COALESCE(roles,'') AS roles,COALESCE(email,'') AS email,COALESCE(password,'') AS password,
        COALESCE(authservice,'') AS authservice, authdata, remoteid,COALESCE(mfasecret,'') AS mfasecret,
        COALESCE(mfaactive,false) AS mfaactive,COALESCE(lastpasswordupdate,0) AS lastpasswordupdate,
        deleteat, EXISTS(SELECT FROM bots WHERE userid=users.id) AS isbot FROM users WHERE id=$1 FOR UPDATE`, owner)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return nil, store.ErrAccountDeletionFailed
	}
	existing, err := acceptedDeletion(ctx, tx.tx, owner, receiptHash)
	if err != nil || existing != nil {
		return existing, err
	}
	if user.Id == "" || s.serviceSettingsFn == nil {
		return nil, store.ErrAccountDeletionDenied
	}
	var session model.Session
	err = tx.tx.GetContext(ctx, &session, `SELECT id,token,userid,roles,createat,expiresat,lastactivityat,deviceid,isoauth,props
        FROM sessions WHERE id=$1 AND userid=$2 FOR UPDATE`, authorization.SessionID(), owner)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, store.ErrAccountDeletionDenied
	}
	if err != nil {
		return nil, store.ErrAccountDeletionFailed
	}
	// Session policy can change while waiting for an existing session writer.
	// Serialize the authoritative policy and deployment check through commit.
	unlock := s.tryLockDeletionConfig()
	if unlock == nil {
		return nil, errDeletionConfigBusy
	}
	defer unlock()
	settings := s.serviceSettingsFn()
	if settings == nil || !model.SafeDereference(settings.EnableSelfServiceAccountDeletion) || settings.EnableMultifactorAuthentication == nil ||
		!authorization.Matches(&user, &session, model.GetMillis(), settings) {
		return nil, store.ErrAccountDeletionDenied
	}
	blockers, err := accountDeletionBlockers(ctx, tx.tx, owner, *settings.EnableMultifactorAuthentication)
	if err != nil {
		return nil, store.ErrAccountDeletionFailed
	}
	if len(blockers) > 0 {
		return nil, store.ErrAccountDeletionDenied
	}
	if s.verifiedDeletionNamespaceFn == nil {
		return nil, store.ErrAccountDeletionDenied
	}
	ns, err := s.verifiedDeletionNamespaceFn()
	if err != nil || ns == nil || !deletionReceiptHashPattern.MatchString(ns.StorageID) {
		return nil, store.ErrAccountDeletionDenied
	}
	if provided := authorization.VerifiedNamespace(); provided != nil && *provided != *ns {
		return nil, store.ErrAccountDeletionDenied
	}
	var supported bool
	if err := tx.tx.GetContext(ctx, &supported, "SELECT NOT pg_is_in_recovery() AND "+supportedFileSearchSQL+" AND "+supportedDeletionRemote); err != nil || !supported {
		return nil, store.ErrAccountDeletionDenied
	}
	// Ordinary attachment and post writers lock their payload owner before
	// channels. A busy bot can also be waiting for this user: release all
	// admission locks and retry from authentication instead of waiting here.
	if _, err = tx.tx.ExecContext(ctx, `SELECT id FROM users WHERE id IN (
		SELECT bot FROM (`+deletionBotPeers+`) peers) ORDER BY id FOR UPDATE NOWAIT`, owner); err != nil {
		var pgErr *pq.Error
		if errors.As(err, &pgErr) && pgErr.Code == "55P03" {
			return nil, errDeletionBotWriterBusy
		}
		return nil, store.ErrAccountDeletionFailed
	}
	var busyKey int64
	err = tx.tx.GetContext(ctx, &busyKey, `WITH keys AS MATERIALIZED (SELECT DISTINCT `+threadMoveKey+` AS key
		FROM channels c JOIN channelmembers m ON m.channelid=c.id WHERE m.userid=$1 AND c.type IN ('D','G') ORDER BY key)
		SELECT key FROM keys WHERE NOT pg_try_advisory_xact_lock(key) LIMIT 1`, owner)
	if err == nil {
		return nil, busyThreadMove(busyKey)
	}
	if !errors.Is(err, sql.ErrNoRows) {
		return nil, store.ErrAccountDeletionFailed
	}
	op := &model.AccountDeletionProgress{
		UserID: owner,
		Phase:  model.AccountDeletionPhaseFrozen,
		Status: model.AccountDeletionPending,
		Lease:  model.AccountDeletionLease{JobID: model.NewId()},
	}
	if _, err = tx.tx.ExecContext(ctx, `UPDATE users SET deleteat=GREATEST(updateat+1,`+deletionNow+`),updateat=GREATEST(updateat+1,`+deletionNow+`) WHERE id=$1`, owner); err != nil {
		return nil, store.ErrAccountDeletionFailed
	}
	if _, err = tx.tx.ExecContext(ctx, `UPDATE channels SET props=COALESCE(NULLIF(props,'null'::jsonb),'{}'::jsonb) || '{"account_deletion_read_only":true}'::jsonb,
        updateat=GREATEST(updateat+1,`+deletionNow+`) WHERE type IN ('D','G') AND id IN (SELECT c.id FROM channels c JOIN channelmembers m ON m.channelid=c.id
        WHERE m.userid=$1 AND c.type IN ('D','G') ORDER BY c.id FOR NO KEY UPDATE OF c)`, owner); err != nil {
		return nil, store.ErrAccountDeletionFailed
	}
	if err = freezeDeletionBotAttachments(ctx, tx.tx, owner); err != nil {
		if errors.Is(err, store.ErrAccountDeletionConflict) {
			return nil, store.ErrAccountDeletionDenied
		}
		return nil, store.ErrAccountDeletionFailed
	}
	// Already queued messages can never be delivered from a marked
	// conversation. Finalize their existing restricted-DM failure while
	// holding the same channel locks as schedule creation and rescheduling.
	if _, err = tx.tx.ExecContext(ctx, `UPDATE scheduledposts sp SET errorcode=$2,processedat=`+deletionNow+`,updateat=`+deletionNow+`
		FROM channels c JOIN channelmembers m ON m.channelid=c.id
		WHERE m.userid=$1 AND c.type IN ('D','G') AND c.props @> '{"account_deletion_read_only":true}'
		AND sp.channelid=c.id AND sp.errorcode=''`, owner, model.ScheduledPostErrorCodeRestrictedDM); err != nil {
		return nil, store.ErrAccountDeletionFailed
	}
	if err = revokeDeletionCredentials(ctx, tx.tx, &user); err != nil {
		return nil, store.ErrAccountDeletionFailed
	}
	_, err = tx.tx.ExecContext(ctx, `INSERT INTO jobs(id,type,status,priority,createat,startat,lastactivityat,progress,data)
        VALUES ($1,'account_deletion','pending',0,`+deletionNow+`,0,`+deletionNow+`,0,jsonb_build_object(
            'user_id',$2::text,'receipt_hash',$3::text,'phase','frozen','cursor','','lease_generation','0',
            'requested_at',(`+deletionNow+`)::text,'next_attempt_at',(`+deletionNow+`)::text))`, op.Lease.JobID, owner, receiptHash)
	if err != nil {
		var pgErr *pq.Error
		if errors.As(err, &pgErr) && pgErr.Code == "23505" && (pgErr.Constraint == "idx_jobs_account_deletion_owner" || pgErr.Constraint == "idx_jobs_account_deletion_receipt") {
			return nil, store.ErrAccountDeletionConflict
		}
		return nil, store.ErrAccountDeletionFailed
	}

	if _, err = tx.tx.ExecContext(ctx, "UPDATE jobs SET data=data||jsonb_build_object('accepted_storage',$2::text,'accepted_prefix',$3::text,'contact_hash',encode(sha256(convert_to(lower($4),'UTF8')),'hex')) WHERE id=$1", op.Lease.JobID, ns.StorageID, ns.Prefix, user.Email); err != nil {
		return nil, store.ErrAccountDeletionFailed
	}
	if err = pinDeletionBotDMs(ctx, tx.tx, owner, op.Lease.JobID); err != nil {
		return nil, store.ErrAccountDeletionFailed
	}
	if err = checkAdminChange(tx); err != nil {
		if errors.Is(err, store.ErrAccountDeletionAdminRequired) {
			return nil, err
		}
		return nil, store.ErrAccountDeletionFailed
	}
	if err = tx.Commit(); err != nil {
		return s.reconcileDeletion(ctx, owner, receiptHash)
	}
	return op, nil
}

// Taking the same advisory lock on a fresh primary transaction waits for the
// original backend to finish COMMIT before interpreting an absent binding.
func (s *SqlAccountDeletionStore) reconcileDeletion(ctx context.Context, owner, hash string) (*model.AccountDeletionProgress, error) {
	ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), s.GetMaster().queryTimeout)
	defer cancel()
	tx, err := s.GetMaster().DB().BeginTxx(ctx, &sql.TxOptions{Isolation: sql.LevelReadCommitted})
	if err != nil {
		return nil, store.ErrAccountDeletionUncertain
	}
	defer tx.Rollback()
	if _, err = tx.ExecContext(ctx, deletionAdminLock); err != nil {
		return nil, store.ErrAccountDeletionUncertain
	}
	op, err := acceptedDeletion(ctx, tx, owner, hash)
	if errors.Is(err, store.ErrAccountDeletionConflict) {
		return nil, err
	}
	if err != nil {
		return nil, store.ErrAccountDeletionUncertain
	}
	if op == nil {
		return nil, store.ErrAccountDeletionFailed
	}
	return op, nil
}

func revokeDeletionCredentials(ctx context.Context, tx *sqlx.Tx, user *model.User) error {
	for _, query := range []string{
		`DELETE FROM oauthaccessdata WHERE userid=$1 OR (COALESCE(userid,'')='' AND
             token IN (SELECT token FROM sessions WHERE userid=$1 AND isoauth))`,
		"DELETE FROM oauthauthdata WHERE userid=$1",
		"DELETE FROM sessions WHERE userid=$1",
		"DELETE FROM useraccesstokens WHERE userid=$1",
		"DELETE FROM desktoptokens WHERE userid=$1",
		"DELETE FROM commandwebhooks WHERE userid=$1",
	} {
		if _, err := tx.ExecContext(ctx, query, user.Id); err != nil {
			return err
		}
	}
	// SAML relay uses the raw email. OAuth state has exactly three colon-
	// separated fields (email, action, cookie), including anonymous states.
	if user.Email != "" {
		_, err := tx.ExecContext(ctx, `DELETE FROM tokens WHERE
            (type='saml' AND lower(extra)=$1) OR (type='oauth' AND
            cardinality(string_to_array(extra,':'))=3 AND lower(split_part(extra,':',1))=$1)`, user.Email)
		if err != nil {
			return err
		}
	}
	// Extra is varchar and the supported PG15 schema allows malformed rows.
	// Decode JSON issuers without casting unrelated rows or reading
	// bearer token strings. Bind both the type and exact original Extra on delete.
	rows, err := tx.QueryContext(ctx, `SELECT DISTINCT type, extra FROM tokens WHERE
        type IN ('password_recovery','verify_email','sso-code-exchange','guest_magic_link','guest_magic_link_invitation')
        AND extra IS NOT NULL`)
	if err != nil {
		return err
	}
	defer rows.Close()
	var kinds, extras []string
	for rows.Next() {
		var kind, extra string
		if err = rows.Scan(&kind, &extra); err != nil {
			return err
		}
		id, email := deletionTokenRecipient(kind, extra)
		if id == user.Id || (id == "" && email != "" && email == user.Email) {
			kinds = append(kinds, kind)
			extras = append(extras, extra)
		}
	}
	if err = rows.Err(); err != nil {
		return err
	}
	if len(kinds) == 0 {
		return nil
	}
	_, err = tx.ExecContext(ctx, `DELETE FROM tokens t USING unnest($1::text[], $2::text[]) AS owner(kind,extra)
        WHERE t.type=owner.kind AND t.extra=owner.extra`, pq.Array(kinds), pq.Array(extras))
	return err
}

// Both initial invalidation and a later frozen-phase retry enumerate the
// persisted marker on primary, including archived and teamless conversations.
func (s *SqlAccountDeletionStore) ListMarkedChannels(rctx request.CTX, userID, afterID string, limit int) (model.ChannelList, error) {
	if !model.IsValidId(userID) || (afterID != "" && !model.IsValidId(afterID)) || limit < 1 || limit > 1000 {
		return nil, store.NewErrInvalidInput("AccountDeletion", "page", nil)
	}
	db := s.GetMaster()
	ctx, cancel := context.WithTimeout(rctx.Context(), db.queryTimeout)
	defer cancel()
	var channels model.ChannelList
	err := db.DB().SelectContext(ctx, &channels, `SELECT c.id,c.teamid,c.name FROM channels c JOIN channelmembers m ON m.channelid=c.id
        WHERE m.userid=$1 AND c.type IN ('D','G') AND c.props @> '{"account_deletion_read_only":true}'::jsonb AND c.id>$2 ORDER BY c.id LIMIT $3`, userID, afterID, limit)
	return channels, err
}
