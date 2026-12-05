// Copyright (c) 2015-present Mattermost, Inc. All Rights Reserved.
// See LICENSE.txt for license information.

package api4

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"

	"github.com/builder-shin/orlu/platform/server/public/model"
)

const huddleMaxBodySize = 256 * 1024

func (api *API) InitHuddles() {
	api.BaseRoutes.Channel.Handle("/huddle/join", api.APISessionRequired(huddleEnabled(joinHuddle))).Methods(http.MethodPost)
	api.BaseRoutes.Users.Handle("/me/huddles", api.APISessionRequired(huddleEnabled(getMyHuddles))).Methods(http.MethodGet)

	root := api.BaseRoutes.APIRoot.PathPrefix("/huddles/{huddle_id:[A-Za-z0-9]+}").Subrouter()
	h := func(f handlerFunc) http.Handler { return api.APISessionRequired(huddleEnabled(f)) }
	root.Handle("/publish", h(publishHuddle)).Methods(http.MethodPost)
	root.Handle("/subscribe", h(subscribeHuddle)).Methods(http.MethodPost)
	root.Handle("/renegotiate", h(renegotiateHuddle)).Methods(http.MethodPut)
	root.Handle("/tracks/close", h(closeHuddleTracks)).Methods(http.MethodPut)
	root.Handle("/me", h(patchHuddleMe)).Methods(http.MethodPut)
	root.Handle("/heartbeat", h(heartbeatHuddle)).Methods(http.MethodPost)
	root.Handle("/leave", h(leaveHuddle)).Methods(http.MethodPost)
}

func huddleEnabled(next handlerFunc) handlerFunc {
	return func(c *Context, w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		if !model.SafeDereference(c.App.Config().ServiceSettings.EnableHuddles) {
			c.Err = model.NewAppError("huddle", "app.huddle.disabled", nil, "", http.StatusNotFound)
			return
		}
		next(c, w, r)
	}
}

// huddleInput decodes a required, non-null JSON object body, rejecting unknown fields.
func huddleInput(c *Context, w http.ResponseWriter, r *http.Request, input any) bool {
	body, err := io.ReadAll(http.MaxBytesReader(w, r.Body, huddleMaxBodySize))
	if err != nil || bytes.Equal(bytes.TrimSpace(body), []byte("null")) {
		c.SetInvalidParam("body")
		return false
	}
	decoder := json.NewDecoder(bytes.NewReader(body))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(input); err != nil {
		c.SetInvalidParam("body")
		return false
	}
	if err := decoder.Decode(new(any)); err != io.EOF {
		c.SetInvalidParam("body")
		return false
	}
	return true
}

func writeHuddleResponse(c *Context, w http.ResponseWriter, value any) {
	if err := json.NewEncoder(w).Encode(value); err != nil {
		c.Logger.Warn("Error writing huddle response")
	}
}

func joinHuddle(c *Context, w http.ResponseWriter, r *http.Request) {
	if c.RequireChannelId(); c.Err != nil {
		return
	}
	res, appErr := c.App.JoinHuddle(c.AppContext, c.AppContext.Session().UserId, c.Params.ChannelId)
	if appErr != nil {
		c.Err = appErr
		return
	}
	writeHuddleResponse(c, w, res)
}

func getMyHuddles(c *Context, w http.ResponseWriter, r *http.Request) {
	res, appErr := c.App.GetMyHuddles(c.AppContext, c.AppContext.Session().UserId)
	if appErr != nil {
		c.Err = appErr
		return
	}
	if res == nil {
		res = []*model.HuddleWithParticipants{}
	}
	writeHuddleResponse(c, w, res)
}

// huddleSDP handles the endpoints that decode a body and answer with an SDP response.
func huddleSDP[T any](c *Context, w http.ResponseWriter, r *http.Request, call func(userID, huddleID string, req *T) (*model.HuddleSDPResponse, *model.AppError)) {
	if c.RequireHuddleId(); c.Err != nil {
		return
	}
	req := new(T)
	if !huddleInput(c, w, r, req) {
		return
	}
	res, appErr := call(c.AppContext.Session().UserId, c.Params.HuddleId, req)
	if appErr != nil {
		c.Err = appErr
		return
	}
	writeHuddleResponse(c, w, res)
}

func publishHuddle(c *Context, w http.ResponseWriter, r *http.Request) {
	huddleSDP(c, w, r, func(u, h string, req *model.HuddlePublishRequest) (*model.HuddleSDPResponse, *model.AppError) {
		return c.App.PublishHuddleTracks(c.AppContext, u, h, req)
	})
}

func subscribeHuddle(c *Context, w http.ResponseWriter, r *http.Request) {
	huddleSDP(c, w, r, func(u, h string, req *model.HuddleSubscribeRequest) (*model.HuddleSDPResponse, *model.AppError) {
		return c.App.SubscribeHuddleTracks(c.AppContext, u, h, req)
	})
}

func closeHuddleTracks(c *Context, w http.ResponseWriter, r *http.Request) {
	huddleSDP(c, w, r, func(u, h string, req *model.HuddleCloseRequest) (*model.HuddleSDPResponse, *model.AppError) {
		return c.App.CloseHuddleTracks(c.AppContext, u, h, req)
	})
}

func renegotiateHuddle(c *Context, w http.ResponseWriter, r *http.Request) {
	if c.RequireHuddleId(); c.Err != nil {
		return
	}
	var req struct {
		SessionDescription model.SessionDescription `json:"session_description"`
	}
	if !huddleInput(c, w, r, &req) {
		return
	}
	if appErr := c.App.RenegotiateHuddle(c.AppContext, c.AppContext.Session().UserId, c.Params.HuddleId, req.SessionDescription); appErr != nil {
		c.Err = appErr
		return
	}
	ReturnStatusOK(w)
}

func patchHuddleMe(c *Context, w http.ResponseWriter, r *http.Request) {
	if c.RequireHuddleId(); c.Err != nil {
		return
	}
	patch := new(model.HuddleParticipantPatch)
	if !huddleInput(c, w, r, patch) {
		return
	}
	if appErr := c.App.PatchHuddleMe(c.AppContext, c.AppContext.Session().UserId, c.Params.HuddleId, patch); appErr != nil {
		c.Err = appErr
		return
	}
	ReturnStatusOK(w)
}

func heartbeatHuddle(c *Context, w http.ResponseWriter, r *http.Request) {
	if c.RequireHuddleId(); c.Err != nil {
		return
	}
	if appErr := c.App.TouchHuddle(c.AppContext, c.AppContext.Session().UserId, c.Params.HuddleId); appErr != nil {
		c.Err = appErr
		return
	}
	ReturnStatusOK(w)
}

func leaveHuddle(c *Context, w http.ResponseWriter, r *http.Request) {
	if c.RequireHuddleId(); c.Err != nil {
		return
	}
	if appErr := c.App.LeaveHuddle(c.AppContext, c.AppContext.Session().UserId, c.Params.HuddleId); appErr != nil {
		c.Err = appErr
		return
	}
	ReturnStatusOK(w)
}
