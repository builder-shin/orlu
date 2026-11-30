// Copyright (c) 2015-present Mattermost, Inc. All Rights Reserved.
// See LICENSE.txt for license information.

package api4

import (
	"encoding/json"
	"io"
	"net/http"

	"github.com/builder-shin/orlu/platform/server/public/model"
	"github.com/builder-shin/orlu/platform/server/public/shared/mlog"
)

func getAccountDeletionEligibility(c *Context, w http.ResponseWriter, _ *http.Request) {
	eligibility, err := c.App.GetAccountDeletionEligibility(c.AppContext)
	if err != nil {
		c.Err = err
		return
	}
	w.Header().Set("Cache-Control", "no-store")
	if err := json.NewEncoder(w).Encode(eligibility); err != nil {
		c.Logger.Warn("Failed to write account deletion eligibility", mlog.Err(err))
	}
}

func requestAccountDeletion(c *Context, w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	var req model.AccountDeletionRequest
	decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, 16*1024))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&req); err != nil || decoder.Decode(&struct{}{}) != io.EOF {
		c.SetInvalidParam("account_deletion")
		return
	}
	if req.Password == "" || !model.IsValidAccountDeletionReceipt(req.Receipt) {
		c.SetInvalidParam("account_deletion")
		return
	}
	if err := c.App.ReauthenticateAccountDeletion(c.AppContext, &req); err != nil {
		c.Err = err
		return
	}
	// Only the durable registration transaction may acknowledge a deletion.
	c.Err = model.NewAppError("requestAccountDeletion", "api.account_deletion.unavailable", nil, "", http.StatusServiceUnavailable)
}
