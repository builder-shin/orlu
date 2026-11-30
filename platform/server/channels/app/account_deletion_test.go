// Copyright (c) 2015-present Mattermost, Inc. All Rights Reserved.
// See LICENSE.txt for license information.

package app

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/builder-shin/orlu/platform/server/channels/store"
	"github.com/builder-shin/orlu/platform/server/public/model"
	"github.com/builder-shin/orlu/platform/server/public/shared/request"
)

type afterEligibilityStore struct {
	store.Store
	users store.UserStore
}

func (s *afterEligibilityStore) User() store.UserStore { return s.users }

type afterEligibilityUserStore struct {
	store.UserStore
	afterRead func()
}

func (s *afterEligibilityUserStore) GetAccountDeletionBlockers(rctx request.CTX, userID string, mfaEnabled bool) ([]string, error) {
	blockers, err := s.UserStore.GetAccountDeletionBlockers(rctx, userID, mfaEnabled)
	s.afterRead()
	return blockers, err
}

func TestAccountDeletionActiveMFAAfterConfigurationChange(t *testing.T) {
	th := Setup(t).InitBasic(t)
	original := th.Server.Store()
	user := th.CreateUser(t)
	password := model.NewTestPassword()
	require.Nil(t, th.App.UpdatePassword(th.Context, user, password))
	th.App.UpdateConfig(func(cfg *model.Config) {
		*cfg.ServiceSettings.EnableSelfServiceAccountDeletion = true
		*cfg.ServiceSettings.EnableMultifactorAuthentication = true
	})
	_, appErr := th.App.GenerateMfaSecret(th.Context, user.Id)
	require.Nil(t, appErr)
	require.NoError(t, original.User().UpdateMfaActive(user.Id, true))
	th.App.InvalidateCacheForUser(user.Id)

	users := &afterEligibilityUserStore{UserStore: original.User(), afterRead: func() {
		th.App.UpdateConfig(func(cfg *model.Config) { *cfg.ServiceSettings.EnableMultifactorAuthentication = false })
	}}
	th.Server.SetStore(&afterEligibilityStore{Store: original, users: users})
	t.Cleanup(func() { th.Server.SetStore(original) })

	rctx := th.Context.WithSession(&model.Session{Id: model.NewId(), UserId: user.Id})
	appErr = th.App.ReauthenticateAccountDeletion(rctx, &model.AccountDeletionRequest{Password: password})
	require.NotNil(t, appErr)
	require.Equal(t, "mfa.validate_token.authenticate.app_error", appErr.Id)
}
