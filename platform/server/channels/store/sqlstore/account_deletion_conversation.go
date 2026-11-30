// Copyright (c) 2015-present Mattermost, Inc. All Rights Reserved.
// See LICENSE.txt for license information.

package sqlstore

import (
	"context"

	"github.com/jmoiron/sqlx"
	"github.com/lib/pq"

	"github.com/builder-shin/orlu/platform/server/channels/store"
	"github.com/builder-shin/orlu/platform/server/public/model"
	"github.com/builder-shin/orlu/platform/server/public/shared/request"
)

// After the Users locks and before any post/root/file lock, serialize writes
// with the deletion transaction. Post writers also update channel counters,
// so take their final row-lock strength up front. Under READ COMMITTED a
// waited-on row yields its latest committed props.
func lockedReadOnlyConversations(ctx context.Context, tx *sqlx.Tx, ids []string) ([]string, error) {
	if len(ids) == 0 {
		return nil, nil
	}
	var marked []string
	// Materialize before filtering. Unmarked conversations must also stay
	// locked until this transaction finishes.
	err := tx.SelectContext(ctx, &marked, `WITH locked AS MATERIALIZED (
		SELECT id,props FROM channels WHERE id=ANY($1) AND type IN ('D','G') ORDER BY id FOR NO KEY UPDATE)
		SELECT id FROM locked WHERE props @> '{"account_deletion_read_only":true}'`, pq.Array(ids))
	return marked, err
}
func lockConversationWrites(ctx context.Context, tx *sqlx.Tx, ids []string) error {
	// Nested move writes protect both endpoints through their own commit, even
	// if the outer coordination connection disappears during a blocked write.
	if guard := moveGuardFromContext(ctx); guard != nil {
		ids = append(append([]string{}, ids...), guard.endpoints...)
	}
	marked, err := lockedReadOnlyConversations(ctx, tx, ids)
	if err != nil {
		return err
	}
	if len(marked) > 0 {
		return store.ErrConversationReadOnly
	}
	return nil
}

func (tx *sqlxTxWrapper) lockConversationWrites(ids ...string) error {
	return tx.lockConversationWritesContext(context.Background(), ids...)
}

func (tx *sqlxTxWrapper) lockConversationWritesContext(ctx context.Context, ids ...string) error {
	ctx, cancel := context.WithTimeout(ctx, tx.queryTimeout)
	defer cancel()
	return lockConversationWrites(ctx, tx.tx, ids)
}

func lockPostConversationWrites(ctx context.Context, tx *sqlxTxWrapper, posts []*model.Post, publishing bool) error {
	channels := make([]string, 0, len(posts))
	for _, post := range posts {
		channels = append(channels, post.ChannelId)
	}
	if err := tx.lockConversationWritesContext(ctx, channels...); err != nil {
		return err
	}
	if publishing {
		return checkDirectPublish(ctx, tx.tx, channels)
	}
	return nil
}

func (s *SqlStore) execConversationWrite(rctx request.CTX, owners, channels []string, query string, args ...any) error {
	return s.withWriteOwners(rctx, owners, func(ctx context.Context, tx *sqlx.Tx) error {
		if err := lockConversationWrites(ctx, tx, channels); err != nil {
			return err
		}
		_, err := tx.ExecContext(ctx, tx.Rebind(query), args...)
		return err
	})
}

func (tx *sqlxTxWrapper) lockStoredPostConversations(ids []string) error {
	var channels []string
	if err := tx.Select(&channels, "SELECT DISTINCT channelid FROM posts WHERE id=ANY($1)", pq.Array(ids)); err != nil {
		return err
	}
	return tx.lockConversationWrites(channels...)
}
