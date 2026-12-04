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

func (f *fakeHuddleSFU) PublishTracks(_ context.Context, _ string, _ model.SessionDescription, tracks []model.HuddleLocalTrack) (*model.HuddleSDPResponse, error) {
	if err := f.record("PublishTracks"); err != nil {
		return nil, err
	}
	res := &model.HuddleSDPResponse{SessionDescription: &model.SessionDescription{Type: "answer", SDP: "ANSWER"}}
	for _, t := range tracks {
		res.Tracks = append(res.Tracks, model.HuddleTrackResult{Mid: t.Mid, TrackName: t.TrackName})
	}
	return res, nil
}

func (f *fakeHuddleSFU) PullTracks(_ context.Context, _ string, remote []cloudflareRemoteTrack) (*model.HuddleSDPResponse, error) {
	if err := f.record("PullTracks"); err != nil {
		return nil, err
	}
	res := &model.HuddleSDPResponse{SessionDescription: &model.SessionDescription{Type: "offer", SDP: "OFFER"}, RequiresImmediateRenegotiation: true}
	for i, t := range remote {
		res.Tracks = append(res.Tracks, model.HuddleTrackResult{Mid: fmt.Sprint(i), TrackName: t.TrackName})
	}
	return res, nil
}

func (f *fakeHuddleSFU) Renegotiate(context.Context, string, model.SessionDescription) error {
	return f.record("Renegotiate")
}

func (f *fakeHuddleSFU) CloseTracks(_ context.Context, _ string, mids []string, _ *model.SessionDescription, _ bool) (*model.HuddleSDPResponse, error) {
	if err := f.record("CloseTracks"); err != nil {
		return nil, err
	}
	res := &model.HuddleSDPResponse{}
	for _, m := range mids {
		res.Tracks = append(res.Tracks, model.HuddleTrackResult{Mid: m})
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
