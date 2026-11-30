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
	if !model.IsAccountDeletionSession(session) {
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
	_, err := a.AuthorizeAccountDeletion(rctx, req)
	return err
}

func (a *App) AuthorizeAccountDeletion(rctx request.CTX, req *model.AccountDeletionRequest) (model.AccountDeletionAuthorization, *model.AppError) {
	var empty model.AccountDeletionAuthorization
	eligibility, appErr := a.GetAccountDeletionEligibility(rctx)
	if appErr != nil {
		return empty, appErr
	}
	if !eligibility.CanDelete {
		return empty, model.NewAppError("ReauthenticateAccountDeletion", "app.account_deletion.blocked", nil, "", http.StatusForbidden)
	}
	rctx = rctx.With(RequestContextWithMaster)
	requestSession := rctx.Session()
	session, err := a.Srv().Store().Session().Get(rctx, requestSession.Id)
	if err != nil && !store.IsErrNotFound(err) {
		return empty, model.NewAppError("AuthorizeAccountDeletion", "app.session.get.app_error", nil, "", http.StatusInternalServerError).Wrap(err)
	}
	now := model.GetMillis()
	if !model.IsAccountDeletionSession(session) || session.Id != requestSession.Id ||
		session.UserId != requestSession.UserId || session.Token != requestSession.Token || session.ExpiresAt <= now || session.IsIdleAt(now, &a.Config().ServiceSettings) {
		return empty, model.NewAppError("AuthorizeAccountDeletion", "api.context.get_session.app_error", nil, "", http.StatusUnauthorized)
	}
	// Once eligible, an MFA-enrolled user must verify a code even if an
	// administrator disables server-wide MFA while this request is running.
	const requireActiveMFA = true
	checked, appErr := a.checkPasswordAndAllCriteria(rctx, session.UserId, req.Password, req.MFACode, requireActiveMFA)
	if appErr != nil {
		return empty, appErr
	}
	proof, ok := model.NewAccountDeletionAuthorization(checked, session, model.GetMillis(), &a.Config().ServiceSettings)
	if !ok {
		return empty, model.NewAppError("AuthorizeAccountDeletion", "app.account_deletion.blocked", nil, "", http.StatusForbidden)
	}
	return proof, nil
}

// acceptAccountDeletion is internal. A non-nil operation means the database
// accepted the request, even if post-commit invalidation needs another try.
func (a *App) acceptAccountDeletion(rctx request.CTX, proof model.AccountDeletionAuthorization, receiptHash string) (*model.AccountDeletionProgress, error) {
	op, err := a.Srv().Store().AccountDeletion().Accept(rctx, proof, receiptHash)
	if err != nil {
		return nil, err
	}
	return op, a.finishAccountDeletionFreeze(rctx, op.UserID)
}

// A frozen-phase worker can replay these effects using just the bound user ID.
func (a *App) finishAccountDeletionFreeze(rctx request.CTX, userID string) error {
	a.Srv().cancelSourceImports(userID)
	sessionErr := a.Srv().Platform().ClearUserSessionCacheWithError(userID)
	a.InvalidateCacheForUser(userID)
	const pageSize = 100
	after := ""
	for {
		channels, err := a.Srv().Store().AccountDeletion().ListMarkedChannels(rctx, userID, after, pageSize)
		if err != nil {
			return store.ErrAccountDeletionPostCommit
		}
		for _, channel := range channels {
			a.Srv().Store().Channel().InvalidateChannel(channel.Id)
			a.Srv().Store().Channel().InvalidateChannelByName(channel.TeamId, channel.Name)
		}
		if len(channels) < pageSize {
			break
		}
		after = channels[len(channels)-1].Id
	}
	user, err := a.Srv().Store().User().Get(rctx.With(RequestContextWithMaster), userID)
	if err != nil || user.DeleteAt == 0 {
		return store.ErrAccountDeletionPostCommit
	}
	a.sendUpdatedUserEvent(&model.User{Id: user.Id, UpdateAt: user.UpdateAt, DeleteAt: user.DeleteAt})
	if sessionErr != nil {
		return store.ErrAccountDeletionPostCommit
	}
	return nil
}
