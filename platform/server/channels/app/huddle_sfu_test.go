// Copyright (c) 2015-present Mattermost, Inc. All Rights Reserved.
// See LICENSE.txt for license information.

package app

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/builder-shin/orlu/platform/server/public/model"
)

func newTestCloudflareSFU(t *testing.T, h http.HandlerFunc) huddleSFU {
	t.Helper()
	ts := httptest.NewServer(h)
	t.Cleanup(ts.Close)
	s := &model.ServiceSettings{
		HuddleCloudflareAppId:           model.NewPointer("APPID"),
		HuddleCloudflareAppSecret:       model.NewPointer("SECRET"),
		HuddleCloudflareTurnKeyId:       model.NewPointer("KEYID"),
		HuddleCloudflareTurnKeyApiToken: model.NewPointer("TURNTOKEN"),
	}
	return newCloudflareSFU(ts.URL, s, ts.Client())
}

func readBody(t *testing.T, r *http.Request) map[string]any {
	t.Helper()
	b, err := io.ReadAll(r.Body)
	require.NoError(t, err)
	m := map[string]any{}
	require.NoError(t, json.Unmarshal(b, &m))
	return m
}

func TestCloudflareSFUNewSession(t *testing.T) {
	sfu := newTestCloudflareSFU(t, func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, http.MethodPost, r.Method)
		assert.Equal(t, "/apps/APPID/sessions/new", r.URL.Path)
		assert.Equal(t, "Bearer SECRET", r.Header.Get("Authorization"))
		_, _ = w.Write([]byte(`{"sessionId":"S1"}`))
	})
	id, err := sfu.NewSession(context.Background())
	require.NoError(t, err)
	assert.Equal(t, "S1", id)
}

func TestCloudflareSFUPublish(t *testing.T) {
	sfu := newTestCloudflareSFU(t, func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, "/apps/APPID/sessions/S1/tracks/new", r.URL.Path)
		b := readBody(t, r)
		assert.Equal(t, map[string]any{"type": "offer", "sdp": "OFFER"}, b["sessionDescription"])
		assert.Equal(t, []any{map[string]any{"location": "local", "mid": "0", "trackName": "mic"}}, b["tracks"])
		_, _ = w.Write([]byte(`{"sessionDescription":{"type":"answer","sdp":"ANSWER"},"tracks":[{"mid":"0","trackName":"mic"}]}`))
	})
	res, err := sfu.PublishTracks(context.Background(), "S1",
		model.SessionDescription{Type: "offer", SDP: "OFFER"},
		[]model.HuddleLocalTrack{{Mid: "0", TrackName: "mic"}})
	require.NoError(t, err)
	assert.Equal(t, &model.SessionDescription{Type: "answer", SDP: "ANSWER"}, res.SessionDescription)
	require.Len(t, res.Tracks, 1)
	assert.Equal(t, "mic", res.Tracks[0].TrackName)
	assert.False(t, res.RequiresImmediateRenegotiation)
}

func TestCloudflareSFUPull(t *testing.T) {
	sfu := newTestCloudflareSFU(t, func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, "/apps/APPID/sessions/S1/tracks/new", r.URL.Path)
		b := readBody(t, r)
		assert.Equal(t, []any{map[string]any{"location": "remote", "sessionId": "S2", "trackName": "mic"}}, b["tracks"])
		_, _ = w.Write([]byte(`{"requiresImmediateRenegotiation":true,"sessionDescription":{"type":"offer","sdp":"O"},"tracks":[{"mid":"3","trackName":"mic","errorCode":"bad"}]}`))
	})
	res, err := sfu.PullTracks(context.Background(), "S1", []cloudflareRemoteTrack{{SessionID: "S2", TrackName: "mic"}})
	require.NoError(t, err)
	assert.True(t, res.RequiresImmediateRenegotiation)
	require.Len(t, res.Tracks, 1)
	assert.Equal(t, "3", res.Tracks[0].Mid)
	assert.Equal(t, "bad", res.Tracks[0].Error)
}

func TestCloudflareSFURenegotiateAndClose(t *testing.T) {
	var paths []string
	sfu := newTestCloudflareSFU(t, func(w http.ResponseWriter, r *http.Request) {
		paths = append(paths, r.Method+" "+r.URL.Path)
		b := readBody(t, r)
		if r.URL.Path == "/apps/APPID/sessions/S1/tracks/close" {
			assert.Equal(t, []any{map[string]any{"mid": "0"}}, b["tracks"])
			assert.Equal(t, true, b["force"])
		}
		_, _ = w.Write([]byte(`{"tracks":[]}`))
	})
	require.NoError(t, sfu.Renegotiate(context.Background(), "S1", model.SessionDescription{Type: "answer", SDP: "A"}))
	_, err := sfu.CloseTracks(context.Background(), "S1", []string{"0"}, nil, true)
	require.NoError(t, err)
	assert.Equal(t, []string{"PUT /apps/APPID/sessions/S1/renegotiate", "PUT /apps/APPID/sessions/S1/tracks/close"}, paths)
}

func TestCloudflareSFUErrorBody(t *testing.T) {
	sfu := newTestCloudflareSFU(t, func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`{"errorCode":"SESSION_ERROR","errorDescription":"boom"}`))
	})
	_, err := sfu.PublishTracks(context.Background(), "S1", model.SessionDescription{}, nil)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "SESSION_ERROR")
}

func TestCloudflareSFUHTTPError(t *testing.T) {
	sfu := newTestCloudflareSFU(t, func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "nope", http.StatusUnauthorized)
	})
	_, err := sfu.NewSession(context.Background())
	require.Error(t, err)
}

func TestCloudflareICEServersFiltersPort53(t *testing.T) {
	sfu := newTestCloudflareSFU(t, func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, "/turn/keys/KEYID/credentials/generate-ice-servers", r.URL.Path)
		assert.Equal(t, "Bearer TURNTOKEN", r.Header.Get("Authorization"))
		assert.Equal(t, map[string]any{"ttl": float64(14400)}, readBody(t, r))
		_, _ = w.Write([]byte(`{"iceServers":[
			{"urls":["stun:stun.cloudflare.com:3478","stun:stun.cloudflare.com:53"]},
			{"urls":["turn:turn.cloudflare.com:53?transport=udp","turn:turn.cloudflare.com:3478?transport=udp","turns:turn.cloudflare.com:443?transport=tcp"],"username":"u","credential":"c"},
			{"urls":["turn:turn.cloudflare.com:53?transport=udp"],"username":"u","credential":"c"}]}`))
	})
	got, err := sfu.ICEServers(context.Background())
	require.NoError(t, err)
	assert.Equal(t, []model.HuddleICEServer{
		{URLs: []string{"stun:stun.cloudflare.com:3478"}},
		{URLs: []string{"turn:turn.cloudflare.com:3478?transport=udp", "turns:turn.cloudflare.com:443?transport=tcp"}, Username: "u", Credential: "c"},
	}, got)
}

func TestCloudflareICEServersSingleObject(t *testing.T) {
	sfu := newTestCloudflareSFU(t, func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`{"iceServers":{"urls":["stun:a:3478"]}}`))
	})
	got, err := sfu.ICEServers(context.Background())
	require.NoError(t, err)
	require.Len(t, got, 1)
}
