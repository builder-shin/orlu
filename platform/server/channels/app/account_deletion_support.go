// Copyright (c) 2015-present Mattermost, Inc. All Rights Reserved.
// See LICENSE.txt for license information.

package app

import (
	"context"
	"github.com/builder-shin/orlu/platform/server/channels/app/platform"
	"net/http"

	"slices"
	"time"

	"github.com/builder-shin/orlu/platform/server/channels/store"
	"github.com/builder-shin/orlu/platform/server/platform/shared/filestore"
	"github.com/builder-shin/orlu/platform/server/public/model"
	"github.com/builder-shin/orlu/platform/server/public/shared/request"
)

func (s *Server) validateDeletionConfigChange(old, next *model.Config) error {
	before, _ := filestore.ConfiguredAccountFileNamespace(&old.FileSettings)
	after, _ := filestore.ConfiguredAccountFileNamespace(&next.FileSettings)
	sameDB := model.SafeDereference(old.SqlSettings.DataSource) == model.SafeDereference(next.SqlSettings.DataSource)
	features := platform.UnsupportedAccountDeletionSettings(next)
	if sameDB && slices.Equal(platform.UnsupportedAccountDeletionSettings(old), features) && model.SafeDereference(before) == model.SafeDereference(after) {
		return nil
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	// Permit a repair back to the storage pinned when every live request was
	// accepted. The worker still requires fresh deployment evidence before acting.
	allowRepair := sameDB && after != nil && !slices.Contains(features, true)
	ns := model.SafeDereference(after)
	var conflict bool
	err := s.Store().GetInternalMasterDB().QueryRowContext(ctx, `SELECT EXISTS(SELECT FROM jobs WHERE type='account_deletion'
		AND status IN ('pending','in_progress') AND (NOT $1 OR data->>'accepted_storage' IS DISTINCT FROM $2
		OR data->>'accepted_prefix' IS DISTINCT FROM $3))`, allowRepair, ns.StorageID, ns.Prefix).Scan(&conflict)
	if err != nil || conflict {
		return store.ErrAccountDeletionConflict
	}
	return nil
}

func (a *App) verifiedDeletionStorage(r request.CTX) (model.AccountFileNamespace, error) {
	var empty model.AccountFileNamespace
	ns, err := a.Srv().Platform().VerifiedDeletionNamespace()
	if err != nil {
		return empty, err
	}
	var primary bool
	if err := a.Srv().Store().GetInternalMasterDB().QueryRowContext(r.Context(), "SELECT NOT pg_is_in_recovery()").Scan(&primary); err != nil || !primary {
		return empty, store.ErrAccountDeletionDenied
	}
	if err := a.Srv().Store().AccountFileWrite().CheckFileSearchPublication(r, false); err != nil {
		return empty, store.ErrAccountDeletionDenied
	}
	return *ns, nil
}

func (a *App) SelfServiceDeletionEligibility(r request.CTX) (*model.AccountDeletionEligibility, *model.AppError) {
	unlock := a.Srv().Platform().GetConfigStore().LockAccountDeletion()
	defer unlock()
	e, err := a.GetAccountDeletionEligibility(r)
	if err == nil && e.CanDelete {
		if _, err := a.verifiedDeletionStorage(r); err != nil {
			e.CanDelete = false
			e.Blockers = append(e.Blockers, "unsupported_environment")
		}
	}
	return e, err
}

func (a *App) RequestSelfServiceDeletion(r request.CTX, req *model.AccountDeletionRequest, hash string) (*model.AccountDeletionStatusResponse, *model.AppError) {
	auth, ae := a.AuthorizeAccountDeletion(r, req)
	if ae != nil {
		return nil, ae
	}
	unavailable := func() *model.AppError {
		return model.NewAppError("RequestSelfServiceDeletion", "api.account_deletion.unavailable", nil, "", http.StatusServiceUnavailable)
	}
	ns, err := a.verifiedDeletionStorage(r)
	if err != nil {
		return nil, unavailable()
	}
	op, err := a.Srv().Store().AccountDeletion().Accept(r, auth.WithVerifiedNamespace(ns), hash)
	if op == nil {
		if err == store.ErrAccountDeletionUncertain {
			return nil, model.NewAppError("RequestSelfServiceDeletion", "app.account_deletion.status_unavailable", nil, "", http.StatusServiceUnavailable)
		}
		if err == store.ErrAccountDeletionDenied || err == store.ErrAccountDeletionConflict {
			return nil, model.NewAppError("RequestSelfServiceDeletion", "app.account_deletion.blocked", nil, "", http.StatusForbidden)
		}
		return nil, unavailable()
	}
	_ = a.finishAccountDeletionFreeze(r, op.UserID)
	status, err := a.Srv().Store().AccountDeletion().LookupReceipt(r, hash)
	if err != nil {
		return nil, model.NewAppError("RequestSelfServiceDeletion", "app.account_deletion.status_unavailable", nil, "", http.StatusServiceUnavailable)
	}
	return status, nil
}
