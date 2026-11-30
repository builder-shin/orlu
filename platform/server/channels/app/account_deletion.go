// Copyright (c) 2015-present Mattermost, Inc. All Rights Reserved.
// See LICENSE.txt for license information.

package app

import (
	"net/http"

	"github.com/builder-shin/orlu/platform/server/channels/store"
	"github.com/builder-shin/orlu/platform/server/public/model"
	"github.com/builder-shin/orlu/platform/server/public/shared/request"
)

func (a *App) GetAccountDeletionEligibility(rctx request.CTX) (*model.AccountDeletionEligibility, *model.AppError) {
	settings := a.Config().ServiceSettings
	result := &model.AccountDeletionEligibility{Enabled: *settings.EnableSelfServiceAccountDeletion, Blockers: []string{}}
	if !result.Enabled {
		return result, nil
	}
	session := rctx.Session()
	if session == nil || session.Id == "" || session.UserId == "" || session.IsUnrestricted() || session.IsIntegration() || session.IsSSOLogin() {
		result.Blockers = append(result.Blockers, model.AccountDeletionUnsupportedAuth)
		return result, nil
	}
	blockers, err := a.Srv().Store().User().GetAccountDeletionBlockers(rctx, session.UserId, *settings.EnableMultifactorAuthentication)
	if store.IsErrNotFound(err) {
		return nil, model.NewAppError("GetAccountDeletionEligibility", "api.context.get_session.app_error", nil, "", http.StatusUnauthorized)
	}
	if err != nil {
		return nil, model.NewAppError("GetAccountDeletionEligibility", "app.user.get.app_error", nil, "", http.StatusInternalServerError).Wrap(err)
	}
	result.Blockers = blockers
	result.CanDelete = len(blockers) == 0
	return result, nil
}

func (a *App) ReauthenticateAccountDeletion(rctx request.CTX, req *model.AccountDeletionRequest) *model.AppError {
	eligibility, appErr := a.GetAccountDeletionEligibility(rctx)
	if appErr != nil {
		return appErr
	}
	if !eligibility.CanDelete {
		return model.NewAppError("ReauthenticateAccountDeletion", "app.account_deletion.blocked", nil, "", http.StatusForbidden)
	}
	// Once eligible, an MFA-enrolled user must verify a code even if an
	// administrator disables server-wide MFA while this request is running.
	const requireActiveMFA = true
	return a.checkPasswordAndAllCriteria(rctx.With(RequestContextWithMaster), rctx.Session().UserId, req.Password, req.MFACode, requireActiveMFA)
}
