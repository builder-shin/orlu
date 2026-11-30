// Copyright (c) 2015-present Mattermost, Inc. All Rights Reserved.
// See LICENSE.txt for license information.

package sqlstore

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/builder-shin/orlu/platform/server/channels/store"
	"github.com/builder-shin/orlu/platform/server/channels/store/storetest"
	"github.com/builder-shin/orlu/platform/server/public/model"
	"github.com/builder-shin/orlu/platform/server/public/shared/mlog"
	"github.com/builder-shin/orlu/platform/server/public/shared/request"
)

func TestJobStore(t *testing.T) {
	StoreTest(t, storetest.TestJobStore)
}

func TestPrivateAccountDeletionJobs(t *testing.T) {
	if testing.Short() {
		t.Skip("requires PostgreSQL")
	}
	settings, err := makeSqlSettings(model.DatabaseDriverPostgres)
	require.NoError(t, err)
	t.Cleanup(func() { storetest.CleanupSqlSettings(settings) })
	ss, err := New(*settings, mlog.CreateTestLogger(t), nil)
	require.NoError(t, err)
	t.Cleanup(ss.Close)
	rctx := request.TestContext(t)
	const privateType = "account_deletion"
	jobStore := ss.Job()
	seed := func(t *testing.T, status string) string {
		t.Helper()
		id := model.NewId()
		_, err := ss.GetMaster().Exec(`INSERT INTO jobs(id,type,createat,startat,lastactivityat,status,priority,progress,data)
			VALUES ($1,$2,2,0,2,$3,0,0,'{"phase":"frozen"}')`, id, privateType, status)
		require.NoError(t, err)
		return id
	}

	t.Run("creation", func(t *testing.T) {
		job := &model.Job{Id: model.NewId(), Type: privateType, Status: model.JobStatusPending}
		_, err := jobStore.Save(job)
		require.Error(t, err)
		_, err = jobStore.SaveOnce(job)
		require.Error(t, err)
		_, err = jobStore.SaveOnceByTypeAndData(job, map[string]string{"phase": "frozen"})
		require.Error(t, err)
	})

	t.Run("lookups including generic watcher and pagination", func(t *testing.T) {
		id := seed(t, model.JobStatusPending)
		job, err := jobStore.Get(rctx, id)
		require.ErrorAs(t, err, new(*store.ErrNotFound))
		require.Nil(t, job)
		public, err := jobStore.Save(&model.Job{Id: model.NewId(), Type: model.JobTypeMigrations, Status: model.JobStatusPending, CreateAt: 1})
		require.NoError(t, err)
		types := []string{privateType, public.Type}
		rows, err := jobStore.GetAllByTypesPage(rctx, types, 0, 1)
		require.NoError(t, err)
		require.Len(t, rows, 1)
		require.Equal(t, public.Id, rows[0].Id)
		rows, err = jobStore.GetAllByTypesAndStatusesPage(rctx, types, []string{model.JobStatusPending}, 0, 1)
		require.NoError(t, err)
		require.Len(t, rows, 1)
		require.Equal(t, public.Id, rows[0].Id)
		rows, err = jobStore.GetAllByStatus(rctx, model.JobStatusPending)
		require.NoError(t, err)
		for _, row := range rows {
			require.NotEqual(t, privateType, row.Type)
		}
		rows, err = jobStore.GetByTypeAndData(rctx, privateType, map[string]string{"phase": "frozen"}, true)
		require.NoError(t, err)
		require.Empty(t, rows)
		count, err := jobStore.GetCountByStatusAndType(model.JobStatusPending, privateType)
		require.NoError(t, err)
		require.Zero(t, count)
		_, err = jobStore.GetNewestJobByStatusAndType(model.JobStatusPending, privateType)
		require.ErrorAs(t, err, new(*store.ErrNotFound))
	})

	t.Run("status and data cannot be mutated by ID", func(t *testing.T) {
		id := seed(t, model.JobStatusPending)
		job, err := jobStore.UpdateStatusOptimistically(id, model.JobStatusPending, model.JobStatusCancelRequested)
		require.NoError(t, err)
		require.Nil(t, job)
		job, err = jobStore.UpdateOptimistically(&model.Job{Id: id, Type: model.JobTypeMigrations, Status: model.JobStatusSuccess}, model.JobStatusPending)
		require.NoError(t, err)
		require.Nil(t, job)
		_, err = jobStore.UpdateStatus(id, model.JobStatusSuccess)
		require.ErrorAs(t, err, new(*store.ErrNotFound))
		_, err = jobStore.Delete(id)
		require.NoError(t, err) // Existing Delete is idempotent for absent IDs.
		var status string
		require.NoError(t, ss.GetMaster().Get(&status, "SELECT status FROM jobs WHERE id=$1", id))
		require.Equal(t, model.JobStatusPending, status)
	})

	t.Run("generic cleanup only deletes old ordinary jobs", func(t *testing.T) {
		var ids []string
		for _, status := range []string{"pending", "processing", "retrying", "completed"} {
			ids = append(ids, seed(t, status))
		}
		public, err := jobStore.Save(&model.Job{Id: model.NewId(), Type: model.JobTypeMigrations, Status: model.JobStatusSuccess, CreateAt: 1})
		require.NoError(t, err)
		require.NoError(t, jobStore.Cleanup(3, 1))
		_, err = jobStore.Get(rctx, public.Id)
		require.ErrorAs(t, err, new(*store.ErrNotFound))
		for _, id := range ids {
			var exists bool
			require.NoError(t, ss.GetMaster().Get(&exists, "SELECT EXISTS (SELECT FROM jobs WHERE id=$1)", id))
			require.True(t, exists)
		}
	})
}
