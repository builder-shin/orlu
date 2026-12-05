// Copyright (c) 2015-present Mattermost, Inc. All Rights Reserved.
// See LICENSE.txt for license information.

package app

import (
	"encoding/json"
	"errors"
	"net/http"
	"slices"
	"sync"
	"time"

	"github.com/builder-shin/orlu/platform/server/channels/store"
	"github.com/builder-shin/orlu/platform/server/public/model"
	"github.com/builder-shin/orlu/platform/server/public/shared/i18n"
	"github.com/builder-shin/orlu/platform/server/public/shared/mlog"
	"github.com/builder-shin/orlu/platform/server/public/shared/request"
)

const (
	huddleSweepInterval = 15 * time.Second
	huddleStaleAfter    = 45 * time.Second
	huddleSweepLimit    = 100
)

func (a *App) huddlesEnabled(where string) *model.AppError {
	if !*a.Config().ServiceSettings.EnableHuddles {
		return model.NewAppError(where, "app.huddle.disabled", nil, "", http.StatusNotImplemented)
	}
	return nil
}

func huddleStoreError(where string, err error) *model.AppError {
	return model.NewAppError(where, "app.huddle.store.app_error", nil, "", http.StatusInternalServerError).Wrap(err)
}

func isHuddleNotFound(err error) bool {
	var nf *store.ErrNotFound
	return errors.As(err, &nf)
}

// publishHuddleEvent broadcasts to the channel. Struct values are sent as JSON strings, like "post" in post events.
func (a *App) publishHuddleEvent(event model.WebsocketEventType, channelID string, data map[string]any) {
	message := model.NewWebSocketEvent(event, "", channelID, "", nil, "")
	for k, v := range data {
		if _, ok := v.(string); !ok {
			b, err := json.Marshal(v)
			if err != nil {
				mlog.Warn("Failed to encode huddle event", mlog.String("event", string(event)), mlog.Err(err))
				continue
			}
			v = string(b)
		}
		message.Add(k, v)
	}
	a.Publish(message)
}

func (a *App) JoinHuddle(rctx request.CTX, userID, channelID string) (*model.HuddleJoinResponse, *model.AppError) {
	if appErr := a.huddlesEnabled("JoinHuddle"); appErr != nil {
		return nil, appErr
	}
	channel, appErr := a.GetChannel(rctx, channelID)
	if appErr != nil {
		return nil, appErr
	}
	if ok, member := a.HasPermissionToChannel(rctx, userID, channelID, model.PermissionReadChannel); !ok || !member {
		return nil, model.NewAppError("JoinHuddle", "app.huddle.no_permission", nil, "", http.StatusForbidden)
	}
	if channel.DeleteAt != 0 {
		return nil, model.NewAppError("JoinHuddle", "app.huddle.archived_channel", nil, "", http.StatusBadRequest)
	}

	// Before the huddle and its post exist, so a Cloudflare outage or bad config doesn't post on every attempt.
	sfu := a.huddleSFU()
	sessionID, err := sfu.NewSession(rctx.Context())
	if err != nil {
		return nil, huddleSFUError("JoinHuddle", err)
	}
	ice, err := sfu.ICEServers(rctx.Context())
	if err != nil {
		return nil, huddleSFUError("JoinHuddle", err)
	}

	defer a.lockHuddleUser(userID)()
	p, err := a.Srv().Store().Huddle().GetActiveParticipantForUser(rctx, userID)
	if err == nil {
		if appErr := a.leaveHuddle(rctx, userID, p.HuddleId, channelID); appErr != nil {
			return nil, appErr
		}
	} else if !isHuddleNotFound(err) {
		return nil, huddleStoreError("JoinHuddle", err)
	}

	res, ended, appErr := a.joinHuddleOnce(rctx, userID, channel, sessionID, ice)
	if ended {
		// The huddle ended between our Join and the re-check; the retry starts a new one.
		res, ended, appErr = a.joinHuddleOnce(rctx, userID, channel, sessionID, ice)
		if ended {
			return nil, model.NewAppError("JoinHuddle", "app.huddle.ended", nil, "", http.StatusConflict)
		}
	}
	return res, appErr
}

func (a *App) joinHuddleOnce(rctx request.CTX, userID string, channel *model.Channel, sessionID string, ice []model.HuddleICEServer) (res *model.HuddleJoinResponse, ended bool, appErr *model.AppError) {
	h, appErr := a.getOrStartHuddle(rctx, userID, channel)
	if appErr != nil {
		return nil, false, appErr
	}
	defer func() {
		// Don't strand a huddle we may have just started with nobody in it.
		if appErr != nil {
			a.endHuddleIfEmpty(rctx, h)
		}
	}()

	hs := a.Srv().Store().Huddle()
	n, err := hs.CountParticipants(rctx, h.Id)
	if err != nil {
		return nil, false, huddleStoreError("JoinHuddle", err)
	}
	// shortcut: count-then-join can overshoot the limit under concurrent joins; add a locked check if it matters.
	if n >= int64(*a.Config().ServiceSettings.HuddleMaxParticipants) {
		return nil, false, model.NewAppError("JoinHuddle", "app.huddle.full", nil, "", http.StatusForbidden)
	}

	now := model.GetMillis()
	p := &model.HuddleParticipant{HuddleId: h.Id, UserId: userID, SfuSessionId: sessionID, JoinAt: now, LastSeenAt: now}
	if err := hs.Join(rctx, p); err != nil {
		var conflict *store.ErrConflict
		if errors.As(err, &conflict) {
			// The same user joined another huddle concurrently (e.g. from a second device).
			return nil, false, model.NewAppError("JoinHuddle", "app.huddle.already_joined", nil, "", http.StatusConflict).Wrap(err)
		}
		return nil, false, huddleStoreError("JoinHuddle", err)
	}

	cur, err := hs.Get(rctx, h.Id)
	if err != nil {
		return nil, false, huddleStoreError("JoinHuddle", err)
	}
	if cur.EndAt != 0 {
		if _, err := hs.Leave(rctx, h.Id, userID, model.GetMillis()); err != nil {
			return nil, false, huddleStoreError("JoinHuddle", err)
		}
		return nil, true, nil
	}

	a.publishHuddleEvent(model.WebsocketEventHuddleParticipantJoined, cur.ChannelId, map[string]any{"participant": p, "channel_id": cur.ChannelId})

	ps, err := hs.GetParticipants(rctx, h.Id)
	if err != nil {
		return nil, false, huddleStoreError("JoinHuddle", err)
	}
	return &model.HuddleJoinResponse{Huddle: cur, Participants: ps, IceServers: ice}, false, nil
}

func (a *App) getOrStartHuddle(rctx request.CTX, userID string, channel *model.Channel) (*model.Huddle, *model.AppError) {
	hs := a.Srv().Store().Huddle()
	h, err := hs.GetActiveForChannel(rctx, channel.Id)
	if err == nil {
		return h, nil
	}
	if !isHuddleNotFound(err) {
		return nil, huddleStoreError("JoinHuddle", err)
	}

	h, err = hs.Start(rctx, &model.Huddle{ChannelId: channel.Id, TeamId: channel.TeamId, CreatorId: userID})
	var conflict *store.ErrConflict
	if errors.As(err, &conflict) {
		// Someone else started it first.
		if h, err = hs.GetActiveForChannel(rctx, channel.Id); err != nil {
			return nil, huddleStoreError("JoinHuddle", err)
		}
		return h, nil
	}
	if err != nil {
		return nil, huddleStoreError("JoinHuddle", err)
	}

	// A missing post shouldn't block the call itself, so post failures are only logged.
	post := &model.Post{
		ChannelId: channel.Id,
		UserId:    userID,
		Type:      model.PostTypeHuddle,
		Message:   i18n.T("app.huddle.post.started"),
		Props:     model.StringInterface{"huddle_id": h.Id},
	}
	if saved, _, appErr := a.CreatePost(rctx, post, channel, model.CreatePostFlags{}); appErr != nil {
		rctx.Logger().Warn("Failed to create huddle post", mlog.String("huddle_id", h.Id), mlog.Err(appErr))
	} else if err := hs.SetPostId(rctx, h.Id, saved.Id); err != nil {
		rctx.Logger().Warn("Failed to set huddle post id", mlog.String("huddle_id", h.Id), mlog.Err(err))
	} else {
		h.PostId = saved.Id
	}

	a.publishHuddleEvent(model.WebsocketEventHuddleStarted, channel.Id, map[string]any{"huddle": h})
	return h, nil
}

// leaveHuddleOnChannelRemoval takes a user removed from a channel out of its huddle. They no longer get the
// channel's events, so they are told directly. Errors are only logged: the removal itself must not fail.
func (a *App) leaveHuddleOnChannelRemoval(rctx request.CTX, userID, channelID string) {
	if !*a.Config().ServiceSettings.EnableHuddles {
		return
	}
	logErr := func(msg string, err error) {
		rctx.Logger().Warn(msg, mlog.String("channel_id", channelID), mlog.String("user_id", userID), mlog.Err(err))
	}
	hs := a.Srv().Store().Huddle()
	h, err := hs.GetActiveForChannel(rctx, channelID)
	if err != nil {
		if !isHuddleNotFound(err) {
			logErr("Failed to load huddle for removed channel member", err)
		}
		return
	}
	if _, err = hs.GetParticipant(rctx, h.Id, userID); err != nil {
		if !isHuddleNotFound(err) {
			logErr("Failed to load huddle participant for removed channel member", err)
		}
		return
	}
	if appErr := a.LeaveHuddle(rctx, userID, h.Id); appErr != nil {
		logErr("Failed to remove channel member from huddle", appErr)
		return
	}
	message := model.NewWebSocketEvent(model.WebsocketEventHuddleParticipantLeft, "", "", userID, nil, "")
	message.Add("huddle_id", h.Id)
	message.Add("user_id", userID)
	message.Add("channel_id", channelID)
	a.Publish(message)
}

func (a *App) LeaveHuddle(rctx request.CTX, userID, huddleID string) *model.AppError {
	defer a.lockHuddleUser(userID)()
	return a.leaveHuddle(rctx, userID, huddleID, "")
}

// leaveHuddle is idempotent and expects the caller to hold lockHuddleUser(userID).
// When the user is rejoining the same channel, the huddle is kept open even if it empties.
func (a *App) leaveHuddle(rctx request.CTX, userID, huddleID, rejoinChannelID string) *model.AppError {
	hs := a.Srv().Store().Huddle()
	p, err := hs.GetParticipant(rctx, huddleID, userID)
	if err != nil {
		if isHuddleNotFound(err) {
			return nil
		}
		return huddleStoreError("LeaveHuddle", err)
	}

	// Close server-side: a user removed from the channel can't be trusted to stop receiving audio.
	// Deferred so others see the leave first: Cloudflare answers a session the client already
	// disconnected only after ~5s.
	if len(p.SfuMids) > 0 {
		defer func() {
			if _, err := a.huddleSFU().CloseTracks(rctx.Context(), p.SfuSessionId, p.SfuMids, nil, true); err != nil {
				rctx.Logger().Warn("Failed to close huddle tracks", mlog.String("huddle_id", huddleID), mlog.String("user_id", userID), mlog.Err(err))
			}
		}()
	}

	left, err := hs.Leave(rctx, huddleID, userID, model.GetMillis())
	if err != nil {
		return huddleStoreError("LeaveHuddle", err)
	}
	if !left {
		return nil
	}
	h, err := hs.Get(rctx, huddleID)
	if err != nil {
		return huddleStoreError("LeaveHuddle", err)
	}
	a.publishHuddleEvent(model.WebsocketEventHuddleParticipantLeft, h.ChannelId, map[string]any{"huddle_id": h.Id, "user_id": userID, "channel_id": h.ChannelId})

	if h.ChannelId != rejoinChannelID {
		a.endHuddleIfEmpty(rctx, h)
	}
	return nil
}

// endHuddleIfEmpty ends the huddle when nobody is left, stamps its post and tells the channel. Errors are logged.
func (a *App) endHuddleIfEmpty(rctx request.CTX, h *model.Huddle) {
	hs := a.Srv().Store().Huddle()
	logErr := func(msg string, err error) {
		rctx.Logger().Warn(msg, mlog.String("huddle_id", h.Id), mlog.Err(err))
	}
	n, err := hs.CountParticipants(rctx, h.Id)
	if err != nil {
		logErr("Failed to count huddle participants", err)
		return
	}
	if n > 0 {
		return
	}
	endAt := model.GetMillis()
	ended, err := hs.End(rctx, h.Id, endAt)
	if err != nil {
		logErr("Failed to end huddle", err)
		return
	}
	if !ended {
		return
	}

	if postID := a.huddlePostID(rctx, h); postID != "" {
		a.stampHuddlePost(rctx, h.Id, postID, endAt)
	}
	a.publishHuddleEvent(model.WebsocketEventHuddleEnded, h.ChannelId, map[string]any{"huddle_id": h.Id, "channel_id": h.ChannelId})
}

// huddlePostID re-reads the post id, which a concurrent starter may have set after our copy was loaded.
func (a *App) huddlePostID(rctx request.CTX, h *model.Huddle) string {
	if h.PostId != "" {
		return h.PostId
	}
	if cur, err := a.Srv().Store().Huddle().Get(rctx, h.Id); err == nil {
		return cur.PostId
	}
	return ""
}

func (a *App) stampHuddlePost(rctx request.CTX, huddleID, postID string, endAt int64) {
	total, err := a.Srv().Store().Huddle().CountDistinctParticipants(rctx, huddleID)
	if err != nil {
		rctx.Logger().Warn("Failed to count huddle participants", mlog.String("huddle_id", huddleID), mlog.Err(err))
	}
	post, err := a.Srv().Store().Post().GetSingle(rctx, postID, false)
	if err != nil {
		rctx.Logger().Warn("Failed to load huddle post", mlog.String("post_id", postID), mlog.Err(err))
		return
	}
	post = post.Clone()
	post.AddProp("end_at", endAt)
	post.AddProp("participant_count", total)
	// System posts can't go through UpdatePost, so overwrite in place (no edit history) and notify like an edit.
	saved, err := a.Srv().Store().Post().Overwrite(rctx, post)
	if err != nil {
		rctx.Logger().Warn("Failed to update huddle post", mlog.String("post_id", postID), mlog.Err(err))
		return
	}
	message := model.NewWebSocketEvent(model.WebsocketEventPostEdited, "", saved.ChannelId, "", nil, "")
	a.markPostDeliveryForBroadcast(rctx, message, saved)
	if appErr := a.publishWebsocketEventForPost(rctx, saved, message); appErr != nil {
		rctx.Logger().Warn("Failed to publish huddle post edit", mlog.String("post_id", postID), mlog.Err(appErr))
	}
	a.invalidateCacheForChannelPosts(saved.ChannelId)
}

func (a *App) TouchHuddle(rctx request.CTX, userID, huddleID string) *model.AppError {
	// Same checks as track ops, so an ended huddle or a user removed from the channel can't be kept alive by heartbeats.
	if _, _, appErr := a.huddleParticipant(rctx, "TouchHuddle", userID, huddleID); appErr != nil {
		return appErr
	}
	if err := a.Srv().Store().Huddle().Touch(rctx, huddleID, userID, model.GetMillis()); err != nil {
		return huddleStoreError("TouchHuddle", err)
	}
	return nil
}

func (a *App) GetMyHuddles(rctx request.CTX, userID string) ([]*model.HuddleWithParticipants, *model.AppError) {
	if appErr := a.huddlesEnabled("GetMyHuddles"); appErr != nil {
		return nil, appErr
	}
	hs, err := a.Srv().Store().Huddle().GetActiveForUserChannels(rctx, userID)
	if err != nil {
		return nil, huddleStoreError("GetMyHuddles", err)
	}
	return hs, nil
}

// sweepHuddles removes participants whose heartbeat stopped, ending huddles that empty out.
func (a *App) sweepHuddles(rctx request.CTX, now int64) {
	if !*a.Config().ServiceSettings.EnableHuddles {
		return
	}
	cutoff := now - huddleStaleAfter.Milliseconds()
	stale, err := a.Srv().Store().Huddle().GetStaleParticipants(rctx, cutoff, huddleSweepLimit)
	if err != nil {
		rctx.Logger().Warn("Failed to load stale huddle participants", mlog.Err(err))
		return
	}
	for _, p := range stale {
		a.sweepHuddleParticipant(rctx, p, cutoff)
	}

	// A crash between Start and Join leaves a huddle nobody is in; a running join re-checks EndAt and retries.
	empty, err := a.Srv().Store().Huddle().GetEmptyActive(rctx, cutoff, huddleSweepLimit)
	if err != nil {
		rctx.Logger().Warn("Failed to load empty huddles", mlog.Err(err))
		return
	}
	for _, h := range empty {
		a.endHuddleIfEmpty(rctx, h)
	}
}

// sweepHuddleParticipant removes p only if it is still the same stale row: the user may have rejoined
// or sent a heartbeat while we waited for their lock.
func (a *App) sweepHuddleParticipant(rctx request.CTX, p *model.HuddleParticipant, cutoff int64) {
	defer a.lockHuddleUser(p.UserId)()
	logErr := func(msg string, err error) {
		rctx.Logger().Warn(msg, mlog.String("huddle_id", p.HuddleId), mlog.String("user_id", p.UserId), mlog.Err(err))
	}
	cur, err := a.Srv().Store().Huddle().GetParticipant(rctx, p.HuddleId, p.UserId)
	if err != nil {
		if !isHuddleNotFound(err) {
			logErr("Failed to reload stale huddle participant", err)
		}
		return
	}
	if cur.JoinAt != p.JoinAt || cur.LastSeenAt >= cutoff {
		return
	}
	if appErr := a.leaveHuddle(rctx, p.UserId, p.HuddleId, ""); appErr != nil {
		logErr("Failed to remove stale huddle participant", appErr)
	}
}

// runHuddleSweeper must run synchronously during startup; Shutdown cancels the stored task.
func runHuddleSweeper(s *Server) {
	a := New(ServerConnector(s.Channels()))
	started := time.Now()
	s.huddleSweeperTask = model.CreateRecurringTask("Huddle Sweeper", func() {
		// After a restart heartbeats look stale for the downtime; give clients one stale window to catch up.
		if time.Since(started) < huddleStaleAfter {
			return
		}
		a.sweepHuddles(request.EmptyContext(s.Log()), model.GetMillis())
	}, huddleSweepInterval)
}

// huddleMicTrack is the only track name allowed in phase 1 (voice only).
const huddleMicTrack = "mic"

func (a *App) lockHuddleUser(userID string) (unlock func()) {
	// shortcut: 인스턴스 하나 기준 잠금, 서버를 여러 대로 늘리면 DB 잠금으로 바꾼다
	v, _ := a.ch.huddleUserLocks.LoadOrStore(userID, &sync.Mutex{})
	mu := v.(*sync.Mutex)
	mu.Lock()
	return mu.Unlock
}

// huddleParticipant returns the caller's participation in a running huddle of a channel they can still read; otherwise 403.
func (a *App) huddleParticipant(rctx request.CTX, where, userID, huddleID string) (*model.Huddle, *model.HuddleParticipant, *model.AppError) {
	if appErr := a.huddlesEnabled(where); appErr != nil {
		return nil, nil, appErr
	}
	hs := a.Srv().Store().Huddle()
	notParticipant := model.NewAppError(where, "app.huddle.not_participant", nil, "", http.StatusForbidden)
	p, err := hs.GetParticipant(rctx, huddleID, userID)
	if isHuddleNotFound(err) {
		return nil, nil, notParticipant
	} else if err != nil {
		return nil, nil, huddleStoreError(where, err)
	}
	h, err := hs.Get(rctx, huddleID)
	if err != nil {
		return nil, nil, huddleStoreError(where, err)
	}
	if h.EndAt != 0 {
		return nil, nil, notParticipant
	}
	if ok, member := a.HasPermissionToChannel(rctx, userID, h.ChannelId, model.PermissionReadChannel); !ok || !member {
		return nil, nil, model.NewAppError(where, "app.huddle.no_permission", nil, "", http.StatusForbidden)
	}
	if p.Tracks == nil {
		p.Tracks = model.StringInterface{}
	}
	return h, p, nil
}

// updateHuddleParticipant saves p without telling the channel, for server-only fields like SfuMids.
func (a *App) updateHuddleParticipant(rctx request.CTX, where string, p *model.HuddleParticipant) *model.AppError {
	if err := a.Srv().Store().Huddle().UpdateParticipant(rctx, p); err != nil {
		if isHuddleNotFound(err) {
			return model.NewAppError(where, "app.huddle.not_participant", nil, "", http.StatusForbidden).Wrap(err)
		}
		return huddleStoreError(where, err)
	}
	return nil
}

func (a *App) saveHuddleParticipant(rctx request.CTX, where string, h *model.Huddle, p *model.HuddleParticipant) *model.AppError {
	if appErr := a.updateHuddleParticipant(rctx, where, p); appErr != nil {
		return appErr
	}
	a.publishHuddleEvent(model.WebsocketEventHuddleParticipantUpdated, h.ChannelId, map[string]any{"participant": p, "channel_id": h.ChannelId})
	return nil
}

// addHuddleMid records an open Cloudflare track so leaving can close it; reports whether it was new.
func addHuddleMid(p *model.HuddleParticipant, mid string) bool {
	if mid == "" || slices.Contains(p.SfuMids, mid) {
		return false
	}
	p.SfuMids = append(p.SfuMids, mid)
	return true
}

func huddleSFUError(where string, err error) *model.AppError {
	return model.NewAppError(where, "app.huddle.sfu.app_error", nil, "", http.StatusInternalServerError).Wrap(err)
}

func huddleBadTracks(where, id string) *model.AppError {
	return model.NewAppError(where, id, nil, "", http.StatusBadRequest)
}

func (a *App) PublishHuddleTracks(rctx request.CTX, userID, huddleID string, req *model.HuddlePublishRequest) (*model.HuddleSDPResponse, *model.AppError) {
	const where = "PublishHuddleTracks"
	defer a.lockHuddleUser(userID)()
	h, p, appErr := a.huddleParticipant(rctx, where, userID, huddleID)
	if appErr != nil {
		return nil, appErr
	}
	// Phase 1 publishes exactly one mic.
	if len(req.Tracks) != 1 {
		return nil, huddleBadTracks(where, "app.huddle.invalid_tracks")
	}
	for _, t := range req.Tracks {
		if t.TrackName != huddleMicTrack {
			return nil, huddleBadTracks(where, "app.huddle.invalid_track_name")
		}
	}

	res, err := a.huddleSFU().PublishTracks(rctx.Context(), p.SfuSessionId, req.SessionDescription, req.Tracks)
	if err != nil {
		return nil, huddleSFUError(where, err)
	}
	names := make(map[string]string, len(req.Tracks))
	for _, t := range req.Tracks {
		names[t.Mid] = t.TrackName
	}
	changed, newMids := false, false
	for i := range res.Tracks {
		r := &res.Tracks[i]
		r.UserId = userID
		if r.TrackName == "" {
			r.TrackName = names[r.Mid]
		}
		if r.Error != "" {
			continue
		}
		newMids = addHuddleMid(p, r.Mid) || newMids
		if r.TrackName == huddleMicTrack && p.Tracks[r.TrackName] != true {
			p.Tracks[r.TrackName] = true
			changed = true
		}
	}
	if changed {
		if appErr := a.saveHuddleParticipant(rctx, where, h, p); appErr != nil {
			return nil, appErr
		}
	} else if newMids {
		if appErr := a.updateHuddleParticipant(rctx, where, p); appErr != nil {
			return nil, appErr
		}
	}
	return res, nil
}

func (a *App) SubscribeHuddleTracks(rctx request.CTX, userID, huddleID string, req *model.HuddleSubscribeRequest) (*model.HuddleSDPResponse, *model.AppError) {
	const where = "SubscribeHuddleTracks"
	defer a.lockHuddleUser(userID)()
	_, p, appErr := a.huddleParticipant(rctx, where, userID, huddleID)
	if appErr != nil {
		return nil, appErr
	}
	if len(req.Tracks) > *a.Config().ServiceSettings.HuddleMaxParticipants {
		return nil, huddleBadTracks(where, "app.huddle.invalid_tracks")
	}
	for _, t := range req.Tracks {
		if t.TrackName != huddleMicTrack {
			return nil, huddleBadTracks(where, "app.huddle.invalid_track_name")
		}
	}
	// Each user has one mic, so a repeated user would only pull the same track twice.
	seen := make(map[string]bool, len(req.Tracks))
	req.Tracks = slices.DeleteFunc(req.Tracks, func(t model.HuddleRemoteTrack) bool {
		dup := seen[t.UserId]
		seen[t.UserId] = true
		return dup
	})

	hs := a.Srv().Store().Huddle()
	results := make([]model.HuddleTrackResult, len(req.Tracks))
	var remote []cloudflareRemoteTrack
	var pulled []int // index into results for each remote track
	for i, t := range req.Tracks {
		results[i] = model.HuddleTrackResult{UserId: t.UserId, TrackName: t.TrackName, Error: "not_published"}
		target, err := hs.GetParticipant(rctx, huddleID, t.UserId)
		if err != nil && !isHuddleNotFound(err) {
			return nil, huddleStoreError(where, err)
		}
		if err != nil || target.Tracks[t.TrackName] != true {
			continue
		}
		results[i].Error = ""
		remote = append(remote, cloudflareRemoteTrack{SessionID: target.SfuSessionId, TrackName: t.TrackName})
		pulled = append(pulled, i)
	}

	out := &model.HuddleSDPResponse{Tracks: results}
	if len(remote) == 0 {
		return out, nil
	}
	res, err := a.huddleSFU().PullTracks(rctx.Context(), p.SfuSessionId, remote)
	if err != nil {
		return nil, huddleSFUError(where, err)
	}
	// Cloudflare answers tracks in request order.
	if len(res.Tracks) != len(remote) {
		return nil, huddleSFUError(where, errors.New("pulled track count mismatch"))
	}
	newMids := false
	for j, i := range pulled {
		results[i].Mid = res.Tracks[j].Mid
		results[i].Error = res.Tracks[j].Error
		if results[i].Error == "" {
			newMids = addHuddleMid(p, results[i].Mid) || newMids
		}
	}
	if newMids {
		if appErr := a.updateHuddleParticipant(rctx, where, p); appErr != nil {
			return nil, appErr
		}
	}
	out.SessionDescription = res.SessionDescription
	out.RequiresImmediateRenegotiation = res.RequiresImmediateRenegotiation
	return out, nil
}

func (a *App) RenegotiateHuddle(rctx request.CTX, userID, huddleID string, answer model.SessionDescription) *model.AppError {
	const where = "RenegotiateHuddle"
	defer a.lockHuddleUser(userID)()
	_, p, appErr := a.huddleParticipant(rctx, where, userID, huddleID)
	if appErr != nil {
		return appErr
	}
	if err := a.huddleSFU().Renegotiate(rctx.Context(), p.SfuSessionId, answer); err != nil {
		return huddleSFUError(where, err)
	}
	return nil
}

func (a *App) CloseHuddleTracks(rctx request.CTX, userID, huddleID string, req *model.HuddleCloseRequest) (*model.HuddleSDPResponse, *model.AppError) {
	const where = "CloseHuddleTracks"
	defer a.lockHuddleUser(userID)()
	_, p, appErr := a.huddleParticipant(rctx, where, userID, huddleID)
	if appErr != nil {
		return nil, appErr
	}
	// A session holds at most one mic plus one pulled track per other participant.
	if limit := 2 * *a.Config().ServiceSettings.HuddleMaxParticipants; len(req.Mids) == 0 || len(req.Mids) > limit {
		return nil, huddleBadTracks(where, "app.huddle.invalid_tracks")
	}

	// Without an offer Cloudflare only closes the tracks when forced.
	res, err := a.huddleSFU().CloseTracks(rctx.Context(), p.SfuSessionId, req.Mids, req.SessionDescription, req.SessionDescription == nil)
	if err != nil {
		return nil, huddleSFUError(where, err)
	}
	// 1단계에서 close는 구독 트랙 정리용이라 공개 상태를 바꾸지 않는다
	for i := range res.Tracks {
		res.Tracks[i].UserId = userID
	}
	// Forget only mids Cloudflare closed; failed ones are retried on leave.
	closed := make(map[string]bool, len(res.Tracks))
	for _, r := range res.Tracks {
		if r.Error == "" {
			closed[r.Mid] = true
		}
	}
	if n := len(p.SfuMids); n > 0 {
		p.SfuMids = slices.DeleteFunc(p.SfuMids, func(m string) bool { return closed[m] })
		if len(p.SfuMids) != n {
			if appErr := a.updateHuddleParticipant(rctx, where, p); appErr != nil {
				return nil, appErr
			}
		}
	}
	return res, nil
}

func (a *App) PatchHuddleMe(rctx request.CTX, userID, huddleID string, patch *model.HuddleParticipantPatch) *model.AppError {
	const where = "PatchHuddleMe"
	defer a.lockHuddleUser(userID)()
	h, p, appErr := a.huddleParticipant(rctx, where, userID, huddleID)
	if appErr != nil {
		return appErr
	}
	if patch.Muted == nil {
		return nil
	}
	p.Muted = *patch.Muted
	return a.saveHuddleParticipant(rctx, where, h, p)
}
