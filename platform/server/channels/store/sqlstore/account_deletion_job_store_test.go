// Copyright (c) 2015-present Mattermost, Inc. All Rights Reserved.
// See LICENSE.txt for license information.

package sqlstore

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"sort"
	"strings"
	"testing"
	"time"

	"github.com/lib/pq"
	"github.com/stretchr/testify/require"

	"github.com/builder-shin/orlu/platform/server/channels/store"
	"github.com/builder-shin/orlu/platform/server/channels/store/storetest"
	"github.com/builder-shin/orlu/platform/server/public/model"
	"github.com/builder-shin/orlu/platform/server/public/shared/mlog"
	"github.com/builder-shin/orlu/platform/server/public/shared/request"
)

func deletionJobTestDB(t *testing.T) *model.SqlSettings {
	t.Helper()
	if testing.Short() {
		t.Skip("requires PostgreSQL")
	}
	settings, err := makeSqlSettings(model.DatabaseDriverPostgres)
	require.NoError(t, err)
	t.Cleanup(func() { storetest.CleanupSqlSettings(settings) })
	return settings
}

func openDeletionJobStore(t *testing.T, settings *model.SqlSettings) *SqlStore {
	t.Helper()
	ss, err := New(*settings, mlog.CreateTestLogger(t), nil)
	require.NoError(t, err)
	t.Cleanup(ss.Close)
	return ss
}

func deletionReceiptHash() string {
	var receipt [32]byte
	copy(receipt[:], model.NewId())
	return fmt.Sprintf("%x", sha256.Sum256(receipt[:]))
}

func insertDeletionJob(ss *SqlStore, id, kind, owner, hash string) error {
	_, err := ss.GetMaster().Exec(`INSERT INTO jobs (id,type,createat,status,data)
		VALUES ($1,$2,777,'pending',jsonb_build_object('user_id',$3::text,'receipt_hash',$4::text,
		'requested_at','777','phase','frozen','cursor','','lease_generation','0','next_attempt_at','0'))`,
		id, kind, owner, hash)
	return err
}

func TestAccountDeletionJobUniqueIdentities(t *testing.T) {
	ss := openDeletionJobStore(t, deletionJobTestDB(t))
	owner, hash, id := model.NewId(), deletionReceiptHash(), model.NewId()
	require.NoError(t, insertDeletionJob(ss, id, model.JobTypeAccountDeletion, owner, hash))
	var duplicate *pq.Error
	require.ErrorAs(t, insertDeletionJob(ss, model.NewId(), model.JobTypeAccountDeletion, owner, deletionReceiptHash()), &duplicate)
	require.Equal(t, pq.ErrorCode("23505"), duplicate.Code)
	require.Equal(t, "idx_jobs_account_deletion_owner", duplicate.Constraint)
	require.ErrorAs(t, insertDeletionJob(ss, model.NewId(), model.JobTypeAccountDeletion, model.NewId(), hash), &duplicate)
	require.Equal(t, pq.ErrorCode("23505"), duplicate.Code)
	require.Equal(t, "idx_jobs_account_deletion_receipt", duplicate.Constraint)
	require.NoError(t, insertDeletionJob(ss, model.NewId(), model.JobTypeS3PathMigration, owner, hash))
	_, err := ss.GetMaster().Exec(`UPDATE jobs SET status='success',lastactivityat=888,
		data=jsonb_build_object('receipt_hash',data->>'receipt_hash','requested_at',data->>'requested_at') WHERE id=$1`, id)
	require.NoError(t, err)
	require.NoError(t, insertDeletionJob(ss, model.NewId(), model.JobTypeAccountDeletion, owner, deletionReceiptHash()))
	require.ErrorAs(t, insertDeletionJob(ss, model.NewId(), model.JobTypeAccountDeletion, model.NewId(), hash), &duplicate)
	require.Equal(t, pq.ErrorCode("23505"), duplicate.Code)
	require.Equal(t, "idx_jobs_account_deletion_receipt", duplicate.Constraint)
}

func TestAccountDeletionJobPrimaryAndRunnable(t *testing.T) {
	primary, replica := deletionJobTestDB(t), deletionJobTestDB(t)
	openDeletionJobStore(t, replica)
	primary.DataSourceReplicas = []string{*replica.DataSource}
	ss := openDeletionJobStore(t, primary)
	ss.UpdateLicense(&model.License{})
	require.NotSame(t, ss.GetReplica(), ss.GetMaster())
	ds, ctx := ss.AccountDeletion(), request.TestContext(t)
	var due []string
	for _, tc := range []struct {
		status, kind, timeKey, timestamp, publicStatus string
		retry, runnable                                bool
	}{
		{"pending", "account_deletion", "next_attempt_at", "0", "pending", false, true},
		{"pending", "account_deletion", "next_attempt_at", "9999999999999", "pending", false, false},
		{"pending", "account_deletion", "next_attempt_at", "0", "retrying", true, true},
		{"pending", "account_deletion", "next_attempt_at", "9999999999999", "retrying", true, false},
		{"in_progress", "account_deletion", "lease_until", "9999999999999", "processing", false, false},
		{"in_progress", "account_deletion", "lease_until", "1", "processing", false, true},
		{"success", "account_deletion", "next_attempt_at", "0", "", false, false},
		{"pending", "account_deletion", "phase", "completed", "pending", false, false},
		{"pending", "s3_path_migration", "next_attempt_at", "arbitrary regular job data", "", false, false},
	} {
		id, hash := model.NewId(), deletionReceiptHash()
		require.NoError(t, insertDeletionJob(ss, id, tc.kind, model.NewId(), hash))
		_, err := ss.GetMaster().Exec("UPDATE jobs SET status=$2, data=data||jsonb_build_object($3::text,$4::text) WHERE id=$1", id, tc.status, tc.timeKey, tc.timestamp)
		require.NoError(t, err)
		if tc.status == model.JobStatusInProgress {
			_, err = ss.GetMaster().Exec(`UPDATE jobs SET data=data||jsonb_build_object('lease_owner',$2::text,'lease_generation','1') WHERE id=$1`, id, model.NewId())
			require.NoError(t, err)
		}
		if tc.retry {
			_, err = ss.GetMaster().Exec(`UPDATE jobs SET data=data||'{"fixed_error_code":"transient"}' WHERE id=$1`, id)
			require.NoError(t, err)
		}
		response, err := ds.LookupReceipt(ctx, hash)
		if tc.publicStatus == "" {
			require.Nil(t, response)
			require.ErrorAs(t, err, new(*store.ErrNotFound))
			require.NotContains(t, err.Error(), hash)
		} else {
			require.NoError(t, err)
			b, err := json.Marshal(response)
			require.NoError(t, err)
			require.JSONEq(t, fmt.Sprintf(`{"requested_at":777,"status":%q}`, tc.publicStatus), string(b))
		}
		if tc.runnable {
			due = append(due, id)
		} else {
			_, err := ds.Claim(ctx, id, model.NewId(), time.Minute)
			require.ErrorIs(t, err, store.ErrAccountDeletionLeaseLost)
		}
	}
	sort.Strings(due)
	for _, n := range []int{1, 2, 100} {
		ids, err := ds.ListRunnable(ctx, n)
		require.NoError(t, err)
		require.Equal(t, due[:min(n, len(due))], ids)
	}
	for _, n := range []int{0, 1001} {
		_, err := ds.ListRunnable(ctx, n)
		require.ErrorAs(t, err, new(*store.ErrInvalidInput))
	}
	for _, hash := range []string{"raw-receipt", strings.Repeat("A", 64), strings.Repeat("g", 64)} {
		response, err := ds.LookupReceipt(ctx, hash)
		require.Nil(t, response)
		require.ErrorAs(t, err, new(*store.ErrInvalidInput))
		require.NotContains(t, err.Error(), hash)
	}
	unknown := deletionReceiptHash()
	_, err := ds.LookupReceipt(ctx, unknown)
	require.ErrorAs(t, err, new(*store.ErrNotFound))
	require.NotContains(t, err.Error(), unknown)
}

func TestAccountDeletionJobLeaseAndRestart(t *testing.T) {
	settings := deletionJobTestDB(t)
	workers := []*SqlStore{openDeletionJobStore(t, settings), openDeletionJobStore(t, settings)}
	admin := openDeletionJobStore(t, settings)
	ctx := request.TestContext(t)
	id, owner, hash := model.NewId(), model.NewId(), deletionReceiptHash()
	require.NoError(t, insertDeletionJob(admin, id, model.JobTypeAccountDeletion, owner, hash))
	// Queue two independent database sessions behind the same row, then release both.
	lock, err := admin.GetInternalMasterDB().BeginTx(t.Context(), nil)
	require.NoError(t, err)
	defer lock.Rollback()
	var holder int
	require.NoError(t, lock.QueryRow("SELECT pg_backend_pid() FROM jobs WHERE id=$1 FOR UPDATE", id).Scan(&holder))
	type result struct {
		worker   int
		progress *model.AccountDeletionProgress
		err      error
	}
	results := make(chan result, 2)
	for i, w := range workers {
		w.GetInternalMasterDB().SetMaxOpenConns(1)
		go func() {
			op, err := w.AccountDeletion().Claim(ctx, id, model.NewId(), 2*time.Second)
			results <- result{i, op, err}
		}()
	}
	require.Eventually(t, func() bool {
		var n int
		err := admin.GetInternalMasterDB().QueryRow("SELECT count(*) FROM pg_stat_activity WHERE datname=current_database() AND cardinality(pg_blocking_pids(pid))>0 AND pid<>$1", holder).Scan(&n)
		return err == nil && n == 2
	}, 3*time.Second, 10*time.Millisecond)
	require.NoError(t, lock.Commit())
	won, lost := <-results, <-results
	if won.err != nil {
		won, lost = lost, won
	}
	require.NoError(t, won.err)
	require.ErrorIs(t, lost.err, store.ErrAccountDeletionLeaseLost)
	require.Nil(t, lost.progress)
	op := won.progress
	lease := op.Lease
	ds := workers[won.worker].AccountDeletion()
	require.Equal(t, id, lease.JobID)
	require.Equal(t, owner, op.UserID)
	require.Equal(t, "frozen", op.Phase)
	require.EqualValues(t, 1, lease.Generation)
	cursor := model.NewId()
	require.NoError(t, ds.Checkpoint(ctx, lease, "frozen", cursor))
	require.ErrorAs(t, ds.Checkpoint(ctx, lease, "completed", cursor), new(*store.ErrInvalidInput))
	require.ErrorAs(t, ds.Checkpoint(ctx, lease, "frozen", "provider response with personal data"), new(*store.ErrInvalidInput))
	require.ErrorAs(t, ds.ScheduleRetry(ctx, lease, "sensitive raw error", 0), new(*store.ErrInvalidInput))
	fake := lease
	fake.Owner = model.NewId()
	require.ErrorIs(t, ds.Checkpoint(ctx, fake, "frozen", ""), store.ErrAccountDeletionLeaseLost)
	require.ErrorIs(t, ds.ScheduleRetry(ctx, fake, "transient", 0), store.ErrAccountDeletionLeaseLost)
	fake = lease
	fake.Generation++
	require.ErrorIs(t, ds.Checkpoint(ctx, fake, "frozen", ""), store.ErrAccountDeletionLeaseLost)
	require.ErrorIs(t, ds.ScheduleRetry(ctx, fake, "transient", 0), store.ErrAccountDeletionLeaseLost)
	var pid int
	require.NoError(t, workers[won.worker].GetInternalMasterDB().QueryRow("SELECT pg_backend_pid()").Scan(&pid))
	var terminated bool
	require.NoError(t, admin.GetInternalMasterDB().QueryRow("SELECT pg_terminate_backend($1)", pid).Scan(&terminated))
	require.True(t, terminated)
	restarted := openDeletionJobStore(t, settings).AccountDeletion()
	require.Eventually(t, func() bool {
		ids, err := restarted.ListRunnable(ctx, 1)
		return err == nil && len(ids) == 1 && ids[0] == id
	}, 5*time.Second, 20*time.Millisecond)
	// The DB clock fences the lease before a successor even claims the job.
	lease.Until = 9999999999999
	require.ErrorIs(t, restarted.Checkpoint(ctx, lease, "frozen", ""), store.ErrAccountDeletionLeaseLost)
	require.ErrorIs(t, restarted.ScheduleRetry(ctx, lease, "transient", 0), store.ErrAccountDeletionLeaseLost)
	op, err = restarted.Claim(ctx, id, model.NewId(), time.Minute)
	require.NoError(t, err)
	require.Equal(t, id, op.Lease.JobID)
	require.EqualValues(t, 2, op.Lease.Generation)
	require.NotEqual(t, lease.Owner, op.Lease.Owner)
	require.Equal(t, cursor, op.Cursor)
	require.ErrorIs(t, restarted.Checkpoint(ctx, lease, "frozen", ""), store.ErrAccountDeletionLeaseLost)
	require.ErrorIs(t, restarted.ScheduleRetry(ctx, lease, "transient", 0), store.ErrAccountDeletionLeaseLost)
	require.NoError(t, restarted.ScheduleRetry(ctx, op.Lease, "transient", 150*time.Millisecond))
	require.ErrorIs(t, restarted.Checkpoint(ctx, op.Lease, "frozen", ""), store.ErrAccountDeletionLeaseLost)
	response, err := restarted.LookupReceipt(ctx, hash)
	require.NoError(t, err)
	b, err := json.Marshal(response)
	require.NoError(t, err)
	require.JSONEq(t, `{"status":"retrying","requested_at":777}`, string(b))
	var data model.StringMap
	var retryDelayMillis int64
	require.NoError(t, admin.GetMaster().QueryRow("SELECT data,(data->>'next_attempt_at')::bigint-lastactivityat FROM jobs WHERE id=$1", id).Scan(&data, &retryDelayMillis))
	require.EqualValues(t, 150, retryDelayMillis)
	require.Empty(t, data["lease_owner"])
	require.Empty(t, data["lease_until"])
	require.Equal(t, "transient", data["fixed_error_code"])
	another := openDeletionJobStore(t, settings).AccountDeletion()
	require.Eventually(t, func() bool {
		ids, err := another.ListRunnable(ctx, 1)
		return err == nil && len(ids) == 1 && ids[0] == id
	}, 3*time.Second, 10*time.Millisecond)
	op, err = another.Claim(ctx, id, model.NewId(), time.Minute)
	require.NoError(t, err)
	require.Equal(t, id, op.Lease.JobID)
	require.EqualValues(t, 3, op.Lease.Generation)
	require.Equal(t, cursor, op.Cursor)
}

func TestAccountDeletionJobCompletedReceipt(t *testing.T) {
	ss := openDeletionJobStore(t, deletionJobTestDB(t))
	ds, ctx := ss.AccountDeletion(), request.TestContext(t)
	id, hash := model.NewId(), deletionReceiptHash()
	require.NoError(t, insertDeletionJob(ss, id, model.JobTypeAccountDeletion, model.NewId(), hash))
	var completed int64
	require.NoError(t, ss.GetMaster().QueryRow(`UPDATE jobs SET status='success',
		lastactivityat=floor(extract(epoch FROM now())*1000)::bigint,
		data=jsonb_build_object('receipt_hash',data->>'receipt_hash','requested_at',data->>'requested_at')
		WHERE id=$1 RETURNING lastactivityat`, id).Scan(&completed))
	response, err := ds.LookupReceipt(ctx, hash)
	require.NoError(t, err)
	b, err := json.Marshal(response)
	require.NoError(t, err)
	require.JSONEq(t, fmt.Sprintf(`{"status":"completed","requested_at":777,"completed_at":%d,"expires_at":%d}`, completed, completed+2592000000), string(b))
	_, err = ss.GetMaster().Exec("UPDATE jobs SET lastactivityat=800 WHERE id=$1", id)
	require.NoError(t, err)
	response, err = ds.LookupReceipt(ctx, hash)
	require.Nil(t, response)
	require.ErrorAs(t, err, new(*store.ErrNotFound))
}

func TestAccountDeletionJobExpiryWhileWaitingForLock(t *testing.T) {
	settings := deletionJobTestDB(t)
	admin, worker := openDeletionJobStore(t, settings), openDeletionJobStore(t, settings).AccountDeletion()
	id := model.NewId()
	require.NoError(t, insertDeletionJob(admin, id, model.JobTypeAccountDeletion, model.NewId(), deletionReceiptHash()))
	ctx := request.TestContext(t)
	op, err := worker.Claim(ctx, id, model.NewId(), 2*time.Second)
	require.NoError(t, err)
	gate, err := admin.GetInternalMasterDB().BeginTx(t.Context(), nil)
	require.NoError(t, err)
	defer gate.Rollback()
	var pid int
	require.NoError(t, gate.QueryRow("SELECT pg_backend_pid() FROM jobs WHERE id=$1 FOR UPDATE", id).Scan(&pid))
	result := make(chan error, 1)
	go func() { result <- worker.Checkpoint(ctx, op.Lease, "frozen", model.NewId()) }()
	require.Eventually(t, func() bool {
		var waitingWhileValid bool
		err := admin.GetInternalMasterDB().QueryRow(`SELECT EXISTS(SELECT FROM pg_stat_activity WHERE $1=ANY(pg_blocking_pids(pid)))
			AND floor(extract(epoch FROM clock_timestamp())*1000)::bigint < $2`, pid, op.Lease.Until).Scan(&waitingWhileValid)
		return err == nil && waitingWhileValid
	}, 3*time.Second, 10*time.Millisecond)
	require.Eventually(t, func() bool {
		var expired bool
		err := admin.GetInternalMasterDB().QueryRow("SELECT floor(extract(epoch FROM clock_timestamp())*1000)::bigint >= $1", op.Lease.Until).Scan(&expired)
		return err == nil && expired
	}, 5*time.Second, 20*time.Millisecond)
	require.NoError(t, gate.Commit())
	require.ErrorIs(t, <-result, store.ErrAccountDeletionLeaseLost)
	_, err = worker.Claim(ctx, id, op.Lease.Owner, time.Minute)
	require.ErrorIs(t, err, store.ErrAccountDeletionLeaseLost)
	next, err := worker.Claim(ctx, id, model.NewId(), time.Minute)
	require.NoError(t, err)
	require.Empty(t, next.Cursor)
}

func TestDeletionWorkerRenewalAndYield(t *testing.T) {
	ss := openDeletionJobStore(t, deletionJobTestDB(t))
	d := ss.AccountDeletion()
	r := request.TestContext(t)
	owner, id := model.NewId(), model.NewId()
	ns := model.AccountFileNamespace{StorageID: deletionReceiptHash(), Prefix: "fixture"}
	require.NoError(t, insertDeletionJob(ss, id, model.JobTypeAccountDeletion, owner, deletionReceiptHash()))
	_, err := ss.GetMaster().DB().Exec("UPDATE jobs SET data=data||jsonb_build_object('accepted_storage',$2::text,'accepted_prefix',$3::text) WHERE id=$1", id, ns.StorageID, ns.Prefix)
	require.NoError(t, err)
	op, err := d.Claim(r, id, model.NewId(), time.Second)
	require.NoError(t, err)
	_, err = d.RefreshWorkerLease(r, op.Lease, time.Minute, model.AccountFileNamespace{}, false)
	require.ErrorIs(t, err, store.ErrAccountDeletionLeaseLost)
	step, err := d.RefreshWorkerLease(r, op.Lease, time.Minute, ns, false)
	require.NoError(t, err)
	require.Equal(t, "freeze", step)
	step, err = d.RefreshWorkerLease(r, op.Lease, time.Minute, ns, true)
	require.NoError(t, err)
	require.Equal(t, "files", step)
	require.NoError(t, d.ReleaseWorkerLease(r, op.Lease))
	_, err = d.RefreshWorkerLease(r, op.Lease, time.Minute, ns, false)
	require.ErrorIs(t, err, store.ErrAccountDeletionLeaseLost)
	resumed, err := d.Claim(r, id, model.NewId(), time.Minute)
	require.NoError(t, err)
	step, err = d.RefreshWorkerLease(r, resumed.Lease, time.Minute, ns, false)
	require.NoError(t, err)
	require.Equal(t, "files", step)
	_, err = ss.GetMaster().DB().Exec("UPDATE jobs SET data=data||'{\"lease_until\":\"0\"}'::jsonb WHERE id=$1", id)
	require.NoError(t, err)
	_, err = d.RefreshWorkerLease(r, resumed.Lease, time.Minute, ns, false)
	require.ErrorIs(t, err, store.ErrAccountDeletionLeaseLost)
}
