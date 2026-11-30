// Copyright (c) 2015-present Mattermost, Inc.
// See LICENSE.txt for license information.

package app

import (
	"bytes"
	"context"
	"database/sql"
	"errors"
	"fmt"
	"image/png"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	s3 "github.com/minio/minio-go/v7"
	"github.com/stretchr/testify/require"

	"github.com/builder-shin/orlu/platform/server/channels/app/internal/accountfilewrite"

	"github.com/builder-shin/orlu/platform/server/channels/jobs/import_delete"
	"github.com/builder-shin/orlu/platform/server/channels/store"
	"github.com/builder-shin/orlu/platform/server/platform/shared/filestore"
	"github.com/builder-shin/orlu/platform/server/public/model"
	"github.com/builder-shin/orlu/platform/server/public/shared/request"
)

func TestPublishedFilePinsStorage(t *testing.T) {
	th, backend := setupManagedUpload(t)
	info, appErr := th.App.UploadFileX(th.Context, th.BasicChannel.Id, "proof.txt", strings.NewReader("proof"), UploadFileSetUserId(th.BasicUser.Id), UploadFileSetTimestamp(time.Now()), UploadFileSetExtractContent(false))
	require.Nil(t, appErr)
	t.Cleanup(func() { require.NoError(t, backend.RemoveFile(info.Path)) })
	var actual string
	require.NoError(t, th.SQLStore.GetMaster().Get(&actual, "SELECT COALESCE(to_jsonb(f)->>'storageid','') FROM fileinfo f WHERE id=$1", info.Id))
	require.Equal(t, backend.ManagedStorageID(), actual)
}

func TestOrdinaryFileRemovalPreservesAlias(t *testing.T) {
	th, backend := setupManagedUpload(t)
	a := &model.FileInfo{Id: model.NewId(), CreatorId: th.BasicUser.Id, Path: "fixture/" + model.NewId(), Name: "original.txt", Size: 5}
	b := *a
	b.Id, b.CreatorId = model.NewId(), th.BasicUser2.Id
	for _, f := range []*model.FileInfo{a, &b} {
		_, err := th.Server.Store().FileInfo().Save(th.Context, f)
		require.NoError(t, err)
	}
	_, err := backend.WriteFile(strings.NewReader("proof"), a.Path)
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, backend.RemoveFile(a.Path)) })
	require.Empty(t, th.App.RemoveFilesFromFileStore(th.Context, []*model.FileInfo{a}))
	data, err := backend.ReadFile(b.Path)
	require.NoError(t, err)
	require.Equal(t, []byte("proof"), data)
}

func TestPrivatePurgeMovesThreeAliasedSlots(t *testing.T) {
	th, backend := setupManagedUpload(t)
	a, _, proof := deletionProof(t, th)
	source := &model.FileInfo{Id: model.NewId(), CreatorId: a.Id, Name: "image.png", MimeType: "image/png", Size: 3}
	source.Path = "fixture/" + source.Id + "/original"
	source.PreviewPath = "fixture/" + source.Id + "/preview"
	source.ThumbnailPath = "fixture/" + source.Id + "/thumbnail"
	b := *source
	b.Id, b.CreatorId = model.NewId(), th.BasicUser2.Id
	dm, appErr := th.App.GetOrCreateDirectChannel(th.Context, a.Id, b.CreatorId)
	require.Nil(t, appErr)
	b.ChannelId = dm.Id
	b.Path, b.ThumbnailPath = "../files/"+source.ThumbnailPath, "/"+source.Path
	for _, f := range []*model.FileInfo{source, &b} {
		_, err := th.Server.Store().FileInfo().Save(th.Context, f)
		require.NoError(t, err)
	}
	for key, value := range map[string]string{source.Path: "one", source.PreviewPath: "preview", source.ThumbnailPath: "two"} {
		_, err := backend.WriteFile(strings.NewReader(value), key)
		require.NoError(t, err)
		t.Cleanup(func() { require.NoError(t, backend.RemoveFile(key)) })
	}
	_, inactiveErr := th.SQLStore.GetMaster().Exec("UPDATE users SET deleteat=1 WHERE id=$1", b.CreatorId)
	require.NoError(t, inactiveErr)
	job, err := th.App.acceptAccountDeletion(th.Context, proof, strings.Repeat("1", 64))
	require.NoError(t, err)
	claim, err := th.Server.Store().AccountDeletion().Claim(th.Context, job.Lease.JobID, model.NewId(), time.Minute)
	require.NoError(t, err)
	done := false
	for i := 0; i < 25 && !done; i++ {
		done, err = th.App.purgeAccountFiles(th.Context, claim.Lease, fileFixtureNamespace(t, backend))
		require.NoError(t, err)
	}
	require.True(t, done)
	fresh, err := th.Server.Store().FileInfo().GetFromMaster(b.Id)
	require.NoError(t, err)
	for key, value := range map[string]string{fresh.Path: "two", fresh.ThumbnailPath: "one", fresh.PreviewPath: "preview"} {
		data, err := backend.ReadFile(key)
		require.NoError(t, err)
		require.Equal(t, value, string(data))
		t.Cleanup(func() { require.NoError(t, backend.RemoveFile(key)) })
	}
	for _, key := range []string{source.Path, source.PreviewPath, source.ThumbnailPath} {
		exists, err := backend.FileExists(key)
		require.NoError(t, err)
		require.False(t, exists)
	}
}

func TestPrivatePurgeReclaimsStoredRepair(t *testing.T) {
	th, backend := setupManagedUpload(t)
	owner, _, proof := deletionProof(t, th)
	a := &model.FileInfo{Id: model.NewId(), CreatorId: owner.Id, Name: "shared.txt", MimeType: "text/plain", Size: 3, Path: "fixture/" + model.NewId()}
	b := *a
	b.Id, b.CreatorId = model.NewId(), th.BasicUser2.Id
	for _, f := range []*model.FileInfo{a, &b} {
		_, err := th.Server.Store().FileInfo().Save(th.Context, f)
		require.NoError(t, err)
	}
	_, err := backend.WriteFile(strings.NewReader("abc"), a.Path)
	require.NoError(t, err)
	t.Cleanup(func() {
		require.NoError(t, backend.RemoveFile(a.Path))
		newB, err := th.Server.Store().FileInfo().GetFromMaster(b.Id)
		if err == nil {
			require.NoError(t, backend.RemoveFile(newB.Path))
		}
	})
	job, err := th.App.acceptAccountDeletion(th.Context, proof, strings.Repeat("2", 64))
	require.NoError(t, err)
	d := th.Server.Store().AccountDeletion()
	claim, err := d.Claim(th.Context, job.Lease.JobID, model.NewId(), time.Minute)
	require.NoError(t, err)
	_, err = d.PrepareFilePurge(th.Context, claim.Lease, fileFixtureNamespace(t, backend), fileFixtureNamespace(t, backend))
	require.NoError(t, err)
	item := model.AccountFilePurgeItem{ResourceID: a.Id, Slot: "original", StorageID: backend.ManagedStorageID(), ObjectKey: a.Path}
	alias, _, err := d.FilePurgeAlias(th.Context, claim.Lease, item)
	require.NoError(t, err)
	require.NotNil(t, alias)
	j := aliasRepairJournal{AccountFileWriteStore: th.Server.Store().AccountFileWrite(), deletions: d, lease: claim.Lease, item: item, alias: *alias}
	op, err := d.RepairFileWrite(th.Context, claim.Lease, item, *alias, "", "reserve", "", nil)
	require.NoError(t, err)
	op, err = accountfilewrite.New(j, backend).WriteAlias(th.Context, op, &model.FileInfo{}, strings.NewReader("abc"), 3, 5<<20)
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, backend.RemoveFile(op.Key)) })
	_, err = th.SQLStore.GetMaster().Exec("UPDATE jobs SET data=data||jsonb_build_object('lease_until','0') WHERE id=$1", claim.Lease.JobID)
	require.NoError(t, err)
	next, err := d.Claim(th.Context, claim.Lease.JobID, model.NewId(), time.Minute)
	require.NoError(t, err)
	require.Error(t, j.transition(th.Context, op, "commit", "", nil))
	done := false
	for i := 0; i < 20 && !done; i++ {
		done, err = th.App.purgeAccountFiles(th.Context, next.Lease, fileFixtureNamespace(t, backend))
		require.NoError(t, err)
	}
	require.True(t, done)
	obj, err := backend.StatManaged(t.Context(), op.ID)
	require.NoError(t, err)
	require.Nil(t, obj, "old uninstalled copy must be drained")
}

func TestPrivatePurgeFencesRawFileChanges(t *testing.T) {
	th, backend := setupManagedUpload(t)
	owner, _, proof := deletionProof(t, th)
	a := &model.FileInfo{Id: model.NewId(), CreatorId: owner.Id, Name: "legacy.txt", Path: "fixture/" + model.NewId(), Size: 3}
	_, err := th.Server.Store().FileInfo().Save(th.Context, a)
	require.NoError(t, err)
	_, err = backend.WriteFile(strings.NewReader("abc"), a.Path)
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, backend.RemoveFile(a.Path)) })
	job, err := th.App.acceptAccountDeletion(th.Context, proof, strings.Repeat("3", 64))
	require.NoError(t, err)
	d := th.Server.Store().AccountDeletion()
	claim, err := d.Claim(th.Context, job.Lease.JobID, model.NewId(), time.Minute)
	require.NoError(t, err)
	for _, spelling := range []string{"/" + a.Path, "../files/" + a.Path} {
		b := *a
		b.Id = model.NewId()
		b.CreatorId = th.BasicUser.Id
		b.Path = spelling
		_, writeErr := th.Server.Store().FileInfo().Save(th.Context, &b)
		require.Error(t, writeErr)
	}
	_, err = d.PrepareFilePurge(th.Context, claim.Lease, fileFixtureNamespace(t, backend), fileFixtureNamespace(t, backend))
	require.NoError(t, err)
	errs := th.App.RemoveFilesFromFileStore(th.Context, []*model.FileInfo{a})
	require.NotEmpty(t, errs)
	b := *a
	b.Id, b.CreatorId = model.NewId(), th.BasicUser.Id
	_, err = th.Server.Store().FileInfo().Save(th.Context, &b)
	require.Error(t, err, "generic save cannot add references after a purge decision")
	_, err = th.Server.Store().FileInfo().PermanentDeleteByUser(th.Context, owner.Id)
	require.Error(t, err)
	require.Error(t, th.Server.Store().FileInfo().PermanentDelete(th.Context, a.Id))
	data, err := backend.ReadFile(a.Path)
	require.NoError(t, err)
	require.Equal(t, "abc", string(data))
}

func TestPrivatePurgeCapturesLegacyPostFiles(t *testing.T) {
	th, backend := setupManagedUpload(t)
	user, _, proof := deletionProof(t, th)
	post := &model.Post{Id: model.NewId(), ChannelId: th.BasicChannel.Id}
	dm, appErr := th.App.GetOrCreateDirectChannel(th.Context, user.Id, th.BasicUser2.Id)
	require.Nil(t, appErr)
	dmPost := &model.Post{Id: model.NewId(), ChannelId: dm.Id}
	oldID := model.NewId()
	name := "old+image.png"
	raw := "/" + post.ChannelId + "/" + user.Id + "/" + oldID + "/" + name
	_, err := th.SQLStore.GetMaster().Exec("INSERT INTO posts(id,userid,filenames,channelid) VALUES($1,$2,$3,$4)", post.Id, user.Id, fmt.Sprintf("[%q]", raw), post.ChannelId)
	require.NoError(t, err)
	base := "teams/" + th.BasicTeam.Id + "/channels/" + post.ChannelId + "/users/" + user.Id + "/" + oldID + "/old image"
	dmName := "/" + dm.Id + "/" + user.Id + "/" + oldID + "/archive.txt"
	_, err = th.SQLStore.GetMaster().Exec("INSERT INTO posts(id,userid,filenames,channelid) VALUES($1,$2,$3,$4)", dmPost.Id, user.Id, fmt.Sprintf("[%q]", dmName), dm.Id)
	require.NoError(t, err)
	lostTeam := model.NewId()
	dmKey := "teams/" + lostTeam + "/channels/" + dm.Id + "/users/" + user.Id + "/" + oldID + "/archive.txt"
	_, err = backend.WriteFile(strings.NewReader("dm"), dmKey)
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, backend.RemoveFile(dmKey)) })
	for _, suffix := range []string{".png", "_preview.png", "_thumb.png"} {
		key := base + suffix
		_, err = backend.WriteFile(strings.NewReader("legacy"), key)
		require.NoError(t, err)
		t.Cleanup(func() { require.NoError(t, backend.RemoveFile(key)) })
	}
	job, err := th.App.acceptAccountDeletion(th.Context, proof, strings.Repeat("4", 64))
	require.NoError(t, err)
	claim, err := th.Server.Store().AccountDeletion().Claim(th.Context, job.Lease.JobID, model.NewId(), time.Minute)
	require.NoError(t, err)
	done := false
	for i := 0; i < 14 && !done; i++ {
		done, err = th.App.purgeAccountFiles(th.Context, claim.Lease, fileFixtureNamespace(t, backend))
		require.NoError(t, err)
	}
	exists, err := backend.FileExists(dmKey)
	require.NoError(t, err)
	require.False(t, exists, "DM legacy file under historical team survived")
	require.True(t, done)
	for _, suffix := range []string{".png", "_preview.png", "_thumb.png"} {
		ok, err := backend.FileExists(base + suffix)
		require.NoError(t, err)
		require.False(t, ok, "legacy post key survived")
	}
}

func TestPrivatePurgeInventoryExceedsTenThousandFiles(t *testing.T) {
	th, backend := setupManagedUpload(t)
	user, _, proof := deletionProof(t, th)
	_, err := th.SQLStore.GetMaster().Exec(`INSERT INTO fileinfo(id,creatorid,path,createat,updateat,deleteat) SELECT substr(md5(g::text||$1),1,26),$1,'fixture/'||g,1,1,0 FROM generate_series(1,10021) g`, user.Id)
	require.NoError(t, err)
	job, err := th.App.acceptAccountDeletion(th.Context, proof, strings.Repeat("5", 64))
	require.NoError(t, err)
	d := th.Server.Store().AccountDeletion()
	claim, err := d.Claim(th.Context, job.Lease.JobID, model.NewId(), 20*time.Minute)
	require.NoError(t, err)
	_, err = d.PrepareFilePurge(th.Context, claim.Lease, fileFixtureNamespace(t, backend), model.AccountFileNamespace{})
	require.Error(t, err)
	_, err = d.PrepareFilePurge(th.Context, claim.Lease, fileFixtureNamespace(t, backend), fileFixtureNamespace(t, backend))
	require.NoError(t, err)
	var count int
	require.NoError(t, th.SQLStore.GetMaster().Get(&count, "SELECT count(DISTINCT resourceid) FROM accountdeletionfileitems WHERE jobid=$1 AND slot='original'", job.Lease.JobID))
	require.Equal(t, 10021, count)
	require.Error(t, d.FinishFilePurge(th.Context, claim.Lease, backend.ManagedStorageID()))
	// Neither the journal nor the object store can use one listing page as
	// the completion boundary. Include real bytes at opposite ends.
	for _, n := range []int{1, 10021} {
		key := fmt.Sprint("fixture/", n)
		_, err := backend.WriteFile(strings.NewReader("x"), key)
		require.NoError(t, err)
		t.Cleanup(func() { require.NoError(t, backend.RemoveFile(key)) })
	}
	done := false
	for i := 0; i < 10025 && !done; i++ {
		done, err = th.App.purgeAccountFiles(th.Context, claim.Lease, fileFixtureNamespace(t, backend))
		require.NoError(t, err)
	}
	require.True(t, done)
	require.NoError(t, th.SQLStore.GetMaster().Get(&count, "SELECT count(*) FROM accountdeletionfileitems WHERE jobid=$1 AND done AND slot='original'", job.Lease.JobID))
	require.Equal(t, 10021, count)
	for _, n := range []int{1, 10021} {
		exists, err := backend.FileExists(fmt.Sprint("fixture/", n))
		require.NoError(t, err)
		require.False(t, exists)
	}
}

func TestPrivatePurgeOriginalDirectionAndConcurrentAccounts(t *testing.T) {
	for _, both := range []bool{false, true} {
		t.Run(fmt.Sprintf("both-%t", both), func(t *testing.T) {
			th, backend := setupManagedUpload(t)
			a, _, proofA := deletionProof(t, th)
			b, _, proofB := deletionProof(t, th)
			original := &model.FileInfo{Id: model.NewId(), CreatorId: b.Id, Name: "bytes.bin", Size: 4}
			key := "20261130/teams/" + th.BasicTeam.Id + "/channels/" + th.BasicChannel.Id + "/users/" + b.Id + "/" + original.Id + "/bytes.bin"
			original.Path = key
			copy := *original
			copy.Id, copy.CreatorId = model.NewId(), a.Id
			for _, f := range []*model.FileInfo{original, &copy} {
				_, err := th.Server.Store().FileInfo().Save(th.Context, f)
				require.NoError(t, err)
			}
			_, err := backend.WriteFile(strings.NewReader("data"), key)
			require.NoError(t, err)
			t.Cleanup(func() { require.NoError(t, backend.RemoveFile(key)) })
			proofs := []model.AccountDeletionAuthorization{proofA}
			if both {
				proofs = append(proofs, proofB)
			}
			var leases []model.AccountDeletionLease
			for i, proof := range proofs {
				job, err := th.App.acceptAccountDeletion(th.Context, proof, strings.Repeat(fmt.Sprint(i+6), 64))
				require.NoError(t, err)
				claim, err := th.Server.Store().AccountDeletion().Claim(th.Context, job.Lease.JobID, model.NewId(), time.Minute)
				require.NoError(t, err)
				leases = append(leases, claim.Lease)
			}
			results := make(chan error, len(leases))
			for _, l := range leases {
				go func() {
					for i := 0; i < 15; i++ {
						done, err := th.App.purgeAccountFiles(th.Context, l, fileFixtureNamespace(t, backend))
						if err != nil || done {
							results <- err
							return
						}
					}
					results <- errors.New("file phase did not finish")
				}()
			}
			for range leases {
				select {
				case err := <-results:
					require.NoError(t, err)
				case <-time.After(15 * time.Second):
					t.Fatal("overlapping claims did not finish")
				}
			}
			exists, err := backend.FileExists(key)
			require.NoError(t, err)
			require.Equal(t, !both, exists)
			if !both {
				info, err := th.Server.Store().FileInfo().GetFromMaster(original.Id)
				require.NoError(t, err)
				require.Equal(t, key, info.Path)
			}
		})
	}
}

func TestPrivatePurgeDrainsSourceAndActor(t *testing.T) {
	th, backend := setupManagedUpload(t)
	a, _, proof := deletionProof(t, th)
	d := th.Server.Store().AccountDeletion()
	var ops []*model.AccountFileWrite
	for _, role := range []string{"sourceownerid", "actorid"} {
		op, err := accountfilewrite.New(th.Server.Store().AccountFileWrite(), backend).Write(th.Context, &model.FileInfo{Id: model.NewId(), CreatorId: th.BasicUser.Id}, strings.NewReader("unfinished"), 10, 5<<20)
		require.NoError(t, err)
		_, err = th.SQLStore.GetMaster().Exec("UPDATE accountfilewrites SET "+role+"=$2 WHERE id=$1", op.ID, a.Id)
		require.NoError(t, err)
		ops = append(ops, op)
		t.Cleanup(func() { require.NoError(t, backend.RemoveFile(op.Key)) })
	}
	job, err := th.App.acceptAccountDeletion(th.Context, proof, strings.Repeat("8", 64))
	require.NoError(t, err)
	claim, err := d.Claim(th.Context, job.Lease.JobID, model.NewId(), time.Minute)
	require.NoError(t, err)
	done := false
	for i := 0; i < 15 && !done; i++ {
		done, err = th.App.purgeAccountFiles(th.Context, claim.Lease, fileFixtureNamespace(t, backend))
		require.NoError(t, err)
	}
	require.True(t, done)
	for _, op := range ops {
		object, err := backend.StatManaged(t.Context(), op.ID)
		require.NoError(t, err)
		require.Nil(t, object)
	}
}

func TestOrdinaryPayloadRemovalBeforeAccept(t *testing.T) {
	th, backend := setupManagedUpload(t)
	a, _, proof := deletionProof(t, th)
	f := &model.FileInfo{Id: model.NewId(), CreatorId: a.Id, Name: "temporary.bin", Path: "fixture/" + model.NewId(), Size: 1}
	_, err := th.Server.Store().FileInfo().Save(th.Context, f)
	require.NoError(t, err)
	_, err = backend.WriteFile(strings.NewReader("a"), f.Path)
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, backend.RemoveFile(f.Path)) })
	entered, release := make(chan struct{}), make(chan struct{})
	finished := make(chan error, 1)
	go func() {
		finished <- th.Server.Store().AccountDeletion().RemoveFilePayloads(th.Context, []*model.FileInfo{f}, model.AccountFileNamespace{StorageID: backend.ManagedStorageID(), Prefix: backend.prefix}, func(key string, _ *int64) error {
			close(entered)
			<-release
			return backend.RemoveFile(key)
		})
	}()
	<-entered
	accepted := make(chan error, 1)
	go func() {
		_, err := th.App.acceptAccountDeletion(th.Context, proof, strings.Repeat("a", 64))
		accepted <- err
	}()
	// The admission transaction has committed, so Accept can proceed while the
	// remote request is in flight. Its obligation must survive the successful reply.
	require.NoError(t, <-accepted)
	var decided bool
	require.NoError(t, th.SQLStore.GetMaster().Get(&decided, "SELECT deletedecided FROM accountlegacyuploadpaths WHERE storageid=$1 AND objectkey=$2", backend.ManagedStorageID(), f.Path))
	require.True(t, decided)
	close(release)
	require.NoError(t, <-finished)
	require.NoError(t, th.SQLStore.GetMaster().Get(&decided, "SELECT deletedecided FROM accountlegacyuploadpaths WHERE storageid=$1 AND objectkey=$2", backend.ManagedStorageID(), f.Path))
	exists, err := backend.FileExists(f.Path)
	require.NoError(t, err)
	require.False(t, exists)
}

func TestPrivatePurgePreservesOtherLegacyPostOnlyFile(t *testing.T) {
	th, b := setupManagedUpload(t)
	owner, _, proof := deletionProof(t, th)
	other := th.BasicUser2.Id
	old := model.NewId()
	remote := "teams/" + th.BasicTeam.Id + "/channels/" + th.BasicChannel.Id + "/users/" + other + "/" + old + "/shared.txt"
	ref := &model.FileInfo{Id: model.NewId(), CreatorId: owner.Id, Path: remote, Name: "shared.txt", Size: 3}
	_, err := th.Server.Store().FileInfo().Save(th.Context, ref)
	require.NoError(t, err)
	_, err = b.WriteFile(strings.NewReader("abc"), remote)
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, b.RemoveFile(remote)) })
	name := "/" + th.BasicChannel.Id + "/" + other + "/" + old + "/shared.txt"
	_, err = th.SQLStore.GetMaster().Exec("INSERT INTO posts(id,userid,channelid,filenames) VALUES($1,$2,$3,$4)", model.NewId(), other, th.BasicChannel.Id, fmt.Sprintf("[%q]", name))
	require.NoError(t, err)
	job, err := th.App.acceptAccountDeletion(th.Context, proof, strings.Repeat("d", 64))
	require.NoError(t, err)
	claim, err := th.Server.Store().AccountDeletion().Claim(th.Context, job.Lease.JobID, model.NewId(), time.Minute)
	require.NoError(t, err)
	done := false
	for i := 0; i < 12 && !done; i++ {
		done, err = th.App.purgeAccountFiles(th.Context, claim.Lease, fileFixtureNamespace(t, b))
		require.NoError(t, err)
	}
	require.True(t, done)
	data, err := b.ReadFile(remote)
	require.NoError(t, err, "other user's unmigrated download must remain readable")
	require.Equal(t, "abc", string(data))
}

func TestPrivatePurgeArchiveReportAndPrefixes(t *testing.T) {
	th, b := setupManagedUpload(t)
	a, _, proof := deletionProof(t, th)
	var keys []string
	write := func(key string) {
		_, err := b.WriteFile(strings.NewReader("raw"), key)
		require.NoError(t, err)
		keys = append(keys, key)
	}
	us, appErr := th.App.CreateUploadSession(th.Context, &model.UploadSession{Id: model.NewId(), Type: model.UploadTypeImport, UserId: a.Id, Filename: "archive.zip", FileSize: 4})
	require.Nil(t, appErr)
	info, appErr := th.App.UploadData(th.Context, us, strings.NewReader("data"))
	require.Nil(t, appErr)
	keys = append(keys, info.Path)
	legacy, appErr := th.App.CreateUploadSession(th.Context, &model.UploadSession{Id: model.NewId(), Type: model.UploadTypeImport, UserId: a.Id, Filename: "partial.zip", FileSize: 20})
	require.Nil(t, appErr)
	for _, suffix := range []string{"", ".tmp", ".tmp.part", ".part"} {
		write(legacy.Path + suffix)
	}
	previous := "fixture/" + model.NewId()
	_, err := th.SQLStore.GetMaster().Exec("INSERT INTO accountlegacyuploadpaths(storageid,ownerid,objectkey) VALUES($1,$2,$3)", b.ManagedStorageID(), a.Id, previous)
	require.NoError(t, err)
	write(previous)
	job, err := th.Server.Store().Job().Save(&model.Job{Id: model.NewId(), Type: model.JobTypeExportUsersToCSV, CreateAt: model.GetMillis(), Status: model.JobStatusInProgress, Data: model.StringMap{"requesting_user_id": a.Id, "date_range": "all", "file_count": "2"}})
	require.NoError(t, err)
	report := makeCompiledFilePath(job.Id, "csv")
	write(report)
	write(makeFilePath(job.Id, 0, "csv"))
	write(makeFilePath(job.Id, 1, "csv"))
	require.Nil(t, th.App.writeReportPart(job.Id, -1, strings.NewReader("csv"), 3, report))
	linked, err := th.Server.Store().AccountFileWrite().ReportPart(th.Context, job.Id, -1)
	require.NoError(t, err)
	keys = append(keys, linked.Key)
	write(getProfileImagePath(a.Id))
	var pngData bytes.Buffer
	require.NoError(t, png.Encode(&pngData, createDummyImage()))
	require.Nil(t, th.App.SetProfileImageFromFile(th.Context, a.Id, bytes.NewReader(pngData.Bytes())))
	pointer, err := th.Server.Store().AccountFileWrite().ProfilePointer(th.Context, a.Id)
	require.NoError(t, err)
	keys = append(keys, "managed-files/"+pointer)
	archived := &model.FileInfo{Id: model.NewId(), CreatorId: a.Id, Name: "deleted.txt", Path: "fixture/" + model.NewId(), Size: 3, DeleteAt: 1, Content: "extracted"}
	_, err = th.Server.Store().FileInfo().Save(th.Context, archived)
	require.NoError(t, err)
	write(archived.Path)
	t.Cleanup(func() {
		for _, key := range keys {
			require.NoError(t, b.RemoveFile(key))
		}
	})
	request, err := th.App.acceptAccountDeletion(th.Context, proof, strings.Repeat("e", 64))
	require.NoError(t, err)
	d := th.Server.Store().AccountDeletion()
	claim, err := d.Claim(th.Context, request.Lease.JobID, model.NewId(), time.Minute)
	require.NoError(t, err)
	done := false
	for i := 0; i < 65 && !done; i++ {
		done, err = th.App.purgeAccountFiles(th.Context, claim.Lease, fileFixtureNamespace(t, b))
		require.NoError(t, err)
	}
	require.True(t, done)
	for _, key := range keys {
		exists, err := b.FileExists(key)
		require.NoError(t, err)
		require.False(t, exists)
	}
	var retained bool
	require.NoError(t, th.SQLStore.GetMaster().Get(&retained, "SELECT EXISTS(SELECT FROM fileinfo WHERE id=$1 AND content='extracted') AND EXISTS(SELECT FROM fileinfo WHERE id=$2 AND importuploadid=$3)", archived.Id, info.Id, us.Id))
	require.True(t, retained)
	receipt, err := d.LookupReceipt(th.Context, strings.Repeat("e", 64))
	require.NoError(t, err)
	require.NotEqual(t, model.AccountDeletionCompleted, receipt.Status)
}

type losePurgeReply struct {
	store.AccountDeletionStore
	key                                               string
	copyCommitted, deleteApplied, checkpointCommitted bool
}

func (s *losePurgeReply) RepairFileWrite(r request.CTX, l model.AccountDeletionLease, item model.AccountFilePurgeItem, a model.AccountFileAlias, id, step, upload string, parts []model.AccountFilePart) (*model.AccountFileWrite, error) {
	op, err := s.AccountDeletionStore.RepairFileWrite(r, l, item, a, id, step, upload, parts)
	if step == "commit" && err == nil && !s.copyCommitted {
		s.copyCommitted = true
		return nil, io.ErrUnexpectedEOF
	}
	return op, err
}
func (s *losePurgeReply) FinishFilePurgeItem(r request.CTX, l model.AccountDeletionLease, item model.AccountFilePurgeItem, retained bool) error {
	if item.ObjectKey == s.key && !s.deleteApplied {
		s.deleteApplied = true
		return io.ErrUnexpectedEOF
	}
	err := s.AccountDeletionStore.FinishFilePurgeItem(r, l, item, retained)
	if item.ObjectKey == s.key && err == nil && !s.checkpointCommitted {
		s.checkpointCommitted = true
		return io.ErrUnexpectedEOF
	}
	return err
}
func TestPrivatePurgeLostReplies(t *testing.T) {
	adapter := new(losePurgeReply)
	th, b := setupManagedUploadWithStore(t, func(base store.Store) store.Store {
		adapter.AccountDeletionStore = base.AccountDeletion()
		return deletionStoreOverride{Store: base, deletions: adapter}
	})
	a, _, proof := deletionProof(t, th)
	source := &model.FileInfo{Id: model.NewId(), CreatorId: a.Id, Name: "sample.dat", Path: "fixture/" + model.NewId(), Size: 3}
	holder := *source
	holder.Id, holder.CreatorId = model.NewId(), th.BasicUser2.Id
	adapter.key = source.Path
	for _, f := range []*model.FileInfo{source, &holder} {
		_, err := th.Server.Store().FileInfo().Save(th.Context, f)
		require.NoError(t, err)
	}
	_, err := b.WriteFile(strings.NewReader("abc"), source.Path)
	require.NoError(t, err)
	t.Cleanup(func() {
		require.NoError(t, b.RemoveFile(source.Path))
		f, err := th.Server.Store().FileInfo().GetFromMaster(holder.Id)
		if err == nil {
			require.NoError(t, b.RemoveFile(f.Path))
		}
	})
	job, err := th.App.acceptAccountDeletion(th.Context, proof, strings.Repeat("f", 64))
	require.NoError(t, err)
	claim, err := adapter.Claim(th.Context, job.Lease.JobID, model.NewId(), time.Minute)
	require.NoError(t, err)
	done := false
	for i := 0; i < 30 && !done; i++ {
		done, err = th.App.purgeAccountFiles(th.Context, claim.Lease, fileFixtureNamespace(t, b))
		if !errors.Is(err, io.ErrUnexpectedEOF) {
			require.NoError(t, err)
		}
	}
	require.True(t, done && adapter.copyCommitted && adapter.deleteApplied && adapter.checkpointCommitted)
	f, err := th.Server.Store().FileInfo().GetFromMaster(holder.Id)
	require.NoError(t, err)
	data, err := b.ReadFile(f.Path)
	require.NoError(t, err)
	require.Equal(t, "abc", string(data))
	exists, err := b.FileExists(source.Path)
	require.NoError(t, err)
	require.False(t, exists)
}

func TestPrivatePurgeInvalidatesPendingCopySnapshot(t *testing.T) {
	th, backend, gate := setupManagedCheckpoint(t)
	a, _, proof := deletionProof(t, th)
	main := &model.FileInfo{Id: model.NewId(), CreatorId: a.Id, Name: "photo.txt", Path: "fixture/" + model.NewId(), Size: 3, ChannelId: th.BasicChannel.Id}
	b := *main
	b.Id, b.CreatorId = model.NewId(), th.BasicUser.Id
	for _, f := range []*model.FileInfo{main, &b} {
		_, err := th.Server.Store().FileInfo().Save(th.Context, f)
		require.NoError(t, err)
	}
	_, err := backend.WriteFile(strings.NewReader("abc"), main.Path)
	require.NoError(t, err)
	t.Cleanup(func() {
		require.NoError(t, backend.RemoveFile(main.Path))
		f, err := th.Server.Store().FileInfo().GetFromMaster(b.Id)
		if err == nil {
			require.NoError(t, backend.RemoveFile(f.Path))
		}
	})
	job, err := th.App.acceptAccountDeletion(th.Context, proof, strings.Repeat("c", 64))
	require.NoError(t, err)
	d := th.Server.Store().AccountDeletion()
	claim, err := d.Claim(th.Context, job.Lease.JobID, model.NewId(), time.Minute)
	require.NoError(t, err)
	var pendingID string
	gate.beforeSet = func(op *model.AccountFileWrite, dst, src *model.FileInfo) {
		require.Equal(t, b.Id, src.Id)
		require.Equal(t, b.CreatorId, op.SourceOwnerID)
		pendingID = dst.Id
		t.Cleanup(func() { require.NoError(t, backend.RemoveFile(op.Key)) })
		for i := 0; i < 12; i++ {
			_, err := th.App.purgeAccountFiles(th.Context, claim.Lease, fileFixtureNamespace(t, backend))
			require.NoError(t, err)
			changed, err := th.Server.Store().FileInfo().GetFromMaster(b.Id)
			require.NoError(t, err)
			if changed.Path != b.Path {
				return
			}
		}
		t.Fatal("alias was not rebound")
	}
	actor := th.BasicUser
	_, appErr := th.App.CopyFileInfos(th.Context.WithSession(&model.Session{UserId: actor.Id, Roles: actor.Roles}), actor.Id, []string{b.Id})
	require.NotNil(t, appErr)
	require.NotEmpty(t, pendingID)
	_, err = th.Server.Store().FileInfo().GetFromMaster(pendingID)
	require.Error(t, err)
}

func TestPrivatePurgeExactLegacyMultipart(t *testing.T) {
	th, b := setupManagedUpload(t)
	a, _, proof := deletionProof(t, th)
	f := &model.FileInfo{Id: model.NewId(), CreatorId: a.Id, Path: "fixture/" + model.NewId(), Name: "part.bin", Size: 4}
	_, err := th.Server.Store().FileInfo().Save(th.Context, f)
	require.NoError(t, err)
	physical := b.prefix + "/" + f.Path
	other := physical + "-other"
	var uploads []string
	for _, key := range []string{physical, other} {
		id, err := b.core.NewMultipartUpload(t.Context(), b.bucket, key, s3.PutObjectOptions{})
		require.NoError(t, err)
		_, err = b.core.PutObjectPart(t.Context(), b.bucket, key, id, 1, strings.NewReader("body"), 4, s3.PutObjectPartOptions{})
		require.NoError(t, err)
		uploads = append(uploads, id)
		t.Cleanup(func() { _ = b.core.AbortMultipartUpload(context.Background(), b.bucket, key, id) })
	}
	job, err := th.App.acceptAccountDeletion(th.Context, proof, strings.Repeat("0", 64))
	require.NoError(t, err)
	d := th.Server.Store().AccountDeletion()
	claim, err := d.Claim(th.Context, job.Lease.JobID, model.NewId(), time.Minute)
	require.NoError(t, err)
	done := false
	for i := 0; i < 12 && !done; i++ {
		done, err = th.App.purgeAccountFiles(th.Context, claim.Lease, fileFixtureNamespace(t, b))
		require.NoError(t, err)
	}
	require.True(t, done)
	_, err = b.core.ListObjectParts(t.Context(), b.bucket, physical, uploads[0], 0, 5)
	require.Equal(t, "NoSuchUpload", s3.ToErrorResponse(err).Code)
	left, err := b.core.ListObjectParts(t.Context(), b.bucket, other, uploads[1], 0, 5)
	require.NoError(t, err)
	require.Len(t, left.ObjectParts, 1)
}

func TestPrivatePurgeRejectsUnprovenIdentity(t *testing.T) {
	th, b := setupManagedUpload(t)
	a, _, proof := deletionProof(t, th)
	info, appErr := th.App.UploadFileX(th.Context, th.BasicChannel.Id, "payload.txt", strings.NewReader("sample"), UploadFileSetUserId(a.Id), UploadFileSetTimestamp(time.Now()), UploadFileSetExtractContent(false))
	require.Nil(t, appErr)
	t.Cleanup(func() { require.NoError(t, b.RemoveFile(info.Path)) })
	job, err := th.App.acceptAccountDeletion(th.Context, proof, strings.Repeat("8", 64))
	require.NoError(t, err)
	d := th.Server.Store().AccountDeletion()
	claim, err := d.Claim(th.Context, job.Lease.JobID, model.NewId(), time.Minute)
	require.NoError(t, err)
	_, err = th.SQLStore.GetMaster().Exec("UPDATE fileinfo SET storageid=$2 WHERE id=$1", info.Id, strings.Repeat("0", 64))
	require.NoError(t, err)
	done, err := th.App.purgeAccountFiles(th.Context, claim.Lease, fileFixtureNamespace(t, b))
	require.Error(t, err)
	require.False(t, done)
	_, err = th.SQLStore.GetMaster().Exec("UPDATE fileinfo SET storageid=$2 WHERE id=$1", info.Id, b.ManagedStorageID())
	require.NoError(t, err)
	_, err = d.PrepareFilePurge(th.Context, claim.Lease, fileFixtureNamespace(t, b), fileFixtureNamespace(t, b))
	require.NoError(t, err)
	_, wrongPrefix := d.PrepareFilePurge(th.Context, claim.Lease, model.AccountFileNamespace{StorageID: b.ManagedStorageID(), Prefix: "different"}, model.AccountFileNamespace{StorageID: b.ManagedStorageID(), Prefix: "different"})
	require.Error(t, wrongPrefix)
	_, err = d.PrepareFilePurge(th.Context, claim.Lease, model.AccountFileNamespace{StorageID: strings.Repeat("1", 64), Prefix: "files"}, model.AccountFileNamespace{StorageID: strings.Repeat("1", 64), Prefix: "files"})
	require.Error(t, err)
	_, err = b.WriteFile(strings.NewReader("sample"), info.Path)
	require.NoError(t, err)
	for i := 0; i < 6 && err == nil; i++ {
		done, err = th.App.purgeAccountFiles(th.Context, claim.Lease, fileFixtureNamespace(t, b))
	}
	require.Error(t, err, "same size with unrelated nonce must not authorize deletion")
	require.False(t, done)
	data, err := b.ReadFile(info.Path)
	require.NoError(t, err)
	require.Equal(t, "sample", string(data))
}

type attachDuringFileRemoval struct {
	store.FileInfoStore
	postID string
	attach func()
}

func (s *attachDuringFileRemoval) GetForPost(id string, primary, deleted, cache bool) ([]*model.FileInfo, error) {
	files, err := s.FileInfoStore.GetForPost(id, primary, deleted, cache)
	if err == nil && id == s.postID && s.attach != nil {
		attach := s.attach
		s.attach = nil
		attach()
	}
	return files, err
}

type attachmentStoreOverride struct {
	store.Store
	files store.FileInfoStore
}

func (s attachmentStoreOverride) FileInfo() store.FileInfoStore { return s.files }

func TestManagedPostFileRemovalChecksOriginalSet(t *testing.T) {
	gate := new(attachDuringFileRemoval)
	th, b := setupManagedUploadWithStore(t, func(base store.Store) store.Store {
		gate.FileInfoStore = base.FileInfo()
		return attachmentStoreOverride{Store: base, files: gate}
	})
	post := th.CreatePost(t, th.BasicChannel)
	gate.postID = post.Id
	first := &model.FileInfo{Id: model.NewId(), Name: "first.txt", Path: "fixture/" + model.NewId(), Size: 1, CreatorId: th.BasicUser.Id, PostId: post.Id, ChannelId: post.ChannelId}
	late := *first
	late.Id, late.Path, late.CreatorId = model.NewId(), "fixture/"+model.NewId(), th.BasicUser2.Id
	for _, f := range []*model.FileInfo{first, &late} {
		_, err := b.WriteFile(strings.NewReader("x"), f.Path)
		require.NoError(t, err)
		t.Cleanup(func() { require.NoError(t, b.RemoveFile(f.Path)) })
	}
	_, err := gate.FileInfoStore.Save(th.Context, first)
	require.NoError(t, err)
	gate.attach = func() { _, err := gate.FileInfoStore.Save(th.Context, &late); require.NoError(t, err) }
	require.NotNil(t, th.App.PermanentDeleteFilesByPost(th.Context, post.Id, nil), "a new attachment appeared after the file list was observed")
	saved, err := gate.FileInfoStore.GetFromMaster(late.Id)
	require.NoError(t, err)
	data, err := b.ReadFile(saved.Path)
	require.NoError(t, err)
	require.Equal(t, "x", string(data))
	data, err = b.ReadFile(first.Path)
	require.NoError(t, err)
	require.Equal(t, "x", string(data))
	require.Nil(t, th.App.PermanentDeleteFilesByPost(th.Context, post.Id, nil))
	_, err = gate.FileInfoStore.GetFromMaster(late.Id)
	require.Error(t, err)
	exists, err := b.FileExists(late.Path)
	require.NoError(t, err)
	require.False(t, exists)
}

func TestPrivatePurgeSealedCompletionReplyLost(t *testing.T) {
	th, b := setupManagedUpload(t)
	a, _, proof := deletionProof(t, th)
	j := th.Server.Store().AccountFileWrite()
	op, err := j.Reserve(th.Context, a.Id, model.NewId(), b.ManagedStorageID())
	require.NoError(t, err)
	upload, err := b.BeginManaged(t.Context(), op.ID, "application/octet-stream")
	require.NoError(t, err)
	t.Cleanup(func() {
		_ = b.AbortManaged(context.Background(), op.ID, upload)
		require.NoError(t, b.RemoveFile(op.Key))
	})
	require.NoError(t, j.Bind(th.Context, op, upload))
	part, err := b.PutManagedPart(t.Context(), op.ID, upload, 1, []byte("sealed"))
	require.NoError(t, err)
	parts := []model.AccountFilePart{part}
	require.NoError(t, j.Seal(th.Context, op, "", parts))
	require.NoError(t, b.CompleteManaged(t.Context(), op.ID, upload, parts))
	before, err := j.Get(th.Context, op.ID)
	require.NoError(t, err)
	require.Equal(t, model.FileWriteSealed, before.State)
	require.Equal(t, parts, before.Parts)
	object, err := b.StatManaged(t.Context(), op.ID)
	require.NoError(t, err)
	require.Equal(t, op.ID, object.Nonce)
	require.EqualValues(t, 6, object.Size)
	job, err := th.App.acceptAccountDeletion(th.Context, proof, strings.Repeat("1", 64))
	require.NoError(t, err)
	d := th.Server.Store().AccountDeletion()
	claim, err := d.Claim(th.Context, job.Lease.JobID, model.NewId(), time.Minute)
	require.NoError(t, err)
	done := false
	for i := 0; i < 12 && !done; i++ {
		done, err = th.App.purgeAccountFiles(th.Context, claim.Lease, fileFixtureNamespace(t, b))
		require.NoError(t, err)
	}
	require.True(t, done)
	object, err = b.StatManaged(t.Context(), op.ID)
	require.NoError(t, err)
	require.Nil(t, object)
	_, err = j.Get(th.Context, op.ID)
	require.ErrorIs(t, err, sql.ErrNoRows)
}

func TestFileRetirementGuards(t *testing.T) {
	th, b := setupManagedUpload(t)
	_, ns, err := th.App.rawFileNamespace()
	require.NoError(t, err)
	fi := th.Server.Store().FileInfo()
	persistPost := func(t *testing.T, channelID string) *model.Post {
		t.Helper()
		p := &model.Post{Id: model.NewId(), ChannelId: channelID, UserId: th.BasicUser.Id}
		_, e := th.SQLStore.GetMaster().Exec("INSERT INTO posts(id,channelid,userid) VALUES($1,$2,$3)", p.Id, p.ChannelId, p.UserId)
		require.NoError(t, e)
		return p
	}

	t.Run("fixed profile remains downloadable", func(t *testing.T) {
		post := persistPost(t, th.BasicChannel.Id)
		k := getProfileImagePath(th.BasicUser2.Id)
		_, err := b.WriteFile(strings.NewReader("profile"), k)
		require.NoError(t, err)
		t.Cleanup(func() { require.NoError(t, b.RemoveFile(k)) })
		f := &model.FileInfo{Id: model.NewId(), CreatorId: th.BasicUser.Id, PostId: post.Id, ChannelId: post.ChannelId, Name: "p", Path: k, Size: 7}
		_, err = fi.Save(th.Context, f)
		require.NoError(t, err)
		require.Nil(t, th.App.PermanentDeleteFilesByPost(th.Context, post.Id, nil))
		data, err := b.ReadFile(k)
		require.NoError(t, err)
		require.Equal(t, "profile", string(data))
	})
	t.Run("read only DM keeps first attachment", func(t *testing.T) {
		dm, appErr := th.App.GetOrCreateDirectChannel(th.Context, th.BasicUser.Id, th.BasicUser2.Id)
		require.Nil(t, appErr)
		post := persistPost(t, dm.Id)
		f := &model.FileInfo{Id: model.NewId(), CreatorId: th.BasicUser2.Id, PostId: post.Id, ChannelId: dm.Id, Name: "p", Path: "fixture/" + model.NewId(), Size: 1}
		_, err := fi.Save(th.Context, f)
		require.NoError(t, err)
		_, err = b.WriteFile(strings.NewReader("b"), f.Path)
		require.NoError(t, err)
		t.Cleanup(func() { require.NoError(t, b.RemoveFile(f.Path)) })
		_, err = th.SQLStore.GetMaster().Exec(`UPDATE channels SET props=COALESCE(props,'{}')||'{"account_deletion_read_only":true}'::jsonb WHERE id=$1`, dm.Id)
		require.NoError(t, err)
		require.NotNil(t, th.App.PermanentDeleteFilesByPost(th.Context, post.Id, nil))
		data, err := b.ReadFile(f.Path)
		require.NoError(t, err)
		require.Equal(t, "b", string(data))
	})
	t.Run("primary includes deleted and rejects a changed set", func(t *testing.T) {
		u := th.CreateUser(t)
		makeFile := func() *model.FileInfo {
			f := &model.FileInfo{Id: model.NewId(), CreatorId: u.Id, Name: "p", Path: "fixture/" + model.NewId(), Size: 1}
			_, err := fi.Save(th.Context, f)
			require.NoError(t, err)
			_, err = b.WriteFile(strings.NewReader("x"), f.Path)
			require.NoError(t, err)
			t.Cleanup(func() { require.NoError(t, b.RemoveFile(f.Path)) })
			return f
		}
		first := makeFile()
		_, err := th.SQLStore.GetMaster().Exec("UPDATE fileinfo SET deleteat=1 WHERE id=$1", first.Id)
		require.NoError(t, err)
		seen, err := fi.GetForUserRemoval(th.Context, u.Id)
		require.NoError(t, err)
		require.Len(t, seen, 1)
		require.EqualValues(t, 1, seen[0].DeleteAt)
		late := makeFile()
		require.Error(t, th.App.retireFileSnapshot(th.Context, "", u.Id, seen))
		for _, f := range []*model.FileInfo{first, late} {
			data, err := b.ReadFile(f.Path)
			require.NoError(t, err)
			require.Equal(t, "x", string(data))
		}
		seen, err = fi.GetForUserRemoval(th.Context, u.Id)
		require.NoError(t, err)
		require.NoError(t, th.App.retireFileSnapshot(th.Context, "", u.Id, seen))
		for _, f := range []*model.FileInfo{first, late} {
			exists, err := b.FileExists(f.Path)
			require.NoError(t, err)
			require.False(t, exists)
		}
	})
	t.Run("legacy scan rechecks references and owner after listing", func(t *testing.T) {
		w := th.Server.Store().AccountFileWrite()
		a, _, proof := deletionProof(t, th)
		raw := "fixture/" + model.NewId()
		_, err := b.WriteFile(strings.NewReader("old"), raw)
		require.NoError(t, err)
		t.Cleanup(func() { require.NoError(t, b.RemoveFile(raw)) })
		_, err = th.SQLStore.GetMaster().Exec("INSERT INTO accountlegacyuploadpaths(storageid,ownerid,objectkey) VALUES($1,$2,$3)", ns.StorageID, a.Id, raw)
		require.NoError(t, err)
		keys, err := w.LegacyUploadPaths(th.Context, ns, "")
		require.NoError(t, err)
		require.Contains(t, keys, raw)
		alias := &model.FileInfo{Id: model.NewId(), CreatorId: th.BasicUser2.Id, Name: "p", Path: "../files/" + raw, Size: 3}
		_, err = fi.Save(th.Context, alias)
		require.NoError(t, err)
		listed, err := w.LegacyUploadPaths(th.Context, ns, "")
		require.NoError(t, err)
		require.NotContains(t, listed, raw)
		require.NoError(t, th.App.drainRawFileKeys(th.Context, ns.StorageID, []string{raw}))
		body, err := b.ReadFile(alias.Path)
		require.NoError(t, err)
		require.Equal(t, "old", string(body))
		nextKey := "fixture/" + model.NewId()
		_, err = th.SQLStore.GetMaster().Exec("INSERT INTO accountlegacyuploadpaths(storageid,ownerid,objectkey) VALUES($1,$2,$3)", ns.StorageID, a.Id, nextKey)
		require.NoError(t, err)
		keys, err = w.LegacyUploadPaths(th.Context, ns, "")
		require.NoError(t, err)
		require.Contains(t, keys, nextKey)
		_, err = th.App.acceptAccountDeletion(th.Context, proof, strings.Repeat("c", 64))
		require.NoError(t, err)
		require.ErrorIs(t, th.App.drainRawFileKeys(th.Context, ns.StorageID, []string{nextKey}), store.ErrAccountDeletionPending)
	})
}

func TestPublishedPredecessorRetainsAlias(t *testing.T) {
	for _, ordinaryFirst := range []bool{false, true} {
		t.Run(fmt.Sprintf("ordinaryFirst=%t", ordinaryFirst), func(t *testing.T) {
			th, b := setupManagedUpload(t)
			a, _, proof := deletionProof(t, th)
			var body bytes.Buffer
			require.NoError(t, png.Encode(&body, createDummyImage()))
			require.Nil(t, th.App.SetProfileImageFromFile(th.Context, a.Id, bytes.NewReader(body.Bytes())))
			j := th.Server.Store().AccountFileWrite()
			first, err := j.ProfilePointer(th.Context, a.Id)
			require.NoError(t, err)
			key := "managed-files/" + first
			expected, err := b.ReadFile(key)
			require.NoError(t, err)
			f := &model.FileInfo{Id: model.NewId(), CreatorId: th.BasicUser2.Id, Path: "../files/" + key, Size: int64(len(expected)), Name: "p.png", MimeType: "image/png"}
			_, err = th.Server.Store().FileInfo().Save(th.Context, f)
			require.NoError(t, err)
			t.Cleanup(func() {
				_ = b.RemoveFile(key)
				fresh, e := th.Server.Store().FileInfo().GetFromMaster(f.Id)
				if e == nil {
					_ = b.RemoveFile(fresh.Path)
				}
			})
			require.Nil(t, th.App.UpdateDefaultProfileImage(th.Context, a))
			second, err := j.ProfilePointer(th.Context, a.Id)
			require.NoError(t, err)
			t.Cleanup(func() { _ = b.RemoveFile("managed-files/" + second) })
			if ordinaryFirst {
				th.App.recoverAccountFileWrites(th.Context, "")
			}
			data, err := b.ReadFile(f.Path)
			require.NoError(t, err)
			require.Equal(t, expected, data)
			job, err := th.App.acceptAccountDeletion(th.Context, proof, strings.Repeat("d", 64))
			require.NoError(t, err)
			claim, err := th.Server.Store().AccountDeletion().Claim(th.Context, job.Lease.JobID, model.NewId(), time.Minute)
			require.NoError(t, err)
			var done bool
			for i := 0; i < 20 && !done; i++ {
				done, err = th.App.purgeAccountFiles(th.Context, claim.Lease, fileFixtureNamespace(t, b))
				require.NoError(t, err)
			}
			require.True(t, done)
			fresh, err := th.Server.Store().FileInfo().GetFromMaster(f.Id)
			require.NoError(t, err)
			data, err = b.ReadFile(fresh.Path)
			require.NoError(t, err)
			require.Equal(t, expected, data)
		})
	}
}

func TestFileRetirementSurvivesDBDeadline(t *testing.T) {
	th, b := setupManagedUpload(t)
	_, ns, err := th.App.rawFileNamespace()
	require.NoError(t, err)
	key := "fixture/" + model.NewId()
	_, err = b.WriteFile(strings.NewReader("before"), key)
	require.NoError(t, err)
	t.Cleanup(func() { _ = b.RemoveFile(key) })
	_, err = th.SQLStore.GetMaster().Exec("INSERT INTO accountlegacyuploadpaths(storageid,ownerid,objectkey) VALUES($1,$2,$3)", ns.StorageID, th.BasicUser.Id, key)
	require.NoError(t, err)
	j := th.Server.Store().AccountFileWrite()
	started := make(chan struct{})
	release := make(chan struct{})
	finished := make(chan error, 1)
	go func() {
		finished <- j.RemoveLegacyUploadPath(th.Context, ns, key, func(k string, size *int64) error {
			close(started)
			<-release
			return b.PurgeAccountFile(context.Background(), k, size)
		})
	}()
	<-started
	deadline := time.Duration(*th.App.Config().SqlSettings.QueryTimeout) * time.Second
	time.Sleep(deadline + 100*time.Millisecond)
	var stable bool
	require.NoError(t, th.SQLStore.GetMaster().Get(&stable, "SELECT deletedecided FROM accountlegacyuploadpaths WHERE objectkey=$1 AND storageid=$2", key, ns.StorageID))
	require.True(t, stable)
	f := &model.FileInfo{Id: model.NewId(), CreatorId: th.BasicUser2.Id, Path: "/" + key, Size: 6, Name: "alias"}
	_, saveErr := th.Server.Store().FileInfo().Save(th.Context, f)
	close(release)
	require.NoError(t, <-finished)
	require.Error(t, saveErr)
	_, err = th.Server.Store().FileInfo().GetFromMaster(f.Id)
	require.Error(t, err)
	exists, err := b.FileExists(key)
	require.NoError(t, err)
	require.False(t, exists)
}

func TestLegacyImportRetirementOwnsEverySuffix(t *testing.T) {
	th, b := setupManagedUpload(t)
	a, _, proof := deletionProof(t, th)
	us, appErr := th.App.CreateUploadSession(th.Context, &model.UploadSession{Id: model.NewId(), Type: model.UploadTypeImport, UserId: a.Id, Filename: "in.zip", FileSize: 64})
	require.Nil(t, appErr)
	tmp := us.Path + ".tmp"
	part := tmp + ".part"
	for _, k := range []string{tmp, part} {
		_, err := b.WriteFile(strings.NewReader("old"), k)
		require.NoError(t, err)
		t.Cleanup(func() { _ = b.RemoveFile(k) })
	}
	physical := b.prefix + "/" + part
	up, err := b.core.NewMultipartUpload(t.Context(), b.bucket, physical, s3.PutObjectOptions{})
	require.NoError(t, err)
	t.Cleanup(func() { _ = b.core.AbortMultipartUpload(context.Background(), b.bucket, physical, up) })
	_, err = b.core.PutObjectPart(t.Context(), b.bucket, physical, up, 1, strings.NewReader("old"), 3, s3.PutObjectPartOptions{})
	require.NoError(t, err)
	job, err := th.App.acceptAccountDeletion(th.Context, proof, strings.Repeat("e", 64))
	require.NoError(t, err)
	th.App.UpdateConfig(func(c *model.Config) { *c.ImportSettings.RetentionDays = 1 })
	retention, err := th.Server.Store().Job().Save(&model.Job{Id: model.NewId(), Type: model.JobTypeImportDelete, CreateAt: model.GetMillis(), Status: model.JobStatusPending})
	require.NoError(t, err)
	import_delete.MakeWorker(th.Server.Jobs, expiredImportFixture{App: th.App}, th.Server.Store()).DoJob(retention)
	require.NotNil(t, th.App.RetireLegacyImportPath(tmp))
	var left int
	require.NoError(t, th.SQLStore.GetMaster().Get(&left, "SELECT count(*) FROM uploadsessions WHERE id=$1", us.Id))
	require.Equal(t, 1, left)
	claim, err := th.Server.Store().AccountDeletion().Claim(th.Context, job.Lease.JobID, model.NewId(), time.Minute)
	require.NoError(t, err)
	done := false
	for i := 0; i < 18 && !done; i++ {
		done, err = th.App.purgeAccountFiles(th.Context, claim.Lease, fileFixtureNamespace(t, b))
		require.NoError(t, err)
	}
	require.True(t, done)
	for _, k := range []string{tmp, part} {
		ok, err := b.FileExists(k)
		require.NoError(t, err)
		require.False(t, ok)
	}
	_, err = b.core.ListObjectParts(t.Context(), b.bucket, physical, up, 0, 1)
	require.Equal(t, "NoSuchUpload", s3.ToErrorResponse(err).Code)
}

func TestRetiredLegacyImportLeavesInventoryForAccept(t *testing.T) {
	th, b := setupManagedUpload(t)
	a, _, proof := deletionProof(t, th)
	us, appErr := th.App.CreateUploadSession(th.Context, &model.UploadSession{Id: model.NewId(), Type: model.UploadTypeImport, UserId: a.Id, Filename: "in.zip", FileSize: 13})
	require.Nil(t, appErr)
	_, ns, err := th.App.rawFileNamespace()
	require.NoError(t, err)
	keys, err := th.Server.Store().AccountFileWrite().RetireLegacyImport(th.Context, ns, us.Path+".tmp", us.Id)
	require.NoError(t, err)
	require.Len(t, keys, 4)
	part := us.Path + ".tmp.part"
	_, err = b.WriteFile(strings.NewReader("old"), part)
	require.NoError(t, err)
	t.Cleanup(func() { _ = b.RemoveFile(part) })
	job, err := th.App.acceptAccountDeletion(th.Context, proof, strings.Repeat("f", 64))
	require.NoError(t, err)
	claim, err := th.Server.Store().AccountDeletion().Claim(th.Context, job.Lease.JobID, model.NewId(), time.Minute)
	require.NoError(t, err)
	done := false
	for i := 0; i < 20 && !done; i++ {
		done, err = th.App.purgeAccountFiles(th.Context, claim.Lease, fileFixtureNamespace(t, b))
		require.NoError(t, err)
	}
	require.True(t, done)
	var count int
	require.NoError(t, th.SQLStore.GetMaster().Get(&count, "SELECT count(*) FROM accountdeletionfileitems WHERE jobid=$1 AND resourceid=$2 AND done", job.Lease.JobID, us.Id))
	require.Equal(t, 4, count)
	exists, err := b.FileExists(part)
	require.NoError(t, err)
	require.False(t, exists)
}

func TestLegacyFileRetirementSources(t *testing.T) {
	th, b := setupManagedUpload(t)
	_, ns, err := th.App.rawFileNamespace()
	require.NoError(t, err)
	t.Run("post metadata and bytes must still exist", func(t *testing.T) {
		postID, oldID := model.NewId(), model.NewId()
		channel, owner, team := th.BasicChannel.Id, th.BasicUser.Id, th.BasicTeam.Id
		oldName := "/" + channel + "/" + owner + "/" + oldID + "/fixture.txt"
		_, err := th.SQLStore.GetMaster().Exec("INSERT INTO posts(id,channelid,userid,filenames,deleteat,updateat,fileids,rootid,originalid,type) VALUES($1,$2,$3,$4,0,1,'[]','','','')", postID, channel, owner, fmt.Sprintf("[%q]", oldName))
		require.NoError(t, err)
		key := "teams/" + team + "/channels/" + channel + "/users/" + owner + "/" + oldID + "/fixture.txt"
		f := &model.FileInfo{CreatorId: owner, PostId: postID, ChannelId: channel, Path: key, Id: model.NewId(), Size: 1, Name: "fixture.txt"}
		files := th.Server.Store().FileInfo()
		post := &model.Post{Id: postID, ChannelId: channel, UserId: owner, Filenames: []string{oldName}}
		_, err = files.CommitLegacyPostFiles(th.Context, post, []*model.FileInfo{f}, ns, b.FileExists)
		require.Error(t, err)
		_, err = b.WriteFile(strings.NewReader("x"), key)
		require.NoError(t, err)
		t.Cleanup(func() { _ = b.RemoveFile(key) })
		_, err = files.CommitLegacyPostFiles(th.Context, post, []*model.FileInfo{f}, ns, b.FileExists)
		require.NoError(t, err)
		_, err = th.SQLStore.GetMaster().Exec("UPDATE posts SET filenames='[]' WHERE id=$1", postID)
		require.NoError(t, err)
		again := *f
		again.Id = model.NewId()
		_, err = files.CommitLegacyPostFiles(th.Context, post, []*model.FileInfo{&again}, ns, b.FileExists)
		require.Error(t, err)
	})
	t.Run("legacy admin import keeps independent file", func(t *testing.T) {
		id := model.NewId()
		name := id + "_fixture.zip"
		key := *th.App.Config().ImportSettings.Directory + "/" + name
		f := &model.FileInfo{CreatorId: th.BasicUser.Id, Path: key, Id: id, Size: 4, Name: "fixture.zip"}
		alias := *f
		alias.Id = model.NewId()
		alias.CreatorId = th.BasicUser2.Id
		alias.Path = "../files/" + key
		for _, row := range []*model.FileInfo{f, &alias} {
			_, err := th.Server.Store().FileInfo().Save(th.Context, row)
			require.NoError(t, err)
		}
		_, err := b.WriteFile(strings.NewReader("body"), key)
		require.NoError(t, err)
		t.Cleanup(func() { _ = b.RemoveFile(key) })
		_, err = th.SQLStore.GetMaster().Exec("UPDATE fileinfo SET importuploadid=$2 WHERE id=$1", f.Id, id)
		require.NoError(t, err)
		require.Nil(t, th.App.DeleteImport(name))
		body, err := b.ReadFile(alias.Path)
		require.NoError(t, err)
		require.Equal(t, "body", string(body))
		_, err = th.Server.Store().FileInfo().GetFromMaster(f.Id)
		require.Error(t, err)
	})
	t.Run("legacy report cleanup preserves an independent FI", func(t *testing.T) {
		owner := th.BasicUser.Id
		job, err := th.Server.Store().Job().Save(&model.Job{Id: model.NewId(), CreateAt: model.GetMillis(), Type: model.JobTypeExportUsersToCSV, Status: model.JobStatusInProgress, Data: model.StringMap{"requesting_user_id": owner, "file_count": "1"}})
		require.NoError(t, err)
		key := makeFilePath(job.Id, 0, "csv")
		_, err = b.WriteFile(strings.NewReader("csv"), key)
		require.NoError(t, err)
		t.Cleanup(func() { _ = b.RemoveFile(key) })
		bRef := &model.FileInfo{Id: model.NewId(), CreatorId: th.BasicUser2.Id, Path: "/" + key, Name: "b.csv", Size: 3}
		_, err = th.Server.Store().FileInfo().Save(th.Context, bRef)
		require.NoError(t, err)
		require.Nil(t, th.App.CleanupReportChunks("csv", job.Id, 1))
		data, err := b.ReadFile(bRef.Path)
		require.NoError(t, err)
		require.Equal(t, "csv", string(data))
	})
}

func TestManagedImportRetirementKeepsDerivativeIdentities(t *testing.T) {
	th, backend := setupManagedUpload(t)
	owner, _, proof := deletionProof(t, th)
	var image bytes.Buffer
	require.NoError(t, png.Encode(&image, createDummyImage()))
	us, appErr := th.App.CreateUploadSession(th.Context, &model.UploadSession{Id: model.NewId(), Type: model.UploadTypeImport, UserId: owner.Id, Filename: "archive.png", FileSize: int64(image.Len())})
	require.Nil(t, appErr)
	info, appErr := th.App.UploadData(th.Context, us, &image)
	require.Nil(t, appErr)
	keys := []string{info.Path, info.PreviewPath, info.ThumbnailPath}
	for _, k := range keys {
		require.NotEmpty(t, k)
		t.Cleanup(func() { _ = backend.RemoveFile(k) })
		exists, err := backend.FileExists(k)
		require.NoError(t, err)
		require.True(t, exists)
	}
	j := th.Server.Store().AccountFileWrite()
	_, err := j.RetireImport(th.Context, us.Id+"_"+info.Name)
	require.NoError(t, err)
	_, ns, err := th.App.rawFileNamespace()
	require.NoError(t, err)
	require.ErrorIs(t, th.App.drainRawFileKeys(th.Context, ns.StorageID, []string{info.Path}), store.ErrFileWriteFenced)
	job, err := th.App.acceptAccountDeletion(th.Context, proof, strings.Repeat("8", 64))
	require.NoError(t, err)
	claim, err := th.Server.Store().AccountDeletion().Claim(th.Context, job.Lease.JobID, model.NewId(), time.Minute)
	require.NoError(t, err)
	done := false
	for i := 0; i < 24 && !done; i++ {
		done, err = th.App.purgeAccountFiles(th.Context, claim.Lease, fileFixtureNamespace(t, backend))
		require.NoError(t, err)
	}
	require.True(t, done)
	var slots []string
	require.NoError(t, th.SQLStore.GetMaster().DB().Select(&slots, "SELECT slot FROM accountdeletionfileitems WHERE jobid=$1 AND resourceid=$2 AND slot IN ('original','preview','thumbnail') AND done", job.Lease.JobID, info.Id))
	require.ElementsMatch(t, []string{"original", "preview", "thumbnail"}, slots)
	for _, k := range keys {
		exists, err := backend.FileExists(k)
		require.NoError(t, err)
		require.False(t, exists)
	}
}

type oldImportFileStore struct{ filestore.FileBackend }
type sharedImportTestStore struct{ store.Store }

func (sharedImportTestStore) Close() {}
func previousImportInstance(t *testing.T, th *TestHelper, b *managedUploadTestStorage) *TestHelper {
	settings := th.App.Config().SqlSettings
	return setupTestHelper(sharedImportTestStore{th.Store}, nil, &settings, th.Server.Platform().SearchEngine, false, true, func(c *model.Config) {
		*c.FileSettings.ExtractContent = false
		*c.ServiceSettings.EnableSelfServiceAccountDeletion = false
	}, []Option{SetFileStore(oldImportFileStore{b})}, t)
}

func TestLegacyCompletedImportWithGeneratedFileID(t *testing.T) {
	th, b := setupManagedUpload(t)
	old := previousImportInstance(t, th, b)
	for _, mode := range []string{"single", "different spelling", "identical old copy", "surviving old copy", "proven", "proven with copy", "commit response lost"} {
		t.Run(mode, func(t *testing.T) {
			us := model.NewId()
			name := us + "_fixture.zip"
			// Drive the original upload entry with a FileBackend exposing the
			// pre-managed interface, backed by the same actual MinIO client.

			session, ae := old.App.CreateUploadSession(th.Context, &model.UploadSession{Id: us, UserId: th.BasicUser.Id, Type: model.UploadTypeImport, Filename: "fixture.zip", FileSize: 4})
			require.Nil(t, ae)
			saved, ae := old.App.UploadData(th.Context, session, strings.NewReader("body"))
			require.Nil(t, ae)
			require.NotEqual(t, us, saved.Id)
			key := saved.Path
			t.Cleanup(func() { _ = b.RemoveFile(key) })
			if mode == "identical old copy" || mode == "surviving old copy" || mode == "proven with copy" {
				ids, ae := old.App.CopyFileInfos(th.Context, th.BasicUser2.Id, []string{saved.Id})
				require.Nil(t, ae)
				if mode == "surviving old copy" {
					require.NoError(t, old.Server.Store().FileInfo().PermanentDelete(th.Context, saved.Id))
					_, err := th.Server.Store().FileInfo().GetFromMaster(ids[0])
					require.NoError(t, err)
					body, err := b.ReadFile(key)
					require.NoError(t, err)
					require.Equal(t, "body", string(body))
				}
				defer func() {
					other, err := th.Server.Store().FileInfo().GetFromMaster(ids[0])
					require.NoError(t, err)
					require.Equal(t, key, other.Path)
				}()
			}

			var err error
			if mode == "different spelling" {
				alias := *saved
				alias.Id, alias.CreatorId = model.NewId(), th.BasicUser2.Id
				alias.Path = "../files/" + key
				_, err = th.Server.Store().FileInfo().Save(th.Context, &alias)
				require.NoError(t, err)
			}
			if mode == "single" || mode == "different spelling" || mode == "identical old copy" || mode == "surviving old copy" {
				require.NotNil(t, th.App.DeleteImport(name))
				if mode != "surviving old copy" {
					_, err = th.Server.Store().FileInfo().GetFromMaster(saved.Id)
					require.NoError(t, err)
				}
				body, err := b.ReadFile(key)
				require.NoError(t, err)
				require.Equal(t, "body", string(body))
				return
			}
			_, err = th.SQLStore.GetMaster().Exec("UPDATE fileinfo SET importuploadid=$2 WHERE id=$1", saved.Id, us)
			require.NoError(t, err)
			if mode == "commit response lost" {
				ns := fileFixtureNamespace(t, b)
				_, err = th.SQLStore.FileInfo().RetireFiles(th.Context, model.AccountFileRemoval{AccountFileNamespace: ns, FileID: saved.Id, ImportPath: saved.Path}, []*model.FileInfo{saved})
				require.NoError(t, err)
				var durable bool
				require.NoError(t, th.SQLStore.GetMaster().Get(&durable, "SELECT EXISTS(SELECT FROM accountlegacyuploadpaths WHERE scopeid=$1 AND objectkey=$2)", us, key))
				require.True(t, durable)
			}
			require.Nil(t, th.App.DeleteImport(name))
			_, err = th.Server.Store().FileInfo().GetFromMaster(saved.Id)
			require.Error(t, err)
			exists, err := b.FileExists(key)
			require.NoError(t, err)
			require.Equal(t, mode == "proven with copy", exists)
			if mode == "proven with copy" {
				// Once the proven original is detached, the remaining alias
				// does not authorize another deletion of this physical object.
				require.NotNil(t, th.App.DeleteImport(name))
				body, err := b.ReadFile(key)
				require.NoError(t, err)
				require.Equal(t, "body", string(body))
			}
		})
	}
}

func TestLegacyImportRetentionNoUser(t *testing.T) {
	th, b := setupManagedUpload(t)
	old := previousImportInstance(t, th, b)
	for _, managed := range []bool{false, true} {
		us, ae := th.App.CreateUploadSession(th.Context, &model.UploadSession{Id: model.NewId(), Type: model.UploadTypeImport, UserId: model.UploadNoUserID, Filename: "fixture.zip", FileSize: 10})
		require.Nil(t, ae)
		key := us.Path + ".tmp"
		_, err := b.WriteFile(strings.NewReader("p"), key)
		require.NoError(t, err)
		t.Cleanup(func() { _ = b.RemoveFile(key) })
		workerApp := th.App
		if !managed {
			workerApp = old.App
		}
		workerApp.UpdateConfig(func(c *model.Config) { *c.ImportSettings.RetentionDays = 1 })
		job, err := th.Server.Store().Job().Save(&model.Job{Id: model.NewId(), Type: model.JobTypeImportDelete, CreateAt: model.GetMillis(), Status: model.JobStatusPending})
		require.NoError(t, err)
		import_delete.MakeWorker(th.Server.Jobs, expiredImportFixture{App: workerApp}, th.Server.Store()).DoJob(job)

		ok, err := b.FileExists(key)
		require.NoError(t, err)
		require.False(t, ok)
		_, err = th.Server.Store().UploadSession().Get(th.Context, us.Id)
		require.Error(t, err)
	}
}

func TestOrdinaryLargeFileRetirement(t *testing.T) {
	th, b := setupManagedUpload(t)
	a := th.BasicUser
	_, err := th.SQLStore.GetMaster().Exec("INSERT INTO fileinfo(id,creatorid,path,createat,updateat,deleteat,size,postid,channelid,thumbnailpath,previewpath,name,extension,mimetype,width,height,haspreviewimage,content) SELECT substr(md5(g::text||$1),1,26),$1,'fixture/'||g,1,1,0,1,'','','','','x','','text/plain',0,0,false,'' FROM generate_series(1,10000) g", a.Id)
	require.NoError(t, err)
	fi := th.Server.Store().FileInfo()
	files, err := fi.GetForUserRemoval(th.Context, a.Id)
	require.NoError(t, err)
	_, ns, err := th.App.rawFileNamespace()
	require.NoError(t, err)
	samples := []string{"fixture/1", "fixture/10000"}
	for _, k := range samples {
		_, err = b.WriteFile(strings.NewReader("x"), k)
		require.NoError(t, err)
		t.Cleanup(func() { _ = b.RemoveFile(k) })
	}
	ctx, cancel := context.WithTimeout(t.Context(), 12*time.Second)
	defer cancel()
	start := time.Now()
	work, err := th.SQLStore.FileInfo().RetireFiles(th.Context.WithContext(ctx), model.AccountFileRemoval{AccountFileNamespace: ns, UserID: a.Id}, files)
	require.NoError(t, err)
	require.Len(t, work.Files, 10000)
	require.Len(t, work.Keys, 10000)
	t.Logf("10000 primary rows committed in %v", time.Since(start))
	require.NoError(t, th.App.drainRawFileKeys(th.Context, ns.StorageID, work.Keys))
	var remaining int
	require.NoError(t, th.SQLStore.GetMaster().Get(&remaining, "SELECT count(*) FROM accountlegacyuploadpaths WHERE storageid=$1 AND scopeid=$2", ns.StorageID, a.Id))
	require.Zero(t, remaining)
	t.Logf("10000 physical checks and ledger acknowledgements in %v", time.Since(start))
	for _, k := range samples {
		ok, err := b.FileExists(k)
		require.NoError(t, err)
		require.False(t, ok)
	}
}

type migrationHeadFailure struct {
	purgeFileBackend
	failKey atomic.Pointer[string]
}

func (f *migrationHeadFailure) FileExists(k string) (bool, error) {
	if stop := f.failKey.Load(); stop != nil && k == *stop {
		return false, context.DeadlineExceeded
	}
	return f.purgeFileBackend.FileExists(k)
}

func TestLegacyPostMigrationRetriesFailedHEAD(t *testing.T) {
	guard := new(migrationHeadFailure)
	th, b := setupManagedUploadFixture(t, "files", nil, func(b purgeFileBackend) filestore.FileBackend { guard.purgeFileBackend = b; return guard })
	p := th.CreatePost(t, th.BasicChannel)
	var names, keys []string
	for i := 0; i < 2; i++ {
		name := fmt.Sprintf("/%s/%s/%s/p.txt", p.ChannelId, p.UserId, model.NewId())
		names = append(names, name)
		parts := strings.Split(name, "/")
		key := fmt.Sprintf("teams/%s/channels/%s/users/%s/%s/p.txt", th.BasicTeam.Id, p.ChannelId, p.UserId, parts[3])
		_, err := b.WriteFile(strings.NewReader("sample"), key)
		require.NoError(t, err)
		keys = append(keys, key)
		t.Cleanup(func() { _ = b.RemoveFile(key) })
	}
	p.Filenames = names
	_, err := th.SQLStore.GetMaster().Exec("UPDATE posts SET filenames=$2,message='concurrent body' WHERE id=$1", p.Id, fmt.Sprintf("[%q,%q]", names[0], names[1]))
	require.NoError(t, err)
	guard.failKey.Store(&keys[1])
	th.App.MigrateFilenamesToFileInfos(th.Context, p)
	current, err := th.Server.Store().Post().GetSingle(th.Context, p.Id, false)
	require.NoError(t, err)
	require.Equal(t, names, []string(current.Filenames))
	infos, err := th.Server.Store().FileInfo().GetForPost(p.Id, true, false, false)
	require.NoError(t, err)
	require.Empty(t, infos)
	// Old binaries could commit the first FI before the post relation. Retry
	// through the normal read path must reuse that FI and preserve the body.
	firstOldID := strings.Split(names[0], "/")[3]
	partial := th.App.getInfoForFilename(th.Context, p, th.BasicTeam.Id, p.ChannelId, p.UserId, firstOldID, "p.txt")
	require.NotNil(t, partial)
	_, err = th.Server.Store().FileInfo().Save(th.Context, partial)
	require.NoError(t, err)
	guard.failKey.Store(nil)
	infos, ae := th.App.GetFileInfosForPostWithMigration(th.Context, p.Id, false)
	require.Nil(t, ae)
	require.Len(t, infos, 2)
	current, err = th.Server.Store().Post().GetSingle(th.Context, p.Id, false)
	require.NoError(t, err)
	require.Equal(t, "concurrent body", current.Message)
	require.Empty(t, current.Filenames)
	require.Contains(t, current.FileIds, partial.Id)
	again := th.App.MigrateFilenamesToFileInfos(th.Context, p)
	require.Len(t, again, 2)
	require.ElementsMatch(t, current.FileIds, []string{again[0].Id, again[1].Id})
}

func TestRetirementScannerReplaysFileInvalidation(t *testing.T) {
	th, b := setupManagedUpload(t)
	p := th.CreatePost(t, th.BasicChannel)
	f := &model.FileInfo{CreatorId: p.UserId, PostId: p.Id, ChannelId: p.ChannelId, Name: "p", Path: "fixture/" + model.NewId(), Size: 1}
	fi := th.Server.Store().FileInfo()
	_, err := fi.Save(th.Context, f)
	require.NoError(t, err)
	_, err = b.WriteFile(strings.NewReader("x"), f.Path)
	require.NoError(t, err)
	t.Cleanup(func() { _ = b.RemoveFile(f.Path) })
	before, err := fi.GetForPost(p.Id, false, false, true)
	require.NoError(t, err)
	require.Len(t, before, 1)
	_, ns, err := th.App.rawFileNamespace()
	require.NoError(t, err)
	// A process exits after SQL COMMIT and before its store decorators run.
	_, err = th.SQLStore.FileInfo().RetireFiles(th.Context, model.AccountFileRemoval{AccountFileNamespace: ns, PostID: p.Id}, before)
	require.NoError(t, err)
	th.App.recoverAccountFileWrites(th.Context, "")
	after, err := fi.GetForPost(p.Id, false, false, true)
	require.NoError(t, err)
	require.Empty(t, after)
}

func TestPrivatePurgeMatchesRootPrefixAliases(t *testing.T) {
	for _, prefix := range []string{".", "a/.."} {
		t.Run(prefix, func(t *testing.T) {
			th, b := setupManagedUploadWithPrefix(t, prefix, nil)
			a, _, proof := deletionProof(t, th)
			f := &model.FileInfo{CreatorId: a.Id, Path: "fixture/" + model.NewId(), Name: "p", Size: 4}
			fi := th.Server.Store().FileInfo()
			_, err := fi.Save(th.Context, f)
			require.NoError(t, err)
			alias := *f
			alias.Id, alias.CreatorId, alias.Path = model.NewId(), th.BasicUser2.Id, "/"+f.Path
			_, err = fi.Save(th.Context, &alias)
			require.NoError(t, err)
			_, err = b.WriteFile(strings.NewReader("body"), f.Path)
			require.NoError(t, err)
			t.Cleanup(func() {
				_ = b.RemoveFile(f.Path)
				now, e := fi.GetFromMaster(alias.Id)
				if e == nil {
					_ = b.RemoveFile(now.Path)
				}
			})
			body, err := b.ReadFile(alias.Path)
			require.NoError(t, err)
			require.Equal(t, "body", string(body))
			job, err := th.App.acceptAccountDeletion(th.Context, proof, strings.Repeat("6", 64))
			require.NoError(t, err)
			claim, err := th.Server.Store().AccountDeletion().Claim(th.Context, job.Lease.JobID, model.NewId(), time.Minute)
			require.NoError(t, err)
			ns := fileFixtureNamespace(t, b)
			require.Equal(t, ".", ns.Prefix)
			_, err = th.App.purgeAccountFiles(th.Context, claim.Lease, model.AccountFileNamespace{StorageID: ns.StorageID, Prefix: ""})
			require.ErrorIs(t, err, store.ErrFileWriteFenced)
			done := false
			for i := 0; i < 12 && !done; i++ {
				done, err = th.App.purgeAccountFiles(th.Context, claim.Lease, ns)
				require.NoError(t, err)
			}
			require.True(t, done)
			fresh, err := fi.GetFromMaster(alias.Id)
			require.NoError(t, err)
			body, err = b.ReadFile(fresh.Path)
			require.NoError(t, err)
			require.Equal(t, "body", string(body))
		})
	}
}

type lostRetirementCallback struct {
	store.FileInfoStore
	fail  bool
	calls []string
}

func (f *lostRetirementCallback) FlushRetiredFile(r request.CTX, id, post string) error {
	if err := f.FileInfoStore.FlushRetiredFile(r, id, post); err != nil {
		return err
	}
	f.calls = append(f.calls, id+":"+post)
	if f.fail {
		return context.DeadlineExceeded
	}
	return nil
}
func TestRetiredFileCallbackRetriesAfterTakeover(t *testing.T) {
	for _, pending := range []bool{false, true} {
		t.Run(fmt.Sprint(pending), func(t *testing.T) {
			callback := new(lostRetirementCallback)
			th, b := setupManagedUploadWithStore(t, func(s store.Store) store.Store {
				callback.FileInfoStore = s.FileInfo()
				return attachmentStoreOverride{Store: s, files: callback}
			})
			a, _, proof := deletionProof(t, th)
			p := th.CreatePost(t, th.BasicChannel)
			f := &model.FileInfo{CreatorId: a.Id, PostId: p.Id, ChannelId: p.ChannelId, Name: "p", Path: "fixture/" + model.NewId(), Size: 1}
			_, err := callback.Save(th.Context, f)
			require.NoError(t, err)
			_, err = b.WriteFile(strings.NewReader("x"), f.Path)
			require.NoError(t, err)
			t.Cleanup(func() { _ = b.RemoveFile(f.Path) })
			ns := fileFixtureNamespace(t, b)
			_, err = th.SQLStore.FileInfo().RetireFiles(th.Context, model.AccountFileRemoval{AccountFileNamespace: ns, PostID: p.Id}, []*model.FileInfo{f})
			require.NoError(t, err)
			callback.fail = true
			var run func() (bool, error)
			if pending {
				job, err := th.App.acceptAccountDeletion(th.Context, proof, strings.Repeat("9", 64))
				require.NoError(t, err)
				claim, err := th.Server.Store().AccountDeletion().Claim(th.Context, job.Lease.JobID, model.NewId(), time.Minute)
				require.NoError(t, err)
				run = func() (bool, error) { return th.App.purgeAccountFiles(th.Context, claim.Lease, ns) }
			} else {
				run = func() (bool, error) {
					err := th.App.drainRawFileKeys(th.Context, ns.StorageID, []string{f.Path})
					return err == nil, err
				}
			}
			for i := 0; i < 20 && len(callback.calls) == 0; i++ {
				done, e := run()
				require.False(t, done)
				if e != nil {
					require.ErrorIs(t, e, context.DeadlineExceeded)
				}
			}
			require.Equal(t, []string{f.Id + ":" + p.Id}, callback.calls)
			var count int
			require.NoError(t, th.SQLStore.GetMaster().Get(&count, "SELECT count(*) FROM accountlegacyuploadpaths WHERE storageid=$1 AND objectkey=$2 AND detachedrefs<>'[]'::jsonb", ns.StorageID, f.Path))
			require.Equal(t, 1, count)
			callback.fail = false
			done, err := run()
			require.NoError(t, err)
			require.True(t, done)
			require.Equal(t, []string{f.Id + ":" + p.Id, f.Id + ":" + p.Id}, callback.calls)
		})
	}
}

func TestUpgradeDrainsUnpublishedArchiveSource(t *testing.T) {
	th, b := setupManagedUpload(t)
	a, _, proof := deletionProof(t, th)
	op, err := accountfilewrite.New(th.Server.Store().AccountFileWrite(), b).Write(th.Context, &model.FileInfo{Id: model.NewId(), CreatorId: th.BasicUser.Id}, strings.NewReader("unfinished"), 10, 5<<20)
	require.NoError(t, err)
	t.Cleanup(func() { _ = b.RemoveFile(op.Key) })
	_, this, _, ok := runtime.Caller(0)
	require.True(t, ok)
	migrations := filepath.Join(filepath.Dir(this), "../db/migrations/postgres")
	down, err := os.ReadFile(filepath.Join(migrations, "000251_record_account_file_purge.down.sql"))
	require.NoError(t, err)
	up, err := os.ReadFile(filepath.Join(migrations, "000251_record_account_file_purge.up.sql"))
	require.NoError(t, err)
	tx, err := th.SQLStore.GetMaster().DB().BeginTxx(t.Context(), nil)
	require.NoError(t, err)
	defer tx.Rollback()
	_, err = tx.Exec(string(down))
	require.NoError(t, err)
	_, err = tx.Exec("UPDATE accountfilewrites SET purpose='archive-profile',state='discarding',sourceownerid=$2,sourcefileid=$3,actorid=$2 WHERE id=$1", op.ID, a.Id, model.NewId())
	require.NoError(t, err)
	_, err = tx.Exec(string(up))
	require.NoError(t, err)
	require.NoError(t, tx.Commit())
	job, err := th.App.acceptAccountDeletion(th.Context, proof, strings.Repeat("2", 64))
	require.NoError(t, err)
	claim, err := th.Server.Store().AccountDeletion().Claim(th.Context, job.Lease.JobID, model.NewId(), time.Minute)
	require.NoError(t, err)
	ns := fileFixtureNamespace(t, b)
	done := false
	for i := 0; i < 16 && !done; i++ {
		done, err = th.App.purgeAccountFiles(th.Context, claim.Lease, ns)
		require.NoError(t, err)
	}
	require.True(t, done)
	object, err := b.StatManaged(t.Context(), op.ID)
	require.NoError(t, err)
	require.Nil(t, object)
}

func TestLegacyReplyMigrationSynchronizesThread(t *testing.T) {
	th, b := setupManagedUpload(t)
	root := th.CreatePost(t, th.BasicChannel)
	reply := th.CreatePostReply(t, root)
	folder := model.NewId()
	legacy := fmt.Sprintf("/%s/%s/%s/f.txt", reply.ChannelId, reply.UserId, folder)
	key := fmt.Sprintf("teams/%s/channels/%s/users/%s/%s/f.txt", th.BasicTeam.Id, reply.ChannelId, reply.UserId, folder)
	_, err := b.WriteFile(strings.NewReader("hello"), key)
	require.NoError(t, err)
	t.Cleanup(func() { _ = b.RemoveFile(key) })
	since := model.GetMillis() - 50
	_, err = th.SQLStore.GetMaster().Exec("UPDATE posts SET updateat=$3,filenames=CASE WHEN id=$2 THEN $4 ELSE filenames END WHERE id IN($1,$2)", root.Id, reply.Id, since, fmt.Sprintf("[%q]", legacy))
	require.NoError(t, err)
	_, err = th.SQLStore.GetMaster().Exec("UPDATE channels SET lastpostat=$2 WHERE id=$1", reply.ChannelId, since)
	require.NoError(t, err)
	reply.Filenames = []string{legacy}
	infos := th.App.MigrateFilenamesToFileInfos(th.Context, reply)
	require.Len(t, infos, 1)
	posts, err := th.SQLStore.Post().GetPostsSince(th.Context, model.GetPostsSinceOptions{UserId: reply.UserId, ChannelId: reply.ChannelId, Time: since, CollapsedThreads: true}, false, th.App.Config().GetSanitizeOptions())
	require.NoError(t, err)
	require.Contains(t, posts.Posts, root.Id)
	current, err := th.SQLStore.Post().GetSingle(th.Context, reply.Id, false)
	require.NoError(t, err)
	require.Equal(t, reply.Message, current.Message)
	require.Equal(t, []string{infos[0].Id}, []string(current.FileIds))
	var last int64
	require.NoError(t, th.SQLStore.GetMaster().Get(&last, "SELECT lastpostat FROM channels WHERE id=$1", reply.ChannelId))
	require.GreaterOrEqual(t, last, current.UpdateAt)
}

func TestPrivatePurgeRequiresOrderedSearchPublication(t *testing.T) {
	th, b := setupManagedUpload(t)
	f := &model.FileInfo{Id: model.NewId(), CreatorId: th.BasicUser2.Id, Name: "f", Path: "fixture/" + model.NewId(), Size: 1}
	_, err := th.Server.Store().FileInfo().Save(th.Context, f)
	require.NoError(t, err)
	_, err = b.WriteFile(strings.NewReader("x"), f.Path)
	require.NoError(t, err)
	t.Cleanup(func() { _ = b.RemoveFile(f.Path) })
	retired := &model.FileInfo{Id: model.NewId(), CreatorId: th.BasicUser2.Id, Name: "retired", Path: "fixture/" + model.NewId(), Size: 1}
	_, err = th.Server.Store().FileInfo().Save(th.Context, retired)
	require.NoError(t, err)
	_, err = b.WriteFile(strings.NewReader("y"), retired.Path)
	require.NoError(t, err)
	t.Cleanup(func() { _ = b.RemoveFile(retired.Path) })
	ns := fileFixtureNamespace(t, b)
	_, err = th.SQLStore.FileInfo().RetireFiles(th.Context, model.AccountFileRemoval{AccountFileNamespace: ns, FileID: retired.Id}, []*model.FileInfo{retired})
	require.NoError(t, err)
	old := previousImportInstance(t, th, b)
	session, ae := old.App.CreateUploadSession(th.Context, &model.UploadSession{Id: model.NewId(), UserId: th.BasicUser2.Id, Type: model.UploadTypeImport, Filename: "fixture.zip", FileSize: 4})
	require.Nil(t, ae)
	_, err = b.WriteFile(strings.NewReader("x"), session.Path+".tmp")
	require.NoError(t, err)
	t.Cleanup(func() { _ = b.RemoveFile(session.Path + ".tmp") })
	_, _, proof := deletionProof(t, th)
	job, err := th.App.acceptAccountDeletion(th.Context, proof, strings.Repeat("1", 64))
	require.NoError(t, err)
	claim, err := th.Server.Store().AccountDeletion().Claim(th.Context, job.Lease.JobID, model.NewId(), time.Minute)
	require.NoError(t, err)
	var marked bool
	const marker = "SELECT EXISTS(SELECT FROM systems WHERE name='AccountFileExternalIndexObserved')"
	require.NoError(t, th.SQLStore.GetMaster().Get(&marked, marker))
	require.False(t, marked)
	th.App.UpdateConfig(func(c *model.Config) { *c.ElasticsearchSettings.EnableIndexing = true })
	done, err := th.App.purgeAccountFiles(th.Context, claim.Lease, fileFixtureNamespace(t, b))
	require.Error(t, err)
	require.False(t, done)
	require.NoError(t, th.SQLStore.GetMaster().Get(&marked, marker))
	require.True(t, marked)
	var prepared bool
	require.NoError(t, th.SQLStore.GetMaster().Get(&prepared, "SELECT jsonb_exists(data,'file_prefix') FROM jobs WHERE id=$1", job.Lease.JobID))
	require.False(t, prepared)
	for _, enabled := range []bool{true, false} {
		th.App.UpdateConfig(func(c *model.Config) { *c.ElasticsearchSettings.EnableIndexing = enabled })
		err = th.App.drainRawFileKeys(th.Context, ns.StorageID, []string{retired.Path})
		require.ErrorIs(t, err, store.ErrFileSearchPublication)
		var debt bool
		require.NoError(t, th.SQLStore.GetMaster().Get(&debt, "SELECT EXISTS(SELECT FROM accountlegacyuploadpaths WHERE scopeid=$1 AND objectkey=$2)", retired.Id, retired.Path))
		require.True(t, debt)
		body, err := b.ReadFile(retired.Path)
		require.NoError(t, err)
		require.Equal(t, "y", string(body))
		err = th.App.retireFileSnapshot(th.Context, "", f.CreatorId, []*model.FileInfo{f})
		require.ErrorIs(t, err, store.ErrFileSearchPublication)
		_, err = th.SQLStore.FileInfo().GetFromMaster(f.Id)
		require.NoError(t, err)
		data, err := b.ReadFile(f.Path)
		require.NoError(t, err)
		require.Equal(t, "x", string(data))
		require.NotNil(t, th.App.RetireLegacyImportPath(session.Path+".tmp"))
		_, err = th.Server.Store().UploadSession().Get(th.Context, session.Id)
		require.NoError(t, err)
		data, err = b.ReadFile(session.Path + ".tmp")
		require.NoError(t, err)
		require.Equal(t, "x", string(data))
		done, err = th.App.purgeAccountFiles(th.Context, claim.Lease, fileFixtureNamespace(t, b))
		require.ErrorIs(t, err, store.ErrFileSearchPublication)
		require.False(t, done)
	}
}
