// Copyright (c) 2015-present Mattermost, Inc. All Rights Reserved.
// See LICENSE.txt for license information.

package api4

import (
	"context"
	"fmt"
	"os"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	s3 "github.com/minio/minio-go/v7"
	"github.com/minio/minio-go/v7/pkg/credentials"
	"github.com/stretchr/testify/require"

	"github.com/builder-shin/orlu/platform/server/channels/app"
	"github.com/builder-shin/orlu/platform/server/channels/store"
	"github.com/builder-shin/orlu/platform/server/channels/store/sqlstore"
	"github.com/builder-shin/orlu/platform/server/platform/shared/filestore"
	"github.com/builder-shin/orlu/platform/server/public/model"
)

func TestAccountPostPurgeReadonlyHTTP(t *testing.T) {
	if os.Getenv("ORLU_TASK1B_MINIO") != "1" {
		t.Skip("requires disposable localhost MinIO")
	}
	cfg := filestore.FileBackendSettings{AmazonS3AccessKeyId: os.Getenv("MINIO_ROOT_USER"), AmazonS3SecretAccessKey: os.Getenv("MINIO_ROOT_PASSWORD"), AmazonS3Endpoint: "127.0.0.1:55900", AmazonS3Bucket: "post-" + model.NewId(), AmazonS3PathPrefix: "files", AmazonS3Region: "us-east-1", AmazonS3RequestTimeoutMilliseconds: 5000}
	backend, err := filestore.NewS3FileBackendWithoutBifrost(cfg)
	require.NoError(t, err)
	require.NoError(t, backend.MakeBucket())
	client, err := s3.New(cfg.AmazonS3Endpoint, &s3.Options{Creds: credentials.NewStaticV4(cfg.AmazonS3AccessKeyId, cfg.AmazonS3SecretAccessKey, ""), Region: cfg.AmazonS3Region})
	require.NoError(t, err)
	t.Cleanup(func() {
		ctx := context.Background()
		// Normal API notifications can generate profiles in this fixture too.
		for item := range client.ListObjects(ctx, cfg.AmazonS3Bucket, s3.ListObjectsOptions{Recursive: true}) {
			require.NoError(t, item.Err)
			require.NoError(t, client.RemoveObject(ctx, cfg.AmazonS3Bucket, item.Key, s3.RemoveObjectOptions{}))
		}
		require.NoError(t, client.RemoveBucket(ctx, cfg.AmazonS3Bucket))
	})
	var th *TestHelper
	var sql *sqlstore.SqlStore
	read := &laggedReactionRead{fetched: make(chan struct{}), resume: make(chan struct{})}
	wrap := func(st store.Store) store.Store {
		read.ReactionStore = st.Reaction()
		return reactionTestStore{st, read}
	}
	if mainHelper.Options.RunParallel {
		stores, db, settings, search := mainHelper.GetNewStores(t)
		sql = db
		t.Cleanup(stores.Close)
		th = setupTestHelper(t, wrap(stores), settings, search, false, true, nil, []app.Option{app.SetFileStore(backend)})
	} else {
		stores, settings, search := setupStores(t)
		sql = mainHelper.GetSQLStore()
		th = setupTestHelper(t, wrap(stores), settings, search, false, true, nil, []app.Option{app.SetFileStore(backend)})
	}
	stores := th.Server.Store()
	ns, err := filestore.AccountFileNamespaceFor(backend)
	require.NoError(t, err)
	require.NoError(t, sqlstore.WithFileNamespace(func() (*model.AccountFileNamespace, error) { return ns, nil })(sql))

	t.Cleanup(func() {
		require.NoError(t, sqlstore.WithFileNamespace(nil)(sql))
		require.NoError(t, sqlstore.WithServiceSettings(nil)(sql))
	})
	th.InitLogin(t).InitBasic(t)
	th.LoginBasic(t)
	require.NoError(t, sqlstore.WithVerifiedDeletionNamespace(th.Server.Platform().GetConfigStore().TryLockAccountDeletion, func() (*model.AccountFileNamespace, error) {
		return &model.AccountFileNamespace{StorageID: strings.Repeat("f", 64), Prefix: "disposable"}, nil
	})(sql))
	t.Cleanup(func() { require.NoError(t, sqlstore.WithVerifiedDeletionNamespace(nil, nil)(sql)) })
	require.NoError(t, sqlstore.WithServiceSettings(func() *model.ServiceSettings { return &th.App.Config().ServiceSettings })(sql))
	th.App.UpdateConfig(func(c *model.Config) { *c.ServiceSettings.EnableSelfServiceAccountDeletion = true })
	ctx := t.Context()
	a, b := th.BasicUser2, th.BasicUser
	session, ae := th.App.CreateSession(th.Context, &model.Session{UserId: a.Id, ExpiresAt: model.GetMillis() + 600000})
	require.Nil(t, ae)
	proof, ae := th.App.AuthorizeAccountDeletion(th.Context.WithSession(session), &model.AccountDeletionRequest{Password: a.Password})
	require.Nil(t, ae)
	dm, ae := th.App.GetOrCreateDirectChannelInTeam(th.Context, th.BasicTeam.Id, a.Id, b.Id)
	require.Nil(t, ae)
	publicRoot, err := stores.Post().Save(th.Context, &model.Post{UserId: a.Id, ChannelId: th.BasicChannel.Id, Message: "privatecanaryterm"})
	require.NoError(t, err)
	publicReply, _, err := th.Client.CreatePost(ctx, &model.Post{ChannelId: th.BasicChannel.Id, RootId: publicRoot.Id, Message: "B keeps this reply"})
	require.NoError(t, err)
	before, _, err := th.Client.SearchPosts(ctx, th.BasicTeam.Id, "privatecanaryterm", false)
	require.NoError(t, err)
	require.Contains(t, before.Posts, publicRoot.Id)
	root, err := stores.Post().Save(th.Context, &model.Post{UserId: a.Id, ChannelId: dm.Id, Message: "private root"})
	require.NoError(t, err)
	var lastKey string
	legacy := func(msg string) *model.Post {
		// Seed historical file references directly so no read or posted WS
		// prepares them before the intended client request.
		folder := model.NewId()
		p, err := stores.Post().Save(th.Context, &model.Post{UserId: b.Id, ChannelId: dm.Id, RootId: root.Id, Message: msg})
		require.NoError(t, err)
		object := fmt.Sprintf("teams/%s/channels/%s/users/%s/%s/data.txt", th.BasicTeam.Id, dm.Id, b.Id, folder)
		lastKey = object
		_, err = backend.WriteFile(strings.NewReader(msg), object)
		require.NoError(t, err)
		t.Cleanup(func() { require.NoError(t, backend.RemoveFile(object)) })
		_, err = sql.GetMaster().Exec(`UPDATE posts SET filenames=$2 WHERE id=$1`, p.Id, fmt.Sprintf("[%q]", "/"+dm.Id+"/"+b.Id+"/"+folder+"/data.txt"))
		require.NoError(t, err)
		return p
	}
	checkFile := func(p *model.Post, fid string) string {
		files, _, err := th.Client.GetFileInfosForPost(ctx, p.Id, "")
		require.NoError(t, err)
		require.Len(t, files, 1)
		if fid != "" {
			require.Equal(t, fid, files[0].Id)
		}
		data, _, err := th.Client.GetFile(ctx, files[0].Id)
		require.NoError(t, err)
		require.Equal(t, p.Message, string(data))
		return files[0].Id
	}
	first := legacy("B previously opened")
	fid := checkFile(first, "")
	late := legacy("B opened after account deletion")
	_, err = stores.FileInfo().Save(th.Context, &model.FileInfo{Id: model.NewId(), CreatorId: a.Id, Name: "data.txt", Path: lastKey, Size: int64(len(late.Message))})
	require.NoError(t, err)
	for _, u := range []*model.User{a, b} {
		_, err = stores.Reaction().Save(&model.Reaction{PostId: publicReply.Id, UserId: u.Id, EmojiName: "smile"})
		require.NoError(t, err)
	}
	read.target.Store(publicReply.Id)
	release := sync.OnceFunc(func() { close(read.resume) })
	defer release()
	delayed := make(chan error, 1)
	go func() { _, err := stores.Reaction().GetForPost(publicReply.Id, true); delayed <- err }()
	select {
	case <-read.fetched:
	case <-time.After(3 * time.Second):
		t.Fatal("no reaction cache miss")
	}
	d := stores.AccountDeletion()
	accepted, err := d.Accept(th.Context, proof, strings.Repeat("9", 64))
	require.NoError(t, err)
	claimed, err := d.Claim(th.Context, accepted.Lease.JobID, model.NewId(), time.Minute)
	require.NoError(t, err)
	l := claimed.Lease
	_, err = d.PrepareFilePurge(th.Context, l, *ns, *ns)
	require.NoError(t, err)
	for {
		item, err := d.NextFilePurge(th.Context, l)
		require.NoError(t, err)
		if item == nil {
			break
		}
		alias, retained, err := d.FilePurgeAlias(th.Context, l, *item)
		require.NoError(t, err)
		require.Nil(t, alias)
		if item.ObjectKey == lastKey {
			require.True(t, retained)
		}
		if !retained {
			require.NoError(t, backend.PurgeAccountFile(ctx, item.ObjectKey, item.ExpectedSize))
		}
		require.NoError(t, d.FinishFilePurgeItem(th.Context, l, *item, retained))
	}
	require.NoError(t, d.FinishFilePurge(th.Context, l, ns.StorageID))
	for {
		batch, err := d.PurgePostBatch(th.Context, l, *ns, "")
		require.NoError(t, err)
		if batch.Done {
			break
		}
		// Consume the SQL batch's reaction invalidation before acknowledging,
		// as the private application publisher does.
		for _, event := range batch.Posts {
			stores.Reaction().InvalidateReactionsForPost(event.ID)
		}
		if batch.Token != "" {
			_, err = d.PurgePostBatch(th.Context, l, *ns, batch.Token)
			require.NoError(t, err)
		}
	}
	release()
	require.NoError(t, <-delayed)
	currentReactions, _, err := th.Client.GetReactions(ctx, publicReply.Id)
	require.NoError(t, err)
	require.Len(t, currentReactions, 1)
	require.Equal(t, b.Id, currentReactions[0].UserId)
	after, _, err := th.Client.SearchPosts(ctx, th.BasicTeam.Id, "privatecanaryterm", false)
	require.NoError(t, err)
	require.NotContains(t, after.Posts, publicRoot.Id)
	fetched, _, err := th.Client.GetPostsByIds(ctx, []string{publicRoot.Id, publicReply.Id})
	require.NoError(t, err)
	require.Len(t, fetched, 2)
	newReply, _, err := th.Client.CreatePost(ctx, &model.Post{ChannelId: th.BasicChannel.Id, RootId: publicRoot.Id, Message: "B can continue here"})
	require.NoError(t, err)
	require.Equal(t, publicRoot.Id, newReply.RootId)
	_, _, err = th.Client.CreatePost(ctx, &model.Post{ChannelId: th.BasicChannel.Id, Message: "fake anchor", Type: model.PostTypeAccountDeletedRoot})
	require.Error(t, err)
	checkFile(late, "")
	checkFile(first, fid)
	thread, _, err := th.Client.GetPostThread(ctx, root.Id, "", false)
	require.NoError(t, err)
	require.Empty(t, thread.Posts[root.Id].Message)
	require.Empty(t, thread.Posts[root.Id].UserId)
	require.Equal(t, "account_deleted_root", thread.Posts[root.Id].Type)
	require.Equal(t, late.Message, thread.Posts[late.Id].Message)
	_, _, err = th.Client.CreatePost(ctx, &model.Post{ChannelId: dm.Id, RootId: root.Id, Message: "new reply"})
	require.Error(t, err)
	_, _, err = th.Client.UploadFile(ctx, []byte("new"), dm.Id, "late.txt")
	require.Error(t, err)
}

type laggedReactionRead struct {
	store.ReactionStore
	target  atomic.Value
	fetched chan struct{}
	resume  chan struct{}
	once    sync.Once
}

func (s *laggedReactionRead) GetForPost(id string, useCache bool) ([]*model.Reaction, error) {
	rows, err := s.ReactionStore.GetForPost(id, useCache)
	if id == s.target.Load() {
		s.once.Do(func() { close(s.fetched); <-s.resume })
	}
	return rows, err
}

type reactionTestStore struct {
	store.Store
	reactions store.ReactionStore
}

func (s reactionTestStore) Reaction() store.ReactionStore { return s.reactions }

func TestReactionInvalidationKeepsNewHTTPReadCurrent(t *testing.T) {
	base, settings, search := setupStores(t)
	read := &laggedReactionRead{ReactionStore: base.Reaction(), fetched: make(chan struct{}), resume: make(chan struct{})}
	th := setupTestHelper(t, reactionTestStore{base, read}, settings, search, false, true, nil, nil).InitLogin(t).InitBasic(t)
	st := th.Server.Store()
	b, p := th.BasicUser, th.BasicPost
	read.target.Store(p.Id)
	done := make(chan error, 1)
	go func() { _, err := st.Reaction().GetForPost(p.Id, true); done <- err }()
	<-read.fetched
	r := &model.Reaction{PostId: p.Id, UserId: b.Id, EmojiName: "smile"}
	_, err := base.Reaction().Save(r)
	st.Reaction().InvalidateReactionsForPost(p.Id)
	close(read.resume)
	require.NoError(t, err)
	require.NoError(t, <-done)
	got, _, err := th.Client.GetReactions(context.Background(), p.Id)
	require.NoError(t, err)
	require.Len(t, got, 1, "the next authenticated read must see the committed reaction")
	require.Equal(t, b.Id, got[0].UserId)
}
