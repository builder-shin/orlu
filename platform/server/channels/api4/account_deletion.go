// Copyright (c) 2015-present Mattermost, Inc. All Rights Reserved.
// See LICENSE.txt for license information.

package api4

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"github.com/builder-shin/orlu/platform/server/channels/store"
	"io"
	"net/http"

	"github.com/builder-shin/orlu/platform/server/public/model"
	"github.com/builder-shin/orlu/platform/server/public/shared/mlog"
)

func getAccountDeletionEligibility(c *Context, w http.ResponseWriter, _ *http.Request) {
	eligibility, err := c.App.SelfServiceDeletionEligibility(c.AppContext)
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
	status, err := c.App.RequestSelfServiceDeletion(c.AppContext, &req, deletionReceiptHash(req.Receipt))
	if err != nil {
		c.Err = err
		return
	}
	w.WriteHeader(http.StatusAccepted)
	_ = json.NewEncoder(w).Encode(status)
}

func deletionReceiptHash(receipt string) string {
	hash := sha256.Sum256([]byte(receipt))
	return hex.EncodeToString(hash[:])
}

func getAccountDeletionStatus(c *Context, w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	var req struct {
		Receipt string `json:"receipt"`
	}
	decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1024))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&req); err != nil || decoder.Decode(&struct{}{}) != io.EOF || !model.IsValidAccountDeletionReceipt(req.Receipt) {
		c.SetInvalidParam("account_deletion")
		return
	}
	status, err := c.App.Srv().Store().AccountDeletion().LookupReceipt(c.AppContext, deletionReceiptHash(req.Receipt))
	if store.IsErrNotFound(err) {
		c.Err = model.NewAppError("getAccountDeletionStatus", "api.account_deletion.unknown", nil, "", http.StatusNotFound)
		return
	}
	if err != nil {
		c.Err = model.NewAppError("getAccountDeletionStatus", "app.account_deletion.status_unavailable", nil, "", http.StatusServiceUnavailable)
		return
	}
	_ = json.NewEncoder(w).Encode(status)
}
