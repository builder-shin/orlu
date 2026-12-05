// Copyright (c) 2015-present Mattermost, Inc. All Rights Reserved.
// See LICENSE.txt for license information.

package app

import (
	"errors"
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/builder-shin/orlu/platform/server/public/model"
)

var testOffer = model.SessionDescription{Type: "offer", SDP: "OFFER"}

func joinTestHuddle(t *testing.T, th *TestHelper, userID string) *model.HuddleParticipant {
	t.Helper()
	res, appErr := th.App.JoinHuddle(th.Context, userID, th.BasicChannel.Id)
	require.Nil(t, appErr)
	p, err := th.App.Srv().Store().Huddle().GetParticipant(th.Context, res.Huddle.Id, userID)
	require.NoError(t, err)
	return p
}

func publishMic(t *testing.T, th *TestHelper, p *model.HuddleParticipant) *model.HuddleSDPResponse {
	t.Helper()
	res, appErr := th.App.PublishHuddleTracks(th.Context, p.UserId, p.HuddleId, &model.HuddlePublishRequest{
		SessionDescription: testOffer,
		Tracks:             []model.HuddleLocalTrack{{Mid: "0", TrackName: "mic"}},
	})
	require.Nil(t, appErr)
	return res
}

func TestPublishHuddleTracksMarksTrack(t *testing.T) {
	mainHelper.Parallel(t)
	th := Setup(t).InitBasic(t)
	fake := setupHuddle(th)
	p := joinTestHuddle(t, th, th.BasicUser.Id)

	res := publishMic(t, th, p)
	require.NotNil(t, res.SessionDescription)
	require.Len(t, res.Tracks, 1)
	assert.Equal(t, "mic", res.Tracks[0].TrackName)
	assert.Equal(t, th.BasicUser.Id, res.Tracks[0].UserId)

	got, err := th.App.Srv().Store().Huddle().GetParticipant(th.Context, p.HuddleId, p.UserId)
	require.NoError(t, err)
	assert.Equal(t, true, got.Tracks["mic"])
	assert.Equal(t, []string{p.SfuSessionId}, fake.Sessions)
}

func TestCloseHuddleTracksKeepsPublishedState(t *testing.T) {
	mainHelper.Parallel(t)
	th := Setup(t).InitBasic(t)
	fake := setupHuddle(th)
	th.AddUserToChannel(t, th.BasicUser2, th.BasicChannel)
	a := joinTestHuddle(t, th, th.BasicUser.Id)
	b := joinTestHuddle(t, th, th.BasicUser2.Id)
	publishMic(t, th, a)
	publishMic(t, th, b)
	sub, appErr := th.App.SubscribeHuddleTracks(th.Context, a.UserId, a.HuddleId, &model.HuddleSubscribeRequest{
		Tracks: []model.HuddleRemoteTrack{{UserId: b.UserId, TrackName: "mic"}},
	})
	require.Nil(t, appErr)

	// Closing the subscribed remote track must not unpublish the caller's own mic.
	closed, appErr := th.App.CloseHuddleTracks(th.Context, a.UserId, a.HuddleId, &model.HuddleCloseRequest{Mids: []string{sub.Tracks[0].Mid}})
	require.Nil(t, appErr)
	require.Len(t, closed.Tracks, 1)
	assert.Equal(t, a.SfuSessionId, fake.Sessions[len(fake.Sessions)-1])
	got, err := th.App.Srv().Store().Huddle().GetParticipant(th.Context, a.HuddleId, a.UserId)
	require.NoError(t, err)
	assert.Equal(t, true, got.Tracks["mic"])
}

func TestPublishRejectsUnknownTrackName(t *testing.T) {
	mainHelper.Parallel(t)
	th := Setup(t).InitBasic(t)
	fake := setupHuddle(th)
	p := joinTestHuddle(t, th, th.BasicUser.Id)

	_, appErr := th.App.PublishHuddleTracks(th.Context, p.UserId, p.HuddleId, &model.HuddlePublishRequest{
		SessionDescription: testOffer,
		Tracks:             []model.HuddleLocalTrack{{Mid: "0", TrackName: "camera"}},
	})
	require.NotNil(t, appErr)
	assert.Equal(t, http.StatusBadRequest, appErr.StatusCode)

	_, appErr = th.App.PublishHuddleTracks(th.Context, p.UserId, p.HuddleId, &model.HuddlePublishRequest{SessionDescription: testOffer})
	require.NotNil(t, appErr)
	assert.Equal(t, http.StatusBadRequest, appErr.StatusCode)
	assert.NotContains(t, fake.Calls, "PublishTracks")
}

func TestSubscribeHuddleTracksMapsUserToSession(t *testing.T) {
	mainHelper.Parallel(t)
	th := Setup(t).InitBasic(t)
	fake := setupHuddle(th)
	th.AddUserToChannel(t, th.BasicUser2, th.BasicChannel)
	a := joinTestHuddle(t, th, th.BasicUser.Id)
	b := joinTestHuddle(t, th, th.BasicUser2.Id)
	publishMic(t, th, b)

	res, appErr := th.App.SubscribeHuddleTracks(th.Context, a.UserId, a.HuddleId, &model.HuddleSubscribeRequest{
		Tracks: []model.HuddleRemoteTrack{{UserId: b.UserId, TrackName: "mic"}},
	})
	require.Nil(t, appErr)
	require.Len(t, fake.Pulled, 1)
	assert.Equal(t, cloudflareRemoteTrack{SessionID: b.SfuSessionId, TrackName: "mic"}, fake.Pulled[0])
	assert.Equal(t, a.SfuSessionId, fake.Sessions[len(fake.Sessions)-1], "pulled into the subscriber's own session")
	require.Len(t, res.Tracks, 1)
	assert.Equal(t, b.UserId, res.Tracks[0].UserId)
	assert.Equal(t, "mic", res.Tracks[0].TrackName)
	assert.Empty(t, res.Tracks[0].Error)
	require.NotNil(t, res.SessionDescription)

	// Too many tracks in one request is rejected outright.
	many := make([]model.HuddleRemoteTrack, *th.App.Config().ServiceSettings.HuddleMaxParticipants+1)
	for i := range many {
		many[i] = model.HuddleRemoteTrack{UserId: b.UserId, TrackName: "mic"}
	}
	_, appErr = th.App.SubscribeHuddleTracks(th.Context, a.UserId, a.HuddleId, &model.HuddleSubscribeRequest{Tracks: many})
	require.NotNil(t, appErr)
	assert.Equal(t, http.StatusBadRequest, appErr.StatusCode)
}

func TestSubscribeRejectsOtherHuddle(t *testing.T) {
	mainHelper.Parallel(t)
	th := Setup(t).InitBasic(t)
	fake := setupHuddle(th)
	a := joinTestHuddle(t, th, th.BasicUser.Id)

	other := th.CreateChannel(t, th.BasicTeam)
	th.AddUserToChannel(t, th.BasicUser2, other)
	res, appErr := th.App.JoinHuddle(th.Context, th.BasicUser2.Id, other.Id)
	require.Nil(t, appErr)
	b, err := th.App.Srv().Store().Huddle().GetParticipant(th.Context, res.Huddle.Id, th.BasicUser2.Id)
	require.NoError(t, err)
	publishMic(t, th, b)

	sub, appErr := th.App.SubscribeHuddleTracks(th.Context, a.UserId, a.HuddleId, &model.HuddleSubscribeRequest{
		Tracks: []model.HuddleRemoteTrack{{UserId: b.UserId, TrackName: "mic"}},
	})
	require.Nil(t, appErr)
	require.Len(t, sub.Tracks, 1)
	assert.Equal(t, "not_published", sub.Tracks[0].Error)
	assert.Equal(t, b.UserId, sub.Tracks[0].UserId)
	assert.Equal(t, "mic", sub.Tracks[0].TrackName)
	assert.NotContains(t, fake.Calls, "PullTracks")
	assert.Empty(t, fake.Pulled)
}

func TestHuddleOpsRequireChannelMembership(t *testing.T) {
	mainHelper.Parallel(t)
	th := Setup(t).InitBasic(t)
	fake := setupHuddle(th)
	th.AddUserToChannel(t, th.BasicUser2, th.BasicChannel)
	a := joinTestHuddle(t, th, th.BasicUser.Id)
	b := joinTestHuddle(t, th, th.BasicUser2.Id)
	publishMic(t, th, b)
	calls := len(fake.Calls)

	require.Nil(t, th.App.RemoveUserFromChannel(th.Context, a.UserId, "", th.BasicChannel))

	_, appErr := th.App.PublishHuddleTracks(th.Context, a.UserId, a.HuddleId, &model.HuddlePublishRequest{
		SessionDescription: testOffer,
		Tracks:             []model.HuddleLocalTrack{{Mid: "0", TrackName: "mic"}},
	})
	require.NotNil(t, appErr)
	assert.Equal(t, http.StatusForbidden, appErr.StatusCode)

	_, appErr = th.App.SubscribeHuddleTracks(th.Context, a.UserId, a.HuddleId, &model.HuddleSubscribeRequest{
		Tracks: []model.HuddleRemoteTrack{{UserId: b.UserId, TrackName: "mic"}},
	})
	require.NotNil(t, appErr)
	assert.Equal(t, http.StatusForbidden, appErr.StatusCode)

	appErr = th.App.RenegotiateHuddle(th.Context, a.UserId, a.HuddleId, model.SessionDescription{Type: "answer", SDP: "ANSWER"})
	require.NotNil(t, appErr)
	assert.Equal(t, http.StatusForbidden, appErr.StatusCode)

	assert.Len(t, fake.Calls, calls, "no SFU calls for a rejected user")
}

func TestHuddleOpsRejectEndedHuddle(t *testing.T) {
	mainHelper.Parallel(t)
	th := Setup(t).InitBasic(t)
	setupHuddle(th)
	p := joinTestHuddle(t, th, th.BasicUser.Id)
	_, err := th.App.Srv().Store().Huddle().End(th.Context, p.HuddleId, model.GetMillis())
	require.NoError(t, err)

	appErr := th.App.RenegotiateHuddle(th.Context, p.UserId, p.HuddleId, model.SessionDescription{Type: "answer", SDP: "ANSWER"})
	require.NotNil(t, appErr)
	assert.Equal(t, http.StatusForbidden, appErr.StatusCode)
	appErr = th.App.PatchHuddleMe(th.Context, p.UserId, p.HuddleId, &model.HuddleParticipantPatch{Muted: model.NewPointer(true)})
	require.NotNil(t, appErr)
	assert.Equal(t, http.StatusForbidden, appErr.StatusCode)
}

func TestTouchHuddleRejectsEndedHuddle(t *testing.T) {
	mainHelper.Parallel(t)
	th := Setup(t).InitBasic(t)
	setupHuddle(th)
	p := joinTestHuddle(t, th, th.BasicUser.Id)
	require.Nil(t, th.App.TouchHuddle(th.Context, p.UserId, p.HuddleId))

	_, err := th.App.Srv().Store().Huddle().End(th.Context, p.HuddleId, model.GetMillis())
	require.NoError(t, err)

	appErr := th.App.TouchHuddle(th.Context, p.UserId, p.HuddleId)
	require.NotNil(t, appErr)
	assert.Equal(t, http.StatusForbidden, appErr.StatusCode)
}

func TestTouchHuddleRequiresChannelMembership(t *testing.T) {
	mainHelper.Parallel(t)
	th := Setup(t).InitBasic(t)
	setupHuddle(th)
	p := joinTestHuddle(t, th, th.BasicUser.Id)
	require.Nil(t, th.App.TouchHuddle(th.Context, p.UserId, p.HuddleId))

	require.Nil(t, th.App.RemoveUserFromChannel(th.Context, p.UserId, "", th.BasicChannel))

	appErr := th.App.TouchHuddle(th.Context, p.UserId, p.HuddleId)
	require.NotNil(t, appErr)
	assert.Equal(t, http.StatusForbidden, appErr.StatusCode)
}

func TestPatchHuddleMeMuted(t *testing.T) {
	mainHelper.Parallel(t)
	th := Setup(t).InitBasic(t)
	setupHuddle(th)
	p := joinTestHuddle(t, th, th.BasicUser.Id)
	publishMic(t, th, p)

	require.Nil(t, th.App.PatchHuddleMe(th.Context, p.UserId, p.HuddleId, &model.HuddleParticipantPatch{Muted: model.NewPointer(true)}))
	got, err := th.App.Srv().Store().Huddle().GetParticipant(th.Context, p.HuddleId, p.UserId)
	require.NoError(t, err)
	assert.True(t, got.Muted)
	assert.Equal(t, true, got.Tracks["mic"], "muting keeps the published track")
}

// joinPublishSubscribe joins a and b, publishes both mics and has a subscribe to b (a gets mids "0" and "1").
func joinPublishSubscribe(t *testing.T, th *TestHelper) (a, b *model.HuddleParticipant) {
	t.Helper()
	th.AddUserToChannel(t, th.BasicUser2, th.BasicChannel)
	a = joinTestHuddle(t, th, th.BasicUser.Id)
	b = joinTestHuddle(t, th, th.BasicUser2.Id)
	publishMic(t, th, a)
	publishMic(t, th, b)
	sub, appErr := th.App.SubscribeHuddleTracks(th.Context, a.UserId, a.HuddleId, &model.HuddleSubscribeRequest{
		Tracks: []model.HuddleRemoteTrack{{UserId: b.UserId, TrackName: "mic"}},
	})
	require.Nil(t, appErr)
	require.Equal(t, "1", sub.Tracks[0].Mid)
	return a, b
}

func TestLeaveHuddleClosesSfuTracks(t *testing.T) {
	mainHelper.Parallel(t)
	th := Setup(t).InitBasic(t)
	fake := setupHuddle(th)
	a, _ := joinPublishSubscribe(t, th)

	require.Nil(t, th.App.LeaveHuddle(th.Context, a.UserId, a.HuddleId))
	require.Len(t, fake.Closed, 1)
	assert.Equal(t, fakeClose{SessionID: a.SfuSessionId, Mids: []string{"0", "1"}, Force: true}, fake.Closed[0])
}

func TestHuddleSweeperClosesSfuTracks(t *testing.T) {
	mainHelper.Parallel(t)
	th := Setup(t).InitBasic(t)
	fake := setupHuddle(th)
	a, _ := joinPublishSubscribe(t, th)
	now := model.GetMillis()
	require.NoError(t, th.App.Srv().Store().Huddle().Touch(th.Context, a.HuddleId, a.UserId, now-50000))

	th.App.sweepHuddles(th.Context, now)

	require.Len(t, fake.Closed, 1)
	assert.Equal(t, fakeClose{SessionID: a.SfuSessionId, Mids: []string{"0", "1"}, Force: true}, fake.Closed[0])
}

func TestCloseHuddleTracksRemovesMids(t *testing.T) {
	mainHelper.Parallel(t)
	th := Setup(t).InitBasic(t)
	fake := setupHuddle(th)
	a, _ := joinPublishSubscribe(t, th)

	_, appErr := th.App.CloseHuddleTracks(th.Context, a.UserId, a.HuddleId, &model.HuddleCloseRequest{Mids: []string{"1"}})
	require.Nil(t, appErr)
	require.Nil(t, th.App.LeaveHuddle(th.Context, a.UserId, a.HuddleId))
	require.Len(t, fake.Closed, 2)
	assert.Equal(t, []string{"0"}, fake.Closed[1].Mids)
}

func TestLeaveHuddleCloseFailureStillLeaves(t *testing.T) {
	mainHelper.Parallel(t)
	th := Setup(t).InitBasic(t)
	fake := setupHuddle(th)
	a := joinTestHuddle(t, th, th.BasicUser.Id)
	publishMic(t, th, a)
	fake.Err = errors.New("cloudflare down")

	require.Nil(t, th.App.LeaveHuddle(th.Context, a.UserId, a.HuddleId))
	require.Len(t, fake.Closed, 1)
	_, err := th.App.Srv().Store().Huddle().GetParticipant(th.Context, a.HuddleId, a.UserId)
	require.Error(t, err)
}

func TestLeaveHuddleMarksLeftBeforeClosingTracks(t *testing.T) {
	mainHelper.Parallel(t)
	th := Setup(t).InitBasic(t)
	fake := setupHuddle(th)
	a := joinTestHuddle(t, th, th.BasicUser.Id)
	publishMic(t, th, a)
	stillIn := true
	fake.OnClose = func() {
		_, err := th.App.Srv().Store().Huddle().GetParticipant(th.Context, a.HuddleId, a.UserId)
		stillIn = err == nil
	}

	require.Nil(t, th.App.LeaveHuddle(th.Context, a.UserId, a.HuddleId))
	require.Len(t, fake.Closed, 1)
	assert.False(t, stillIn, "participant must be marked left before the slow Cloudflare close")
}

func TestHuddleSweeperSkipsRejoinedUser(t *testing.T) {
	mainHelper.Parallel(t)
	th := Setup(t).InitBasic(t)
	fake := setupHuddle(th)
	hs := th.App.Srv().Store().Huddle()
	old := joinTestHuddle(t, th, th.BasicUser.Id)
	now := model.GetMillis()
	require.NoError(t, hs.Touch(th.Context, old.HuddleId, old.UserId, now-50000))
	cutoff := now - huddleStaleAfter.Milliseconds()
	stale, err := hs.GetStaleParticipants(th.Context, cutoff, huddleSweepLimit)
	require.NoError(t, err)
	require.Len(t, stale, 1)

	// The user rejoins (and publishes) between the sweeper's read and its leave.
	cur := joinTestHuddle(t, th, th.BasicUser.Id)
	require.NotEqual(t, old.JoinAt, cur.JoinAt)
	publishMic(t, th, cur)

	th.App.sweepHuddleParticipant(th.Context, stale[0], cutoff)

	got, err := hs.GetParticipant(th.Context, cur.HuddleId, cur.UserId)
	require.NoError(t, err)
	assert.Equal(t, cur.JoinAt, got.JoinAt)
	for _, c := range fake.Closed {
		assert.NotEqual(t, cur.SfuSessionId, c.SessionID)
	}
}

func TestCloseHuddleTracksKeepsFailedMids(t *testing.T) {
	mainHelper.Parallel(t)
	th := Setup(t).InitBasic(t)
	fake := setupHuddle(th)
	a, _ := joinPublishSubscribe(t, th)
	fake.CloseErrMids = map[string]bool{"1": true}

	_, appErr := th.App.CloseHuddleTracks(th.Context, a.UserId, a.HuddleId, &model.HuddleCloseRequest{Mids: []string{"0", "1"}})
	require.Nil(t, appErr)
	require.Nil(t, th.App.LeaveHuddle(th.Context, a.UserId, a.HuddleId))
	require.Len(t, fake.Closed, 2)
	assert.Equal(t, []string{"1"}, fake.Closed[1].Mids)
}

func TestHuddleTrackRequestBounds(t *testing.T) {
	mainHelper.Parallel(t)
	th := Setup(t).InitBasic(t)
	fake := setupHuddle(th)
	th.App.UpdateConfig(func(cfg *model.Config) { cfg.ServiceSettings.HuddleMaxParticipants = model.NewPointer(2) })
	th.AddUserToChannel(t, th.BasicUser2, th.BasicChannel)
	a := joinTestHuddle(t, th, th.BasicUser.Id)
	b := joinTestHuddle(t, th, th.BasicUser2.Id)
	publishMic(t, th, b)

	// The same user twice is pulled once.
	res, appErr := th.App.SubscribeHuddleTracks(th.Context, a.UserId, a.HuddleId, &model.HuddleSubscribeRequest{
		Tracks: []model.HuddleRemoteTrack{{UserId: b.UserId, TrackName: "mic"}, {UserId: b.UserId, TrackName: "mic"}},
	})
	require.Nil(t, appErr)
	assert.Len(t, fake.Pulled, 1)
	assert.Len(t, res.Tracks, 1)

	// Only one mic can be published.
	_, appErr = th.App.PublishHuddleTracks(th.Context, a.UserId, a.HuddleId, &model.HuddlePublishRequest{
		SessionDescription: testOffer,
		Tracks:             []model.HuddleLocalTrack{{Mid: "0", TrackName: "mic"}, {Mid: "1", TrackName: "mic"}},
	})
	require.NotNil(t, appErr)
	assert.Equal(t, http.StatusBadRequest, appErr.StatusCode)

	// Close is bounded by twice the participant limit.
	_, appErr = th.App.CloseHuddleTracks(th.Context, a.UserId, a.HuddleId, &model.HuddleCloseRequest{Mids: []string{"1", "2", "3", "4", "5"}})
	require.NotNil(t, appErr)
	assert.Equal(t, http.StatusBadRequest, appErr.StatusCode)
}
