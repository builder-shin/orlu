// Copyright (c) 2015-present Mattermost, Inc. All Rights Reserved.
// See LICENSE.txt for license information.

package api4

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/builder-shin/orlu/platform/server/channels/app"
	"github.com/builder-shin/orlu/platform/server/public/model"
)

// fakeCloudflare serves only what join needs: session creation and ICE servers.
func fakeCloudflare(t *testing.T) {
	cf := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.HasSuffix(r.URL.Path, "/sessions/new") {
			_, _ = w.Write([]byte(`{"sessionId":"cf-session"}`))
			return
		}
		_, _ = w.Write([]byte(`{"iceServers":{"urls":["stun:stun.example.com:3478"]}}`))
	}))
	t.Cleanup(cf.Close)
	t.Cleanup(app.SetCloudflareRealtimeBaseURLForTesting(cf.URL))
}

func TestHuddleAPI(t *testing.T) {
	th := Setup(t).InitBasic(t)
	ctx := t.Context()
	fakeCloudflare(t)

	joinURL := "/channels/" + th.BasicChannel.Id + "/huddle/join"

	_, err := th.Client.DoAPIPost(ctx, joinURL, "")
	require.Error(t, err)
	resp, err := th.Client.DoAPIPost(ctx, joinURL, "")
	require.Error(t, err)
	assert.Equal(t, http.StatusNotFound, resp.StatusCode)
	assert.Equal(t, "no-store", resp.Header.Get("Cache-Control"))

	th.App.UpdateConfig(func(cfg *model.Config) { cfg.ServiceSettings.EnableHuddles = model.NewPointer(true) })

	resp, err = th.Client.DoAPIPost(ctx, joinURL, "")
	require.NoError(t, err)
	assert.Equal(t, "no-store", resp.Header.Get("Cache-Control"))
	var joined model.HuddleJoinResponse
	require.NoError(t, json.NewDecoder(resp.Body).Decode(&joined))
	resp.Body.Close()
	require.NotNil(t, joined.Huddle)
	huddleID := joined.Huddle.Id

	// A user outside the channel's team cannot join.
	other := th.CreateClient()
	outsider := th.CreateUser(t)
	_, _, err = other.Login(ctx, outsider.Email, outsider.Password)
	require.NoError(t, err)
	resp, err = other.DoAPIPost(ctx, joinURL, "")
	require.Error(t, err)
	assert.Equal(t, http.StatusForbidden, resp.StatusCode)

	mine := func() []model.HuddleWithParticipants {
		resp, err := th.Client.DoAPIGet(ctx, "/users/me/huddles", "")
		require.NoError(t, err)
		defer resp.Body.Close()
		var list []model.HuddleWithParticipants
		require.NoError(t, json.NewDecoder(resp.Body).Decode(&list))
		return list
	}
	list := mine()
	require.Len(t, list, 1)
	assert.Equal(t, huddleID, list[0].Huddle.Id)

	base := "/huddles/" + huddleID
	// Unknown field, null body and empty body are all 400.
	for _, body := range []string{`{"bogus":1}`, `null`, ``} {
		resp, err = th.Client.DoAPIPut(ctx, base+"/me", body)
		require.Error(t, err, body)
		assert.Equal(t, http.StatusBadRequest, resp.StatusCode, body)
		resp, err = th.Client.DoAPIPost(ctx, base+"/publish", body)
		require.Error(t, err, body)
		assert.Equal(t, http.StatusBadRequest, resp.StatusCode, body)
	}

	_, err = th.Client.DoAPIPut(ctx, base+"/me", `{"muted":true}`)
	require.NoError(t, err)
	_, err = th.Client.DoAPIPost(ctx, base+"/heartbeat", "")
	require.NoError(t, err)

	_, err = th.Client.DoAPIPost(ctx, base+"/leave", "")
	require.NoError(t, err)
	assert.Empty(t, mine())
}

// A user removed from the channel no longer gets its events, so they are told directly that they left.
func TestHuddleAPIRemovedMemberIsTold(t *testing.T) {
	th := Setup(t).InitBasic(t)
	fakeCloudflare(t)
	th.App.UpdateConfig(func(cfg *model.Config) { cfg.ServiceSettings.EnableHuddles = model.NewPointer(true) })

	client2 := th.CreateClient()
	th.LoginBasic2WithClient(t, client2)
	ws := th.CreateConnectedWebSocketClientWithClient(t, client2)

	res, appErr := th.App.JoinHuddle(th.Context, th.BasicUser2.Id, th.BasicChannel.Id)
	require.Nil(t, appErr)
	require.Nil(t, th.App.RemoveUserFromChannel(th.Context, th.BasicUser2.Id, th.BasicUser.Id, th.BasicChannel))

	timeout := time.After(5 * time.Second)
	for {
		select {
		case ev := <-ws.EventChannel:
			if ev.EventType() != model.WebsocketEventHuddleParticipantLeft {
				continue
			}
			assert.Equal(t, res.Huddle.Id, ev.GetData()["huddle_id"])
			assert.Equal(t, th.BasicUser2.Id, ev.GetData()["user_id"])
			return
		case <-timeout:
			require.FailNow(t, "removed user got no huddle_participant_left event")
		}
	}
}
