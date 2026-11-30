// Copyright (c) 2015-present Mattermost, Inc.
// See LICENSE.txt for license information.

package app

import (
	"archive/zip"
	"bytes"
	"crypto/sha256"
	"fmt"
	"image/png"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/builder-shin/orlu/platform/server/channels/app/imports"
	"github.com/builder-shin/orlu/platform/server/channels/jobs/import_delete"
	"github.com/builder-shin/orlu/platform/server/channels/store"
	"github.com/builder-shin/orlu/platform/server/public/model"
	"github.com/builder-shin/orlu/platform/server/public/shared/request"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestManagedImageObjects(t *testing.T) {
	th, backend := setupManagedUpload(t)
	var buf bytes.Buffer
	require.NoError(t, png.Encode(&buf, createDummyImage()))
	owner := th.BasicUser.Id
	rctx := th.Context.WithSession(&model.Session{UserId: owner})
	for _, creator := range []string{owner, model.BookmarkFileOwner} {
		info, appErr := th.App.UploadFileX(rctx, th.BasicChannel.Id, "picture.png", bytes.NewReader(buf.Bytes()), UploadFileSetUserId(creator), UploadFileSetTimestamp(time.Now()), UploadFileSetExtractContent(false))
		require.Nil(t, appErr)
		keys := []string{info.Path, info.PreviewPath, info.ThumbnailPath}
		for _, key := range keys {
			data, err := backend.ReadFile(key)
			require.NoError(t, err)
			require.NotEmpty(t, data)
			require.NoError(t, backend.RemoveFile(key))
		}
		for _, key := range keys {
			require.Regexp(t, "^managed-files/[a-z0-9]{26}$", key)
		}
		require.NotEqual(t, keys[0], keys[1])
		require.NotEqual(t, keys[1], keys[2])
	}
}

func TestManagedFrozenProfile(t *testing.T) {
	th, backend := setupManagedUpload(t)
	owner, _, proof := deletionProof(t, th)
	_, err := th.App.acceptAccountDeletion(th.Context, proof, strings.Repeat("9", 64))
	require.NoError(t, err)
	_, _, _ = th.App.GetProfileImage(owner)
	existing, err := backend.FileExists(getProfileImagePath(owner.Id))
	require.NoError(t, err)
	if existing {
		require.NoError(t, backend.RemoveFile(getProfileImagePath(owner.Id)))
	}
	require.False(t, existing, "lazy getter persisted a deleted user's cached profile")
	var buf bytes.Buffer
	require.NoError(t, png.Encode(&buf, createDummyImage()))
	require.NotNil(t, th.App.SetProfileImageFromFile(th.Context, owner.Id, bytes.NewReader(buf.Bytes())))
}

func TestManagedIndependentCopy(t *testing.T) {
	th, backend := setupManagedUpload(t)
	user := th.BasicUser
	rctx := th.Context.WithSession(&model.Session{UserId: user.Id, Roles: user.Roles})
	src, appErr := th.App.UploadFileX(rctx, th.BasicChannel.Id, "copy.txt", strings.NewReader("independent"), UploadFileSetUserId(user.Id), UploadFileSetTimestamp(time.Now()), UploadFileSetExtractContent(false))
	require.Nil(t, appErr)
	defer backend.RemoveFile(src.Path)
	ids, appErr := th.App.CopyFileInfos(rctx, user.Id, []string{src.Id})
	require.Nil(t, appErr)
	dst, appErr := th.App.GetFileInfo(rctx, ids[0])
	require.Nil(t, appErr)
	require.NotEqual(t, src.Path, dst.Path, "committed copy aliases another file")
	defer backend.RemoveFile(dst.Path)
	data, err := backend.ReadFile(dst.Path)
	require.NoError(t, err)
	require.Equal(t, []byte("independent"), data)
}

func TestManagedUploadPrefixes(t *testing.T) {
	th, backend := setupManagedUpload(t)
	us, appErr := th.App.CreateUploadSession(th.Context, &model.UploadSession{Id: model.NewId(), Type: model.UploadTypeAttachment, UserId: th.BasicUser.Id, ChannelId: th.BasicChannel.Id, Filename: "staged.txt", FileSize: (5 << 20) + 4})
	require.Nil(t, appErr)
	original := us.Path
	rctx := th.Context.WithSession(&model.Session{UserId: us.UserId})
	body := bytes.Repeat([]byte("z"), 5<<20)
	info, appErr := th.App.UploadData(rctx, us, bytes.NewReader(body))
	require.Nil(t, appErr)
	require.Nil(t, info)
	prefix, appErr := th.App.GetUploadSession(rctx.With(RequestContextWithMaster), us.Id)
	require.Nil(t, appErr)
	if original == prefix.Path {
		defer backend.RemoveFile(original)
	}
	require.NotEqual(t, original, prefix.Path, "a committed prefix overwrites a reusable storage path")
	info, appErr = th.App.UploadData(rctx, prefix, strings.NewReader("tail"))
	require.Nil(t, appErr)
	defer backend.RemoveFile(info.Path)
	require.NotEqual(t, prefix.Path, info.Path)
	data, err := backend.ReadFile(info.Path)
	require.NoError(t, err)
	require.Equal(t, append(body, []byte("tail")...), data)
	th.App.recoverAccountFileWrites(th.Context, "")
	found, err := backend.FileExists(prefix.Path)
	require.NoError(t, err)
	require.False(t, found)
}

func TestManagedImportArchive(t *testing.T) {
	th, backend := setupManagedUpload(t)
	us, appErr := th.App.CreateUploadSession(th.Context, &model.UploadSession{Id: model.NewId(), Type: model.UploadTypeImport, UserId: th.BasicUser.Id, Filename: "example.zip", FileSize: 4})
	require.Nil(t, appErr)
	info, appErr := th.App.UploadData(th.Context, us, strings.NewReader("data"))
	require.Nil(t, appErr)
	defer backend.RemoveFile(info.Path)
	require.Regexp(t, "^managed-files/", info.Path)
	names, appErr := th.App.ListImports()
	require.Nil(t, appErr)
	require.Contains(t, names, us.Id+"_example.zip")
	require.Nil(t, th.App.DeleteImport(us.Id+"_example.zip"))
	exists, err := backend.FileExists(info.Path)
	require.NoError(t, err)
	require.False(t, exists)
}

func TestManagedReportRequestOwner(t *testing.T) {
	th, backend := setupManagedUpload(t)
	owner, _, proof := deletionProof(t, th)
	job, err := th.Server.Store().Job().Save(&model.Job{Id: model.NewId(), Type: model.JobTypeExportUsersToCSV, CreateAt: model.GetMillis(), Status: model.JobStatusInProgress, Data: model.StringMap{"requesting_user_id": owner.Id, "date_range": "all"}})
	require.NoError(t, err)
	appErr := th.App.SaveReportChunk("csv", job.Id, 0, testData)
	require.Nil(t, appErr)
	key := makeFilePath(job.Id, 0, "csv")
	found, err := backend.FileExists(key)
	require.NoError(t, err)
	if found {
		defer backend.RemoveFile(key)
	}
	require.False(t, found, "CSV chunk was written outside the requester's journal")
	require.NoError(t, func() error {
		_, err := th.App.acceptAccountDeletion(th.Context, proof, strings.Repeat("a", 64))
		return err
	}())
	require.NotNil(t, th.App.CompileReportChunks("csv", job.Id, 1, []string{"one", "two", "three"}))
	require.Nil(t, th.App.CleanupReportChunks("csv", job.Id, 1))
}

type managedAdapterCheckpoint struct {
	store.AccountFileWriteStore
	beforeSet     func(*model.AccountFileWrite, *model.FileInfo, *model.FileInfo)
	afterSet      func(*model.AccountFileWrite, *model.FileInfo, *model.FileInfo) error
	beforeProfile func(*model.AccountFileWrite)
	afterProfile  func(*model.AccountFileWrite) error
	beforeUpload  func(*model.AccountFileWrite, *model.UploadSession, *model.FileInfo)
	afterUpload   func() error
}

func (g *managedAdapterCheckpoint) CommitFileSet(rctx request.CTX, op *model.AccountFileWrite, info, src *model.FileInfo) error {
	if g.beforeSet != nil {
		g.beforeSet(op, info, src)
	}
	if err := g.AccountFileWriteStore.CommitFileSet(rctx, op, info, src); err != nil {
		return err
	}
	if g.afterSet != nil {
		return g.afterSet(op, info, src)
	}
	return nil
}
func (g *managedAdapterCheckpoint) CommitProfile(rctx request.CTX, op *model.AccountFileWrite, prev string, stamp int64, source *model.FileInfo) error {
	if g.beforeProfile != nil {
		g.beforeProfile(op)
	}
	if err := g.AccountFileWriteStore.CommitProfile(rctx, op, prev, stamp, source); err != nil {
		return err
	}
	if g.afterProfile != nil {
		return g.afterProfile(op)
	}
	return nil
}
func (g *managedAdapterCheckpoint) CommitUpload(rctx request.CTX, op *model.AccountFileWrite, us *model.UploadSession, info *model.FileInfo) error {
	if g.beforeUpload != nil {
		g.beforeUpload(op, us, info)
	}
	if err := g.AccountFileWriteStore.CommitUpload(rctx, op, us, info); err != nil {
		return err
	}
	if g.afterUpload != nil {
		return g.afterUpload()
	}
	return nil
}

func setupManagedCheckpoint(t *testing.T) (*TestHelper, *managedUploadTestStorage, *managedAdapterCheckpoint) {
	t.Helper()
	gate := new(managedAdapterCheckpoint)
	th, backend := setupManagedUploadWithStore(t, func(base store.Store) store.Store {
		gate.AccountFileWriteStore = base.AccountFileWrite()
		return fileWriteJournalOverride{base, gate}
	})
	return th, backend, gate
}

func TestManagedCopyFreezeOrdering(t *testing.T) {
	for _, tc := range []struct {
		name                 string
		freezeSource, before bool
	}{
		{"source first", true, true}, {"source after publish", true, false}, {"destination first", false, true}, {"destination after publish", false, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			th, backend, gate := setupManagedCheckpoint(t)
			person, _, proof := deletionProof(t, th)
			th.LinkUserToTeam(t, person, th.BasicTeam)
			th.AddUserToChannel(t, person, th.BasicChannel)
			owner, target := person, th.BasicUser
			if !tc.freezeSource {
				owner, target = target, owner
			}
			rctx := th.Context.WithSession(&model.Session{UserId: target.Id, Roles: target.Roles})
			var body bytes.Buffer
			require.NoError(t, png.Encode(&body, createDummyImage()))
			src, appErr := th.App.UploadFileX(th.Context, th.BasicChannel.Id, "figure.png", bytes.NewReader(body.Bytes()), UploadFileSetUserId(owner.Id), UploadFileSetTimestamp(time.Now()), UploadFileSetExtractContent(false))
			require.Nil(t, appErr)
			for _, key := range []string{src.Path, src.PreviewPath, src.ThumbnailPath} {
				defer backend.RemoveFile(key)
			}

			var observed []*model.AccountFileWrite
			gate.beforeSet = func(op *model.AccountFileWrite, dst, source *model.FileInfo) {
				require.Equal(t, src.Id, source.Id)
				var err error
				observed, err = gate.List(rctx, person.Id, "", 100)
				require.NoError(t, err)
				require.Len(t, observed, 3)
				for _, op := range observed {
					require.Equal(t, owner.Id, op.SourceOwnerID)
					require.Equal(t, src.Id, op.SourceFileID)
					require.Equal(t, target.Id, op.OwnerID)
					require.Equal(t, model.FileWriteStored, op.State)
					stat, statErr := backend.StatManaged(t.Context(), op.ID)
					require.NoError(t, statErr)
					require.Equal(t, op.ID, stat.Nonce)
				}
				if tc.before {
					_, err = th.App.acceptAccountDeletion(rctx, proof, strings.Repeat("3", 64))
					require.NoError(t, err)
				}
			}
			gate.afterSet = func(_ *model.AccountFileWrite, _, _ *model.FileInfo) error {
				_, err := th.App.acceptAccountDeletion(rctx, proof, strings.Repeat("3", 64))
				require.NoError(t, err)
				return io.ErrUnexpectedEOF
			}
			ids, appErr := th.App.CopyFileInfos(rctx, target.Id, []string{src.Id})
			if tc.before {
				require.NotNil(t, appErr)
				require.Empty(t, ids)
				th.App.recoverAccountFileWrites(th.Context, "")
				for _, op := range observed {
					stat, err := backend.StatManaged(t.Context(), op.ID)
					require.NoError(t, err)
					require.Nil(t, stat)
				}
			} else {
				require.Nil(t, appErr)
				require.Len(t, ids, 1)
				dst, err := th.Server.Store().FileInfo().Get(ids[0])
				require.NoError(t, err)
				th.App.recoverAccountFileWrites(th.Context, "")
				for i, key := range []string{dst.Path, dst.PreviewPath, dst.ThumbnailPath} {
					defer backend.RemoveFile(key)
					sourceKey := []string{src.Path, src.PreviewPath, src.ThumbnailPath}[i]
					require.NotEqual(t, sourceKey, key)
					sourceBytes, err := backend.ReadFile(sourceKey)
					require.NoError(t, err)
					dstBytes, err := backend.ReadFile(key)
					require.NoError(t, err)
					require.Equal(t, sha256.Sum256(sourceBytes), sha256.Sum256(dstBytes))
				}
			}
		})
	}
}

func TestManagedHistoricalImportAndCallback(t *testing.T) {
	th, backend := setupManagedUpload(t)
	user := th.BasicUser
	inactive, appErr := th.App.UpdateActive(th.Context, user, false)
	require.Nil(t, appErr)
	require.Positive(t, inactive.DeleteAt)
	filename := filepath.Join(t.TempDir(), "archived.txt")
	require.NoError(t, os.WriteFile(filename, []byte("historical"), 0600))
	post := &model.Post{UserId: user.Id, ChannelId: th.BasicChannel.Id, CreateAt: model.GetMillis()}
	info, appErr := th.App.importAttachment(th.Context, &imports.AttachmentImportData{Path: &filename}, post, th.BasicTeam.Id, false)
	require.Nil(t, appErr)
	defer backend.RemoveFile(info.Path)
	require.Regexp(t, "^managed-files/", info.Path)
	_, appErr = th.App.UploadFileX(th.Context, post.ChannelId, "new.txt", strings.NewReader("new"), UploadFileSetTimestamp(time.Now()), UploadFileSetUserId(user.Id))
	require.NotNil(t, appErr)
	require.NoError(t, th.Server.Store().FileInfo().SetContent(th.Context, info, "historical"))
	_, err := th.SQLStore.GetMaster().Exec("UPDATE fileinfo SET path=$2 WHERE id=$1", info.Id, "moved/"+model.NewId())
	require.NoError(t, err)
	require.Error(t, th.Server.Store().FileInfo().SetContent(th.Context, info, "stale"))
	require.Error(t, th.Server.Store().FileInfo().SetMiniPreview(th.Context, info, []byte("stale")))
}

func TestManagedProfileInterruption(t *testing.T) {
	for _, freeze := range []bool{true, false} {
		t.Run(fmt.Sprint("freeze=", freeze), func(t *testing.T) {
			th, backend, gate := setupManagedCheckpoint(t)
			user, _, proof := deletionProof(t, th)
			var buf bytes.Buffer
			require.NoError(t, png.Encode(&buf, createDummyImage()))

			var key string
			gate.beforeProfile = func(op *model.AccountFileWrite) {
				key = op.Key
				if freeze {
					_, err := th.App.acceptAccountDeletion(th.Context, proof, strings.Repeat("9", 64))
					require.NoError(t, err)
					th.App.UpdateConfig(func(c *model.Config) { *c.ServiceSettings.EnableSelfServiceAccountDeletion = false })
				}
			}
			gate.afterProfile = func(_ *model.AccountFileWrite) error { return io.ErrUnexpectedEOF }
			appErr := th.App.SetProfileImageFromFile(th.Context, user.Id, bytes.NewReader(buf.Bytes()))
			require.NotEmpty(t, key)
			th.App.recoverAccountFileWrites(th.Context, "")
			found, err := backend.FileExists(key)
			require.NoError(t, err)
			if freeze {
				require.NotNil(t, appErr)
				require.False(t, found)
				return
			}
			require.Nil(t, appErr)
			require.True(t, found)
			defer backend.RemoveFile(key)
			canonical, err := gate.ProfilePointer(th.Context, user.Id)
			require.NoError(t, err)
			require.Equal(t, key, "managed-files/"+canonical)
			loaded, _, appErr := th.App.GetProfileImage(user)
			require.Nil(t, appErr)
			remote, err := backend.ReadFile(key)
			require.NoError(t, err)
			require.Equal(t, remote, loaded)
		})
	}
}

func TestManagedUploadConfigurationTransition(t *testing.T) {
	th, backend := setupManagedUpload(t)
	owner, _, proof := deletionProof(t, th)
	th.App.UpdateConfig(func(c *model.Config) { *c.ServiceSettings.EnableSelfServiceAccountDeletion = false })
	testManagedUploadDuringFreeze(t, th, backend, owner.Id, func() {
		th.App.UpdateConfig(func(c *model.Config) { *c.ServiceSettings.EnableSelfServiceAccountDeletion = true })
		_, err := th.App.acceptAccountDeletion(th.Context, proof, strings.Repeat("e", 64))
		require.NoError(t, err)
		th.App.UpdateConfig(func(c *model.Config) { *c.ServiceSettings.EnableSelfServiceAccountDeletion = false })
	})
}

func TestManagedDisabledIntakePreservesProfileAndPrefix(t *testing.T) {
	th, backend := setupManagedUpload(t)
	owner := th.BasicUser
	var body bytes.Buffer
	require.NoError(t, png.Encode(&body, createDummyImage()))
	require.Nil(t, th.App.SetProfileImageFromFile(th.Context, owner.Id, bytes.NewReader(body.Bytes())))
	id, err := th.Server.Store().AccountFileWrite().ProfilePointer(th.Context, owner.Id)
	require.NoError(t, err)
	require.NotEmpty(t, id)
	defer backend.RemoveFile("managed-files/" + id)
	th.App.UpdateConfig(func(c *model.Config) { *c.ServiceSettings.EnableSelfServiceAccountDeletion = false })
	actual, _, appErr := th.App.GetProfileImage(owner)
	require.Nil(t, appErr)
	expected, err := backend.ReadFile("managed-files/" + id)
	require.NoError(t, err)
	require.Equal(t, expected, actual)
	info, appErr := th.App.UploadFileX(th.Context, th.BasicChannel.Id, "flag-off.txt", strings.NewReader("fixture"), UploadFileSetTimestamp(time.Now()), UploadFileSetUserId(owner.Id))
	require.Nil(t, appErr)
	defer backend.RemoveFile(info.Path)
	require.Regexp(t, "^managed-files/", info.Path)
}

func TestManagedUploadInterruptedFinalization(t *testing.T) {
	for _, kind := range []model.UploadType{model.UploadTypeImport, model.UploadTypeAttachment} {
		t.Run(string(kind), func(t *testing.T) {
			th, backend, gate := setupManagedCheckpoint(t)
			user, session, proof := deletionProof(t, th)
			ctx := th.Context.WithSession(session)
			us := &model.UploadSession{Id: model.NewId(), UserId: user.Id, Type: kind, Filename: "fixture.txt", ChannelId: th.BasicChannel.Id, FileSize: (5 << 20) + 4}
			if kind == model.UploadTypeImport {
				us.ChannelId = ""
			}
			us, appErr := th.App.CreateUploadSession(ctx, us)
			require.Nil(t, appErr)

			// Drop the response after the first prefix's database commit.
			gate.afterUpload = func() error { return io.ErrUnexpectedEOF }
			_, appErr = th.App.UploadData(ctx, us, bytes.NewReader(bytes.Repeat([]byte("x"), 5<<20)))
			require.Nil(t, appErr)
			prefix, appErr := th.App.GetUploadSession(ctx.With(RequestContextWithMaster), us.Id)
			require.Nil(t, appErr)
			require.EqualValues(t, 5<<20, prefix.FileOffset)
			key := prefix.Path
			var candidate string
			gate.beforeUpload = func(op *model.AccountFileWrite, _ *model.UploadSession, info *model.FileInfo) {
				require.Nil(t, info)
				candidate = op.Key
				_, err := th.App.acceptAccountDeletion(ctx, proof, strings.Repeat("f", 64))
				require.NoError(t, err)
				th.App.UpdateConfig(func(c *model.Config) { *c.ServiceSettings.EnableSelfServiceAccountDeletion = false })
			}
			_, appErr = th.App.UploadData(ctx, prefix, strings.NewReader("tail"))
			require.NotNil(t, appErr)
			require.NotEqual(t, key, candidate)
			th.App.recoverAccountFileWrites(th.Context, "")
			current, appErr := th.App.GetUploadSession(ctx.With(RequestContextWithMaster), us.Id)
			require.Nil(t, appErr)
			require.EqualValues(t, 5<<20, current.FileOffset)
			require.Equal(t, key, current.Path)
			found, err := backend.FileExists(candidate)
			require.NoError(t, err)
			require.False(t, found)
			require.NoError(t, th.Server.Store().UploadSession().Delete(us.Id))
			th.App.recoverAccountFileWrites(th.Context, "")
			found, err = backend.FileExists(key)
			require.NoError(t, err)
			require.False(t, found)
		})
	}
}

func TestManagedUploadFinalCommitResponseLoss(t *testing.T) {
	th, backend, gate := setupManagedCheckpoint(t)
	owner, session, proof := deletionProof(t, th)
	ctx := th.Context.WithSession(session)
	us, appErr := th.App.CreateUploadSession(ctx, &model.UploadSession{Id: model.NewId(), Type: model.UploadTypeAttachment, UserId: owner.Id, ChannelId: th.BasicChannel.Id, Filename: "result.txt", FileSize: 4})
	require.Nil(t, appErr)

	committed := false
	gate.beforeUpload = func(_ *model.AccountFileWrite, _ *model.UploadSession, info *model.FileInfo) { committed = info != nil }
	gate.afterUpload = func() error {
		if committed {
			_, err := th.App.acceptAccountDeletion(ctx, proof, strings.Repeat("f", 64))
			require.NoError(t, err)
		}
		return io.ErrUnexpectedEOF
	}
	info, appErr := th.App.UploadData(ctx, us, strings.NewReader("body"))
	require.Nil(t, appErr)
	require.True(t, committed)
	defer backend.RemoveFile(info.Path)
	th.App.recoverAccountFileWrites(ctx, "")
	got, err := backend.ReadFile(info.Path)
	require.NoError(t, err)
	require.Equal(t, []byte("body"), got)
}

type interruptedManagedComplete struct {
	store.AccountFileWriteStore
	id         string
	recovering bool
}

func (g *interruptedManagedComplete) MarkStored(rctx request.CTX, op *model.AccountFileWrite) error {
	if g.recovering {
		return g.AccountFileWriteStore.MarkStored(rctx, op)
	}
	g.id = op.ID
	return io.ErrUnexpectedEOF
}

func TestManagedProfileCompleteRecovery(t *testing.T) {
	gate := new(interruptedManagedComplete)
	th, backend := setupManagedUploadWithStore(t, func(base store.Store) store.Store {
		gate.AccountFileWriteStore = base.AccountFileWrite()
		return fileWriteJournalOverride{base, gate}
	})
	user, _, proof := deletionProof(t, th)
	var body bytes.Buffer
	require.NoError(t, png.Encode(&body, createDummyImage()))
	require.NotNil(t, th.App.SetProfileImageFromFile(th.Context, user.Id, bytes.NewReader(body.Bytes())))
	op, err := gate.Get(th.Context, gate.id)
	require.NoError(t, err)
	require.Equal(t, model.FileWriteSealed, op.State)
	obj, err := backend.StatManaged(t.Context(), op.ID)
	require.NoError(t, err)
	require.Equal(t, op.ID, obj.Nonce)
	_, err = th.App.acceptAccountDeletion(th.Context, proof, strings.Repeat("0", 64))
	require.NoError(t, err)
	gate.recovering = true
	th.App.recoverAccountFileWrites(th.Context, "")
	op, err = gate.Get(th.Context, op.ID)
	require.NoError(t, err)
	require.Equal(t, model.FileWriteStored, op.State)
	require.Error(t, gate.CommitProfile(th.Context, op, "", model.GetMillis(), nil))
	th.App.recoverAccountFileWrites(th.Context, "")
	obj, err = backend.StatManaged(t.Context(), op.ID)
	require.NoError(t, err)
	require.Nil(t, obj)
}

func TestManagedCopySourceReplaced(t *testing.T) {
	th, backend, gate := setupManagedCheckpoint(t)
	rctx := th.Context.WithSession(&model.Session{UserId: th.BasicUser.Id, Roles: th.BasicUser.Roles})
	src, appErr := th.App.UploadFileX(rctx, th.BasicChannel.Id, "document.txt", strings.NewReader("stale"), UploadFileSetTimestamp(time.Now()), UploadFileSetUserId(th.BasicUser.Id))
	require.Nil(t, appErr)
	defer backend.RemoveFile(src.Path)

	var candidate string
	gate.beforeSet = func(op *model.AccountFileWrite, _, _ *model.FileInfo) {
		candidate = op.Key
		_, err := th.SQLStore.GetMaster().Exec("UPDATE fileinfo SET path=$2 WHERE id=$1", src.Id, "other/"+model.NewId())
		require.NoError(t, err)
	}
	_, appErr = th.App.CopyFileInfos(rctx, th.BasicUser.Id, []string{src.Id})
	require.NotNil(t, appErr)
	_, err := th.SQLStore.GetMaster().Exec("UPDATE accountfilewrites SET leaseuntil=clock_timestamp() WHERE objectkey=$1", candidate)
	require.NoError(t, err)
	th.App.recoverAccountFileWrites(rctx, "")
	found, err := backend.FileExists(candidate)
	require.NoError(t, err)
	require.False(t, found)
}

func TestManagedReportDelivery(t *testing.T) {
	th, backend := setupManagedUpload(t)
	job, err := th.Server.Store().Job().Save(&model.Job{Id: model.NewId(), Type: model.JobTypeExportUsersToCSV, CreateAt: model.GetMillis(), Status: model.JobStatusInProgress, Data: model.StringMap{"requesting_user_id": th.BasicUser.Id, "date_range": "all"}})
	require.NoError(t, err)
	require.Nil(t, th.App.SaveReportChunk("csv", job.Id, 0, testData))
	defer func() { require.Nil(t, th.App.CleanupReportChunks("csv", job.Id, 1)) }()
	require.Nil(t, th.App.CompileReportChunks("csv", job.Id, 1, []string{"a", "b", "c"}))
	op, err := th.Server.Store().AccountFileWrite().ReportPart(th.Context, job.Id, -1)
	require.NoError(t, err)
	defer backend.RemoveFile(op.Key)
	require.Nil(t, th.App.SendReportToUser(th.Context, job, "csv"))
	info, err := th.Server.Store().FileInfo().Get(job.Id)
	require.NoError(t, err)
	require.NotEmpty(t, info.PostId)
	bot, appErr := th.App.GetSystemBot(th.Context)
	require.Nil(t, appErr)
	// Delivery can lazily create the system bot's profile when building a notification.
	profileID, err := th.Server.Store().AccountFileWrite().ProfilePointer(th.Context, bot.UserId)
	require.NoError(t, err)
	if profileID != "" {
		defer backend.RemoveFile("managed-files/" + profileID)
	}
	require.Equal(t, bot.UserId, info.CreatorId)
	payloadOwner, err := th.Server.Store().AccountFileWrite().FilePayloadOwner(th.Context, info.Id)
	require.NoError(t, err)
	require.Equal(t, th.BasicUser.Id, payloadOwner)
	require.Equal(t, th.BasicUser.Id, op.OwnerID)
	require.Equal(t, op.Key, info.Path)
	got, err := backend.ReadFile(info.Path)
	require.NoError(t, err)
	require.Contains(t, string(got), "some-name,400,2024-01-01")
}

func TestManagedRemoteUploadImage(t *testing.T) {
	th, backend := setupManagedUpload(t)
	user := th.BasicUser
	remote := model.NewId()
	_, err := th.SQLStore.GetMaster().Exec("UPDATE users SET remoteid=$1 WHERE id=$2", remote, user.Id)
	require.NoError(t, err)
	var buf bytes.Buffer
	require.NoError(t, png.Encode(&buf, createDummyImage()))
	us, appErr := th.App.CreateUploadSession(th.Context, &model.UploadSession{Id: model.NewId(), Type: model.UploadTypeAttachment, ChannelId: th.BasicChannel.Id, UserId: user.Id, Filename: "remote.png", RemoteId: remote, ReqFileId: model.NewId(), FileSize: int64(buf.Len())})
	require.Nil(t, appErr)
	info, appErr := th.App.UploadData(th.Context, us, &buf)
	require.Nil(t, appErr)
	require.Equal(t, us.ReqFileId, info.Id)
	require.Equal(t, remote, *info.RemoteId)
	require.Equal(t, user.Id, info.CreatorId)
	for _, key := range []string{info.Path, info.PreviewPath, info.ThumbnailPath} {
		require.Regexp(t, "^managed-files/", key)
		data, err := backend.ReadFile(key)
		require.NoError(t, err)
		require.NotEmpty(t, data)
		require.NoError(t, backend.RemoveFile(key))
	}
}

func TestManagedProfileReplacement(t *testing.T) {
	th, backend := setupManagedUpload(t)
	owner := th.BasicUser
	var body bytes.Buffer
	require.NoError(t, png.Encode(&body, createDummyImage()))
	require.Nil(t, th.App.SetProfileImageFromFile(th.Context, owner.Id, bytes.NewReader(body.Bytes())))
	journal := th.Server.Store().AccountFileWrite()
	first, err := journal.ProfilePointer(th.Context, owner.Id)
	require.NoError(t, err)
	require.Nil(t, th.App.UpdateDefaultProfileImage(th.Context, owner))
	second, err := journal.ProfilePointer(th.Context, owner.Id)
	require.NoError(t, err)
	require.NotEqual(t, first, second)
	defer backend.RemoveFile("managed-files/" + second)
	prev, err := journal.Get(th.Context, first)
	require.NoError(t, err)
	require.Equal(t, model.FileWriteDiscarding, prev.State)
	th.App.recoverAccountFileWrites(th.Context, "")
	obj, err := backend.StatManaged(t.Context(), first)
	require.NoError(t, err)
	require.Nil(t, obj)
}

func TestManagedArchiveSourceLifetime(t *testing.T) {
	for _, before := range []bool{true, false} {
		t.Run(fmt.Sprint("freezeBefore=", before), func(t *testing.T) {
			th, backend, gate := setupManagedCheckpoint(t)
			archiveOwner, _, proof := deletionProof(t, th)
			target := th.BasicUser
			var archive bytes.Buffer
			zw := zip.NewWriter(&archive)
			entry, err := zw.Create("attachment.txt")
			require.NoError(t, err)
			_, err = io.WriteString(entry, "restored by archive")
			require.NoError(t, err)
			imageEntry, err := zw.Create("avatar.png")
			require.NoError(t, err)
			require.NoError(t, png.Encode(imageEntry, createDummyImage()))
			require.NoError(t, zw.Close())
			us, appErr := th.App.CreateUploadSession(th.Context, &model.UploadSession{Id: model.NewId(), UserId: archiveOwner.Id, Type: model.UploadTypeImport, Filename: "archive.zip", FileSize: int64(archive.Len())})
			require.Nil(t, appErr)
			archiveInfo, appErr := th.App.UploadData(th.Context, us, &archive)
			require.Nil(t, appErr)
			defer backend.RemoveFile(archiveInfo.Path)
			ctx := request.CTX(th.Context)
			ctx, key, appErr := th.App.ResolveImportFile(ctx, us.Id+"_archive.zip")
			require.Nil(t, appErr)
			rd, appErr := th.App.FileReader(key)
			require.Nil(t, appErr)
			defer rd.Close()
			zr, err := zip.NewReader(rd.(io.ReaderAt), archiveInfo.Size)
			require.NoError(t, err)
			source := zr.File[0]
			avatar := &imports.Avatar{ProfileImageData: zr.File[1]}
			if !before {
				require.Nil(t, th.App.importProfileImage(ctx, target.Id, avatar))
				pointer, err := gate.ProfilePointer(ctx, target.Id)
				require.NoError(t, err)
				profile, err := gate.Get(ctx, pointer)
				require.NoError(t, err)
				require.Empty(t, profile.SourceOwnerID)
				require.Equal(t, target.Id, profile.OwnerID)
				defer backend.RemoveFile(profile.Key)
			}
			gate.beforeSet = func(op *model.AccountFileWrite, _, _ *model.FileInfo) {
				require.Equal(t, archiveOwner.Id, op.SourceOwnerID, "an open archive reader lost the uploader's recovery obligation")
				require.Equal(t, archiveInfo.Id, op.SourceFileID)
				require.Equal(t, target.Id, op.OwnerID)
				if before {
					_, err := th.App.acceptAccountDeletion(th.Context, proof, strings.Repeat("d", 64))
					require.NoError(t, err)
				}
			}
			info, appErr := th.App.importAttachment(ctx, &imports.AttachmentImportData{Path: &source.Name, Data: source}, &model.Post{UserId: target.Id, ChannelId: th.BasicChannel.Id, CreateAt: model.GetMillis()}, th.BasicTeam.Id, false)
			if before {
				require.NotNil(t, th.App.importProfileImage(ctx, target.Id, avatar))
				require.NotNil(t, appErr)
				th.App.recoverAccountFileWrites(th.Context, "")
				return
			}
			require.Nil(t, appErr)
			defer backend.RemoveFile(info.Path)
			_, err = th.App.acceptAccountDeletion(th.Context, proof, strings.Repeat("d", 64))
			require.NoError(t, err)
			data, err := backend.ReadFile(info.Path)
			require.NoError(t, err)
			require.Equal(t, []byte("restored by archive"), data)
			installed, err := th.Server.Store().FileInfo().Get(info.Id)
			require.NoError(t, err)
			require.Equal(t, target.Id, installed.CreatorId)
		})
	}
}

func TestManagedThreadMoveFileGuard(t *testing.T) {
	for _, drop := range []bool{false, true} {
		t.Run(fmt.Sprint("drop=", drop), func(t *testing.T) {
			th, backend, gate := setupManagedCheckpoint(t)
			th.App.UpdateConfig(func(c *model.Config) { *c.WranglerSettings.MoveThreadFromDirectMessageChannelEnable = true })
			actor, owner := th.BasicUser, th.BasicUser2
			ctx := th.Context.WithSession(&model.Session{UserId: actor.Id, Roles: actor.Roles})
			source, appErr := th.App.GetOrCreateDirectChannelInTeam(ctx, th.BasicTeam.Id, actor.Id, owner.Id)
			require.Nil(t, appErr)
			file, appErr := th.App.UploadFileX(th.Context, source.Id, "thread.txt", strings.NewReader("move bytes"), UploadFileSetTimestamp(time.Now()), UploadFileSetUserId(owner.Id), UploadFileSetExtractContent(false))
			require.Nil(t, appErr)
			defer backend.RemoveFile(file.Path)
			post, _, appErr := th.App.CreatePost(th.Context, &model.Post{UserId: owner.Id, ChannelId: source.Id, Message: model.NewId(), FileIds: []string{file.Id}}, source, model.CreatePostFlags{})
			require.Nil(t, appErr)
			defer func() {
				// MoveThread notifications can lazily initialize participant and bot profiles.
				var keys []string
				require.NoError(t, th.SQLStore.GetMaster().DB().Select(&keys, "SELECT objectkey FROM accountfilewrites WHERE storageid=$1 AND purpose='profile' AND state='linked'", backend.ManagedStorageID()))
				for _, k := range keys {
					require.NoError(t, backend.RemoveFile(k))
				}
			}()
			// Historical attachments can carry the conversation only on their post.
			_, err := th.SQLStore.GetMaster().Exec("UPDATE fileinfo SET channelid=NULL WHERE id=$1", file.Id)
			require.NoError(t, err)
			var copiedID, key string
			gate.beforeSet = func(op *model.AccountFileWrite, info, src *model.FileInfo) {
				require.Equal(t, actor.Id, op.ActorID)
				require.Equal(t, owner.Id, op.SourceOwnerID)
				require.Equal(t, owner.Id, op.OwnerID)
				require.Equal(t, model.UploadNoUserID, info.CreatorId)
				require.Equal(t, post.Id, src.PostId)
				copiedID, key = info.Id, op.Key
				if drop {
					var killed bool
					require.NoError(t, th.SQLStore.GetMaster().QueryRow(`SELECT pg_terminate_backend(pid) FROM pg_locks WHERE locktype='advisory' AND granted AND objsubid=1
                        AND database=(SELECT oid FROM pg_database WHERE datname=current_database())
                        AND ((classid::bigint<<32)|objid::bigint)=hashtextextended('orlu:thread-move:' || $1,0)`, source.Id).Scan(&killed))
					require.True(t, killed)
				}
			}
			appErr = th.App.MoveThread(ctx, post.Id, source.Id, th.BasicChannel.Id, actor)
			require.NotEmpty(t, copiedID)
			if drop {
				require.NotNil(t, appErr)
				saved, err := th.Server.Store().FileInfo().GetByIds([]string{copiedID}, true, false, true)
				require.NoError(t, err)
				require.Empty(t, saved)
				_, err = th.SQLStore.GetMaster().Exec("UPDATE accountfilewrites SET leaseuntil=clock_timestamp() WHERE objectkey=$1", key)
				require.NoError(t, err)
				th.App.recoverAccountFileWrites(th.Context, "")
				found, err := backend.FileExists(key)
				require.NoError(t, err)
				require.False(t, found)
				return
			}
			require.Nil(t, appErr)
			defer backend.RemoveFile(key)
			info, err := th.Server.Store().FileInfo().Get(copiedID)
			require.NoError(t, err)
			require.NotEmpty(t, info.PostId)
			realOwner, err := gate.FilePayloadOwner(ctx, copiedID)
			require.NoError(t, err)
			require.Equal(t, owner.Id, realOwner)
			got, err := backend.ReadFile(key)
			require.NoError(t, err)
			require.Equal(t, []byte("move bytes"), got)
		})
	}
}

func TestManagedLegacyUploadRemainder(t *testing.T) {
	th, backend := setupManagedUpload(t)
	us, appErr := th.App.CreateUploadSession(th.Context, &model.UploadSession{Id: model.NewId(), Type: model.UploadTypeImport, UserId: th.BasicUser.Id, Filename: "archive.zip", FileSize: 8})
	require.Nil(t, appErr)
	key := us.Path + model.IncompleteUploadSuffix
	_, err := backend.WriteFile(strings.NewReader("head"), key)
	require.NoError(t, err)
	_, err = backend.WriteFile(strings.NewReader("abandoned"), key+".part")
	require.NoError(t, err)
	_, err = th.SQLStore.GetMaster().Exec("UPDATE uploadsessions SET fileoffset=4,remoteid=NULL,reqfileid=NULL WHERE id=$1", us.Id)
	require.NoError(t, err)
	us.FileOffset = 4
	info, appErr := th.App.UploadData(th.Context, us, strings.NewReader("tail"))
	require.Nil(t, appErr)
	defer backend.RemoveFile(info.Path)
	got, err := backend.ReadFile(info.Path)
	require.NoError(t, err)
	require.Equal(t, "headtail", string(got))
	paths, err := th.Server.Store().AccountFileWrite().LegacyUploadPaths(th.Context, model.AccountFileNamespace{StorageID: backend.ManagedStorageID(), Prefix: backend.prefix}, "")
	require.NoError(t, err)
	require.ElementsMatch(t, []string{key, key + ".part"}, paths)
	th.App.recoverAccountFileWrites(th.Context, "")
	for _, retired := range paths {
		exists, err := backend.FileExists(retired)
		require.NoError(t, err)
		require.False(t, exists)
	}
}

func TestManagedConcurrentLazyProfile(t *testing.T) {
	th, backend, gate := setupManagedCheckpoint(t)
	owner := th.BasicUser
	var body bytes.Buffer
	require.NoError(t, png.Encode(&body, createDummyImage()))
	gate.beforeProfile = func(lazy *model.AccountFileWrite) {
		gate.beforeProfile = nil
		require.Nil(t, th.App.SetProfileImageFromFile(th.Context, owner.Id, bytes.NewReader(body.Bytes())))
		_, err := th.SQLStore.GetMaster().Exec("UPDATE accountfilewrites SET leaseuntil=clock_timestamp() WHERE id=$1", lazy.ID)
		require.NoError(t, err)
	}
	got, _, appErr := th.App.GetProfileImage(owner)
	require.Nil(t, appErr)
	id, err := gate.ProfilePointer(th.Context, owner.Id)
	require.NoError(t, err)
	key := "managed-files/" + id
	defer backend.RemoveFile(key)
	current, err := backend.ReadFile(key)
	require.NoError(t, err)
	require.Equal(t, current, got)
	th.App.recoverAccountFileWrites(th.Context, "")
}

func TestManagedLegacyReportDelivery(t *testing.T) {
	th, backend := setupManagedUpload(t)
	owner, _, proof := deletionProof(t, th)
	job, err := th.Server.Store().Job().Save(&model.Job{Id: model.NewId(), Type: model.JobTypeExportUsersToCSV, CreateAt: model.GetMillis(), Status: model.JobStatusInProgress, Data: model.StringMap{"requesting_user_id": owner.Id, "date_range": "all"}})
	require.NoError(t, err)
	key := makeCompiledFilePath(job.Id, "csv")
	_, err = backend.WriteFile(strings.NewReader("legacy,csv"), key)
	require.NoError(t, err)
	defer backend.RemoveFile(key)
	_, err = th.App.acceptAccountDeletion(th.Context, proof, strings.Repeat("b", 64))
	require.NoError(t, err)
	require.NotNil(t, th.App.SendReportToUser(th.Context, job, "csv"))
	var linked int
	require.NoError(t, th.SQLStore.GetMaster().DB().Get(&linked, "SELECT count(*) FROM fileinfo WHERE path=$1", key))
	require.Zero(t, linked)
}

func TestManagedImageFreezeWithIntakeDisabled(t *testing.T) {
	th, backend, gate := setupManagedCheckpoint(t)
	owner, session, proof := deletionProof(t, th)
	rctx := th.Context.WithSession(session)
	var buf bytes.Buffer
	require.NoError(t, png.Encode(&buf, createDummyImage()))
	var keys []string
	var fileID string
	gate.beforeSet = func(op *model.AccountFileWrite, info, _ *model.FileInfo) {
		require.Equal(t, owner.Id, op.OwnerID)
		fileID = info.Id
		keys = []string{info.Path, info.PreviewPath, info.ThumbnailPath}
		for _, key := range keys {
			require.Regexp(t, "^managed-files/", key)
			found, err := backend.FileExists(key)
			require.NoError(t, err)
			require.True(t, found)
		}
		_, err := th.App.acceptAccountDeletion(th.Context, proof, strings.Repeat("c", 64))
		require.NoError(t, err)
		th.App.UpdateConfig(func(c *model.Config) { *c.ServiceSettings.EnableSelfServiceAccountDeletion = false })
	}
	_, appErr := th.App.UploadFileX(rctx, th.BasicChannel.Id, "bookmark.png", &buf, UploadFileSetUserId(model.BookmarkFileOwner), UploadFileSetTimestamp(time.Now()))
	require.NotNil(t, appErr)
	require.Len(t, keys, 3)
	rows, err := th.Server.Store().FileInfo().GetByIds([]string{fileID}, true, false, true)
	require.NoError(t, err)
	require.Empty(t, rows)
	th.App.recoverAccountFileWrites(th.Context, "")
	for _, key := range keys {
		found, err := backend.FileExists(key)
		require.NoError(t, err)
		require.False(t, found)
	}
}

// File contents and session metadata are real. Only the object modification time
// is shifted so the retention job runs without waiting for the configured days.
type expiredImportFixture struct {
	*App
}

func (f expiredImportFixture) FileModTime(key string) (time.Time, *model.AppError) {
	stamp, err := f.App.FileModTime(key)
	if err == nil && strings.HasSuffix(key, model.IncompleteUploadSuffix) {
		return stamp.Add(-48 * time.Hour), nil
	}
	return stamp, err
}

func TestRetentionKeepsAdvancedImportSession(t *testing.T) {
	th, backend := setupManagedUpload(t)
	th.App.UpdateConfig(func(c *model.Config) { *c.ImportSettings.RetentionDays = 1 })
	us, appErr := th.App.CreateUploadSession(th.Context, &model.UploadSession{Id: model.NewId(), Type: model.UploadTypeImport, UserId: th.BasicUser.Id, Filename: "resume.zip", FileSize: 12})
	require.Nil(t, appErr)
	legacy := us.Path + model.IncompleteUploadSuffix
	_, err := backend.WriteFile(strings.NewReader("head"), legacy)
	require.NoError(t, err)
	defer backend.RemoveFile(legacy)
	us.FileOffset = 4
	require.NoError(t, th.Server.Store().UploadSession().Update(us))
	info, appErr := th.App.UploadData(th.Context, us, strings.NewReader("next"))
	require.Nil(t, appErr)
	require.Nil(t, info)
	prefix, appErr := th.App.GetUploadSession(th.Context.With(RequestContextWithMaster), us.Id)
	require.Nil(t, appErr)
	defer backend.RemoveFile(prefix.Path)
	job, err := th.Server.Store().Job().Save(&model.Job{Id: model.NewId(), Type: model.JobTypeImportDelete, CreateAt: model.GetMillis(), Status: model.JobStatusPending})
	require.NoError(t, err)
	unmoved, appErr := th.App.CreateUploadSession(th.Context, &model.UploadSession{Id: model.NewId(), Type: model.UploadTypeImport, UserId: th.BasicUser.Id, Filename: "expired.zip", FileSize: 12})
	require.Nil(t, appErr)
	expiredPath := unmoved.Path + model.IncompleteUploadSuffix
	_, err = backend.WriteFile(strings.NewReader("old"), expiredPath)
	require.NoError(t, err)
	defer backend.RemoveFile(expiredPath)
	worker := import_delete.MakeWorker(th.Server.Jobs, expiredImportFixture{App: th.App}, th.Server.Store())
	worker.DoJob(job)
	completed, err := th.Server.Store().Job().Get(th.Context.With(RequestContextWithMaster), job.Id)
	require.NoError(t, err)
	require.Equal(t, model.JobStatusSuccess, completed.Status)
	_, appErr = th.App.GetUploadSession(th.Context.With(RequestContextWithMaster), unmoved.Id)
	require.NotNil(t, appErr)
	require.Equal(t, 404, appErr.StatusCode)
	for _, k := range []string{legacy, expiredPath} {
		exists, err := backend.FileExists(k)
		require.NoError(t, err)
		require.False(t, exists)
	}
	th.App.recoverAccountFileWrites(th.Context, "")
	exists, err := backend.FileExists(legacy)
	require.NoError(t, err)
	require.False(t, exists)
	saved, appErr := th.App.GetUploadSession(th.Context.With(RequestContextWithMaster), us.Id)
	require.Nil(t, appErr, "retaining an expired legacy object deleted the advanced session")
	require.Equal(t, prefix.Path, saved.Path)
	require.EqualValues(t, 8, saved.FileOffset)
	info, appErr = th.App.UploadData(th.Context, saved, strings.NewReader("tail"))
	require.Nil(t, appErr)
	defer backend.RemoveFile(info.Path)
	got, err := backend.ReadFile(info.Path)
	require.NoError(t, err)
	require.Equal(t, "headnexttail", string(got))
	th.App.recoverAccountFileWrites(th.Context, "")
}

func TestRemoteUploadValidatesOriginBeforeStorage(t *testing.T) {
	for _, origin := range []string{"local", "other-remote"} {
		t.Run(origin, func(t *testing.T) {
			th, backend := setupManagedUpload(t)
			owner := th.BasicUser
			if origin == "other-remote" {
				_, err := th.SQLStore.GetMaster().Exec("UPDATE users SET remoteid=$1 WHERE id=$2", model.NewId(), owner.Id)
				require.NoError(t, err)
			}
			// This pre-upgrade session predates receiver-side user-origin validation.
			us, appErr := th.App.CreateUploadSession(th.Context, &model.UploadSession{Id: model.NewId(), Type: model.UploadTypeAttachment, UserId: owner.Id, ChannelId: th.BasicChannel.Id, Filename: "origin.txt", FileSize: 4, RemoteId: model.NewId(), ReqFileId: model.NewId()})
			require.Nil(t, appErr)
			body := strings.NewReader("body")
			_, appErr = th.App.UploadData(th.Context, us, body)
			require.NotNil(t, appErr)
			ops, err := th.Server.Store().AccountFileWrite().List(th.Context, owner.Id, "", 10)
			require.NoError(t, err)
			for _, op := range ops {
				defer backend.RemoveFile(op.Key)
			}
			keys, err := backend.ListDirectoryRecursively("managed-files")
			require.NoError(t, err)
			page, err := backend.core.ListMultipartUploads(t.Context(), backend.bucket, backend.prefix+"/managed-files/", "", "", "", 1000)
			require.NoError(t, err)
			assert.Equal(t, 4, body.Len(), "an invalid remote session consumed body bytes")
			assert.Len(t, ops, 0)
			assert.Len(t, keys, 0)
			assert.Empty(t, page.Uploads)
			assert.False(t, page.IsTruncated)
		})
	}
}

func TestRemoteUploadRechecksOriginBeforePublication(t *testing.T) {
	th, backend, gate := setupManagedCheckpoint(t)
	owner, remote := th.BasicUser, model.NewId()
	_, err := th.SQLStore.GetMaster().Exec("UPDATE users SET remoteid=$1 WHERE id=$2", remote, owner.Id)
	require.NoError(t, err)
	us, appErr := th.App.CreateUploadSession(th.Context, &model.UploadSession{Id: model.NewId(), Type: model.UploadTypeAttachment, UserId: owner.Id, ChannelId: th.BasicChannel.Id, Filename: "origin.txt", FileSize: 4, RemoteId: remote, ReqFileId: model.NewId()})
	require.Nil(t, appErr)
	var key string
	gate.beforeUpload = func(op *model.AccountFileWrite, _ *model.UploadSession, _ *model.FileInfo) {
		key = op.Key
		_, err := th.SQLStore.GetMaster().Exec("UPDATE users SET remoteid=NULL WHERE id=$1", owner.Id)
		require.NoError(t, err)
	}
	_, appErr = th.App.UploadData(th.Context, us, strings.NewReader("data"))
	require.NotNil(t, appErr)
	require.NotEmpty(t, key)
	defer backend.RemoveFile(key)
	current, appErr := th.App.GetUploadSession(th.Context.With(RequestContextWithMaster), us.Id)
	require.Nil(t, appErr)
	require.Zero(t, current.FileOffset)
	require.NotEqual(t, key, current.Path)
	_, err = th.SQLStore.GetMaster().Exec("UPDATE accountfilewrites SET leaseuntil=clock_timestamp() WHERE objectkey=$1", key)
	require.NoError(t, err)
	th.App.recoverAccountFileWrites(th.Context, "")
	found, err := backend.FileExists(key)
	require.NoError(t, err)
	require.False(t, found)
}
