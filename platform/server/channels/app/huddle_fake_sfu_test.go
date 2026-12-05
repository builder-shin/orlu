// Copyright (c) 2015-present Mattermost, Inc. All Rights Reserved.
// See LICENSE.txt for license information.

package app

import (
	"context"
	"fmt"
	"sync"

	"github.com/builder-shin/orlu/platform/server/public/model"
)

// fakeHuddleSFU records calls and returns canned answers; shared by huddle app tests.
type fakeHuddleSFU struct {
	mu       sync.Mutex
	sessions int
	Calls    []string
	Err      error
	Sessions []string                // session id of each track/renegotiate call
	Pulled   []cloudflareRemoteTrack // every remote track asked for
	Closed   []fakeClose
	// CloseErrMids makes CloseTracks report a per-track error for these mids.
	CloseErrMids map[string]bool
	// OnClose runs at the start of CloseTracks.
	OnClose func()
}

type fakeClose struct {
	SessionID string
	Mids      []string
	Force     bool
}

func (f *fakeHuddleSFU) recordSession(call, sessionID string) error {
	f.mu.Lock()
	f.Sessions = append(f.Sessions, sessionID)
	f.mu.Unlock()
	return f.record(call)
}

func (f *fakeHuddleSFU) record(call string) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.Calls = append(f.Calls, call)
	return f.Err
}

func (f *fakeHuddleSFU) NewSession(context.Context) (string, error) {
	if err := f.record("NewSession"); err != nil {
		return "", err
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	f.sessions++
	return fmt.Sprintf("session-%d", f.sessions), nil
}

func (f *fakeHuddleSFU) PublishTracks(_ context.Context, sessionID string, _ model.SessionDescription, tracks []model.HuddleLocalTrack) (*model.HuddleSDPResponse, error) {
	if err := f.recordSession("PublishTracks", sessionID); err != nil {
		return nil, err
	}
	res := &model.HuddleSDPResponse{SessionDescription: &model.SessionDescription{Type: "answer", SDP: "ANSWER"}}
	for _, t := range tracks {
		res.Tracks = append(res.Tracks, model.HuddleTrackResult{Mid: t.Mid, TrackName: t.TrackName})
	}
	return res, nil
}

func (f *fakeHuddleSFU) PullTracks(_ context.Context, sessionID string, remote []cloudflareRemoteTrack) (*model.HuddleSDPResponse, error) {
	f.mu.Lock()
	f.Pulled = append(f.Pulled, remote...)
	f.mu.Unlock()
	if err := f.recordSession("PullTracks", sessionID); err != nil {
		return nil, err
	}
	res := &model.HuddleSDPResponse{SessionDescription: &model.SessionDescription{Type: "offer", SDP: "OFFER"}, RequiresImmediateRenegotiation: true}
	// Pulled mids start at "1" so they don't collide with a published mic on mid "0".
	for i, t := range remote {
		res.Tracks = append(res.Tracks, model.HuddleTrackResult{Mid: fmt.Sprint(i + 1), TrackName: t.TrackName})
	}
	return res, nil
}

func (f *fakeHuddleSFU) Renegotiate(_ context.Context, sessionID string, _ model.SessionDescription) error {
	return f.recordSession("Renegotiate", sessionID)
}

func (f *fakeHuddleSFU) CloseTracks(_ context.Context, sessionID string, mids []string, _ *model.SessionDescription, force bool) (*model.HuddleSDPResponse, error) {
	if f.OnClose != nil {
		f.OnClose()
	}
	f.mu.Lock()
	f.Closed = append(f.Closed, fakeClose{SessionID: sessionID, Mids: append([]string(nil), mids...), Force: force})
	f.mu.Unlock()
	if err := f.recordSession("CloseTracks", sessionID); err != nil {
		return nil, err
	}
	res := &model.HuddleSDPResponse{}
	for _, m := range mids {
		r := model.HuddleTrackResult{Mid: m}
		if f.CloseErrMids[m] {
			r.Error = "close_failed"
		}
		res.Tracks = append(res.Tracks, r)
	}
	return res, nil
}

func (f *fakeHuddleSFU) ICEServers(context.Context) ([]model.HuddleICEServer, error) {
	if err := f.record("ICEServers"); err != nil {
		return nil, err
	}
	return []model.HuddleICEServer{{URLs: []string{"turn:turn.example.com:3478"}, Username: "u", Credential: "c"}}, nil
}

// setupHuddle enables huddles and swaps in a fake SFU.
func setupHuddle(th *TestHelper) *fakeHuddleSFU {
	fake := &fakeHuddleSFU{}
	th.App.ch.huddleSFUFactory = func() huddleSFU { return fake }
	th.App.UpdateConfig(func(cfg *model.Config) { cfg.ServiceSettings.EnableHuddles = model.NewPointer(true) })
	return fake
}
