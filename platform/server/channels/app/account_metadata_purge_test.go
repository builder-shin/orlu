// Copyright (c) 2015-present Mattermost, Inc. All Rights Reserved.
// See LICENSE.txt for license information.

package app

import (
	"archive/zip"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	s3 "github.com/minio/minio-go/v7"
	"github.com/stretchr/testify/require"

	"github.com/builder-shin/orlu/platform/server/channels/store"
	"github.com/builder-shin/orlu/platform/server/platform/shared/filestore"
	"github.com/builder-shin/orlu/platform/server/public/model"
)

func TestAccountMetadataFilePostAndConversation(t *testing.T) {
	th, backend := setupManagedUpload(t)
	t.Cleanup(func() {
		ctx := context.Background()
		for object := range backend.core.Client.ListObjects(ctx, backend.bucket, s3.ListObjectsOptions{Recursive: true}) {
			require.NoError(t, object.Err)
			require.NoError(t, backend.core.RemoveObject(ctx, backend.bucket, object.Key, s3.RemoveObjectOptions{}))
		}
	})
	user, oldSession, proof := deletionProof(t, th)
	r := th.Context
	us, appErr := th.App.CreateUploadSession(r, &model.UploadSession{Id: model.NewId(), UserId: user.Id, Type: model.UploadTypeImport, Filename: "lifecycle.zip", FileSize: 4})
	require.Nil(t, appErr)
	_, appErr = th.App.UploadData(r, us, strings.NewReader("data"))
	require.Nil(t, appErr)
	source, _, appErr := th.App.ResolveImportFile(r, us.Id+"_lifecycle.zip")
	require.Nil(t, appErr)
	newJob := func(name string) *model.Job {
		return &model.Job{Id: model.NewId(), Type: model.JobTypeImportProcess, CreateAt: model.GetMillis(), Status: model.JobStatusPending, Data: model.StringMap{"import_file": name}}
	}
	ownedJob, err := th.Server.Store().Job().Save(newJob(us.Id + "_lifecycle.zip"))
	require.NoError(t, err)
	otherJob, err := th.Server.Store().Job().Save(newJob("administrator.zip"))
	require.NoError(t, err)
	stream, writer := io.Pipe()
	defer writer.Close()
	imported := make(chan *model.AppError, 1)
	go func() {
		_, err := th.App.BulkImport(source, stream, nil, false, 1)
		imported <- err
	}()
	_, err = io.WriteString(writer, "{\"type\":\"version\",\"version\":1}\n")
	require.NoError(t, err)
	th.App.UpdateConfig(func(c *model.Config) { *c.ServiceSettings.EnableIncomingWebhooks = true })
	hook, hookErr := th.App.CreateIncomingWebhookForChannel(user.Id, th.BasicChannel, &model.IncomingWebhook{ChannelId: th.BasicChannel.Id})
	require.Nil(t, hookErr)
	root := th.CreatePost(t, th.BasicChannel)
	botUser := th.CreateUser(t)
	bot, err := th.Server.Store().Bot().Save(&model.Bot{UserId: botUser.Id, OwnerId: user.Id, Username: botUser.Username})
	require.NoError(t, err)
	bm, err := th.Server.Store().ChannelBookmark().Save(&model.ChannelBookmark{ChannelId: th.BasicChannel.Id, OwnerId: user.Id, Type: model.ChannelBookmarkLink, DisplayName: "shared", LinkUrl: "https://example.org/"}, false)
	require.NoError(t, err)
	dm, errApp := th.App.GetOrCreateDirectChannel(r, user.Id, th.BasicUser.Id)
	require.Nil(t, errApp)
	dmHook, err := th.Server.Store().Webhook().SaveIncoming(&model.IncomingWebhook{UserId: user.Id, ChannelId: dm.Id, TeamId: th.BasicTeam.Id})
	require.NoError(t, err)
	otherText := "freely quoted " + user.Username
	otherPost, _, errApp := th.App.CreatePostAsUser(r, &model.Post{UserId: th.BasicUser.Id, ChannelId: dm.Id, Message: otherText}, "", true)
	require.Nil(t, errApp)
	systemPost, _, sysErr := th.App.CreatePost(r, &model.Post{UserId: th.BasicUser.Id, ChannelId: dm.Id, Message: "added fixture account", Type: model.PostTypeAddToChannel, Props: model.StringInterface{model.PostPropsAddedUserId: user.Id, "addedUsername": user.Username}}, dm, model.CreatePostFlags{})
	require.Nil(t, sysErr)
	gm, gmErr := th.App.CreateGroupChannel(r, []string{user.Id, th.BasicUser.Id, th.BasicUser2.Id}, th.BasicUser.Id)
	require.Nil(t, gmErr)
	_, err = th.SQLStore.GetMaster().Exec("UPDATE channels SET autotranslation=true WHERE id=?", gm.Id)
	require.NoError(t, err)
	oldStatus := &model.Status{UserId: user.Id, Status: model.StatusOnline, ActiveChannel: dm.Id}
	th.Server.Platform().SaveAndBroadcastStatus(oldStatus)
	hash := strings.Repeat("b", 64)
	j, err := th.App.acceptAccountDeletion(r, proof, hash)
	require.NoError(t, err)
	_, restartErr := th.App.BulkImport(source, strings.NewReader("{\"type\":\"version\",\"version\":1}\n"), nil, false, 1)
	require.NotNil(t, restartErr)
	_, err = th.Server.Store().Job().Save(newJob(us.Id + "_lifecycle.zip"))
	require.Error(t, err)
	st := th.Server.Store()
	work, err := st.AccountDeletion().Claim(r, j.Lease.JobID, model.NewId(), time.Minute)
	require.NoError(t, err)
	ns := fileFixtureNamespace(t, backend)
	th.App.UpdateConfig(func(c *model.Config) { *c.ConnectedWorkspacesSettings.EnableSharedChannels = true })
	_, err = th.App.purgeAccountFiles(r, work.Lease, ns)
	require.ErrorIs(t, err, store.ErrAccountDeletionConflict)
	th.App.UpdateConfig(func(c *model.Config) { *c.ConnectedWorkspacesSettings.EnableSharedChannels = false })
	remoteChannel := model.NewId()
	_, err = th.SQLStore.GetMaster().Exec("INSERT INTO sharedchannels(channelid) VALUES(?)", remoteChannel)
	require.NoError(t, err)
	_, err = th.App.purgeAccountFiles(r, work.Lease, ns)
	require.ErrorIs(t, err, store.ErrAccountDeletionConflict)
	_, err = th.SQLStore.GetMaster().Exec("DELETE FROM sharedchannels WHERE channelid=?", remoteChannel)
	require.NoError(t, err)
	select {
	case stopped := <-imported:
		require.NotNil(t, stopped)
	case <-time.After(2 * time.Second):
		t.Fatal("source cancellation did not interrupt the JSONL reader")
	}
	events, closeWS := connectFakeWebSocket(t, th, th.BasicUser.Id, "", []model.WebsocketEventType{model.WebsocketEventChannelUpdated})
	defer closeWS()
	for _, purge := range []func() (bool, error){
		func() (bool, error) { return th.App.purgeAccountFiles(r, work.Lease, ns) },
		func() (bool, error) { return th.App.purgeAccountPosts(r, work.Lease, ns) },
		func() (bool, error) { return th.App.purgeAccountMetadata(r, work.Lease, ns) },
	} {
		done := false
		for i := 0; i < 50 && !done; i++ {
			done, err = purge()
			require.NoError(t, err)
		}
		require.True(t, done)
	}
	var sent model.Channel
	deadline := time.After(5 * time.Second)
	for sent.Id != gm.Id {
		select {
		case e := <-events:
			require.NoError(t, json.Unmarshal([]byte(e.GetData()["channel"].(string)), &sent))
		case <-deadline:
			t.Fatal("missing group channel event")
		}
	}
	current, err := st.Channel().GetChannelOfType(r.With(RequestContextWithMaster), gm.Id, model.ChannelTypeGroup)
	require.NoError(t, err)
	require.Equal(t, gm.Name, sent.Name)
	require.Equal(t, model.GetGroupDisplayNameFromUsers([]*model.User{th.BasicUser, th.BasicUser2}, true), sent.DisplayName)
	require.True(t, sent.AutoTranslation)
	require.Equal(t, current.UpdateAt, sent.UpdateAt)
	require.Equal(t, current.CreateAt, sent.CreateAt)
	require.Nil(t, th.App.HandleIncomingWebhook(r, hook.Id, &model.IncomingWebhookRequest{Text: "작업 완료"}))
	require.NotNil(t, th.App.HandleIncomingWebhook(r, hook.Id, &model.IncomingWebhookRequest{Text: "작업 완료", RootId: root.Id}))
	require.NotNil(t, th.App.HandleIncomingWebhook(r, dmHook.Id, &model.IncomingWebhookRequest{Text: "작업 완료"}))
	quoted, err := st.Post().GetSingle(r, otherPost.Id, false)
	require.NoError(t, err)
	require.Equal(t, otherText, quoted.Message)
	keptHook, err := st.Webhook().GetIncoming(hook.Id, true)
	require.NoError(t, err)
	require.True(t, keptHook.CustodyRestricted)
	copyHook := *keptHook
	copyHook.CustodyRestricted = false
	copyHook.ChannelLocked = false
	_, err = st.Webhook().UpdateIncoming(&copyHook)
	require.Error(t, err)
	// A stale editable snapshot cannot revive a previously disabled transferred hook.
	require.NoError(t, st.Webhook().DeleteIncoming(keptHook.Id, model.GetMillis()))
	_, err = st.Webhook().UpdateIncoming(keptHook)
	require.Error(t, err)
	posts, listErr := th.App.GetPosts(r, th.BasicChannel.Id, 0, 20)
	require.Nil(t, listErr)
	var notice *model.Post
	for _, entry := range posts.Posts {
		if entry.Message == "작업 완료" {
			notice = entry
			break
		}
	}
	require.NotNil(t, notice)
	require.Empty(t, notice.RootId)
	require.Empty(t, notice.FileIds)
	require.Empty(t, notice.ChannelMentionsAll())
	require.Empty(t, notice.GetPreviewedPostProp())
	if notice.Metadata != nil {
		require.Empty(t, notice.Metadata.Embeds)
		require.Empty(t, notice.Metadata.Files)
	}
	keptBot, err := st.Bot().Get(bot.UserId, false)
	require.NoError(t, err)
	custodian, err := st.User().Get(r, keptBot.OwnerId)
	require.NoError(t, err)
	require.True(t, custodian.IsSystemAdmin())
	keptBookmark, err := st.ChannelBookmark().Get(bm.Id, false)
	require.NoError(t, err)
	require.Equal(t, keptBot.OwnerId, keptBookmark.OwnerId)
	require.Equal(t, bm.LinkUrl, keptBookmark.LinkUrl)
	_, err = st.Job().Get(r, ownedJob.Id)
	require.True(t, store.IsErrNotFound(err))
	_, err = st.Job().Get(r, otherJob.Id)
	require.NoError(t, err)
	require.Nil(t, th.Server.Platform().GetStatusFromCache(user.Id))
	th.Server.Platform().AddStatusCacheSkipClusterSend(oldStatus)
	require.Nil(t, th.Server.Platform().GetStatusFromCache(user.Id))
	_, err = st.User().Get(r, user.Id)
	require.True(t, store.IsErrNotFound(err))
	systemPost, err = st.Post().GetSingle(r, systemPost.Id, false)
	require.NoError(t, err)
	require.Empty(t, systemPost.Message)
	require.NotContains(t, systemPost.GetProps(), "addedUsername")
	preserved, err := st.Channel().GetForConversationPolicy(r, dm.Id)
	require.NoError(t, err)
	require.Equal(t, true, preserved.Props[model.ChannelPropAccountDeletionReadOnly])
	_, err = st.Channel().GetMember(r, dm.Id, th.BasicUser.Id)
	require.NoError(t, err)
	op, err := st.AccountDeletion().LookupReceipt(r, hash)
	require.NoError(t, err)
	require.Equal(t, model.AccountDeletionCompleted, op.Status)
	registered, signupErr := th.App.CreateUser(r, &model.User{Username: user.Username, Email: user.Email, Password: model.NewTestPassword()})
	require.Nil(t, signupErr)
	require.NotEqual(t, user.Id, registered.Id)
	_, err = st.Channel().GetMember(r, dm.Id, registered.Id)
	require.True(t, store.IsErrNotFound(err))
	_, err = st.Session().Get(r, oldSession.Token)
	require.True(t, store.IsErrNotFound(err))

}

func TestDeletionPreservesOutgoingResponseAuthority(t *testing.T) {
	th, _ := setupManagedUpload(t)
	a, _, proof := deletionProof(t, th)
	th.App.UpdateConfig(func(c *model.Config) {
		*c.ServiceSettings.EnableOutgoingWebhooks = true
		*c.ServiceSettings.AllowedUntrustedInternalConnections = "localhost,127.0.0.1"
	})
	reply := "@channel before"
	endpoint := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		require.NoError(t, json.NewEncoder(w).Encode(&model.OutgoingWebhookResponse{Text: &reply}))
	}))
	defer endpoint.Close()
	hook, ae := th.App.CreateOutgoingWebhook(&model.OutgoingWebhook{CreatorId: a.Id, ChannelId: th.BasicChannel.Id, TeamId: th.BasicTeam.Id, TriggerWords: []string{"fixture"}, CallbackURLs: []string{endpoint.URL}})
	require.Nil(t, ae)
	r := th.Context
	allowed, _ := th.App.HasPermissionToChannel(r, a.Id, th.BasicChannel.Id, model.PermissionUseChannelMentions)
	require.False(t, allowed)
	allowed, _ = th.App.HasPermissionToChannel(r, th.SystemAdminUser.Id, th.BasicChannel.Id, model.PermissionUseChannelMentions)
	require.True(t, allowed)
	checkResponse := func() {
		current, err := th.Server.Store().Webhook().GetOutgoing(hook.Id)
		require.NoError(t, err)
		th.App.TriggerWebhook(r, &model.OutgoingWebhookPayload{}, current, th.BasicPost, th.BasicChannel)
		posts, ae := th.App.GetPosts(r, th.BasicChannel.Id, 0, 20)
		require.Nil(t, ae)
		for _, p := range posts.Posts {
			if p.Message == reply {
				require.Equal(t, a.Id, p.UserId)
				require.Equal(t, true, p.GetProp(model.PostPropsMentionHighlightDisabled))
				return
			}
		}
		t.Fatal("missing outgoing callback response")
	}
	checkResponse()
	_, err := th.App.acceptAccountDeletion(r, proof, strings.Repeat("9", 64))
	require.ErrorIs(t, err, store.ErrAccountDeletionDenied)
	reply = "@channel after"
	checkResponse()
	require.NoError(t, th.Server.Store().Webhook().DeleteOutgoing(hook.Id, model.GetMillis()))
	_, err = th.App.acceptAccountDeletion(r, proof, strings.Repeat("9", 64))
	require.ErrorIs(t, err, store.ErrAccountDeletionDenied)
}

func TestUntransferredLockedDMUsesExistingTarget(t *testing.T) {
	th := Setup(t).InitBasic(t)
	th.App.UpdateConfig(func(c *model.Config) { *c.ServiceSettings.EnableIncomingWebhooks = true })
	dm, ae := th.App.GetOrCreateDirectChannelInTeam(th.Context, th.BasicTeam.Id, th.BasicUser.Id, th.BasicUser2.Id)
	require.Nil(t, ae)
	hook, err := th.Server.Store().Webhook().SaveIncoming(&model.IncomingWebhook{UserId: th.BasicUser.Id, TeamId: th.BasicTeam.Id, ChannelId: dm.Id, ChannelLocked: true})
	require.NoError(t, err)
	send := func(target string) *model.AppError {
		return th.App.HandleIncomingWebhook(th.Context, hook.Id, &model.IncomingWebhookRequest{Text: "notice", ChannelName: "@" + target})
	}
	require.Nil(t, send(th.BasicUser2.Username))
	countDM := func() int {
		var n int
		require.NoError(t, th.SQLStore.GetMaster().Get(&n, "SELECT count(*) FROM channels WHERE type='D'"))
		return n
	}
	count := countDM()
	require.NotNil(t, send(th.BasicUser.Username))
	require.Equal(t, count, countDM())
	_, err = th.SQLStore.GetMaster().Exec("UPDATE channels SET props=COALESCE(props,'{}') || '{\"account_deletion_read_only\":true}'::jsonb WHERE id=?", dm.Id)
	require.NoError(t, err)
	require.NotNil(t, send(th.BasicUser2.Username))
	require.Equal(t, count, countDM())
}

func TestDeletionRetainsFinalBatchWhenHubStops(t *testing.T) {
	var stopped *App
	t.Run("stop a local publisher", func(t *testing.T) { stopped = Setup(t).App })
	th, backend := setupManagedUpload(t)
	r := th.Context
	_, _, proof := deletionProof(t, th)
	hash := strings.Repeat("3", 64)
	job, err := th.App.acceptAccountDeletion(r, proof, hash)
	require.NoError(t, err)
	d := th.Server.Store().AccountDeletion()
	claimed, err := d.Claim(r, job.Lease.JobID, model.NewId(), time.Minute)
	require.NoError(t, err)
	ns := fileFixtureNamespace(t, backend)
	for _, run := range []func() (bool, error){
		func() (bool, error) { return th.App.purgeAccountFiles(r, claimed.Lease, ns) },
		func() (bool, error) { return th.App.purgeAccountPosts(r, claimed.Lease, ns) },
	} {
		done := false
		for i := 0; i < 30 && !done; i++ {
			done, err = run()
			require.NoError(t, err)
		}
		require.True(t, done)
	}
	var batch *model.AccountMetadataPurgeBatch
	for range 30 {
		batch, err = d.PurgeMetadataBatch(r, claimed.Lease, ns, "")
		require.NoError(t, err)
		if batch.Final {
			break
		}
		if batch.Token != "" {
			_, err = d.PurgeMetadataBatch(r, claimed.Lease, ns, batch.Token)
			require.NoError(t, err)
		}
	}
	require.True(t, batch.Final)
	require.Error(t, stopped.finalizeNotifiedDeletion(r, d, claimed.Lease, batch))
	replayed, err := d.PurgeMetadataBatch(r, claimed.Lease, ns, "")
	require.NoError(t, err)
	require.Equal(t, batch, replayed)
	status, err := d.LookupReceipt(r, hash)
	require.NoError(t, err)
	require.Equal(t, model.AccountDeletionProcessing, status.Status)
	done, err := th.App.purgeAccountMetadata(r, claimed.Lease, ns)
	require.NoError(t, err)
	require.True(t, done)
}

type importReaderBackend struct {
	purgeFileBackend
	readKey        string
	readBackend    *filestore.S3FileBackend
	blockFirstOpen atomic.Bool
	opening        chan struct{}
}

func (b *importReaderBackend) ReaderContext(ctx context.Context, path string) (filestore.ReadCloseSeeker, error) {
	if path != b.readKey {
		return b.purgeFileBackend.Reader(path)
	}
	if b.blockFirstOpen.Swap(false) {
		close(b.opening)
		<-ctx.Done()
		return nil, ctx.Err()
	}
	return b.readBackend.ReaderContext(ctx, path)
}

func TestDeletionCancelsOpenS3ArchiveBeforeBulkImport(t *testing.T) {
	started, interrupted := make(chan struct{}), make(chan struct{})
	endpoint := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		close(started)
		select {
		case <-r.Context().Done():
			close(interrupted)
		case <-time.After(8 * time.Second):
		}
	}))
	defer endpoint.Close()
	// Use the production MinIO SDK reader against a controlled, stalled GET.
	stalled, err := filestore.NewS3FileBackendWithoutBifrost(filestore.FileBackendSettings{AmazonS3Endpoint: strings.TrimPrefix(endpoint.URL, "http://"), AmazonS3Bucket: "archive", AmazonS3Region: "us-east-1", AmazonS3AccessKeyId: "fixture", AmazonS3SecretAccessKey: "test-only", AmazonS3RequestTimeoutMilliseconds: 1000})
	require.NoError(t, err)
	var files *importReaderBackend
	th, backend := setupManagedUploadFixture(t, "files", nil, func(b purgeFileBackend) filestore.FileBackend {
		files = &importReaderBackend{purgeFileBackend: b, readBackend: stalled, opening: make(chan struct{})}
		return files
	})
	user, _, proof := deletionProof(t, th)
	us, ae := th.App.CreateUploadSession(th.Context, &model.UploadSession{Id: model.NewId(), UserId: user.Id, Type: model.UploadTypeImport, Filename: "archive.zip", FileSize: 4})
	require.Nil(t, ae)
	info, ae := th.App.UploadData(th.Context, us, strings.NewReader("data"))
	require.Nil(t, ae)
	defer backend.RemoveFile(info.Path)
	source, key, ae := th.App.ResolveImportFile(th.Context, us.Id+"_archive.zip")
	require.Nil(t, ae)
	files.readKey = key
	files.blockFirstOpen.Store(true)
	openResult := make(chan *model.AppError, 1)
	go func() {
		_, _, release, ae := th.App.OpenImportFile(source, key)
		if release != nil {
			release()
		}
		openResult <- ae
	}()
	select {
	case <-files.opening:
	case <-time.After(5 * time.Second):
		t.Fatal("owner-bound open did not start")
	}
	finished := make(chan error, 1)
	go func() {
		_, rd, release, err := th.App.OpenImportFile(source, key)
		if err != nil {
			finished <- err
			return
		}
		rd.(interface{ CancelTimeout() bool }).CancelTimeout()
		_, readErr := zip.NewReader(rd.(io.ReaderAt), info.Size)
		release()
		finished <- readErr
	}()
	select {
	case <-started:
	case <-time.After(5 * time.Second):
		t.Fatal("archive request did not start")
	}
	_, err = th.App.acceptAccountDeletion(th.Context, proof, strings.Repeat("6", 64))
	require.NoError(t, err)
	select {
	case <-interrupted:
	case <-time.After(2 * time.Second):
		t.Fatal("source freeze did not cancel the active S3 request")
	}
	select {
	case err := <-finished:
		require.Error(t, err)
	case <-time.After(2 * time.Second):
		t.Fatal("ZIP reader did not return")
	}
	select {
	case err := <-openResult:
		require.NotNil(t, err)
	case <-time.After(2 * time.Second):
		t.Fatal("freeze did not cancel acquisition")
	}
	require.Empty(t, th.Server.cancelSourceImports(user.Id))
	_, _, _, ae = th.App.OpenImportFile(source, key)
	require.NotNil(t, ae)
}
