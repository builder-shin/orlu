// Copyright (c) 2015-present Mattermost, Inc. All Rights Reserved.
// See LICENSE.txt for license information.

package api4

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"testing"

	"github.com/builder-shin/orlu/platform/server/channels/store/sqlstore"
	"github.com/builder-shin/orlu/platform/server/public/model"
	"github.com/stretchr/testify/require"
)

func TestDeletionConversationHTTP(t *testing.T) {
	if testing.Short() {
		t.SkipNow()
	}
	var th *TestHelper
	var sqlDB *sqlstore.SqlStore
	if mainHelper.Options.RunParallel {
		stores, db, settings, search := mainHelper.GetNewStores(t)
		sqlDB = db
		t.Cleanup(stores.Close)
		th = setupTestHelper(t, stores, settings, search, false, true, nil, nil)
		th.InitLogin(t)
	} else {
		th = Setup(t)
		sqlDB = mainHelper.GetSQLStore()
	}
	th.InitBasic(t)
	require.NoError(t, sqlstore.WithVerifiedDeletionNamespace(th.Server.Platform().GetConfigStore().TryLockAccountDeletion, func() (*model.AccountFileNamespace, error) {
		return &model.AccountFileNamespace{StorageID: strings.Repeat("f", 64), Prefix: "disposable"}, nil
	})(sqlDB))
	t.Cleanup(func() { require.NoError(t, sqlstore.WithVerifiedDeletionNamespace(nil, nil)(sqlDB)) })
	require.NoError(t, sqlstore.WithServiceSettings(func() *model.ServiceSettings { return &th.App.Config().ServiceSettings })(sqlDB))
	t.Cleanup(func() { require.NoError(t, sqlstore.WithServiceSettings(nil)(sqlDB)) })
	th.LoginBasic(t)
	th.App.UpdateConfig(func(c *model.Config) { *c.ServiceSettings.EnableSelfServiceAccountDeletion = true })
	ctx := t.Context()
	a, b := th.BasicUser2, th.BasicUser
	session, ae := th.App.CreateSession(th.Context, &model.Session{UserId: a.Id, ExpiresAt: model.GetMillis() + 600000})
	require.Nil(t, ae)
	proof, ae := th.App.AuthorizeAccountDeletion(th.Context.WithSession(session), &model.AccountDeletionRequest{Password: a.Password})
	require.Nil(t, ae)
	dm, ae := th.App.GetOrCreateDirectChannelInTeam(th.Context, th.BasicTeam.Id, a.Id, b.Id)
	require.Nil(t, ae)
	th.LinkUserToTeam(t, th.SystemAdminUser, th.BasicTeam)
	gm, ae := th.App.CreateGroupChannelInTeam(th.Context, th.BasicTeam.Id, []string{a.Id, b.Id, th.SystemAdminUser.Id}, b.Id)
	require.Nil(t, ae)
	rawPatch := func(value bool) (*http.Response, error) {
		return th.Client.DoAPIPutJSON(ctx, "/channels/"+dm.Id+"/patch", map[string]any{"header": fmt.Sprintf("header-%t", value), "props": map[string]bool{model.ChannelPropAccountDeletionReadOnly: value}})
	}
	raw, err := rawPatch(true)
	require.NoError(t, err)
	var patched model.Channel
	require.NoError(t, json.NewDecoder(raw.Body).Decode(&patched))
	raw.Body.Close()
	require.NotContains(t, patched.Props, model.ChannelPropAccountDeletionReadOnly)
	// Seed a file written before managed multipart uploads were introduced.
	path := "conversation-tests/" + model.NewId() + ".txt"
	_, ae = th.App.WriteFile(strings.NewReader("conversation attachment"), path)
	require.Nil(t, ae)
	t.Cleanup(func() { require.Nil(t, th.App.RemoveFile(path)) })
	file, err := th.Server.Store().FileInfo().Save(th.Context, &model.FileInfo{CreatorId: b.Id, ChannelId: dm.Id, Name: "history.txt", Path: path, Size: 23, MimeType: "text/plain"})
	require.NoError(t, err)
	fileID := file.Id
	post, _, err := th.Client.CreatePost(ctx, &model.Post{ChannelId: dm.Id, Message: "before", FileIds: []string{fileID}})
	require.NoError(t, err)
	reply, _, err := th.Client.CreatePost(ctx, &model.Post{ChannelId: dm.Id, RootId: post.Id, Message: "prior reply"})
	require.NoError(t, err)
	post.Message = "revised before acceptance"
	_, _, err = th.Client.UpdatePost(ctx, post.Id, post)
	require.NoError(t, err)
	prior, err := th.Server.Store().Post().GetEditHistoryForPost(post.Id)
	require.NoError(t, err)
	require.NotEmpty(t, prior)
	st := th.Server.Store()
	th.Server.SetLicense(model.NewTestLicense("ldap"))
	unlinked := newSchemeAdminTestLdapGroup(t, th)
	linked := newSchemeAdminTestLdapGroup(t, th)
	_, err = st.Group().CreateGroupSyncable(model.NewGroupChannel(linked.Id, gm.Id, true))
	require.NoError(t, err)
	_, err = st.AccountDeletion().Accept(th.Context, proof, strings.Repeat("7", 64))
	require.NoError(t, err)
	patch := &model.GroupSyncablePatch{AutoAdd: model.NewPointer(false)}
	_, res, err := th.SystemAdminClient.LinkGroupSyncable(ctx, unlinked.Id, gm.Id, model.GroupSyncableTypeChannel, patch)
	require.Error(t, err)
	require.Equal(t, http.StatusBadRequest, res.StatusCode)
	_, err = st.Group().GetGroupSyncable(unlinked.Id, th.BasicTeam.Id, model.GroupSyncableTypeTeam)
	require.Error(t, err)
	_, res, err = th.SystemAdminClient.PatchGroupSyncable(ctx, linked.Id, gm.Id, model.GroupSyncableTypeChannel, patch)
	require.Error(t, err)
	require.Equal(t, http.StatusBadRequest, res.StatusCode)
	res, err = th.SystemAdminClient.UnlinkGroupSyncable(ctx, linked.Id, gm.Id, model.GroupSyncableTypeChannel)
	require.Error(t, err)
	require.Equal(t, http.StatusBadRequest, res.StatusCode)
	historical, err := st.Group().GetGroupSyncable(linked.Id, gm.Id, model.GroupSyncableTypeChannel)
	require.NoError(t, err)
	require.True(t, historical.AutoAdd)
	require.Zero(t, historical.DeleteAt)
	for _, purged := range []bool{false, true} {
		if purged {
			db := st.GetInternalMasterDB()
			_, err = db.Exec("DELETE FROM channelmembers WHERE userid=$1", a.Id)
			require.NoError(t, err)
			_, err = db.Exec("DELETE FROM users WHERE id=$1", a.Id)
			require.NoError(t, err)
		}
		raw, err := rawPatch(false)
		require.Error(t, err)
		require.Equal(t, http.StatusBadRequest, raw.StatusCode)
		raw.Body.Close()
		teams, _, err := th.Client.GetDirectOrGroupMessageMembersCommonTeams(ctx, dm.Id)
		require.NoError(t, err)
		require.Empty(t, teams)
		history, _, err := th.Client.GetPostThread(ctx, post.Id, "", false)
		require.NoError(t, err)
		require.Equal(t, reply.Message, history.Posts[reply.Id].Message)
		data, _, err := th.Client.GetFile(ctx, fileID)
		require.NoError(t, err)
		require.Equal(t, "conversation attachment", string(data))
		denied := func(resp *model.Response, err error) {
			t.Helper()
			require.Error(t, err)
			require.NotNil(t, resp)
			require.Contains(t, []int{http.StatusBadRequest, http.StatusForbidden}, resp.StatusCode)
		}
		_, resp, err := th.Client.CreatePost(ctx, &model.Post{ChannelId: dm.Id, Message: "after"})
		denied(resp, err)
		_, resp, err = th.SystemAdminClient.CreatePost(ctx, &model.Post{ChannelId: gm.Id, Message: "admin"})
		denied(resp, err)
		_, resp, err = th.Client.UploadFile(ctx, []byte("late"), dm.Id, "late.txt")
		denied(resp, err)
		_, resp, err = th.Client.SaveReaction(ctx, &model.Reaction{PostId: post.Id, UserId: b.Id, EmojiName: "smile"})
		denied(resp, err)
		_, resp, err = th.Client.ExecuteCommandWithTeam(ctx, dm.Id, th.BasicTeam.Id, "/echo late")
		denied(resp, err)
		_, resp, err = th.Client.CreateScheduledPost(ctx, &model.ScheduledPost{Draft: model.Draft{UserId: b.Id, ChannelId: dm.Id, Message: "late"}, ScheduledAt: model.GetMillis() + 600000})
		denied(resp, err)
		_, resp, err = th.Client.RestorePostVersion(ctx, post.Id, prior[0].Id)
		denied(resp, err)
		resp, err = th.Client.DeletePost(ctx, post.Id)
		denied(resp, err)
		_, resp, err = th.Client.PatchChannel(ctx, dm.Id, &model.ChannelPatch{Header: model.NewPointer("late")})
		denied(resp, err)
		convert, err := th.Client.DoAPIPostJSON(ctx, "/channels/"+gm.Id+"/convert_to_channel", &model.GroupMessageConversionRequestBody{TeamID: th.BasicTeam.Id, Name: "conversation", DisplayName: "Conversation"})
		require.Error(t, err)
		require.Equal(t, http.StatusBadRequest, convert.StatusCode)
		convert.Body.Close()
	}
}
