// Copyright (c) 2015-present Mattermost, Inc. All Rights Reserved.
// See LICENSE.txt for license information.

package accountfilewrite

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"sync/atomic"
	"testing"

	s3 "github.com/minio/minio-go/v7"
	"github.com/stretchr/testify/require"

	"github.com/builder-shin/orlu/platform/server/channels/store/sqlstore"
	"github.com/builder-shin/orlu/platform/server/channels/store/storetest"
	"github.com/builder-shin/orlu/platform/server/platform/shared/filestore"
	"github.com/builder-shin/orlu/platform/server/public/model"
	"github.com/builder-shin/orlu/platform/server/public/shared/mlog"
	"github.com/builder-shin/orlu/platform/server/public/shared/request"
)

func TestFileWriteRefusesUnconfirmedResults(t *testing.T) {
	if os.Getenv("ORLU_TASK1B_MINIO") != "1" {
		t.Skip("requires disposable localhost MinIO and PostgreSQL")
	}
	settings := storetest.MakeSqlSettings(model.DatabaseDriverPostgres)
	t.Cleanup(func() { storetest.CleanupSqlSettings(settings) })
	ss, err := sqlstore.New(*settings, mlog.CreateTestLogger(t), nil)
	require.NoError(t, err)
	t.Cleanup(ss.Close)
	r := request.TestContext(t)
	ctx := t.Context()
	owner := model.NewId()
	_, err = ss.GetMaster().Exec("INSERT INTO users(id,deleteat) VALUES($1,0)", owner)
	require.NoError(t, err)
	bucket := "failure-" + model.NewId()
	backend, core := localMinIO(t, bucket)
	require.NoError(t, backend.MakeBucket())
	t.Cleanup(func() { require.NoError(t, core.Client.RemoveBucket(context.Background(), bucket)) })
	journal := ss.AccountFileWrite()
	w := New(journal, backend)
	op, err := journal.Reserve(r, owner, model.NewId(), backend.ManagedStorageID())
	require.NoError(t, err)
	up, err := backend.BeginManaged(ctx, op.ID, "text/plain")
	require.NoError(t, err)
	require.NoError(t, journal.Bind(r, op, up))
	part, err := backend.PutManagedPart(ctx, op.ID, up, 1, []byte("body"))
	require.NoError(t, err)
	require.NoError(t, journal.Seal(r, op, "", []model.AccountFilePart{part}))
	op, err = journal.Get(r, op.ID)
	require.NoError(t, err)
	// Force NoSuchUpload without publication directly on the disposable provider.
	key := "tenant/" + op.Key
	require.NoError(t, core.AbortMultipartUpload(ctx, bucket, key, up))
	assertSealed := func() {
		t.Helper()
		require.Error(t, w.Recover(r, op))
		saved, err := journal.Get(r, op.ID)
		require.NoError(t, err)
		require.Equal(t, model.FileWriteSealed, saved.State)
	}
	assertSealed()
	for _, tc := range []struct{ nonce, body string }{{model.NewId(), "body"}, {op.ID, "wrong size"}} {
		_, err = core.Client.PutObject(ctx, bucket, key, strings.NewReader(tc.body), int64(len(tc.body)), s3.PutObjectOptions{UserMetadata: map[string]string{"Orlu-Operation": tc.nonce}})
		require.NoError(t, err)
		assertSealed()
	}
	require.NoError(t, backend.DeleteManaged(ctx, op.ID))

	// An HTTP fault upstream of the real S3 provider must not be interpreted as absence.
	for _, status := range []int{http.StatusForbidden, http.StatusServiceUnavailable} {
		t.Run(fmt.Sprint(status), func(t *testing.T) {
			var requests atomic.Int64
			fault := httptest.NewServer(http.HandlerFunc(func(res http.ResponseWriter, req *http.Request) { requests.Add(1); res.WriteHeader(status) }))
			defer fault.Close()
			fb, err := filestore.NewS3FileBackendWithoutBifrost(filestore.FileBackendSettings{AmazonS3Endpoint: strings.TrimPrefix(fault.URL, "http://"), AmazonS3Bucket: bucket, AmazonS3Region: "us-east-1", AmazonS3AccessKeyId: os.Getenv("MINIO_ROOT_USER"), AmazonS3SecretAccessKey: os.Getenv("MINIO_ROOT_PASSWORD"), AmazonS3RequestTimeoutMilliseconds: 250})
			require.NoError(t, err)
			badWriter := New(journal, fb)
			info := model.NewInfo("display.txt")
			info.Id = model.NewId()
			info.CreatorId = model.NewId()
			_, err = badWriter.Write(r, info, strings.NewReader("body"), 4, 5<<20)
			require.Error(t, err)
			require.Zero(t, requests.Load())
			info.CreatorId = owner
			_, err = badWriter.Write(r, info, strings.NewReader("body"), 4, 5<<20)
			require.Error(t, err)
			require.Positive(t, requests.Load())
			var state string
			require.NoError(t, ss.GetMaster().Get(&state, "SELECT state FROM accountfilewrites WHERE fileid=$1", info.Id))
			require.Equal(t, model.FileWriteReserved, state)
			_, err = fb.StatManaged(ctx, op.ID)
			require.Error(t, err)
			require.Error(t, fb.AbortManaged(ctx, op.ID, up))
			require.Error(t, badWriter.Recover(r, op)) // The recovery namespace differs.
		})
	}
}
