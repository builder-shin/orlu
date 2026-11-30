// Copyright (c) 2015-present Mattermost, Inc. All Rights Reserved.
// See LICENSE.txt for license information.

package app

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/builder-shin/orlu/platform/server/channels/store"
	"github.com/builder-shin/orlu/platform/server/public/model"
	"github.com/builder-shin/orlu/platform/server/public/shared/request"
)

func userBlockError(err error) *model.AppError {
	switch {
	case errors.Is(err, store.ErrUserBlock):
		return model.NewAppError("UserBlock", "app.user_block.direct_unavailable", nil, "", http.StatusForbidden)
	case store.IsErrNotFound(err), errors.Is(err, store.ErrAccountDeletionPending):
		return model.NewAppError("UserBlock", "app.user_block.target_unavailable", nil, "", http.StatusNotFound)
	default:
		return model.NewAppError("UserBlock", "app.user_block.store_error", nil, "", http.StatusInternalServerError).Wrap(err)
	}
}

func (a *App) IsUserBlocked(r request.CTX, blockerID, actorID string) (bool, *model.AppError) {
	if blockerID == "" || actorID == "" || blockerID == actorID {
		return false, nil
	}
	ids, err := a.Srv().Store().Safety().BlockRelations(r, blockerID, []string{actorID}, false)
	if err != nil {
		return false, userBlockError(err)
	}
	return len(ids) > 0, nil
}

func (a *App) CheckDirectMessageBlock(r request.CTX, actorID, otherID string) *model.AppError {
	for _, pair := range [][2]string{{actorID, otherID}, {otherID, actorID}} {
		blocked, err := a.IsUserBlocked(r, pair[0], pair[1])
		if err != nil {
			return err
		}
		if blocked {
			return userBlockError(store.ErrUserBlock)
		}
	}
	return nil
}

func (a *App) checkDirectChannelBlock(r request.CTX, channel *model.Channel) *model.AppError {
	if channel.Type != model.ChannelTypeDirect {
		return nil
	}
	first, second := channel.GetBothUsersForDM()
	return a.CheckDirectMessageBlock(r, first, second)
}

func (a *App) SetUserBlock(r request.CTX, targetID string, enabled bool) *model.AppError {
	ownerID := r.Session().UserId
	if enabled && ownerID == targetID {
		return model.NewAppError("SetUserBlock", "app.user_block.self", nil, "", http.StatusBadRequest)
	}
	r = r.With(RequestContextWithMaster)
	st := a.Srv().Store().Safety()
	var readable []string
	admin := false
	if enabled {
		if !model.SafeDereference(a.Config().ServiceSettings.EnableBasicSafety) {
			return userBlockError(store.NewErrNotFound("User", ""))
		}
		visible, err := a.UserCanSeeOtherUser(r, ownerID, targetID)
		if err != nil {
			return err
		}
		if !visible {
			return userBlockError(store.NewErrNotFound("User", ""))
		}
		admin = a.HasPermissionTo(r, ownerID, model.PermissionManageSystem)
		ids, dbErr := st.SharedBlockChannels(r, ownerID, targetID)
		if dbErr != nil {
			return userBlockError(dbErr)
		}
		for _, id := range ids {
			if canRead, member := a.HasPermissionToChannel(r, ownerID, id, model.PermissionReadChannelContent); canRead && member {
				readable = append(readable, id)
			}
		}
	}
	if err := st.SetUserBlock(r, ownerID, targetID, enabled, admin, readable); err != nil {
		return userBlockError(err)
	}
	a.Publish(userBlockPreferenceEvent(ownerID, targetID, enabled))
	return nil
}

func userBlockPreferenceEvent(ownerID, targetID string, enabled bool) *model.WebSocketEvent {
	kind := model.WebsocketEventPreferencesDeleted
	if enabled {
		kind = model.WebsocketEventPreferencesChanged
	}
	event := model.NewWebSocketEvent(kind, "", "", ownerID, nil, "")
	prefs := model.Preferences{{UserId: ownerID, Category: model.PreferenceCategoryBlockedUser, Name: targetID, Value: "true"}}
	data, _ := json.Marshal(prefs)
	event.Add("preferences", string(data))
	// Concurrent commits and broadcasts can be observed in different orders.
	// A consumer of this category reconciles from GET /users/me/blocks.
	event.Add("user_blocks_changed", true)
	return event
}
