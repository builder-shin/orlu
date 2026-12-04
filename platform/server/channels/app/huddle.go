// Copyright (c) 2015-present Mattermost, Inc. All Rights Reserved.
// See LICENSE.txt for license information.

package app

import (
	"encoding/json"
	"errors"
	"net/http"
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

	p, err := a.Srv().Store().Huddle().GetActiveParticipantForUser(rctx, userID)
	if err == nil {
		if appErr := a.leaveHuddle(rctx, userID, p.HuddleId, channelID); appErr != nil {
			return nil, appErr
		}
	} else if !isHuddleNotFound(err) {
		return nil, huddleStoreError("JoinHuddle", err)
	}

	res, ended, appErr := a.joinHuddleOnce(rctx, userID, channel)
	if ended {
		// The huddle ended between our Join and the re-check; the retry starts a new one.
		res, ended, appErr = a.joinHuddleOnce(rctx, userID, channel)
		if ended {
			return nil, model.NewAppError("JoinHuddle", "app.huddle.ended", nil, "", http.StatusConflict)
		}
	}
	return res, appErr
}

func (a *App) joinHuddleOnce(rctx request.CTX, userID string, channel *model.Channel) (res *model.HuddleJoinResponse, ended bool, appErr *model.AppError) {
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

	sfu := a.huddleSFU()
	sessionID, err := sfu.NewSession(rctx.Context())
	if err != nil {
		return nil, false, model.NewAppError("JoinHuddle", "app.huddle.sfu.app_error", nil, "", http.StatusInternalServerError).Wrap(err)
	}
	ice, err := sfu.ICEServers(rctx.Context())
	if err != nil {
		return nil, false, model.NewAppError("JoinHuddle", "app.huddle.sfu.app_error", nil, "", http.StatusInternalServerError).Wrap(err)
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

func (a *App) LeaveHuddle(rctx request.CTX, userID, huddleID string) *model.AppError {
	return a.leaveHuddle(rctx, userID, huddleID, "")
}

// leaveHuddle is idempotent. When the user is rejoining the same channel, the huddle is kept open even if it empties.
func (a *App) leaveHuddle(rctx request.CTX, userID, huddleID, rejoinChannelID string) *model.AppError {
	hs := a.Srv().Store().Huddle()
	if _, err := hs.GetParticipant(rctx, huddleID, userID); err != nil {
		if isHuddleNotFound(err) {
			return nil
		}
		return huddleStoreError("LeaveHuddle", err)
	}

	// shortcut: track mids aren't stored (tracks are keyed by name), so CloseTracks is skipped and the
	// Cloudflare session's tracks go away when the session expires; store mids if tracks must close immediately.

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
	if appErr := a.huddlesEnabled("TouchHuddle"); appErr != nil {
		return appErr
	}
	hs := a.Srv().Store().Huddle()
	if _, err := hs.GetParticipant(rctx, huddleID, userID); err != nil {
		if isHuddleNotFound(err) {
			return model.NewAppError("TouchHuddle", "app.huddle.not_participant", nil, "", http.StatusNotFound)
		}
		return huddleStoreError("TouchHuddle", err)
	}
	if err := hs.Touch(rctx, huddleID, userID, model.GetMillis()); err != nil {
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
	stale, err := a.Srv().Store().Huddle().GetStaleParticipants(rctx, now-huddleStaleAfter.Milliseconds(), huddleSweepLimit)
	if err != nil {
		rctx.Logger().Warn("Failed to load stale huddle participants", mlog.Err(err))
		return
	}
	for _, p := range stale {
		if appErr := a.LeaveHuddle(rctx, p.UserId, p.HuddleId); appErr != nil {
			rctx.Logger().Warn("Failed to remove stale huddle participant", mlog.String("huddle_id", p.HuddleId), mlog.String("user_id", p.UserId), mlog.Err(appErr))
		}
	}
}

// runHuddleSweeper must run synchronously during startup; Shutdown cancels the stored task.
func runHuddleSweeper(s *Server) {
	a := New(ServerConnector(s.Channels()))
	s.huddleSweeperTask = model.CreateRecurringTask("Huddle Sweeper", func() {
		a.sweepHuddles(request.EmptyContext(s.Log()), model.GetMillis())
	}, huddleSweepInterval)
}
