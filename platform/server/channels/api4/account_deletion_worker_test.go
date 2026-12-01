// Copyright (c) 2015-present Mattermost, Inc. All Rights Reserved.
// See LICENSE.txt for license information.

package api4

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/builder-shin/orlu/platform/server/channels/app"
	"github.com/builder-shin/orlu/platform/server/channels/store"
	"github.com/builder-shin/orlu/platform/server/channels/store/sqlstore"
	"github.com/builder-shin/orlu/platform/server/platform/shared/filestore"
	"github.com/builder-shin/orlu/platform/server/public/model"
	"github.com/builder-shin/orlu/platform/server/public/shared/mlog"
	"github.com/builder-shin/orlu/platform/server/public/shared/request"
	s3 "github.com/minio/minio-go/v7"
	"github.com/minio/minio-go/v7/pkg/credentials"
	"github.com/stretchr/testify/require"
)

type offlineDeletionStorage struct {
	*filestore.S3FileBackend
	offline atomic.Bool
	started chan struct{}
	resume  chan struct{}
	once    sync.Once
}

func (s *offlineDeletionStorage) PurgeAccountFile(ctx context.Context, key string, size *int64) error {
	if s.offline.Load() {
		s.once.Do(func() { close(s.started) })
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-s.resume:
		}
		return errors.New("temporary fixture storage failure")
	}
	return s.S3FileBackend.PurgeAccountFile(ctx, key, size)
}

// The app calls FinalizeDeletion after the final hub acknowledgement. Pause
// exactly there so the operator fixture can withdraw its evidence.
type finalAckStore struct {
	store.Store
	deletion *observedFinalAck
}

func (s finalAckStore) AccountDeletion() store.AccountDeletionStore { return s.deletion }

type observedFinalAck struct {
	store.AccountDeletionStore
	tokens chan string
	resume chan struct{}
	result chan error
	once   sync.Once
}

func (s *observedFinalAck) FinalizeDeletion(r request.CTX, l model.AccountDeletionLease, token string) error {
	first := false
	s.once.Do(func() { first = true })
	select {
	case s.tokens <- token:
	case <-r.Context().Done():
		return r.Context().Err()
	}
	if first {
		select {
		case <-s.resume:
		case <-r.Context().Done():
			return r.Context().Err()
		}
	}
	err := s.AccountDeletionStore.FinalizeDeletion(r, l, token)
	if first {
		s.result <- err
	}
	return err
}

func TestSelfServiceDeletionPipeline(t *testing.T) {
	endpoint := os.Getenv("ORLU_UGC_TEST_MINIO")
	if endpoint == "" {
		if os.Getenv("ORLU_TASK1B_MINIO") != "1" {
			t.Skip("requires disposable MinIO")
		}
		endpoint = "127.0.0.1:55900"
	}
	host, _, err := net.SplitHostPort(endpoint)
	require.NoError(t, err)
	require.Equal(t, "127.0.0.1", host)
	cfg := filestore.FileBackendSettings{AmazonS3AccessKeyId: os.Getenv("MINIO_ROOT_USER"), AmazonS3SecretAccessKey: os.Getenv("MINIO_ROOT_PASSWORD"), AmazonS3Endpoint: endpoint, AmazonS3Bucket: "receipt-" + model.NewId(), AmazonS3PathPrefix: "files", AmazonS3Region: "us-east-1", AmazonS3RequestTimeoutMilliseconds: 5000}
	backend, err := filestore.NewS3FileBackendWithoutBifrost(cfg)
	require.NoError(t, err)
	require.NoError(t, backend.MakeBucket())
	client, err := s3.New(cfg.AmazonS3Endpoint, &s3.Options{Creds: credentials.NewStaticV4(cfg.AmazonS3AccessKeyId, cfg.AmazonS3SecretAccessKey, ""), Region: cfg.AmazonS3Region})
	require.NoError(t, err)
	t.Cleanup(func() {
		ctx := context.Background()
		for o := range client.ListObjects(ctx, cfg.AmazonS3Bucket, s3.ListObjectsOptions{Recursive: true}) {
			require.NoError(t, o.Err)
			require.NoError(t, client.RemoveObject(ctx, cfg.AmazonS3Bucket, o.Key, s3.RemoveObjectOptions{}))
		}
		require.NoError(t, client.RemoveBucket(ctx, cfg.AmazonS3Bucket))
	})
	deployment := model.NewId()
	evidence, _ := json.Marshal(map[string]any{"deployment": deployment, "storage_id": backend.ManagedStorageID(), "prefix": "files", "single_instance": true, "old_writers_stopped": true, "legacy_absent": true, "external_index_absent": true, "legacy_group_titles_verified": true})
	t.Setenv("RAILWAY_DEPLOYMENT_ID", deployment)
	proofDir := t.TempDir()
	require.NoError(t, os.Chmod(proofDir, 0700))
	proofPath := filepath.Join(proofDir, "proof.json")
	t.Setenv("ORLU_ACCOUNT_DELETION_PROOF_FILE", proofPath)
	_, settings, search := setupStores(t)
	logger, err := mlog.NewLogger()
	require.NoError(t, err)
	sql, err := sqlstore.New(*settings, logger, nil)
	require.NoError(t, err)

	db := sql
	require.NoError(t, sqlstore.WithFileNamespace(func() (*model.AccountFileNamespace, error) { return filestore.AccountFileNamespaceFor(backend) })(sql))
	files := &offlineDeletionStorage{S3FileBackend: backend, started: make(chan struct{}), resume: make(chan struct{})}
	ack := &observedFinalAck{AccountDeletionStore: sql.AccountDeletion(), tokens: make(chan string, 4), resume: make(chan struct{}), result: make(chan error, 1)}
	configureFiles := func(c *model.Config) {
		*c.FileSettings.DriverName = model.ImageDriverS3
		*c.FileSettings.AmazonS3Bucket = cfg.AmazonS3Bucket
		*c.FileSettings.AmazonS3Endpoint = cfg.AmazonS3Endpoint
		*c.FileSettings.AmazonS3Region = cfg.AmazonS3Region
		*c.FileSettings.AmazonS3PathPrefix = "files"
		*c.FileSettings.AmazonS3SSL = false
		*c.ServiceSettings.EnableSelfServiceAccountDeletion = true
	}
	th := setupTestHelper(t, finalAckStore{Store: sql, deletion: ack}, settings, search, false, true, func(c *model.Config) {
		configureFiles(c)
		*c.JobSettings.RunJobs = false
	}, []app.Option{app.SetFileStore(files), app.RunEssentialJobs})
	th.Server.Platform().SetSqlStore(sql)
	require.NoError(t, sqlstore.WithVerifiedDeletionNamespace(th.Server.Platform().GetConfigStore().TryLockAccountDeletion, th.Server.Platform().VerifiedDeletionNamespace)(sql))
	require.NoError(t, sqlstore.WithServiceSettings(func() *model.ServiceSettings { return &th.App.Config().ServiceSettings })(sql))
	th.InitLogin(t)
	th.InitBasic(t)
	th.LoginBasic(t)
	const receipt = "AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA"
	ctx := t.Context()
	other := th.CreateClient()
	th.LoginBasic2WithClient(t, other)
	dm, ae := th.App.GetOrCreateDirectChannelInTeam(th.Context, th.BasicTeam.Id, th.BasicUser.Id, th.BasicUser2.Id)
	require.Nil(t, ae)
	root, _, err := th.Client.CreatePost(ctx, &model.Post{ChannelId: dm.Id, Message: "fixture-owned root"})
	require.NoError(t, err)
	upload, _, err := other.UploadFile(ctx, []byte("other attachment"), dm.Id, "other.txt")
	require.NoError(t, err)
	fileID := upload.FileInfos[0].Id
	reply, _, err := other.CreatePost(ctx, &model.Post{ChannelId: dm.Id, RootId: root.Id, Message: "other reply", FileIds: []string{fileID}})
	require.NoError(t, err)
	const disabledAt = int64(1730000000000)
	disabledHook := model.NewId()
	_, err = db.GetInternalMasterDB().ExecContext(ctx, "INSERT INTO outgoingwebhooks(id,creatorid,deleteat) VALUES($1,$2,$3)", disabledHook, th.BasicUser.Id, disabledAt)
	require.NoError(t, err)
	// Boot with polling off. Updating config alone does not start a worker.
	th.App.UpdateConfig(func(c *model.Config) { *c.JobSettings.RunJobs = true })
	getEligibility := func() model.AccountDeletionEligibility {
		res, err := th.Client.DoAPIGet(ctx, "/users/me/deletion", "")
		require.NoError(t, err)
		defer res.Body.Close()
		var e model.AccountDeletionEligibility
		require.NoError(t, json.NewDecoder(res.Body).Decode(&e))
		return e
	}
	require.Contains(t, getEligibility().Blockers, "unsupported_environment")
	tmpProof := proofPath + ".new"
	require.NoError(t, os.WriteFile(tmpProof, evidence, 0600))
	require.NoError(t, os.Rename(tmpProof, proofPath))
	require.Contains(t, getEligibility().Blockers, "unsupported_environment", "changing RunJobs cannot start an absent poller")
	t.Run("hot config cannot replace running SQL pools", func(t *testing.T) {
		boot := *settings
		boot.DataSourceReplicas = []string{*boot.DataSource}
		running, err := sqlstore.New(boot, logger, nil)
		require.NoError(t, err)
		// Start the real worker after initialization. Unrelated generic schedulers
		// are not part of the SQL topology check.
		other := setupTestHelper(t, running, &boot, search, false, true, configureFiles, []app.Option{app.SetFileStore(files)})
		other.Server.Platform().SetSqlStore(running)
		require.NoError(t, other.Server.Jobs.StartWorkers())
		t.Cleanup(func() { require.NoError(t, other.Server.Jobs.StopWorkers()) })
		other.App.UpdateConfig(func(c *model.Config) { c.SqlSettings.DataSourceReplicas = nil })
		require.Empty(t, other.App.Config().SqlSettings.DataSourceReplicas)
		_, err = other.Server.Platform().VerifiedDeletionNamespace()
		require.Error(t, err, "hot replica settings cannot replace the live SQL pool")
	})
	denial, err := th.Client.DoAPIPostJSON(ctx, "/users/me/deletion", map[string]string{"receipt": receipt, "password": th.BasicUser.Password})
	require.Error(t, err)
	require.Equal(t, http.StatusServiceUnavailable, denial.StatusCode)
	var premature bool
	require.NoError(t, db.GetInternalMasterDB().QueryRowContext(ctx, "SELECT EXISTS(SELECT FROM jobs WHERE type='account_deletion')").Scan(&premature))
	require.False(t, premature)

	require.NoError(t, th.Server.Jobs.StartWorkers())
	require.True(t, getEligibility().CanDelete)
	require.NoError(t, os.Chmod(proofPath, 0644))
	require.Contains(t, getEligibility().Blockers, "unsupported_environment")
	require.NoError(t, os.Chmod(proofPath, 0600))
	// A persistent mount can survive a restart within the same deployment.
	old := time.Now().Add(-24 * time.Hour)
	require.NoError(t, os.Chtimes(proofPath, old, old))
	require.Contains(t, getEligibility().Blockers, "unsupported_environment")
	require.NoError(t, os.WriteFile(tmpProof, evidence, 0600))
	require.NoError(t, os.Rename(tmpProof, proofPath))
	require.True(t, getEligibility().CanDelete)
	t.Setenv("RAILWAY_DEPLOYMENT_ID", "mismatched-deployment")
	require.Contains(t, getEligibility().Blockers, "unsupported_environment")
	t.Setenv("RAILWAY_DEPLOYMENT_ID", deployment)

	resp, err := th.Client.DoAPIPostJSON(ctx, "/users/me/deletion", map[string]string{"receipt": receipt, "password": th.BasicUser.Password})
	require.NoError(t, err)
	defer resp.Body.Close()
	require.Equal(t, http.StatusAccepted, resp.StatusCode)
	require.Equal(t, "no-store", resp.Header.Get("Cache-Control"))
	var accepted model.AccountDeletionStatusResponse
	require.NoError(t, json.NewDecoder(resp.Body).Decode(&accepted))
	require.Contains(t, []model.AccountDeletionStatus{model.AccountDeletionPending, model.AccountDeletionProcessing}, accepted.Status)
	require.Positive(t, accepted.RequestedAt)
	require.Zero(t, accepted.CompletedAt)
	require.NoError(t, th.Server.Jobs.StopWorkers())
	th.App.UpdateConfig(func(c *model.Config) { *c.ServiceSettings.EnableSelfServiceAccountDeletion = false })
	th.App.UpdateConfig(func(c *model.Config) { *c.FileSettings.AmazonS3PathPrefix = "unverified" })
	require.Equal(t, "files", *th.App.Config().FileSettings.AmazonS3PathPrefix)
	th.App.UpdateConfig(func(c *model.Config) { *c.ElasticsearchSettings.EnableIndexing = true })
	require.False(t, *th.App.Config().ElasticsearchSettings.EnableIndexing)
	require.False(t, *th.App.Config().ServiceSettings.EnableSelfServiceAccountDeletion)
	_, err = th.Server.Store().RemoteCluster().Save(&model.RemoteCluster{Name: "test_remote", SiteURL: "https://example.org", CreatorId: th.BasicUser2.Id})
	require.Error(t, err, "shared integration cannot be introduced while a private deletion is pending")
	files.offline.Store(true)
	require.NoError(t, th.Server.Jobs.StartWorkers())
	select {
	case <-files.started:
	case <-time.After(12 * time.Second):
		t.Fatal("worker did not start the storage operation")
	}
	var firstExpiry int64
	const workerExpiry = "SELECT (data->>'lease_until')::bigint FROM jobs WHERE type='account_deletion' AND status='in_progress'"
	require.NoError(t, db.GetInternalMasterDB().QueryRowContext(ctx, workerExpiry).Scan(&firstExpiry))
	require.Eventually(t, func() bool {
		var renewed int64
		return db.GetInternalMasterDB().QueryRowContext(ctx, workerExpiry).Scan(&renewed) == nil && renewed > firstExpiry
	}, 30*time.Second, 200*time.Millisecond)
	require.NoError(t, th.Server.Jobs.StopWorkers())
	close(files.resume)
	require.NoError(t, th.Server.Jobs.StartWorkers())
	anon := th.CreateClient()
	require.Eventually(t, func() bool {
		res, err := anon.DoAPIPostJSON(ctx, "/users/deletion/status", map[string]string{"receipt": receipt})
		if err != nil {
			return false
		}
		defer res.Body.Close()
		var status model.AccountDeletionStatusResponse
		return json.NewDecoder(res.Body).Decode(&status) == nil && status.Status == model.AccountDeletionRetrying && status.CompletedAt == 0
	}, 20*time.Second, 500*time.Millisecond)
	files.offline.Store(false)
	var originalAck string
	select {
	case originalAck = <-ack.tokens:
	case <-time.After(35 * time.Second):
		t.Fatal("worker did not acknowledge its final batch")
	}
	require.NoError(t, os.Remove(proofPath))
	close(ack.resume)
	select {
	case err := <-ack.result:
		require.Error(t, err)
	case <-time.After(5 * time.Second):
		t.Fatal("finalizer did not return")
	}
	var checkpoint bool
	require.NoError(t, db.GetInternalMasterDB().QueryRowContext(ctx, `SELECT EXISTS(SELECT FROM jobs WHERE type='account_deletion' AND status<>'success'
        AND (data->>'metadata_batch')::jsonb->>'Token'=$1)`, originalAck).Scan(&checkpoint))
	require.True(t, checkpoint)
	require.NoError(t, os.WriteFile(tmpProof, evidence, 0600))
	require.NoError(t, os.Rename(tmpProof, proofPath))
	select {
	case replay := <-ack.tokens:
		require.True(t, replay == originalAck, "worker must replay the same acknowledged batch")
	case <-time.After(25 * time.Second):
		t.Fatal("worker did not replay its final batch")
	}

	require.Eventually(t, func() bool {
		res, err := anon.DoAPIPostJSON(ctx, "/users/deletion/status", map[string]string{"receipt": receipt})
		if err != nil {
			return false
		}
		defer res.Body.Close()
		var status model.AccountDeletionStatusResponse
		return json.NewDecoder(res.Body).Decode(&status) == nil && status.Status == model.AccountDeletionCompleted && status.ExpiresAt-status.CompletedAt == 30*24*time.Hour.Milliseconds()
	}, 50*time.Second, time.Second)
	var handedTo string
	var stillInactive int64
	require.NoError(t, db.GetInternalMasterDB().QueryRowContext(ctx, "SELECT creatorid,deleteat FROM outgoingwebhooks WHERE id=$1", disabledHook).Scan(&handedTo, &stillInactive))
	require.Equal(t, th.SystemAdminUser.Id, handedTo)
	require.Equal(t, disabledAt, stillInactive)
	anchor, _, err := other.GetPost(ctx, root.Id, "")
	require.NoError(t, err)
	require.Equal(t, model.PostTypeAccountDeletedRoot, anchor.Type)
	require.Empty(t, anchor.Message)
	kept, _, err := other.GetPost(ctx, reply.Id, "")
	require.NoError(t, err)
	require.Equal(t, "other reply", kept.Message)
	require.Equal(t, root.Id, kept.RootId)
	data, _, err := other.GetFile(ctx, fileID)
	require.NoError(t, err)
	require.Equal(t, "other attachment", string(data))
	_, _, err = other.CreatePost(ctx, &model.Post{ChannelId: dm.Id, Message: "after deletion"})
	require.Error(t, err)
	_, _, err = th.Client.GetMe(ctx, "")
	require.Error(t, err)
	registered, ae := th.App.CreateUser(th.Context, &model.User{Username: th.BasicUser.Username, Email: th.BasicUser.Email, Password: model.NewTestPassword()})
	require.Nil(t, ae)
	require.NotEqual(t, th.BasicUser.Id, registered.Id)
	var oldMembership bool
	require.NoError(t, db.GetInternalMasterDB().QueryRowContext(ctx, "SELECT EXISTS(SELECT FROM channelmembers WHERE userid=$1 AND channelid=$2)", registered.Id, dm.Id).Scan(&oldMembership))
	require.False(t, oldMembership)
	res, err := anon.DoAPIPostJSON(ctx, "/users/deletion/status", map[string]string{"receipt": receipt})
	require.NoError(t, err)
	body, err := io.ReadAll(res.Body)
	require.NoError(t, err)
	require.NoError(t, res.Body.Close())
	for _, private := range []string{receipt, th.BasicUser.Email, th.BasicUser.Id, backend.ManagedStorageID()} {
		require.False(t, strings.Contains(string(body), private), "status exposed private data")
	}
	require.False(t, strings.Contains(th.LogBuffer.String(), receipt), "server logged a raw receipt")

}
