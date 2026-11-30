// Copyright (c) 2015-present Mattermost, Inc.
// See LICENSE.txt for license information.

package sqlstore

import (
	"context"
	"database/sql"
	"errors"
	"sync"
	"time"

	"github.com/jmoiron/sqlx"
	"github.com/lib/pq"

	"github.com/builder-shin/orlu/platform/server/channels/store"
	"github.com/builder-shin/orlu/platform/server/public/shared/request"
)

// The bigint key space is disjoint from the two-int admin-change lock.
const threadMoveKey = "hashtextextended('orlu:thread-move:' || c.id,0)"

type threadMoveGuard struct {
	ctx         context.Context
	tx          *sqlx.Tx
	releaseOnce sync.Once
	cancel      context.CancelFunc
	endpoints   []string
	store       *SqlStore
	timeout     time.Duration
}

func (g *threadMoveGuard) Check() error {
	ctx, cancel := context.WithTimeout(g.ctx, g.timeout)
	defer cancel()
	_, err := g.tx.ExecContext(ctx, "SELECT 1")
	return err
}

func (g *threadMoveGuard) Close() {
	g.releaseOnce.Do(func() {
		g.cancel()
		_ = g.tx.Rollback()
		g.store.activeThreadMoves.Add(-1)
	})
}

type threadMoveContextKey struct{}

func (g *threadMoveGuard) Bind(rctx request.CTX) request.CTX {
	return rctx.WithContext(context.WithValue(rctx.Context(), threadMoveContextKey{}, g))
}

func moveGuardFromContext(ctx context.Context) *threadMoveGuard {
	g, _ := ctx.Value(threadMoveContextKey{}).(*threadMoveGuard)
	return g
}

func checkMoveBeforeCommit(ctx context.Context) error {
	if guard := moveGuardFromContext(ctx); guard != nil {
		return guard.Check()
	}
	return nil
}

// BeginThreadMove reserves only D/G endpoints. Transaction-scoped locks are
// released by rollback or disconnect, never carried into another pool checkout.
func (s *SqlAccountDeletionStore) BeginThreadMove(rctx request.CTX, sourceID, targetID string) (store.ThreadMoveGuard, error) {
	db := s.GetMaster()
	ctx, cancel := context.WithTimeout(rctx.Context(), db.queryTimeout)
	defer cancel()
	ids := pq.Array([]string{sourceID, targetID})
	var keys []int64
	if err := db.DB().SelectContext(ctx, &keys, `SELECT DISTINCT `+threadMoveKey+` AS key FROM channels c WHERE c.id=ANY($1) AND c.type IN ('D','G') ORDER BY key`, ids); err != nil {
		return nil, err
	}
	if len(keys) == 0 {
		return nil, nil
	}
	// Leave at least half the primary pool available for nested writer transactions.
	maxOpen := db.DB().Stats().MaxOpenConnections
	n := s.activeThreadMoves.Add(1)
	if maxOpen > 0 && n > int64(maxOpen/2) {
		s.activeThreadMoves.Add(-1)
		return nil, errors.New("insufficient database capacity for thread move")
	}
	// Bound pool checkout separately from the lifetime of the acquired transaction.
	// database/sql releases the transaction and connection on request cancellation.
	moveCtx, stopMove := context.WithCancel(rctx.Context())
	checkoutTimer := time.AfterFunc(db.queryTimeout, stopMove)
	tx, err := db.DB().BeginTxx(moveCtx, &sql.TxOptions{Isolation: sql.LevelReadCommitted})
	checkoutTimer.Stop()
	if err != nil {
		stopMove()
		s.activeThreadMoves.Add(-1)
		return nil, err
	}
	guard := &threadMoveGuard{ctx: moveCtx, tx: tx, store: s.SqlStore, timeout: db.queryTimeout, cancel: stopMove, endpoints: []string{sourceID, targetID}}
	context.AfterFunc(moveCtx, guard.Close)
	for _, key := range keys {
		if _, err := tx.ExecContext(ctx, "SELECT pg_advisory_xact_lock($1::bigint)", key); err != nil {
			guard.Close()
			return nil, err
		}
	}
	var restricted bool
	if err := tx.GetContext(ctx, &restricted, `SELECT EXISTS(SELECT FROM channels WHERE id=ANY($1) AND type IN ('D','G') AND props @> '{"account_deletion_read_only":true}')`, ids); err != nil {
		guard.Close()
		return nil, err
	}
	if restricted {
		guard.Close()
		return nil, store.ErrConversationReadOnly
	}
	return guard, nil
}
