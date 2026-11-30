// Copyright (c) 2015-present Mattermost, Inc.
// See LICENSE.txt for license information.

package app

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"strings"
	"testing"
	"time"

	"github.com/builder-shin/orlu/platform/server/channels/app/internal/accountfilewrite"
	"github.com/builder-shin/orlu/platform/server/channels/store/sqlstore"
	"github.com/builder-shin/orlu/platform/server/platform/shared/filestore"
	"github.com/builder-shin/orlu/platform/server/public/model"
	"github.com/builder-shin/orlu/platform/server/public/shared/mlog"
	"github.com/builder-shin/orlu/platform/server/public/shared/request"
	"github.com/stretchr/testify/require"
)

type purgeProcessFixture struct {
	SQL           model.SqlSettings
	Bucket, JobID string
	Item          model.AccountFilePurgeItem
}

func TestPrivatePurgeProcessExit(t *testing.T) {
	if os.Getenv("ORLU_F2_PURGE_CHILD") == "1" {
		var f purgeProcessFixture
		require.NoError(t, json.NewDecoder(os.Stdin).Decode(&f))
		db, err := sqlstore.New(f.SQL, mlog.CreateTestLogger(t), nil)
		require.NoError(t, err)
		b, err := filestore.NewS3FileBackendWithoutBifrost(filestore.FileBackendSettings{AmazonS3AccessKeyId: os.Getenv("MINIO_ROOT_USER"), AmazonS3SecretAccessKey: os.Getenv("MINIO_ROOT_PASSWORD"), AmazonS3Endpoint: "127.0.0.1:55900", AmazonS3Bucket: f.Bucket, AmazonS3PathPrefix: "files", AmazonS3RequestTimeoutMilliseconds: 5000, AmazonS3Region: "us-east-1"})
		require.NoError(t, err)
		r := request.TestContext(t)
		d := db.AccountDeletion()
		claim, err := d.Claim(r, f.JobID, model.NewId(), time.Minute)
		require.NoError(t, err)
		_, err = d.PrepareFilePurge(r, claim.Lease, fileFixtureNamespace(t, b), fileFixtureNamespace(t, b))
		require.NoError(t, err)
		alias, _, err := d.FilePurgeAlias(r, claim.Lease, f.Item)
		require.NoError(t, err)
		require.NotNil(t, alias)
		op, err := d.RepairFileWrite(r, claim.Lease, f.Item, *alias, "", "reserve", "", nil)
		require.NoError(t, err)
		j := aliasRepairJournal{AccountFileWriteStore: db.AccountFileWrite(), deletions: d, lease: claim.Lease, item: f.Item, alias: *alias}
		reader, err := b.Reader(f.Item.ObjectKey)
		require.NoError(t, err)
		_, err = accountfilewrite.New(j, b).WriteAlias(r, op, &model.FileInfo{}, reader, 4, 5<<20)
		require.NoError(t, err)
		reader.Close()
		fmt.Fprintln(os.Stdout, "ready-"+op.ID)
		select {}
	}
	th, b := setupManagedUpload(t)
	a, _, proof := deletionProof(t, th)
	info := &model.FileInfo{Id: model.NewId(), CreatorId: a.Id, Path: "fixture/" + model.NewId(), Name: "bytes", Size: 4}
	alias := *info
	alias.Id, alias.CreatorId = model.NewId(), th.BasicUser2.Id
	for _, f := range []*model.FileInfo{info, &alias} {
		_, err := th.Server.Store().FileInfo().Save(th.Context, f)
		require.NoError(t, err)
	}
	_, err := b.WriteFile(strings.NewReader("data"), info.Path)
	require.NoError(t, err)
	t.Cleanup(func() {
		require.NoError(t, b.RemoveFile(info.Path))
		f, err := th.Server.Store().FileInfo().GetFromMaster(alias.Id)
		if err == nil {
			require.NoError(t, b.RemoveFile(f.Path))
		}
	})
	job, err := th.App.acceptAccountDeletion(th.Context, proof, strings.Repeat("b", 64))
	require.NoError(t, err)
	input, err := json.Marshal(purgeProcessFixture{SQL: th.App.Config().SqlSettings, Bucket: b.bucket, JobID: job.Lease.JobID, Item: model.AccountFilePurgeItem{ResourceID: info.Id, Slot: "original", ObjectKey: info.Path, StorageID: b.ManagedStorageID()}})
	require.NoError(t, err)
	ctx, cancel := context.WithTimeout(t.Context(), 20*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, os.Args[0], "-test.run=^TestPrivatePurgeProcessExit$")
	cmd.Env = append(os.Environ(), "ORLU_F2_PURGE_CHILD=1")
	cmd.Stdin = bytes.NewReader(input)
	out, err := cmd.StdoutPipe()
	require.NoError(t, err)
	require.NoError(t, cmd.Start())
	scan := bufio.NewScanner(out)
	var candidate string
	for scan.Scan() {
		if id, ok := strings.CutPrefix(scan.Text(), "ready-"); ok && model.IsValidId(id) {
			candidate = id
			break
		}
	}
	require.NotEmpty(t, candidate)
	require.NoError(t, cmd.Process.Kill())
	require.Error(t, cmd.Wait())
	t.Cleanup(func() { require.NoError(t, b.RemoveFile("managed-files/"+candidate)) })
	_, err = th.SQLStore.GetMaster().Exec("UPDATE jobs SET data=data||jsonb_build_object('lease_until','0') WHERE id=$1", job.Lease.JobID)
	require.NoError(t, err)
	claim, err := th.Server.Store().AccountDeletion().Claim(th.Context, job.Lease.JobID, model.NewId(), time.Minute)
	require.NoError(t, err)
	done := false
	for i := 0; i < 20 && !done; i++ {
		done, err = th.App.purgeAccountFiles(th.Context, claim.Lease, fileFixtureNamespace(t, b))
		require.NoError(t, err)
	}
	require.True(t, done)
	obj, err := b.StatManaged(t.Context(), candidate)
	require.NoError(t, err)
	require.Nil(t, obj)
	saved, err := th.Server.Store().FileInfo().GetFromMaster(alias.Id)
	require.NoError(t, err)
	data, err := b.ReadFile(saved.Path)
	require.NoError(t, err)
	require.Equal(t, "data", string(data))
}
