// Copyright (c) 2015-present Mattermost, Inc. All Rights Reserved.
// See LICENSE.txt for license information.

package app

import (
	"archive/zip"
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net"
	"os"
	"path"
	"strings"
	"sync"
	"testing"
	"testing/iotest"
	"time"

	"github.com/builder-shin/orlu/platform/server/channels/app/imports"
	"github.com/builder-shin/orlu/platform/server/channels/store"
	"github.com/builder-shin/orlu/platform/server/channels/store/sqlstore"
	"github.com/builder-shin/orlu/platform/server/platform/shared/filestore"
	"github.com/builder-shin/orlu/platform/server/public/model"
	"github.com/builder-shin/orlu/platform/server/public/shared/request"
	s3 "github.com/minio/minio-go/v7"
	"github.com/minio/minio-go/v7/pkg/credentials"
	"github.com/stretchr/testify/require"
)

type managedUploadTestStorage struct {
	*filestore.S3FileBackend
	core           s3.Core
	bucket, prefix string
}

func fileFixtureNamespace(t *testing.T, b interface {
	ManagedStorageID() string
	AccountFilePrefix() (string, error)
}) model.AccountFileNamespace {
	t.Helper()
	prefix, err := b.AccountFilePrefix()
	require.NoError(t, err)
	return model.AccountFileNamespace{StorageID: b.ManagedStorageID(), Prefix: prefix}
}

func setupManagedUpload(t *testing.T) (*TestHelper, *managedUploadTestStorage) {
	return setupManagedUploadWithStore(t, nil)
}
func setupManagedUploadWithStore(t *testing.T, decorate func(store.Store) store.Store) (*TestHelper, *managedUploadTestStorage) {
	return setupManagedUploadWithPrefix(t, "files", decorate)
}
func setupManagedUploadWithPrefix(t *testing.T, prefix string, decorate func(store.Store) store.Store) (*TestHelper, *managedUploadTestStorage) {
	return setupManagedUploadFixture(t, prefix, decorate, nil)
}
func setupManagedUploadFixture(t *testing.T, prefix string, decorate func(store.Store) store.Store, wrap func(purgeFileBackend) filestore.FileBackend) (*TestHelper, *managedUploadTestStorage) {
	t.Helper()
	endpoint := os.Getenv("ORLU_UGC_TEST_MINIO")
	if endpoint == "" {
		if os.Getenv("ORLU_TASK1B_MINIO") != "1" {
			t.Skip("requires disposable localhost MinIO")
		}
		endpoint = "127.0.0.1:55900"
	}
	host, _, err := net.SplitHostPort(endpoint)
	require.NoError(t, err)
	require.Equal(t, "127.0.0.1", host)
	cfg := filestore.FileBackendSettings{AmazonS3AccessKeyId: os.Getenv("MINIO_ROOT_USER"), AmazonS3SecretAccessKey: os.Getenv("MINIO_ROOT_PASSWORD"), AmazonS3Endpoint: endpoint, AmazonS3Bucket: "app-" + model.NewId(), AmazonS3PathPrefix: prefix, AmazonS3RequestTimeoutMilliseconds: 5000, AmazonS3Region: "us-east-1"}
	backend, err := filestore.NewS3FileBackendWithoutBifrost(cfg)
	require.NoError(t, err)
	require.NoError(t, backend.MakeBucket())
	client, err := s3.New(cfg.AmazonS3Endpoint, &s3.Options{Creds: credentials.NewStaticV4(cfg.AmazonS3AccessKeyId, cfg.AmazonS3SecretAccessKey, ""), Region: cfg.AmazonS3Region})
	require.NoError(t, err)
	t.Cleanup(func() {
		require.NoError(t, client.RemoveBucket(context.Background(), cfg.AmazonS3Bucket), "disposable fixture bucket %s", cfg.AmazonS3Bucket)
	})
	db, sql, settings, search := setupStores(t)
	require.NoError(t, sqlstore.WithFileNamespace(func() (*model.AccountFileNamespace, error) { return filestore.AccountFileNamespaceFor(backend) })(sql))
	if decorate != nil {
		db = decorate(db)
	}
	var files filestore.FileBackend = backend
	if wrap != nil {
		files = wrap(backend)
	}
	th := setupTestHelper(db, sql, settings, search, false, true, nil, []Option{SetFileStore(files)}, t).InitBasic(t)
	require.NoError(t, sqlstore.WithExternalFileIndexing(func() bool { return *th.App.Config().ElasticsearchSettings.EnableIndexing })(sql))
	th.App.UpdateConfig(func(c *model.Config) { *c.ServiceSettings.EnableSelfServiceAccountDeletion = true })
	return th, &managedUploadTestStorage{S3FileBackend: backend, core: s3.Core{Client: client}, bucket: cfg.AmazonS3Bucket, prefix: cfg.AmazonS3PathPrefix}
}

func TestManagedOriginalUpload(t *testing.T) {
	th, backend := setupManagedUpload(t)
	owner := th.BasicUser.Id
	for _, data := range [][]byte{nil, []byte("small"), bytes.Repeat([]byte("y"), (5<<20)+17)} {
		info, aerr := th.App.UploadFileX(th.Context, th.BasicChannel.Id, "visible.txt", bytes.NewReader(data), UploadFileSetUserId(owner), UploadFileSetTimestamp(time.Now()), UploadFileSetExtractContent(false))
		require.Nil(t, aerr)
		require.Equal(t, "visible.txt", info.Name)
		require.Equal(t, owner, info.CreatorId)
		require.Equal(t, th.BasicChannel.Id, info.ChannelId)
		require.True(t, model.IsValidId(info.Id))
		require.Contains(t, info.MimeType, "text/plain")
		require.Regexp(t, "^managed-files/[a-z0-9]{26}$", info.Path)
		remote, err := backend.ReadFile(info.Path)
		require.NoError(t, err)
		require.True(t, bytes.Equal(data, remote))
		payload, err := json.Marshal(info)
		require.NoError(t, err)
		require.NotContains(t, string(payload), "managed-files/")
		ops, err := th.App.Srv().Store().AccountFileWrite().List(th.Context, owner, "", 100)
		require.NoError(t, err)
		require.Empty(t, ops)
		require.NoError(t, backend.RemoveFile(info.Path))
		require.NoError(t, th.App.Srv().Store().FileInfo().PermanentDelete(th.Context, info.Id))
	}
	th.App.UpdateConfig(func(c *model.Config) { *c.FileSettings.MaxFileSize = 3 })
	_, aerr := th.App.UploadFileX(th.Context, th.BasicChannel.Id, "size.txt", strings.NewReader("1234"), UploadFileSetUserId(owner), UploadFileSetTimestamp(time.Now()))
	require.NotNil(t, aerr)
	require.Equal(t, 413, aerr.StatusCode)
	_, aerr = th.App.UploadFileX(th.Context, th.BasicChannel.Id, "error.txt", iotest.ErrReader(io.ErrUnexpectedEOF), UploadFileSetUserId(owner), UploadFileSetTimestamp(time.Now()))
	require.NotNil(t, aerr)
	ops, err := th.App.Srv().Store().AccountFileWrite().List(th.Context, owner, "", 10)
	require.NoError(t, err)
	require.Len(t, ops, 2)
	for _, op := range ops {
		require.Equal(t, model.FileWriteUploading, op.State)
		obj, err := backend.StatManaged(t.Context(), op.ID)
		require.NoError(t, err)
		require.Nil(t, obj)
	}
	_, err = th.SQLStore.GetMaster().Exec("UPDATE accountfilewrites SET leaseuntil=clock_timestamp() WHERE ownerid=$1", owner)
	require.NoError(t, err)
	th.App.recoverAccountFileWrites(th.Context, "")
	ops, err = th.App.Srv().Store().AccountFileWrite().List(th.Context, owner, "", 10)
	require.NoError(t, err)
	require.Empty(t, ops)
}

type fileWriteJournalOverride struct {
	store.Store
	journal store.AccountFileWriteStore
}

func (s fileWriteJournalOverride) AccountFileWrite() store.AccountFileWriteStore { return s.journal }

type uncertainFileCommit struct {
	store.AccountFileWriteStore
	commit bool
	id     string
}

func (s *uncertainFileCommit) CommitFileInfo(r request.CTX, op *model.AccountFileWrite, info *model.FileInfo) error {
	s.id = info.Id
	if s.commit {
		if err := s.AccountFileWriteStore.CommitFileInfo(r, op, info); err != nil {
			return err
		}
	}
	return io.ErrUnexpectedEOF
}
func TestManagedUploadCommitResponseLoss(t *testing.T) {
	th, backend := setupManagedUpload(t)
	base := th.Server.Store()
	journal := &uncertainFileCommit{AccountFileWriteStore: base.AccountFileWrite(), commit: true}
	th.Server.SetStore(fileWriteJournalOverride{base, journal})
	t.Cleanup(func() { th.Server.SetStore(base) })
	upload := func() (*model.FileInfo, *model.AppError) {
		return th.App.UploadFileX(th.Context, th.BasicChannel.Id, "report.txt", strings.NewReader("body"), UploadFileSetUserId(th.BasicUser.Id), UploadFileSetTimestamp(time.Now()), UploadFileSetExtractContent(false))
	}
	info, aerr := upload()
	persisted, err := base.FileInfo().GetByIds([]string{journal.id}, false, false, true)
	require.NoError(t, err)
	require.Len(t, persisted, 1)
	t.Cleanup(func() { require.NoError(t, backend.RemoveFile(persisted[0].Path)) })
	require.Nil(t, aerr)
	require.Equal(t, persisted[0].Id, info.Id)
	require.Equal(t, persisted[0].Path, info.Path)
	journal.commit = false
	info, aerr = upload()
	require.NotNil(t, aerr)
	require.Nil(t, info)
	ops, err := journal.List(th.Context, th.BasicUser.Id, "", 10)
	require.NoError(t, err)
	require.Len(t, ops, 1)
	require.Equal(t, model.FileWriteStored, ops[0].State)
	require.NoError(t, backend.RemoveFile(ops[0].Key))
}
func TestManagedUploadBot(t *testing.T) {
	th, backend := setupManagedUpload(t)
	bot := th.BasicUser2.Id
	_, err := th.SQLStore.GetMaster().Exec("INSERT INTO bots(userid,ownerid,deleteat) VALUES($1,$2,0)", bot, th.BasicUser.Id)
	require.NoError(t, err)
	upload := func(user string) (*model.FileInfo, *model.AppError) {
		return th.App.UploadFileX(th.Context, th.BasicChannel.Id, "bot.png", strings.NewReader("body"), UploadFileSetUserId(user), UploadFileSetTimestamp(time.Now()), UploadFileSetRaw(), UploadFileSetExtractContent(false))
	}
	info, aerr := upload(bot)
	require.Nil(t, aerr)
	data, err := backend.ReadFile(info.Path)
	require.NoError(t, err)
	require.NoError(t, backend.RemoveFile(info.Path))
	require.Equal(t, "body", string(data))
	require.Equal(t, "bot.png", info.Name)
	require.Equal(t, "image/png", info.MimeType)
	require.Equal(t, bot, info.CreatorId)
	require.True(t, model.IsValidId(info.Id))
	require.Regexp(t, "^managed-files/[a-z0-9]{26}$", info.Path)
	_, err = th.SQLStore.GetMaster().Exec("UPDATE bots SET deleteat=1 WHERE userid=$1", bot)
	require.NoError(t, err)
	info, aerr = upload(bot)
	require.NotNil(t, aerr)
	require.Nil(t, info)
	_, err = th.SQLStore.GetMaster().Exec("UPDATE users SET deleteat=1 WHERE id=$1", th.BasicUser.Id)
	require.NoError(t, err)
	info, aerr = upload(th.BasicUser.Id)
	require.NotNil(t, aerr)
	require.Nil(t, info)
}

func TestManagedAttachmentExportRoundTrip(t *testing.T) {
	th := Setup(t).InitBasic(t)
	post := &model.Post{Message: "export-" + model.NewId(), UserId: th.BasicUser.Id, ChannelId: th.BasicChannel.Id}
	names := map[string]string{}
	var legacyPath string
	for _, tc := range []struct {
		name, body string
		managed    bool
	}{{"report.pdf", "first", true}, {"report.pdf", "second", true}, {"legacy.txt", "third", false}} {
		file := model.NewInfo(tc.name)
		file.Id = model.NewId()
		file.CreatorId = post.UserId
		file.ChannelId = post.ChannelId
		file.Size = int64(len(tc.body))
		if tc.managed {
			file.Path = filestore.ManagedFilePrefix + model.NewId()
		} else {
			file.Path = "legacy/" + file.Id + "/" + tc.name
			legacyPath = file.Path
		}
		_, appErr := th.App.WriteFile(strings.NewReader(tc.body), file.Path)
		require.Nil(t, appErr)
		_, err := th.Server.Store().FileInfo().Save(th.Context, file)
		require.NoError(t, err)
		post.FileIds = append(post.FileIds, file.Id)
		names[tc.body] = tc.name
	}
	created, _, appErr := th.App.CreatePost(th.Context, post, th.BasicChannel, model.CreatePostFlags{})
	require.Nil(t, appErr)
	var zipped bytes.Buffer
	appErr = th.App.BulkExport(th.Context, &zipped, t.TempDir(), nil, model.BulkExportOpts{IncludeAttachments: true, CreateArchive: true, TeamName: th.BasicTeam.Name, ChannelName: th.BasicChannel.Name})
	require.Nil(t, appErr)
	zr, err := zip.NewReader(bytes.NewReader(zipped.Bytes()), int64(zipped.Len()))
	require.NoError(t, err)
	entries := map[string]*zip.File{}
	for _, f := range zr.File {
		entries[f.Name] = f
	}
	require.Contains(t, entries, path.Join(model.ExportDataDir, legacyPath))
	manifest, err := entries["import.jsonl"].Open()
	require.NoError(t, err)
	defer manifest.Close()
	var files []imports.AttachmentImportData
	scanner := bufio.NewScanner(manifest)
	for scanner.Scan() {
		var line imports.LineImportData
		require.NoError(t, json.Unmarshal(scanner.Bytes(), &line))
		if line.Post != nil && line.Post.Message != nil && *line.Post.Message == post.Message {
			files = *line.Post.Attachments
			break
		}
	}
	require.NoError(t, scanner.Err())
	require.Len(t, files, 3)
	for _, file := range files {
		require.Contains(t, entries, path.Join(model.ExportDataDir, *file.Path))
	}
	// Restore the unmodified manifest and ZIP into a channel without this post.
	// Remove only the fixture post to force the importer to create new FileInfo rows.
	require.NoError(t, th.Server.Store().Post().PermanentDelete(th.Context, created.Id))
	source, err := entries["import.jsonl"].Open()
	require.NoError(t, err)
	defer source.Close()
	_, appErr = th.App.BulkImportWithPathAndOpts(th.Context, source, zr, false, false, 1, model.ExportDataDir, model.BulkImportOpts{ImportedUsers: model.ImportedUsersInactive})
	require.Nil(t, appErr)
	posts, err := th.Server.Store().Post().GetPostsCreatedAt(post.ChannelId, created.CreateAt)
	require.NoError(t, err)
	var restoredID string
	for _, candidate := range posts {
		if candidate.Message == post.Message && candidate.Id != created.Id {
			restoredID = candidate.Id
		}
	}
	require.NotEmpty(t, restoredID)
	restoredFiles, err := th.Server.Store().FileInfo().GetForPost(restoredID, false, false, true)
	require.NoError(t, err)
	require.Len(t, restoredFiles, 3)
	for _, restored := range restoredFiles {
		body, appErr := th.App.ReadFile(restored.Path)
		require.Nil(t, appErr)
		name, ok := names[string(body)]
		require.True(t, ok)
		require.Equal(t, name, restored.Name)
		require.Equal(t, model.NewInfo(name).MimeType, restored.MimeType)
		delete(names, string(body))
	}
	require.Empty(t, names)
}

type reservationError struct{ store.AccountFileWriteStore }

func (s reservationError) ReserveFor(request.CTX, string, string, string, model.AccountFileWriteBinding, *model.FileInfo) (*model.AccountFileWrite, error) {
	return nil, io.ErrUnexpectedEOF
}

func TestManagedUploadReservationFailure(t *testing.T) {
	th, backend := setupManagedUpload(t)
	base := th.Server.Store()
	th.Server.SetStore(fileWriteJournalOverride{base, reservationError{base.AccountFileWrite()}})
	t.Cleanup(func() { th.Server.SetStore(base) })
	_, aerr := th.App.UploadFileX(th.Context, th.BasicChannel.Id, "safe.txt", strings.NewReader("body"), UploadFileSetTimestamp(time.Now()), UploadFileSetUserId(th.BasicUser.Id))
	require.NotNil(t, aerr)
	ops, err := base.AccountFileWrite().List(th.Context, th.BasicUser.Id, "", 10)
	require.NoError(t, err)
	require.Empty(t, ops)
	files, err := backend.ListDirectoryRecursively("")
	require.NoError(t, err)
	require.Empty(t, files)
}

// Pause after the first full part. On the managed path the journal and its
// bound MPU exist before the request asks for the final bytes.
type pausedFileTail struct {
	signal func()
	resume <-chan struct{}
	source io.Reader
}

func (p pausedFileTail) Read(buf []byte) (int, error) {
	p.signal()
	<-p.resume
	return p.source.Read(buf)
}

func TestManagedUploadBotConversionDuringWrite(t *testing.T) {
	th, backend := setupManagedUpload(t)
	owner := th.BasicUser2
	bot, err := th.Server.Store().Bot().Save(&model.Bot{UserId: owner.Id, Username: owner.Username, OwnerId: th.BasicUser.Id})
	require.NoError(t, err)
	testManagedUploadDuringFreeze(t, th, backend, owner.Id, func() {
		converted, aerr := th.App.ConvertBotToUser(th.Context, bot, &model.UserPatch{Password: new(model.NewTestPassword())}, false)
		require.Nil(t, aerr)
		require.Equal(t, owner.Id, converted.Id)
		disabled, aerr := th.App.UpdateActive(th.Context, converted, false)
		require.Nil(t, aerr)
		require.Positive(t, disabled.DeleteAt)
	})
}

func TestAccountDeletionAcceptDuringManagedUpload(t *testing.T) {
	th, backend := setupManagedUpload(t)
	owner, _, proof := deletionProof(t, th)
	testManagedUploadDuringFreeze(t, th, backend, owner.Id, func() {
		_, err := th.App.acceptAccountDeletion(th.Context, proof, strings.Repeat("4", 64))
		require.NoError(t, err)
	})
}

func testManagedUploadDuringFreeze(t *testing.T, th *TestHelper, backend *managedUploadTestStorage, ownerID string, freeze func()) {
	t.Helper()
	started, resume := make(chan struct{}), make(chan struct{})
	release := sync.OnceFunc(func() { close(resume) })
	defer release()
	tail := pausedFileTail{signal: sync.OnceFunc(func() { close(started) }), resume: resume, source: strings.NewReader("tail")}
	input := io.MultiReader(bytes.NewReader(bytes.Repeat([]byte("p"), 5<<20)), tail)
	type uploadResult struct {
		info *model.FileInfo
		err  *model.AppError
	}
	done := make(chan uploadResult, 1)
	go func() {
		info, aerr := th.App.UploadFileX(th.Context, th.BasicChannel.Id, "during.txt", input, UploadFileSetUserId(ownerID), UploadFileSetTimestamp(time.Now()), UploadFileSetExtractContent(false))
		done <- uploadResult{info, aerr}
	}()
	select {
	case <-started:
	case <-time.After(10 * time.Second):
		t.Fatal("writer did not reach the tail")
	}
	journal := th.Server.Store().AccountFileWrite()
	before, err := journal.List(th.Context, ownerID, "", 10)
	require.NoError(t, err)
	freeze()
	release()
	var result uploadResult
	select {
	case result = <-done:
	case <-time.After(10 * time.Second):
		t.Fatal("writer did not finish")
	}
	if result.info != nil {
		require.NoError(t, backend.RemoveFile(result.info.Path))
	}
	require.NotNil(t, result.err, "an upload started before freeze published after freeze")
	require.Nil(t, result.info)
	require.Len(t, before, 1)
	op := before[0]
	require.Equal(t, model.FileWriteUploading, op.State)
	require.NotEmpty(t, op.UploadID)
	listed, err := backend.core.ListObjectParts(t.Context(), backend.bucket, path.Join(backend.prefix, op.Key), op.UploadID, 0, 10)
	require.NoError(t, err)
	require.Len(t, listed.ObjectParts, 1)
	part := listed.ObjectParts[0]
	require.EqualValues(t, 5<<20, part.Size)
	require.NotEmpty(t, part.ETag)
	require.ErrorIs(t, journal.Seal(th.Context, op, "", []model.AccountFilePart{{Number: part.PartNumber, ETag: part.ETag, Size: part.Size}}), store.ErrFileWriteFenced)
	info := &model.FileInfo{Id: op.FileID, CreatorId: ownerID, Path: op.Key, Size: part.Size}
	require.ErrorIs(t, journal.CommitFileInfo(th.Context, op, info), store.ErrFileWriteFenced)
	retained, err := journal.Get(th.Context, op.ID)
	require.NoError(t, err)
	require.Equal(t, op.UploadID, retained.UploadID)
	saved, err := th.Server.Store().FileInfo().GetByIds([]string{op.FileID}, true, false, true)
	require.NoError(t, err)
	require.Empty(t, saved)
	th.App.recoverAccountFileWrites(th.Context, "")
	left, err := journal.List(th.Context, ownerID, "", 10)
	require.NoError(t, err)
	require.Empty(t, left)
	object, err := backend.StatManaged(t.Context(), op.ID)
	require.NoError(t, err)
	require.Nil(t, object)
	var uploads int
	err = backend.WalkManagedUploads(t.Context(), op.ID, 1, func(filestore.ManagedUpload) error { uploads++; return nil })
	require.NoError(t, err)
	require.Zero(t, uploads)
}
