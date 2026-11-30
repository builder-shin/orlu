// Copyright (c) 2015-present Mattermost, Inc. All Rights Reserved.
// See LICENSE.txt for license information.

package app

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"io"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/lib/pq"
	"github.com/stretchr/testify/require"

	"github.com/builder-shin/orlu/platform/server/channels/store"
	"github.com/builder-shin/orlu/platform/server/channels/store/sqlstore"
	"github.com/builder-shin/orlu/platform/server/public/model"
	"github.com/builder-shin/orlu/platform/server/public/shared/request"
)

// Forward the real PostgreSQL transaction and drop only its first COMMIT reply.
type lostDeletionReply struct {
	driver.Connector
	responded atomic.Bool
	offline   bool
}
type deletionConn struct {
	driver.Conn
	fault *lostDeletionReply
}
type deletionTx struct {
	driver.Tx
	fault *lostDeletionReply
}

func (c *lostDeletionReply) Connect(ctx context.Context) (driver.Conn, error) {
	conn, err := c.Connector.Connect(ctx)
	if err != nil {
		return nil, err
	}
	return &deletionConn{conn, c}, nil
}
func (c *deletionConn) BeginTx(ctx context.Context, opts driver.TxOptions) (driver.Tx, error) {
	if c.fault.offline && c.fault.responded.Load() {
		return nil, io.ErrUnexpectedEOF
	}
	tx, err := c.Conn.(driver.ConnBeginTx).BeginTx(ctx, opts)
	if err != nil {
		return nil, err
	}
	return &deletionTx{tx, c.fault}, nil
}
func (t *deletionTx) Commit() error {
	if err := t.Tx.Commit(); err != nil {
		return err
	}
	if t.fault.responded.CompareAndSwap(false, true) {
		return io.ErrUnexpectedEOF
	}
	return nil
}

type deletionStoreOverride struct {
	store.Store
	deletions store.AccountDeletionStore
}

func (s deletionStoreOverride) AccountDeletion() store.AccountDeletionStore { return s.deletions }

type brokenMarkedChannelLookup struct{ store.AccountDeletionStore }

func (brokenMarkedChannelLookup) ListMarkedChannels(request.CTX, string, string, int) (model.ChannelList, error) {
	return nil, io.ErrUnexpectedEOF
}

func TestAccountDeletionAcceptCommitResponse(t *testing.T) {
	for _, offline := range []bool{false, true} {
		name := "confirmed"
		if offline {
			name = "primary unavailable"
		}
		t.Run(name, func(t *testing.T) {
			th := Setup(t).InitBasic(t)
			th.App.UpdateConfig(func(c *model.Config) { *c.ServiceSettings.EnableSelfServiceAccountDeletion = true })
			user, session, proof := deletionProof(t, th)
			original := th.Server.Store()
			sqlSettings := th.App.Config().SqlSettings
			ss, err := sqlstore.New(sqlSettings, th.TestLogger, nil, sqlstore.WithVerifiedDeletionNamespace(th.Server.Platform().GetConfigStore().TryLockAccountDeletion, deletionStoreTestNamespace), sqlstore.WithServiceSettings(func() *model.ServiceSettings { return &th.App.Config().ServiceSettings }))
			require.NoError(t, err)
			defer ss.Close()
			pg, err := pq.NewConnector(*sqlSettings.DataSource)
			require.NoError(t, err)
			fault := &lostDeletionReply{Connector: pg, offline: offline}
			faultDB := sql.OpenDB(fault)
			defer faultDB.Close()
			originalMaster := ss.GetInternalMasterDB()
			ss.SetMasterX(faultDB)
			defer ss.SetMasterX(originalMaster)
			th.Server.SetStore(deletionStoreOverride{original, ss.AccountDeletion()})
			defer th.Server.SetStore(original)
			hash := strings.Repeat("8", 64)
			_, ae := th.App.GetSession(session.Token)
			require.Nil(t, ae)
			op, err := th.App.acceptAccountDeletion(th.Context, proof, hash)
			require.True(t, fault.responded.Load(), "commit was submitted before its reply was lost")
			if offline {
				require.ErrorIs(t, err, store.ErrAccountDeletionUncertain)
				require.Nil(t, op)
			} else {
				require.NoError(t, err)
				require.Equal(t, user.Id, op.UserID)
				_, ae = th.App.GetSession(session.Token)
				require.NotNil(t, ae)
			}
			// Simulate a failure after the transaction is known to have committed.
			th.Server.SetStore(deletionStoreOverride{original, brokenMarkedChannelLookup{original.AccountDeletion()}})
			committed, err := th.App.acceptAccountDeletion(th.Context, proof, hash)
			require.ErrorIs(t, err, store.ErrAccountDeletionPostCommit)
			require.NotNil(t, committed)
			th.Server.SetStore(original)
			retried, err := th.App.acceptAccountDeletion(th.Context, proof, hash)
			require.NoError(t, err)
			require.Equal(t, committed, retried)
			_, ae = th.App.GetSession(session.Token)
			require.NotNil(t, ae)
		})
	}
}
