// Copyright (c) 2015-present Mattermost, Inc. All Rights Reserved.
// See LICENSE.txt for license information.

package sqlstore

import (
	"context"
	"database/sql"
	"slices"
	"strconv"
	"strings"

	sq "github.com/builder-shin/orlu/platform/server/third_party/squirrel"
	"github.com/jmoiron/sqlx"
	"github.com/lib/pq"

	"github.com/builder-shin/orlu/platform/server/channels/store"
	"github.com/builder-shin/orlu/platform/server/public/shared/request"
)

// Writers share the owner lock with other writers, but exclude Accept's
// UPDATE and the final DELETE. Under READ COMMITTED the second statement
// sees a binding committed while the first statement waited.
func lockWriteOwners(ctx context.Context, tx *sqlx.Tx, ownerIDs []string) error {
	if len(ownerIDs) == 0 {
		return nil
	}
	ids := slices.Clone(ownerIDs)
	slices.Sort(ids)
	ids = slices.Compact(ids)
	var locked []string
	if err := tx.SelectContext(ctx, &locked, "SELECT id FROM users WHERE id=ANY($1) ORDER BY id FOR SHARE", pq.Array(ids)); err != nil {
		return err
	}
	if len(locked) != len(ids) {
		return store.NewErrNotFound("User", "")
	}
	return rejectBoundWriteOwners(ctx, tx, ids)
}

func rejectBoundWriteOwners(ctx context.Context, tx *sqlx.Tx, ids []string) error {
	var bound bool
	if err := tx.GetContext(ctx, &bound, "SELECT EXISTS (SELECT FROM jobs WHERE "+deletionJobType+" AND data->>'user_id'=ANY($1))", pq.Array(ids)); err != nil {
		return err
	}
	if bound {
		return store.ErrAccountDeletionPending
	}
	return nil
}

func (s *SqlStore) withWriteOwners(rctx request.CTX, ids []string, write func(context.Context, *sqlx.Tx) error) error {
	ctx := context.Background()
	if rctx != nil {
		ctx = rctx.Context()
	}
	db := s.GetMaster()
	ctx, cancel := context.WithTimeout(ctx, db.queryTimeout)
	defer cancel()
	tx, err := db.DB().BeginTxx(ctx, &sql.TxOptions{Isolation: sql.LevelReadCommitted})
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if err := lockWriteOwners(ctx, tx, ids); err != nil {
		return err
	}
	if err := write(ctx, tx); err != nil {
		return err
	}
	if err := checkMoveBeforeCommit(ctx); err != nil {
		return err
	}
	return tx.Commit()
}

func (s *SqlStore) execOwnerWrite(rctx request.CTX, ownerID, query string, args ...any) (sql.Result, error) {
	var result sql.Result
	err := s.withWriteOwners(rctx, []string{ownerID}, func(ctx context.Context, tx *sqlx.Tx) error {
		var err error
		result, err = tx.ExecContext(ctx, tx.Rebind(query), args...)
		return err
	})
	return result, err
}

func (tx *sqlxTxWrapper) lockWriteOwners(ids ...string) error {
	ctx, cancel := context.WithTimeout(context.Background(), tx.queryTimeout)
	defer cancel()
	return lockWriteOwners(ctx, tx.tx, ids)
}

// Server-wide housekeeping updates only its remaining eligible recipients.
func (s *SqlStore) maintenanceOwners(tx *sqlxTxWrapper, candidates sq.SelectBuilder) ([]string, error) {
	var ids []string
	selection := s.getQueryBuilder().Select("id").From("users").Where(sq.Expr("id IN (?)", candidates)).OrderBy("id").Suffix("FOR SHARE")
	if err := tx.SelectBuilder(&ids, selection); err != nil {
		return nil, err
	}
	var eligible []string
	err := tx.Select(&eligible, "SELECT id FROM users WHERE id=ANY($1) AND "+deletionUnboundUser, pq.Array(ids))
	return eligible, err
}

func (s *SqlStore) execOwnerBuilder(rctx request.CTX, ownerID string, builder Builder) (sql.Result, error) {
	query, args, err := builder.ToSql()
	if err != nil {
		return nil, err
	}
	return s.execOwnerWrite(rctx, ownerID, query, args...)
}

// Take an exclusive row lock up front for Users updates. Two concurrent
// profile updates must not both take SHARE and later try to upgrade it.
func (us SqlUserStore) execUserUpdate(id, query string, args ...any) (sql.Result, error) {
	var result sql.Result
	err := us.withWriteOwners(nil, nil, func(ctx context.Context, tx *sqlx.Tx) error {
		var locked string
		if err := tx.GetContext(ctx, &locked, "SELECT id FROM users WHERE id=$1 FOR NO KEY UPDATE", id); err != nil {
			return err
		}
		if err := rejectBoundWriteOwners(ctx, tx, []string{id}); err != nil {
			return err
		}
		var err error
		result, err = tx.ExecContext(ctx, tx.Rebind(query), args...)
		return err
	})
	return result, err
}

func (s *SqlStore) execNamedOwnerWrite(ownerID, query string, value any) (sql.Result, error) {
	query, args, err := sqlx.Named(namedParamRegex.ReplaceAllStringFunc(query, strings.ToLower), value)
	if err != nil {
		return nil, err
	}
	return s.execOwnerWrite(nil, ownerID, query, args...)
}

// Credential IDs are immutable. Missing rows remain an idempotent no-op,
// as before Accept revoked them. A surviving row requires its real owner.
func (s *SqlStore) updateCredentialRow(table, id, update string, args ...any) error {
	return s.withWriteOwners(nil, nil, func(ctx context.Context, tx *sqlx.Tx) error {
		var owner string
		if err := tx.GetContext(ctx, &owner, "SELECT userid FROM "+table+" WHERE id=$1", id); err != nil {
			if err == sql.ErrNoRows {
				return nil
			}
			return err
		}
		if err := lockWriteOwners(ctx, tx, []string{owner}); err != nil {
			return err
		}
		args = append(args, owner)
		query := tx.Rebind(update) + " AND userid=$" + strconv.Itoa(len(args))
		_, err := tx.ExecContext(ctx, query, args...)
		return err
	})
}

// The administrator invariant also covers commands, webhooks and bookmarks
// whose owner can create a custodian obligation.
func (s *SqlStore) execCustodianWrite(ownerID, query string, args ...any) (sql.Result, error) {
	tx, err := s.beginAdminChange(ownerID)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()
	if err = tx.lockWriteOwners(ownerID); err != nil {
		return nil, err
	}
	ctx, cancel := context.WithTimeout(context.Background(), tx.queryTimeout)
	defer cancel()
	result, err := tx.tx.ExecContext(ctx, tx.tx.Rebind(query), args...)
	if err != nil {
		return nil, err
	}
	return result, commitAdminChange(tx)
}

func (s *SqlStore) execNamedCustodianWrite(ownerID, query string, value any) (sql.Result, error) {
	query, args, err := sqlx.Named(namedParamRegex.ReplaceAllStringFunc(query, strings.ToLower), value)
	if err != nil {
		return nil, err
	}
	return s.execCustodianWrite(ownerID, query, args...)
}
