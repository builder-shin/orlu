// Copyright (c) 2015-present Mattermost, Inc. All Rights Reserved.
// See LICENSE.txt for license information.

package accountfilewrite

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"io"
	"os"
	"os/exec"
	"strings"
	"testing"
	"time"

	"github.com/builder-shin/orlu/platform/server/channels/store"
	"github.com/builder-shin/orlu/platform/server/channels/store/sqlstore"
	"github.com/builder-shin/orlu/platform/server/channels/store/storetest"
	"github.com/builder-shin/orlu/platform/server/platform/shared/filestore"
	"github.com/builder-shin/orlu/platform/server/public/model"
	"github.com/builder-shin/orlu/platform/server/public/shared/mlog"
	"github.com/builder-shin/orlu/platform/server/public/shared/request"
	s3 "github.com/minio/minio-go/v7"
	"github.com/minio/minio-go/v7/pkg/credentials"
	"github.com/stretchr/testify/require"
)

type processFixture struct {
	DB                   model.SqlSettings
	Bucket, Owner, Phase string
}

func localMinIO(t *testing.T, bucket string) (*filestore.S3FileBackend, s3.Core) {
	t.Helper()
	creds := credentials.NewStaticV4(os.Getenv("MINIO_ROOT_USER"), os.Getenv("MINIO_ROOT_PASSWORD"), "")
	client, err := s3.New("127.0.0.1:55900", &s3.Options{Creds: creds, Region: "us-east-1"})
	require.NoError(t, err)
	backend, err := filestore.NewS3FileBackendWithoutBifrost(filestore.FileBackendSettings{
		AmazonS3Region: "us-east-1", AmazonS3Endpoint: "127.0.0.1:55900", AmazonS3Bucket: bucket, AmazonS3PathPrefix: "tenant",
		AmazonS3AccessKeyId: os.Getenv("MINIO_ROOT_USER"), AmazonS3SecretAccessKey: os.Getenv("MINIO_ROOT_PASSWORD"), AmazonS3RequestTimeoutMilliseconds: 5000,
	})
	require.NoError(t, err)
	return backend, s3.Core{Client: client}
}

type faultJournal struct {
	store.AccountFileWriteStore
	stop func(string)
}

func (s faultJournal) Reserve(r request.CTX, owner, file, storage string) (*model.AccountFileWrite, error) {
	op, err := s.AccountFileWriteStore.Reserve(r, owner, file, storage)
	if err == nil {
		s.stop("reserved")
	}
	return op, err
}
func (s faultJournal) Bind(r request.CTX, op *model.AccountFileWrite, id string) error {
	err := s.AccountFileWriteStore.Bind(r, op, id)
	if err == nil {
		s.stop("uploading")
	}
	return err
}
func (s faultJournal) Seal(r request.CTX, op *model.AccountFileWrite, channelID string, parts []model.AccountFilePart) error {
	err := s.AccountFileWriteStore.Seal(r, op, channelID, parts)
	if err == nil {
		s.stop("sealed")
	}
	return err
}
func (s faultJournal) MarkStored(r request.CTX, op *model.AccountFileWrite) error {
	err := s.AccountFileWriteStore.MarkStored(r, op)
	if err == nil {
		s.stop("stored")
	}
	return err
}

type faultStorage struct {
	filestore.ManagedMultipartBackend
	stop func(string)
}

func (s faultStorage) BeginManaged(ctx context.Context, id, mime string) (string, error) {
	upload, err := s.ManagedMultipartBackend.BeginManaged(ctx, id, mime)
	if err == nil {
		s.stop("begin-response")
	}
	return upload, err
}
func (s faultStorage) CompleteManaged(ctx context.Context, id, upload string, parts []model.AccountFilePart) error {
	err := s.ManagedMultipartBackend.CompleteManaged(ctx, id, upload, parts)
	if err == nil {
		s.stop("complete-response")
	}
	return err
}
func (s faultStorage) DeleteManaged(ctx context.Context, id string) error {
	err := s.ManagedMultipartBackend.DeleteManaged(ctx, id)
	if err == nil {
		s.stop("delete-response")
	}
	return err
}

// The parent terminates this process while a real DB or S3 call has succeeded but the
// coordinator has not yet received its response. No mock acknowledges remote writes.
func TestFileWriteChildProcess(t *testing.T) {
	if os.Getenv("ORLU_FILEWRITE_CHILD") != "1" {
		t.Skip("subprocess helper")
	}
	var f processFixture
	fixture := os.NewFile(4, "fixture")
	defer fixture.Close()
	require.NoError(t, json.NewDecoder(fixture).Decode(&f))
	ss, err := sqlstore.New(f.DB, mlog.CreateTestLogger(t), nil, sqlstore.SkipMigrations())
	require.NoError(t, err)
	defer ss.Close()
	ss.GetInternalMasterDB().SetMaxOpenConns(1)
	backend, _ := localMinIO(t, f.Bucket)
	ctx := request.TestContext(t)
	stop := func(phase string) {
		if f.Phase != phase {
			return
		}
		var pid int
		require.NoError(t, ss.GetInternalMasterDB().QueryRowContext(t.Context(), "SELECT pg_backend_pid()").Scan(&pid))
		// Signal readiness over fd 3, independent of test framework or database logs.
		ready := os.NewFile(3, "checkpoint")
		defer ready.Close()
		require.NoError(t, json.NewEncoder(ready).Encode(pid))
		var release [1]byte
		_, err := io.ReadFull(os.Stdin, release[:])
		require.NoError(t, err)
	}
	w := New(faultJournal{ss.AccountFileWrite(), stop}, faultStorage{backend, stop})
	if f.Phase == "delete-response" {
		ops, err := ss.AccountFileWrite().List(ctx, f.Owner, "", 10)
		require.NoError(t, err)
		require.Len(t, ops, 1)
		err = w.Recover(ctx, ops[0])
		require.NoError(t, err)
		return
	}
	info := model.NewInfo("private.txt")
	info.Id = model.NewId()
	info.CreatorId = f.Owner
	_, err = w.Write(ctx, info, strings.NewReader("body"), 10, 5<<20)
	if f.Phase == "reserved" || f.Phase == "uploading" {
		require.Error(t, err)
	} else {
		require.NoError(t, err)
	}
}

func TestFileWriteCrashRecovery(t *testing.T) {
	if os.Getenv("ORLU_TASK1B_MINIO") != "1" {
		t.Skip("requires disposable localhost MinIO and PostgreSQL")
	}
	settings := storetest.MakeSqlSettings(model.DatabaseDriverPostgres)
	t.Cleanup(func() { storetest.CleanupSqlSettings(settings) })
	ss, err := sqlstore.New(*settings, mlog.CreateTestLogger(t), nil)
	require.NoError(t, err)
	t.Cleanup(ss.Close)
	bucket := "recover-" + model.NewId()
	backend, core := localMinIO(t, bucket)
	require.NoError(t, backend.MakeBucket())
	t.Cleanup(func() { require.NoError(t, core.Client.RemoveBucket(context.Background(), bucket)) })
	ctx := request.TestContext(t)
	journal := ss.AccountFileWrite()
	w := New(journal, backend)
	for _, phase := range []string{"reserved", "begin-response", "uploading", "sealed", "complete-response", "stored", "delete-response"} {
		t.Run(phase, func(t *testing.T) {
			owner := model.NewId()
			_, err := ss.GetMaster().Exec("INSERT INTO users(id,deleteat) VALUES($1,0)", owner)
			require.NoError(t, err)
			freeze := func() {
				_, err := ss.GetMaster().Exec("UPDATE users SET deleteat=1 WHERE id=$1", owner)
				require.NoError(t, err)
			}
			if phase == "delete-response" {
				info := model.NewInfo("private.txt")
				info.Id = model.NewId()
				info.CreatorId = owner
				_, err := w.Write(ctx, info, strings.NewReader("body"), 10, 5<<20)
				require.NoError(t, err)
				freeze()
			}
			cfg, sendConfig, err := os.Pipe()
			require.NoError(t, err)
			defer cfg.Close()
			defer sendConfig.Close()
			deadline, cancel := context.WithTimeout(t.Context(), 30*time.Second)
			defer cancel()
			cmd := exec.CommandContext(deadline, os.Args[0], "-test.run=^TestFileWriteChildProcess$", "-test.count=1")
			cmd.Env = append(os.Environ(), "ORLU_FILEWRITE_CHILD=1")
			ready, notify, err := os.Pipe()
			require.NoError(t, err)
			defer ready.Close()
			cmd.ExtraFiles = []*os.File{notify, cfg}
			release, err := cmd.StdinPipe()
			require.NoError(t, err)
			defer release.Close()
			require.NoError(t, cmd.Start())
			defer cmd.Process.Kill()
			require.NoError(t, json.NewEncoder(sendConfig).Encode(processFixture{DB: *settings, Bucket: bucket, Owner: owner, Phase: phase}))
			sendConfig.Close()
			cfg.Close()
			notify.Close()
			var pid int
			require.NoError(t, json.NewDecoder(ready).Decode(&pid))
			ops, err := journal.List(ctx, owner, "", 10)
			require.NoError(t, err)
			require.Len(t, ops, 1)
			op := ops[0]
			key := "tenant/" + op.Key
			switch phase {
			case "reserved", "uploading":
				var killed bool
				require.NoError(t, ss.GetInternalMasterDB().QueryRowContext(t.Context(), "SELECT pg_terminate_backend($1)", pid).Scan(&killed))
				require.True(t, killed)
				freeze()
				require.NoError(t, w.Recover(ctx, op))
				_, err = release.Write([]byte{1})
				require.NoError(t, err)
				require.NoError(t, cmd.Wait())
				if phase == "uploading" {
					_, err = backend.PutManagedPart(t.Context(), op.ID, op.UploadID, 1, []byte("body"))
					require.Error(t, err)
					require.Error(t, journal.Seal(ctx, op, "", []model.AccountFilePart{{Number: 1, ETag: "late", Size: 4}}))
				} else {
					// Begin arrived after freeze and cleanup. It can create only an empty anonymous MPU.
					count := 0
					err = backend.WalkManagedUploads(t.Context(), op.ID, 1, func(u filestore.ManagedUpload) error {
						listing, err := core.ListObjectParts(t.Context(), bucket, key, u.UploadID, 0, 1000)
						require.NoError(t, err)
						require.Empty(t, listing.ObjectParts)
						count++
						u.Initiated = time.Now().Add(-2 * time.Hour)
						return w.CleanupAnonymous(ctx, u)
					})
					require.NoError(t, err)
					require.Equal(t, 1, count)
				}
			default:
				require.NoError(t, cmd.Process.Kill())
				require.Error(t, cmd.Wait())
				freeze()
				if phase == "begin-response" {
					// Simulate two additional Begin retries, neither of which can send any body parts.
					for i := 0; i < 2; i++ {
						_, err := backend.BeginManaged(t.Context(), op.ID, "text/plain")
						require.NoError(t, err)
					}
					count := 0
					err = backend.WalkManagedUploads(t.Context(), op.ID, 1, func(u filestore.ManagedUpload) error {
						listing, err := core.ListObjectParts(t.Context(), bucket, key, u.UploadID, 0, 1)
						require.NoError(t, err)
						require.Empty(t, listing.ObjectParts)
						count++
						return nil
					})
					require.NoError(t, err)
					require.Equal(t, 3, count)
				}
				if op.State == model.FileWriteSealed {
					require.NoError(t, w.Recover(ctx, op))
					op, err = journal.Get(ctx, op.ID)
					require.NoError(t, err)
					require.Equal(t, model.FileWriteStored, op.State)
				}
				require.NoError(t, w.Recover(ctx, op))
				if len(op.Parts) > 0 {
					require.Error(t, backend.CompleteManaged(t.Context(), op.ID, op.UploadID, op.Parts))
				}
			}
			_, err = journal.Get(ctx, op.ID)
			require.ErrorIs(t, err, sql.ErrNoRows)
			obj, err := backend.StatManaged(t.Context(), op.ID)
			require.NoError(t, err)
			require.Nil(t, obj)
			require.NoError(t, backend.WalkManagedUploads(t.Context(), op.ID, 1, func(filestore.ManagedUpload) error { return errors.New("uncleaned MPU") }))
		})
	}
}
