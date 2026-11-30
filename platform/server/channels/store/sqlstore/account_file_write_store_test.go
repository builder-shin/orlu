// Copyright (c) 2015-present Mattermost, Inc. All Rights Reserved.
// See LICENSE.txt for license information.

package sqlstore

import (
	"strings"
	"testing"
	"time"

	"github.com/builder-shin/orlu/platform/server/channels/db"
	"github.com/builder-shin/orlu/platform/server/channels/store/storetest"
	"github.com/builder-shin/orlu/platform/server/public/model"
	"github.com/builder-shin/orlu/platform/server/public/shared/mlog"
	"github.com/builder-shin/orlu/platform/server/public/shared/request"
	"github.com/stretchr/testify/require"
)

func TestAccountFileWriteFencing(t *testing.T) {
	if testing.Short() {
		t.Skip("requires PostgreSQL")
	}
	settings, err := makeSqlSettings(model.DatabaseDriverPostgres)
	require.NoError(t, err)
	t.Cleanup(func() { storetest.CleanupSqlSettings(settings) })
	ss, err := New(*settings, mlog.CreateTestLogger(t), nil)
	require.NoError(t, err)
	t.Cleanup(ss.Close)
	ctx := request.TestContext(t)
	writes := ss.AccountFileWrite()
	owner, file := model.NewId(), model.NewId()
	_, err = writes.Reserve(ctx, owner, file, strings.Repeat("a", 64))
	require.Error(t, err)
	_, err = ss.GetMaster().Exec("INSERT INTO users(id,deleteat) VALUES ($1,0)", owner)
	require.NoError(t, err)
	for _, tc := range []string{"remote", "bot"} {
		other := model.NewId()
		_, err = ss.GetMaster().Exec("INSERT INTO users(id,deleteat,password) VALUES($1,0,'local')", other)
		require.NoError(t, err)
		if tc == "remote" {
			_, err = ss.GetMaster().Exec("UPDATE users SET remoteid=$1 WHERE id=$2", model.NewId(), other)
		} else {
			_, err = ss.GetMaster().Exec("INSERT INTO bots(userid,ownerid,deleteat) VALUES($1,$2,0)", other, owner)
		}
		require.NoError(t, err)
		blockers, err := ss.User().GetAccountDeletionBlockers(ctx, other, true)
		require.NoError(t, err)
		require.Contains(t, blockers, model.AccountDeletionUnsupportedAuth)
		op, err := writes.Reserve(ctx, other, file, strings.Repeat("a", 64))
		require.NoError(t, err)
		require.Equal(t, other, op.OwnerID)
		require.NoError(t, writes.Bind(ctx, op, "bound-"+tc))
		require.NoError(t, writes.Seal(ctx, op, "", []model.AccountFilePart{{Number: 1, ETag: "etag", Size: 1}}))
	}
	retired, err := writes.Reserve(ctx, owner, file, strings.Repeat("a", 64))
	require.NoError(t, err)
	_, err = ss.GetMaster().Exec("UPDATE accountfilewrites SET leaseuntil=clock_timestamp() WHERE id=$1", retired.ID)
	require.NoError(t, err)
	require.Error(t, writes.Bind(ctx, retired, "expired"))
	require.NoError(t, writes.ClaimCleanup(ctx, retired))
	first, err := writes.Reserve(ctx, owner, file, strings.Repeat("a", 64))
	require.NoError(t, err)
	conn, err := ss.GetInternalMasterDB().Conn(t.Context())
	require.NoError(t, err)
	defer conn.Close()
	var pid int
	require.NoError(t, conn.QueryRowContext(t.Context(), "SELECT pg_backend_pid()").Scan(&pid))
	_, err = ss.GetMaster().Exec("SELECT pg_terminate_backend($1)", pid)
	require.NoError(t, err)
	_, err = ss.GetMaster().Exec("UPDATE users SET deleteat=1 WHERE id=$1", owner)
	require.NoError(t, err)
	require.Error(t, writes.Bind(ctx, first, "late"))
	_, err = writes.Reserve(ctx, owner, file, strings.Repeat("a", 64))
	require.Error(t, err)
	require.NoError(t, writes.ClaimCleanup(ctx, first))
	first, err = writes.Get(ctx, first.ID)
	require.NoError(t, err)
	require.Equal(t, model.FileWriteAborting, first.State)
	_, err = ss.GetMaster().Exec("UPDATE users SET deleteat=0 WHERE id=$1", owner)
	require.NoError(t, err)
	// The sealer waits on the same owner row held by a freeze transaction.
	blocked, err := writes.Reserve(ctx, owner, model.NewId(), strings.Repeat("a", 64))
	require.NoError(t, err)
	require.NoError(t, writes.Bind(ctx, blocked, "mpu-before-freeze"))
	freeze, err := ss.GetInternalMasterDB().BeginTx(t.Context(), nil)
	require.NoError(t, err)
	defer freeze.Rollback()
	var freezerPID int
	require.NoError(t, freeze.QueryRow("SELECT pg_backend_pid()").Scan(&freezerPID))
	_, err = freeze.Exec("UPDATE users SET deleteat=1 WHERE id=$1", owner)
	require.NoError(t, err)
	sealResult := make(chan error, 1)
	go func() {
		sealResult <- writes.Seal(ctx, blocked, "", []model.AccountFilePart{{Number: 1, ETag: "p", Size: 1}})
	}()
	require.Eventually(t, func() bool {
		var waiting bool
		err := ss.GetInternalMasterDB().QueryRowContext(t.Context(), "SELECT EXISTS(SELECT FROM pg_stat_activity WHERE $1=ANY(pg_blocking_pids(pid)))", freezerPID).Scan(&waiting)
		return err == nil && waiting
	}, 3*time.Second, 10*time.Millisecond)
	require.NoError(t, freeze.Commit())
	require.Error(t, <-sealResult)
	require.NoError(t, writes.ClaimCleanup(ctx, blocked))
	_, err = ss.GetMaster().Exec("UPDATE users SET deleteat=0 WHERE id=$1", owner)
	require.NoError(t, err)
	second, err := writes.Reserve(ctx, owner, file, strings.Repeat("a", 64))
	require.NoError(t, err)
	require.NoError(t, writes.Bind(ctx, second, "mpu"))
	parts := []model.AccountFilePart{{Number: 1, ETag: "etag", Size: 3}}
	require.Error(t, writes.Seal(ctx, second, "", nil))
	require.Error(t, writes.Seal(ctx, second, "", make([]model.AccountFilePart, 10001)))
	for _, badPart := range []model.AccountFilePart{{Number: 2, ETag: "tag", Size: 0}, {Number: 1, ETag: "", Size: 0}, {Number: 1, ETag: "tag", Size: 5<<30 + 1}} {
		require.Error(t, writes.Seal(ctx, second, "", []model.AccountFilePart{badPart}))
	}
	require.Error(t, writes.Seal(ctx, second, "", []model.AccountFilePart{{Number: 1, ETag: "a", Size: 3}, {Number: 2, ETag: "b", Size: 1}}))
	bad := *second
	bad.Generation++
	require.Error(t, writes.Seal(ctx, &bad, "", parts))
	require.NoError(t, writes.Seal(ctx, second, "", parts))
	require.Error(t, writes.Seal(ctx, second, "", parts))
	require.Error(t, writes.ClaimCleanup(ctx, second))
	require.NoError(t, writes.MarkStored(ctx, second))
	op, err := writes.Get(ctx, second.ID)
	require.NoError(t, err)
	require.Equal(t, parts, op.Parts)
	require.EqualValues(t, 3, op.Size)
	info := model.NewInfo("display.txt")
	info.Path = op.Key
	info.Id = file
	info.CreatorId = owner
	info.Size = 3
	info.Name = "../bad"
	require.Error(t, writes.CommitFileInfo(ctx, op, info))
	op, err = writes.Get(ctx, op.ID)
	require.NoError(t, err)
	require.Equal(t, model.FileWriteStored, op.State)
	info.Name = "display.txt"
	_, err = ss.GetMaster().Exec("INSERT INTO fileinfo(id) VALUES($1)", file)
	require.NoError(t, err)
	require.Error(t, writes.CommitFileInfo(ctx, op, info))
	op, err = writes.Get(ctx, op.ID)
	require.NoError(t, err)
	require.Equal(t, model.FileWriteStored, op.State)
	_, err = ss.GetMaster().Exec("DELETE FROM fileinfo WHERE id=$1", file)
	require.NoError(t, err)
	require.NoError(t, writes.CommitFileInfo(ctx, op, info))
	// A lost commit response is settled by the immutable file ID and exact operation key.
	require.NoError(t, writes.CommitFileInfo(ctx, op, info))
	saved, err := ss.FileInfo().Get(file)
	require.NoError(t, err)
	require.Equal(t, "display.txt", saved.Name)
	require.Equal(t, op.Key, saved.Path)
	require.Error(t, writes.ClaimCleanup(ctx, op))

	// Rollback must refuse to discard a surviving journal, even during a downgrade.
	down, err := db.Assets().ReadFile("migrations/postgres/000247_create_account_file_writes.down.sql")
	require.NoError(t, err)
	rollback, err := ss.GetInternalMasterDB().BeginTx(t.Context(), nil)
	require.NoError(t, err)
	defer rollback.Rollback()
	_, err = rollback.Exec(string(down))
	require.ErrorContains(t, err, "Cannot remove AccountFileWrites while file writes require recovery")
}
