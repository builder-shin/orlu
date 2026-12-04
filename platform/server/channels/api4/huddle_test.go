// Copyright (c) 2015-present Mattermost, Inc. All Rights Reserved.
// See LICENSE.txt for license information.

package api4

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/builder-shin/orlu/platform/server/channels/app"
	"github.com/builder-shin/orlu/platform/server/public/model"
)

func TestHuddleAPI(t *testing.T) {
	th := Setup(t).InitBasic(t)
	ctx := t.Context()

	// Fake Cloudflare Realtime/TURN: only session creation and ICE servers are needed for join.
	cf := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.HasSuffix(r.URL.Path, "/sessions/new") {
			_, _ = w.Write([]byte(`{"sessionId":"cf-session"}`))
			return
		}
		_, _ = w.Write([]byte(`{"iceServers":{"urls":["stun:stun.example.com:3478"]}}`))
	}))
	defer cf.Close()
	defer app.SetCloudflareRealtimeBaseURLForTesting(cf.URL)()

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
