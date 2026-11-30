// Copyright (c) 2015-present Mattermost, Inc. All Rights Reserved.
// See LICENSE.txt for license information.

package api4

import (
	"net/http"

	"github.com/builder-shin/orlu/platform/server/public/model"
)

func (api *API) InitUserBlocks() {
	root := api.BaseRoutes.Users
	root.Handle("/me/blocks", api.APISessionRequired(listUserBlocks)).Methods(http.MethodGet)
	root.Handle("/me/blocks/{user_id:[A-Za-z0-9]+}", api.APISessionRequired(updateUserBlock)).Methods(http.MethodPut, http.MethodDelete)
}

func listUserBlocks(c *Context, w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	ids, err := c.App.Srv().Store().Safety().BlockRelations(c.AppContext, c.AppContext.Session().UserId, nil, false)
	if err != nil {
		c.Err = model.NewAppError("listUserBlocks", "app.user_block.store_error", nil, "", http.StatusInternalServerError).Wrap(err)
		return
	}
	writeSafetyResponse(c, w, model.UserBlockList{UserIDs: ids})
}
func updateUserBlock(c *Context, w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	c.RequireUserId()
	if c.Err != nil {
		return
	}
	if c.Err = c.App.SetUserBlock(c.AppContext, c.Params.UserId, r.Method == http.MethodPut); c.Err != nil {
		return
	}
	ReturnStatusOK(w)
}
