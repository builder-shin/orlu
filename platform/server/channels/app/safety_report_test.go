// Copyright (c) 2015-present Mattermost, Inc. All Rights Reserved.
// See LICENSE.txt for license information.

package app

import (
	"encoding/json"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/builder-shin/orlu/platform/server/channels/app/internal/accountfilewrite"
	"github.com/builder-shin/orlu/platform/server/public/model"
)

func TestSafetyReportHideRecoveredByReporterDeletion(t *testing.T) {
	th, backend := setupManagedUpload(t)
	r := th.Context
	st := th.Server.Store()
	reporter, _, proof := deletionProof(t, th)
	bot, ae := th.App.CreateBot(r, &model.Bot{Username: "bot" + model.NewId(), OwnerId: reporter.Id})
	require.Nil(t, ae)
	direct, ae := th.App.GetOrCreateDirectChannel(r, reporter.Id, bot.UserId)
	require.Nil(t, ae)
	other, ae := th.App.GetOrCreateDirectChannel(r, th.BasicUser2.Id, bot.UserId)
	require.Nil(t, ae)
	th.App.UpdateConfig(func(c *model.Config) {
		*c.ServiceSettings.SiteURL = "http://127.0.0.1:1"
		*c.ServiceSettings.EnablePermalinkPreviews = true
		*c.ServiceSettings.EnableBasicSafety = true
	})
	db := th.SQLStore.GetMaster().DB()
	botUser, ae := th.App.GetUser(r, bot.UserId)
	require.Nil(t, ae)
	_, _, ae = th.App.GetProfileImage(botUser)
	require.Nil(t, ae)
	var profileKey string
	require.NoError(t, db.Get(&profileKey, "SELECT 'managed-files/'||profilewriteid FROM users WHERE id=$1", bot.UserId))
	profileBefore, err := backend.ReadFile(profileKey)
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, backend.RemoveFile(profileKey)) })
	unfinished := &model.FileInfo{Id: model.NewId(), CreatorId: bot.UserId, ChannelId: direct.Id}
	op, err := accountfilewrite.New(st.AccountFileWrite(), backend).WriteFor(r, unfinished, strings.NewReader("unfinished"), 10, 5<<20, bot.UserId, model.AccountFileWriteBinding{Purpose: model.FilePurposeOriginal, ChannelID: direct.Id}, nil)
	require.NoError(t, err)
	session, ae := th.App.CreateUploadSession(r, &model.UploadSession{Id: model.NewId(), Type: model.UploadTypeAttachment, UserId: bot.UserId, ChannelId: direct.Id, Filename: "partial.txt", FileSize: 10})
	require.Nil(t, ae)
	source := &model.FileInfo{Id: model.NewId(), CreatorId: bot.UserId, ChannelId: direct.Id, Name: "image.png", MimeType: "image/png", Size: 3}
	source.Path = "fixture/" + source.Id + "/original"
	source.PreviewPath = "fixture/" + source.Id + "/preview"
	source.ThumbnailPath = "fixture/" + source.Id + "/thumb"
	for key, value := range map[string]string{source.Path: "one", source.PreviewPath: "two", source.ThumbnailPath: "tri"} {
		_, err := backend.WriteFile(strings.NewReader(value), key)
		require.NoError(t, err)
	}
	_, err = st.FileInfo().Save(r, source)
	require.NoError(t, err)
	botPost, _, ae := th.App.CreatePostAsUser(r, &model.Post{ChannelId: direct.Id, UserId: bot.UserId, Message: "private answer", FileIds: model.StringArray{source.Id}}, "", true)
	require.Nil(t, ae)
	// An imported independent reply can survive without current membership.
	privateReply, err := st.Post().Save(r, &model.Post{ChannelId: direct.Id, UserId: th.BasicUser2.Id, RootId: botPost.Id, Message: "independent historical reply"})
	require.NoError(t, err)
	copy := *source
	copy.Id, copy.CreatorId, copy.ChannelId, copy.PostId = model.NewId(), th.BasicUser2.Id, other.Id, ""
	_, err = st.FileInfo().Save(r, &copy)
	require.NoError(t, err)
	survivor, _, ae := th.App.CreatePostAsUser(r, &model.Post{ChannelId: other.Id, UserId: bot.UserId, Message: "other private answer"}, "", true)
	require.Nil(t, ae)
	reply, _, ae := th.App.CreatePostAsUser(r, &model.Post{ChannelId: other.Id, UserId: th.BasicUser2.Id, RootId: survivor.Id, Message: "independent reply", FileIds: model.StringArray{copy.Id}}, "", true)
	require.Nil(t, ae)
	_, err = db.Exec("INSERT INTO persistentnotifications(postid,createat,lastsentat,deleteat,sentcount) VALUES($1,1,0,0,0)", botPost.Id)
	require.NoError(t, err)
	_, err = db.Exec("INSERT INTO preferences(userid,category,name,value) VALUES ($1,'blocked_user',$2,'true'), ($2,'blocked_user',$1,'true'), ($2,'blocked_user',$3,'true')", reporter.Id, th.BasicUser2.Id, bot.UserId)
	require.NoError(t, err)
	th.LinkUserToTeam(t, reporter, th.BasicTeam)
	th.AddUserToChannel(t, reporter, th.BasicChannel)
	author := reporter.Id
	info, ae := th.App.UploadFileX(r, th.BasicChannel.Id, "report.txt", strings.NewReader("source bytes"), UploadFileSetUserId(author), UploadFileSetTimestamp(time.Now()), UploadFileSetExtractContent(false))
	require.Nil(t, ae)
	post, _, ae := th.App.CreatePostAsUser(r, &model.Post{ChannelId: th.BasicChannel.Id, UserId: author, Message: "source words", FileIds: model.StringArray{info.Id}}, "", true)
	require.Nil(t, ae)
	sharedReply, _, ae := th.App.CreatePostAsUser(r, &model.Post{ChannelId: post.ChannelId, UserId: th.BasicUser2.Id, RootId: post.Id, Message: "independent shared reply"}, "", true)
	require.Nil(t, ae)
	link := th.App.GetSiteURL() + "/" + th.BasicTeam.Name + "/pl/" + post.Id
	peerSession := r.WithSession(&model.Session{UserId: th.BasicUser2.Id, Roles: th.BasicUser2.Roles})
	preview, _, ae := th.App.CreatePostAsUser(peerSession, &model.Post{ChannelId: post.ChannelId, UserId: th.BasicUser2.Id, Message: link}, "", true)
	require.Nil(t, ae)
	require.Equal(t, post.Id, preview.GetProps()[suppressSafetyPermalink])
	before, ae := th.App.GetSinglePost(peerSession, preview.Id, false)
	require.Nil(t, ae)
	readerPreview := th.App.getEmbedsAndImages(peerSession, before, false).GetPreviewPost()
	require.NotNil(t, readerPreview)
	require.Equal(t, post.Id, readerPreview.PostID)
	require.Equal(t, post.Message, readerPreview.Post.Message)
	independent, err := st.Safety().SaveReport(r, th.BasicUser2.Id, model.SafetyReportInput{PostID: post.Id, ReadChannelID: post.ChannelId, Reason: "other", Comment: "independent description"})
	require.NoError(t, err)
	report, err := st.Safety().SaveReport(r, reporter.Id, model.SafetyReportInput{PostID: preview.Id, ReadChannelID: preview.ChannelId, Reason: "rights", Comment: "reporter words"})
	require.NoError(t, err)
	files, err := st.FileInfo().GetForPost(post.Id, true, true, false)
	require.NoError(t, err)
	require.Len(t, files, 1)
	ns := fileFixtureNamespace(t, backend)
	work, err := st.Safety().HideReportPost(r, th.SystemAdminUser.Id, independent.ID, "action taken", ns, files)
	require.NoError(t, err)
	require.NotEmpty(t, work.Keys)
	// The request terminated immediately after the commit. Bytes still exist.
	exists, err := backend.FileExists(info.Path)
	require.NoError(t, err)
	require.True(t, exists)
	events, closeWS := connectFakeWebSocket(t, th, th.BasicUser.Id, "", []model.WebsocketEventType{model.WebsocketEventPostEdited})
	defer closeWS()
	hash := strings.Repeat("4", 64)
	job, err := th.App.acceptAccountDeletion(r, proof, hash)
	require.NoError(t, err)
	deletion := st.AccountDeletion()
	_, _, ae = th.App.CreatePostAsUser(r, &model.Post{ChannelId: direct.Id, UserId: bot.UserId, Message: "late"}, "", true)
	require.NotNil(t, ae)
	progress, err := deletion.Claim(r, job.Lease.JobID, model.NewId(), time.Minute)
	require.NoError(t, err)
	for i, stage := range []func() (bool, error){
		func() (bool, error) { return th.App.purgeAccountFiles(r, progress.Lease, ns) },
		func() (bool, error) { return th.App.purgeAccountPosts(r, progress.Lease, ns) },
		func() (bool, error) { return th.App.purgeAccountMetadata(r, progress.Lease, ns) },
	} {
		done := false
		for i := 0; i < 30 && !done; i++ {
			done, err = stage()
			require.NoError(t, err)
		}
		require.True(t, done)
		if i == 0 {
			require.NoError(t, deletion.ReleaseWorkerLease(r, progress.Lease))
			progress, err = deletion.Claim(r, job.Lease.JobID, model.NewId(), time.Minute)
			require.NoError(t, err)
		}
	}
	current, err := deletion.LookupReceipt(r, hash)
	require.NoError(t, err)
	require.Equal(t, model.AccountDeletionCompleted, current.Status)
	exists, err = backend.FileExists(info.Path)
	require.NoError(t, err)
	require.False(t, exists)
	var count int
	require.NoError(t, th.SQLStore.GetMaster().DB().Get(&count, "SELECT count(*) FROM safetyreports WHERE id=$1 OR reporterid=$2 OR reviewerid=$2 OR targetid=$2", report.ID, reporter.Id))
	require.Zero(t, count)
	for _, key := range []string{source.Path, source.PreviewPath, source.ThumbnailPath} {
		exists, err = backend.FileExists(key)
		require.NoError(t, err)
		require.False(t, exists)
	}
	preserved, err := st.FileInfo().Get(copy.Id)
	require.NoError(t, err)
	for key, value := range map[string]string{preserved.Path: "one", preserved.PreviewPath: "two", preserved.ThumbnailPath: "tri"} {
		data, err := backend.ReadFile(key)
		require.NoError(t, err)
		require.Equal(t, value, string(data))
		t.Cleanup(func() { require.NoError(t, backend.RemoveFile(key)) })
	}
	profileAfter, err := backend.ReadFile(profileKey)
	require.NoError(t, err)
	require.Equal(t, profileBefore, profileAfter)
	unfinishedObject, err := backend.StatManaged(t.Context(), op.ID)
	require.NoError(t, err)
	require.Nil(t, unfinishedObject)
	var pending int
	require.NoError(t, db.Get(&pending, `SELECT (SELECT count(*) FROM uploadsessions WHERE id=$1)+(SELECT count(*) FROM accountfilewrites WHERE id=$2)`, session.Id, op.ID))
	require.Zero(t, pending)
	var correct bool
	require.NoError(t, db.Get(&correct, `SELECT NOT EXISTS(SELECT FROM posts WHERE channelid=$1 AND userid=$2)
		AND NOT EXISTS(SELECT FROM persistentnotifications WHERE postid=$3)
		AND NOT EXISTS(SELECT FROM preferences WHERE category='blocked_user' AND (userid=$4 OR name=$4))
		AND EXISTS(SELECT FROM preferences WHERE category='blocked_user' AND userid=$5 AND name=$2)
		AND EXISTS(SELECT FROM posts WHERE id=$6 AND userid=$2)
		AND EXISTS(SELECT FROM posts WHERE id=$7 AND rootid=$6 AND userid=$5)
		AND EXISTS(SELECT FROM safetyreports WHERE id=$8 AND comment='independent description' AND targetid='' AND postid='')
		AND EXISTS(SELECT FROM posts WHERE id=$11 AND rootid=$12 AND userid=$5)
		AND EXISTS(SELECT FROM bots WHERE userid=$2 AND ownerid<>$4)
		AND NOT EXISTS(SELECT FROM channels WHERE id=$1 AND name=$13)
		AND NOT EXISTS(SELECT FROM channelmembers WHERE channelid=$1 AND userid IN ($2,$4))
		AND EXISTS(SELECT FROM channels WHERE id=$14 AND name=$15)
		AND (SELECT count(*) FROM channelmembers WHERE channelid=$14 AND userid IN ($2,$5))=2
		AND EXISTS(SELECT FROM posts WHERE id=$16 AND channelid=$1 AND rootid=$3 AND userid=$5 AND message='independent historical reply')
		AND EXISTS(SELECT FROM posts WHERE id=$3 AND userid='' AND message='')
		AND EXISTS(SELECT FROM channels WHERE id=$1 AND props @> '{"account_deletion_read_only":true}')
		AND EXISTS(SELECT FROM posts WHERE id=$9 AND message=$10 AND COALESCE(props->>'previewed_post','')='')`, direct.Id, bot.UserId, botPost.Id, reporter.Id, th.BasicUser2.Id, survivor.Id, reply.Id, independent.ID, preview.Id, link, sharedReply.Id, post.Id, model.GetDMNameFromIds(reporter.Id, bot.UserId), other.Id, model.GetDMNameFromIds(th.BasicUser2.Id, bot.UserId), privateReply.Id))
	require.True(t, correct)
	refreshed, ae := th.App.GetSinglePost(peerSession, preview.Id, false)
	require.Nil(t, ae)
	require.Nil(t, th.App.getEmbedsAndImages(peerSession, refreshed, false).GetPreviewPost())
	deadline := time.After(5 * time.Second)
	for {
		select {
		case event := <-events:
			var hidden model.Post
			require.NoError(t, json.Unmarshal([]byte(event.GetData()["post"].(string)), &hidden))
			if hidden.Id != post.Id {
				continue
			}
			require.Equal(t, model.PostTypeAccountDeletedRoot, hidden.Type)
			require.Empty(t, hidden.Message)
			return
		case <-deadline:
			t.Fatal("missing recovered post notification")
		}
	}
}
