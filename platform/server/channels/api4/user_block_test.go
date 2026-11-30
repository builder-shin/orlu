// Copyright (c) 2015-present Mattermost, Inc. All Rights Reserved.
// See LICENSE.txt for license information.

package api4

import (
	"encoding/json"
	"net/http"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/builder-shin/orlu/platform/server/channels/store"
	"github.com/builder-shin/orlu/platform/server/public/model"
	"github.com/builder-shin/orlu/platform/server/public/shared/request"
)

func enableUserBlockTest(t *testing.T) *TestHelper {
	t.Helper()
	th := Setup(t).InitBasic(t)
	th.LoginBasic(t)
	th.App.UpdateConfig(func(cfg *model.Config) { cfg.ServiceSettings.EnableBasicSafety = model.NewPointer(true) })
	return th
}

func TestUserBlockDirectAndGroupMessages(t *testing.T) {
	th := enableUserBlockTest(t)
	ctx := t.Context()
	a, b := th.BasicUser.Id, th.BasicUser2.Id
	dm, _, err := th.Client.CreateDirectChannel(ctx, a, b)
	require.NoError(t, err)
	history := th.CreatePostWithClient(t, th.Client, dm)
	th.LinkUserToTeam(t, th.TeamAdminUser, th.BasicTeam)
	fourth := th.CreateUser(t)
	th.LinkUserToTeam(t, fourth, th.BasicTeam)
	gm, _, err := th.Client.CreateGroupChannel(ctx, []string{a, b, fourth.Id})
	require.NoError(t, err)
	session, _, err := th.Client.CreateUpload(ctx, &model.UploadSession{ChannelId: dm.Id, Filename: "file.txt", FileSize: 4, Type: model.UploadTypeAttachment})
	require.NoError(t, err)
	resp, err := th.Client.DoAPIPut(ctx, "/users/me/blocks/"+b, "")
	require.NoError(t, err)
	resp.Body.Close()
	th.App.UpdateConfig(func(cfg *model.Config) { cfg.ServiceSettings.EnableBasicSafety = new(false) })
	listed, err := th.Client.DoAPIGet(ctx, "/users/me/blocks", "")
	require.NoError(t, err)
	var blocked model.UserBlockList
	require.NoError(t, json.NewDecoder(listed.Body).Decode(&blocked))
	listed.Body.Close()
	require.Equal(t, []string{b}, blocked.UserIDs)
	_, err = th.Client.DoAPIPut(ctx, "/users/me/blocks/"+fourth.Id, "")
	require.Error(t, err)
	_, _, err = th.Client.UploadData(ctx, session.Id, strings.NewReader("data"))
	CheckErrorID(t, err, "app.user_block.direct_unavailable")
	_, _, err = th.Client.UploadFile(ctx, []byte("data"), dm.Id, "file.txt")
	CheckErrorID(t, err, "app.user_block.direct_unavailable")
	_, _, err = th.Client.ExecuteCommandWithTeam(ctx, dm.Id, th.BasicTeam.Id, "/me after")
	CheckErrorID(t, err, "app.user_block.direct_unavailable")
	history.Message = "edited"
	_, _, err = th.Client.UpdatePost(ctx, history.Id, history)
	CheckErrorID(t, err, "app.user_block.direct_unavailable")
	_, appErr := th.App.SaveScheduledPost(th.Context, &model.ScheduledPost{Draft: model.Draft{UserId: a, ChannelId: dm.Id, Message: "later"}, ScheduledAt: model.GetMillis() + 120000}, "")
	require.NotNil(t, appErr)
	require.Equal(t, "app.user_block.direct_unavailable", appErr.Id)
	again, _, err := th.Client.CreateGroupChannel(ctx, []string{a, b, fourth.Id})
	require.NoError(t, err)
	require.Equal(t, gm.Id, again.Id)
	th.CreatePostWithClient(t, th.Client, gm)
	otherTeam := th.CreateTeamWithClient(t, th.SystemAdminClient)
	th.LinkUserToTeam(t, th.BasicUser, otherTeam)
	th.LinkUserToTeam(t, th.BasicUser2, otherTeam)
	_, _, err = th.Client.CreateDirectChannelInTeam(ctx, otherTeam.Id, a, b)
	CheckErrorID(t, err, "app.user_block.direct_unavailable")
	_, _, err = th.Client.GetPost(ctx, history.Id, "")
	require.NoError(t, err)
	_, _, err = th.Client.CreatePost(ctx, &model.Post{ChannelId: dm.Id, Message: "after block"})
	require.Error(t, err)
	_, _, err = th.Client.CreateDirectChannel(ctx, a, b)
	require.NoError(t, err)
	th.LoginBasic2(t)
	_, _, err = th.Client.CreatePost(ctx, &model.Post{ChannelId: dm.Id, Message: "reverse"})
	require.Error(t, err)
	th.CreatePostWithClient(t, th.Client, th.BasicChannel)
	th.LoginTeamAdmin(t)
	_, _, err = th.Client.CreateGroupChannel(ctx, []string{a, b, th.TeamAdminUser.Id})
	CheckErrorID(t, err, "app.user_block.direct_unavailable")
	th.LoginBasic(t)
	resp, err = th.Client.DoAPIDelete(ctx, "/users/me/blocks/"+b)
	require.NoError(t, err)
	resp.Body.Close()
	th.CreatePostWithClient(t, th.Client, dm)
}

func TestUserBlockNotificationRecipients(t *testing.T) {
	th := enableUserBlockTest(t)
	b := th.BasicUser2
	p := &model.Post{Id: model.NewId(), ChannelId: th.BasicChannel.Id, UserId: th.BasicUser.Id, Message: "@" + b.Username}
	require.NoError(t, th.App.Srv().Store().Preference().Save(model.Preferences{{UserId: b.Id, Category: "blocked_user", Name: p.UserId, Value: "true"}}))
	mentions, err := th.App.SendNotifications(th.Context, p, th.BasicTeam, th.BasicChannel, th.BasicUser, nil, false)
	require.NoError(t, err)
	require.NotContains(t, mentions, b.Id)
}

func TestUserBlockMutualUnblockAndDeletion(t *testing.T) {
	th := enableUserBlockTest(t)
	ctx := t.Context()
	a, b := th.BasicUser.Id, th.BasicUser2.Id
	const route = "/users/me/blocks"
	list := func() []string {
		t.Helper()
		resp, err := th.Client.DoAPIGet(ctx, route, "")
		require.NoError(t, err)
		defer resp.Body.Close()
		var got struct {
			IDs []string `json:"user_ids"`
		}
		require.NoError(t, json.NewDecoder(resp.Body).Decode(&got))
		require.NotNil(t, got.IDs)
		return got.IDs
	}
	require.Empty(t, list())
	for _, id := range []string{th.CreateUser(t).Id, model.NewId()} {
		resp, err := th.Client.DoAPIPut(ctx, route+"/"+id, "")
		require.Error(t, err)
		require.Equal(t, http.StatusNotFound, resp.StatusCode)
	}
	resp, err := th.Client.DoAPIPut(ctx, route+"/"+b, "")
	require.NoError(t, err)
	resp.Body.Close()
	require.Equal(t, []string{b}, list())
	prefs := model.Preferences{{UserId: a, Category: "unrelated", Name: "x", Value: "true"}, {UserId: a, Category: "blocked_user", Name: b, Value: "true"}}
	_, err = th.Client.UpdatePreferences(ctx, a, prefs)
	require.Error(t, err)
	_, err = th.Client.DeletePreferences(ctx, a, prefs)
	CheckErrorID(t, err, "app.user_block.reserved")
	for _, op := range []func() error{
		func() error { _, err := th.LocalClient.UpdatePreferences(ctx, a, prefs); return err },
		func() error { _, err := th.LocalClient.DeletePreferences(ctx, a, prefs); return err },
	} {
		CheckErrorID(t, op(), "app.user_block.reserved")
	}
	all, _, err := th.Client.GetPreferences(ctx, a)
	require.NoError(t, err)
	require.Contains(t, all, prefs[1])
	require.NotContains(t, all, prefs[0])
	th.LoginBasic2(t)
	resp, err = th.Client.DoAPIPut(ctx, route+"/"+a, "")
	require.NoError(t, err)
	resp.Body.Close()
	th.LoginBasic(t)
	for i := 0; i < 2; i++ {
		resp, err = th.Client.DoAPIDelete(ctx, route+"/"+b)
		require.NoError(t, err)
		resp.Body.Close()
	}
	require.Empty(t, list())
	th.LoginBasic2(t)
	require.Equal(t, []string{a}, list())
}

func TestUserBlockExistingConversationEligibility(t *testing.T) {
	th := enableUserBlockTest(t)
	a, b := th.BasicUser.Id, th.BasicUser2.Id
	ctx := t.Context()
	dm, _, err := th.Client.CreateDirectChannel(ctx, a, b)
	require.NoError(t, err)
	history := th.CreatePostWithClient(t, th.Client, dm)
	require.Nil(t, th.App.RemoveUserFromTeam(th.Context, th.BasicTeam.Id, b, th.SystemAdminUser.Id))
	_, _, err = th.Client.GetPost(ctx, history.Id, "")
	require.NoError(t, err)
	resp, err := th.Client.DoAPIPut(ctx, "/users/me/blocks/"+b, "")
	require.NoError(t, err)
	resp.Body.Close()
	resp, err = th.Client.DoAPIDelete(ctx, "/users/me/blocks/"+b)
	require.NoError(t, err)
	resp.Body.Close()
	_, _, err = th.Client.CreatePost(ctx, &model.Post{ChannelId: dm.Id, Message: "still read only"})
	CheckErrorID(t, err, "api.post.create_post.can_not_post_in_restricted_dm.error")
}

func TestUserBlockOwnWebsocketAndSharedPost(t *testing.T) {
	th := enableUserBlockTest(t)
	ctx := t.Context()
	a, b := th.BasicUser, th.BasicUser2
	wa := th.CreateConnectedWebSocketClient(t)
	defer wa.Close()
	th.LoginBasic2(t)
	wb := th.CreateConnectedWebSocketClient(t)
	defer wb.Close()
	resp, err := th.Client.DoAPIPut(ctx, "/users/me/blocks/"+a.Id, "")
	require.NoError(t, err)
	resp.Body.Close()
	wait := func(w *model.WebSocketClient, kind model.WebsocketEventType, match func(*model.WebSocketEvent) bool) *model.WebSocketEvent {
		t.Helper()
		timer := time.NewTimer(10 * time.Second)
		defer timer.Stop()
		for {
			select {
			case ev := <-w.EventChannel:
				if ev != nil && ev.EventType() == kind && match(ev) {
					return ev
				}
			case <-timer.C:
				t.Fatal("websocket event missing")
			}
		}
	}
	own := wait(wb, model.WebsocketEventPreferencesChanged, func(e *model.WebSocketEvent) bool {
		return strings.Contains(e.GetData()["preferences"].(string), "blocked_user")
	})
	require.Equal(t, b.Id, own.GetBroadcast().UserId)
	th.LoginBasic(t)
	p, _, err := th.Client.CreatePost(ctx, &model.Post{ChannelId: th.BasicChannel.Id, Message: "@" + b.Username + " shared text"})
	require.NoError(t, err)
	for _, tc := range []struct {
		ws     *model.WebSocketClient
		silent bool
	}{{wa, false}, {wb, true}} {
		ev := wait(tc.ws, model.WebsocketEventPosted, func(e *model.WebSocketEvent) bool {
			v, _ := e.GetData()["post"].(string)
			return strings.Contains(v, p.Id)
		})
		var got model.Post
		require.NoError(t, json.Unmarshal([]byte(ev.GetData()["post"].(string)), &got))
		require.Equal(t, p.Message, got.Message)
		require.Equal(t, tc.silent, got.IsNotificationSuppressed())
		if tc.silent {
			require.Equal(t, "[]", ev.GetData()["mentions"])
			require.Equal(t, true, got.GetProp(model.PostPropsMentionHighlightDisabled))
		}
	}
}

func TestUserBlockCurrentAdminAndUnavailableTargets(t *testing.T) {
	th := enableUserBlockTest(t)
	ctx := t.Context()
	route := "/users/me/blocks/"
	_, err := th.Client.DoAPIPut(ctx, route+th.BasicUser.Id, "")
	CheckErrorID(t, err, "app.user_block.self")
	other := th.CreateUser(t)
	foreign := th.CreateTeamWithClient(t, th.SystemAdminClient)
	th.LinkUserToTeam(t, other, foreign)
	_, err = th.Client.DoAPIPut(ctx, route+other.Id, "")
	CheckErrorID(t, err, "app.user_block.target_unavailable")
	res, err := th.SystemAdminClient.DoAPIPut(ctx, route+other.Id, "")
	require.NoError(t, err)
	res.Body.Close()
	appErr := th.App.UpdateUserActive(th.Context, other.Id, false)
	require.Nil(t, appErr)
	_, err = th.SystemAdminClient.DoAPIPut(ctx, route+other.Id, "")
	CheckErrorID(t, err, "app.user_block.target_unavailable")
	res, err = th.SystemAdminClient.DoAPIDelete(ctx, route+other.Id)
	require.NoError(t, err)
	res.Body.Close()
	res, err = th.Client.DoAPIPut(ctx, route+th.BasicUser2.Id, "")
	require.NoError(t, err)
	res.Body.Close()
	all, _, err := th.SystemAdminClient.GetPreferences(ctx, th.BasicUser.Id)
	require.NoError(t, err)
	for _, pref := range all {
		require.NotEqual(t, "blocked_user", pref.Category)
	}
	_, _, err = th.SystemAdminClient.GetPreferencesByCategory(ctx, th.BasicUser.Id, "blocked_user")
	require.Error(t, err)
}

// Delay the first HTTP request after its real SQL transaction commits and
// before the app can publish its preference event.
type delayedBlockStore struct {
	store.Store
	safety *delayedBlockCommit
}

func (s delayedBlockStore) Safety() store.SafetyStore { return s.safety }

type delayedBlockCommit struct {
	store.SafetyStore
	firstEnabled       bool
	committed, release chan struct{}
}

func (s *delayedBlockCommit) SetUserBlock(r request.CTX, owner, target string, enabled, admin bool, readable []string) error {
	err := s.SafetyStore.SetUserBlock(r, owner, target, enabled, admin, readable)
	if err == nil && enabled == s.firstEnabled {
		close(s.committed)
		select {
		case <-s.release:
		case <-r.Context().Done():
			return r.Context().Err()
		}
	}
	return err
}

func TestUserBlockReorderedInvalidations(t *testing.T) {
	for _, first := range []bool{true, false} {
		name := "delete then put"
		if first {
			name = "put then delete"
		}
		t.Run(name, func(t *testing.T) {
			db, settings, search := setupStores(t)
			wait := &delayedBlockCommit{db.Safety(), first, make(chan struct{}), make(chan struct{})}
			th := setupTestHelper(t, delayedBlockStore{db, wait}, settings, search, false, true, func(c *model.Config) { c.ServiceSettings.EnableBasicSafety = new(true) }, nil)
			th.InitLogin(t).InitBasic(t)
			th.LoginBasic(t)
			second, observer := model.NewAPIv4Client(th.Client.URL), model.NewAPIv4Client(th.Client.URL)
			th.LoginBasicWithClient(t, second)
			th.LoginBasicWithClient(t, observer)
			ws := th.CreateConnectedWebSocketClientWithClient(t, observer)
			defer ws.Close()
			release := sync.OnceFunc(func() { close(wait.release) })
			defer release()
			ctx := t.Context()
			target := th.BasicUser2.Id
			if !first {
				require.NoError(t, db.Safety().SetUserBlock(th.Context, th.BasicUser.Id, target, true, false, nil))
			}
			const base = "/users/me/blocks"
			change := func(c *model.Client4, enabled bool) error {
				var resp *http.Response
				var err error
				if enabled {
					resp, err = c.DoAPIPut(ctx, base+"/"+target, "")
				} else {
					resp, err = c.DoAPIDelete(ctx, base+"/"+target)
				}
				if err == nil {
					resp.Body.Close()
				}
				return err
			}
			done := make(chan error, 1)
			go func() { done <- change(th.Client, first) }()
			select {
			case <-wait.committed:
			case <-time.After(8 * time.Second):
				t.Fatal("first transaction did not commit")
			}
			require.NoError(t, change(second, !first))
			release()
			require.NoError(t, <-done)
			for _, enabled := range []bool{!first, first} {
				kind := model.WebsocketEventPreferencesDeleted
				if enabled {
					kind = model.WebsocketEventPreferencesChanged
				}
				timer := time.NewTimer(5 * time.Second)
			event:
				for {
					select {
					case ev := <-ws.EventChannel:
						if ev != nil && (ev.EventType() == model.WebsocketEventPreferencesChanged || ev.EventType() == model.WebsocketEventPreferencesDeleted) && strings.Contains(ev.GetData()["preferences"].(string), "blocked_user") {
							require.Equal(t, kind, ev.EventType())
							require.Equal(t, true, ev.GetData()["user_blocks_changed"])
							require.Equal(t, th.BasicUser.Id, ev.GetBroadcast().UserId)
							break event
						}
					case <-timer.C:
						t.Fatal("missing owner invalidation")
					}
				}
				timer.Stop()
				// Third connection consumes only the marker and fetches the primary snapshot.
				resp, err := observer.DoAPIGet(ctx, base, "")
				require.NoError(t, err)
				var snapshot model.UserBlockList
				require.NoError(t, json.NewDecoder(resp.Body).Decode(&snapshot))
				resp.Body.Close()
				primary, err := db.Safety().BlockRelations(th.Context, th.BasicUser.Id, nil, false)
				require.NoError(t, err)
				require.Equal(t, primary, snapshot.UserIDs)
				if first {
					require.Empty(t, snapshot.UserIDs)
				} else {
					require.Equal(t, []string{target}, snapshot.UserIDs)
				}
			}
		})
	}
}
