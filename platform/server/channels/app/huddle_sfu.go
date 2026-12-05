// Copyright (c) 2015-present Mattermost, Inc. All Rights Reserved.
// See LICENSE.txt for license information.

package app

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/builder-shin/orlu/platform/server/public/model"
)

var cloudflareRealtimeBaseURL = "https://rtc.live.cloudflare.com/v1"

const (
	cloudflareRequestTimeout = 10 * time.Second
	cloudflareTurnTTL        = 14400
)

type huddleSFU interface {
	NewSession(ctx context.Context) (string, error)
	PublishTracks(ctx context.Context, sessionID string, offer model.SessionDescription, tracks []model.HuddleLocalTrack) (*model.HuddleSDPResponse, error)
	PullTracks(ctx context.Context, sessionID string, remote []cloudflareRemoteTrack) (*model.HuddleSDPResponse, error)
	Renegotiate(ctx context.Context, sessionID string, answer model.SessionDescription) error
	CloseTracks(ctx context.Context, sessionID string, mids []string, offer *model.SessionDescription, force bool) (*model.HuddleSDPResponse, error)
	ICEServers(ctx context.Context) ([]model.HuddleICEServer, error)
}

type cloudflareRemoteTrack struct{ SessionID, TrackName string }

// Cloudflare wire format (camelCase), kept private from our snake_case API models.
type cfSessionDescription struct {
	Type string `json:"type"`
	SDP  string `json:"sdp"`
}

type cfTrack struct {
	Location  string `json:"location,omitempty"`
	Mid       string `json:"mid,omitempty"`
	TrackName string `json:"trackName,omitempty"`
	SessionID string `json:"sessionId,omitempty"`
	ErrorCode string `json:"errorCode,omitempty"`
}

type cfTracksRequest struct {
	SessionDescription *cfSessionDescription `json:"sessionDescription,omitempty"`
	Tracks             []cfTrack             `json:"tracks"`
	Force              *bool                 `json:"force,omitempty"`
}

type cfTracksResponse struct {
	SessionID                      string                `json:"sessionId"`
	SessionDescription             *cfSessionDescription `json:"sessionDescription"`
	Tracks                         []cfTrack             `json:"tracks"`
	RequiresImmediateRenegotiation bool                  `json:"requiresImmediateRenegotiation"`
	ErrorCode                      string                `json:"errorCode"`
	ErrorDescription               string                `json:"errorDescription"`
}

type cloudflareSFU struct {
	baseURL string
	appID   string
	secret  string
	keyID   string
	token   string
	client  *http.Client
}

func newCloudflareSFU(baseURL string, s *model.ServiceSettings, client *http.Client) huddleSFU {
	return &cloudflareSFU{
		baseURL: strings.TrimRight(baseURL, "/"),
		appID:   model.SafeDereference(s.HuddleCloudflareAppId),
		secret:  model.SafeDereference(s.HuddleCloudflareAppSecret),
		keyID:   model.SafeDereference(s.HuddleCloudflareTurnKeyId),
		token:   model.SafeDereference(s.HuddleCloudflareTurnKeyApiToken),
		client:  client,
	}
}

// huddleSFU returns the test-injected SFU if set, else a Cloudflare client for the current config.
func (a *App) huddleSFU() huddleSFU {
	if a.ch.huddleSFUFactory != nil {
		return a.ch.huddleSFUFactory()
	}
	return newCloudflareSFU(cloudflareRealtimeBaseURL, &a.Config().ServiceSettings, &http.Client{Timeout: cloudflareRequestTimeout})
}

func (c *cloudflareSFU) do(ctx context.Context, method, path, bearer string, in, out any) error {
	var body io.Reader
	if in != nil {
		b, err := json.Marshal(in)
		if err != nil {
			return err
		}
		body = bytes.NewReader(b)
	}
	ctx, cancel := context.WithTimeout(ctx, cloudflareRequestTimeout)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, method, c.baseURL+path, body)
	if err != nil {
		return err
	}
	req.Header.Set("Authorization", "Bearer "+bearer)
	if in != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	resp, err := c.client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	raw, err := io.ReadAll(io.LimitReader(resp.Body, 4<<20))
	if err != nil {
		return err
	}
	if resp.StatusCode < 200 || resp.StatusCode > 299 {
		return fmt.Errorf("cloudflare %s %s: status %d: %s", method, path, resp.StatusCode, truncate(string(raw), 200))
	}
	if out == nil || len(bytes.TrimSpace(raw)) == 0 {
		return nil
	}
	return json.Unmarshal(raw, out)
}

func truncate(s string, n int) string {
	if len(s) > n {
		return s[:n]
	}
	return s
}

func (c *cloudflareSFU) sessionPath(sessionID, suffix string) string {
	return "/apps/" + url.PathEscape(c.appID) + "/sessions/" + url.PathEscape(sessionID) + suffix
}

func (c *cloudflareSFU) NewSession(ctx context.Context) (string, error) {
	var res cfTracksResponse
	if err := c.do(ctx, http.MethodPost, "/apps/"+url.PathEscape(c.appID)+"/sessions/new", c.secret, nil, &res); err != nil {
		return "", err
	}
	if res.ErrorCode != "" {
		return "", fmt.Errorf("cloudflare new session: %s: %s", res.ErrorCode, res.ErrorDescription)
	}
	if res.SessionID == "" {
		return "", fmt.Errorf("cloudflare new session: empty sessionId")
	}
	return res.SessionID, nil
}

func (c *cloudflareSFU) tracks(ctx context.Context, method, sessionID, suffix string, req cfTracksRequest) (*model.HuddleSDPResponse, error) {
	var res cfTracksResponse
	if err := c.do(ctx, method, c.sessionPath(sessionID, suffix), c.secret, req, &res); err != nil {
		return nil, err
	}
	if res.ErrorCode != "" {
		return nil, fmt.Errorf("cloudflare %s: %s: %s", suffix, res.ErrorCode, res.ErrorDescription)
	}
	out := &model.HuddleSDPResponse{
		Tracks:                         make([]model.HuddleTrackResult, 0, len(res.Tracks)),
		RequiresImmediateRenegotiation: res.RequiresImmediateRenegotiation,
	}
	if res.SessionDescription != nil {
		out.SessionDescription = &model.SessionDescription{Type: res.SessionDescription.Type, SDP: res.SessionDescription.SDP}
	}
	for _, t := range res.Tracks {
		out.Tracks = append(out.Tracks, model.HuddleTrackResult{Mid: t.Mid, TrackName: t.TrackName, Error: t.ErrorCode})
	}
	return out, nil
}

func (c *cloudflareSFU) PublishTracks(ctx context.Context, sessionID string, offer model.SessionDescription, tracks []model.HuddleLocalTrack) (*model.HuddleSDPResponse, error) {
	req := cfTracksRequest{SessionDescription: &cfSessionDescription{Type: offer.Type, SDP: offer.SDP}, Tracks: make([]cfTrack, 0, len(tracks))}
	for _, t := range tracks {
		req.Tracks = append(req.Tracks, cfTrack{Location: "local", Mid: t.Mid, TrackName: t.TrackName})
	}
	return c.tracks(ctx, http.MethodPost, sessionID, "/tracks/new", req)
}

func (c *cloudflareSFU) PullTracks(ctx context.Context, sessionID string, remote []cloudflareRemoteTrack) (*model.HuddleSDPResponse, error) {
	req := cfTracksRequest{Tracks: make([]cfTrack, 0, len(remote))}
	for _, t := range remote {
		req.Tracks = append(req.Tracks, cfTrack{Location: "remote", SessionID: t.SessionID, TrackName: t.TrackName})
	}
	return c.tracks(ctx, http.MethodPost, sessionID, "/tracks/new", req)
}

func (c *cloudflareSFU) Renegotiate(ctx context.Context, sessionID string, answer model.SessionDescription) error {
	var res cfTracksResponse
	err := c.do(ctx, http.MethodPut, c.sessionPath(sessionID, "/renegotiate"), c.secret,
		cfTracksRequest{SessionDescription: &cfSessionDescription{Type: answer.Type, SDP: answer.SDP}}, &res)
	if err != nil {
		return err
	}
	if res.ErrorCode != "" {
		return fmt.Errorf("cloudflare renegotiate: %s: %s", res.ErrorCode, res.ErrorDescription)
	}
	return nil
}

func (c *cloudflareSFU) CloseTracks(ctx context.Context, sessionID string, mids []string, offer *model.SessionDescription, force bool) (*model.HuddleSDPResponse, error) {
	req := cfTracksRequest{Tracks: make([]cfTrack, 0, len(mids)), Force: &force}
	for _, m := range mids {
		req.Tracks = append(req.Tracks, cfTrack{Mid: m})
	}
	if offer != nil {
		req.SessionDescription = &cfSessionDescription{Type: offer.Type, SDP: offer.SDP}
	}
	return c.tracks(ctx, http.MethodPut, sessionID, "/tracks/close", req)
}

func (c *cloudflareSFU) ICEServers(ctx context.Context) ([]model.HuddleICEServer, error) {
	var res struct {
		IceServers       json.RawMessage `json:"iceServers"`
		ErrorCode        string          `json:"errorCode"`
		ErrorDescription string          `json:"errorDescription"`
	}
	path := "/turn/keys/" + url.PathEscape(c.keyID) + "/credentials/generate-ice-servers"
	if err := c.do(ctx, http.MethodPost, path, c.token, map[string]int{"ttl": cloudflareTurnTTL}, &res); err != nil {
		return nil, err
	}
	if res.ErrorCode != "" {
		return nil, fmt.Errorf("cloudflare turn: %s: %s", res.ErrorCode, res.ErrorDescription)
	}
	type cfICE struct {
		URLs       []string `json:"urls"`
		Username   string   `json:"username"`
		Credential string   `json:"credential"`
	}
	var list []cfICE
	raw := bytes.TrimSpace(res.IceServers)
	if len(raw) > 0 && raw[0] == '{' {
		var one cfICE
		if err := json.Unmarshal(raw, &one); err != nil {
			return nil, err
		}
		list = []cfICE{one}
	} else if len(raw) > 0 {
		if err := json.Unmarshal(raw, &list); err != nil {
			return nil, err
		}
	}
	out := []model.HuddleICEServer{}
	for _, s := range list {
		var urls []string
		for _, u := range s.URLs {
			// Port 53 is blocked by browsers (Chrome/Firefox) and stalls ICE gathering.
			if !hasPort53(u) {
				urls = append(urls, u)
			}
		}
		if len(urls) > 0 {
			out = append(out, model.HuddleICEServer{URLs: urls, Username: s.Username, Credential: s.Credential})
		}
	}
	return out, nil
}

func hasPort53(u string) bool {
	u = strings.SplitN(u, "?", 2)[0]
	return strings.HasSuffix(u, ":53")
}

// SetCloudflareRealtimeBaseURLForTesting points the Cloudflare client at a fake server; call the returned func to restore.
func SetCloudflareRealtimeBaseURLForTesting(u string) func() {
	old := cloudflareRealtimeBaseURL
	cloudflareRealtimeBaseURL = u
	return func() { cloudflareRealtimeBaseURL = old }
}
