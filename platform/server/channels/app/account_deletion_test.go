// Copyright (c) 2015-present Mattermost, Inc. All Rights Reserved.
// See LICENSE.txt for license information.

package app

import (
	"encoding/json"
	"fmt"
	"testing"
	"time"

	"github.com/dgryski/dgoogauth"
	"github.com/stretchr/testify/require"
	"golang.org/x/crypto/bcrypt"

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

	session, appErr := th.App.CreateSession(th.Context, &model.Session{UserId: user.Id, ExpiresAt: model.GetMillis() + 60000})
	require.Nil(t, appErr)
	rctx := th.Context.WithSession(session)
	appErr = th.App.ReauthenticateAccountDeletion(rctx, &model.AccountDeletionRequest{Password: password})
	require.NotNil(t, appErr)
	require.Equal(t, "mfa.validate_token.authenticate.app_error", appErr.Id)
}

func TestAccountDeletionAuthorizationRequiresStoredSession(t *testing.T) {
	th := Setup(t).InitBasic(t)
	user := th.CreateUser(t)
	password := model.NewTestPassword()
	require.Nil(t, th.App.UpdatePassword(th.Context, user, password))
	th.App.UpdateConfig(func(c *model.Config) { *c.ServiceSettings.EnableSelfServiceAccountDeletion = true })
	ctx := th.Context.WithSession(&model.Session{Id: model.NewId(), UserId: user.Id})
	err := th.App.ReauthenticateAccountDeletion(ctx, &model.AccountDeletionRequest{Password: password})
	require.NotNil(t, err, "a session absent from primary storage cannot authorize account deletion")
}

func TestAccountDeletionAuthorizationMatchesCheckedCredentials(t *testing.T) {
	th := Setup(t).InitBasic(t)
	user := th.CreateUser(t)
	password := model.NewTestPassword()
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.MinCost)
	require.NoError(t, err)
	require.NoError(t, th.Server.Store().User().UpdatePassword(user.Id, string(hash)))
	th.App.UpdateConfig(func(c *model.Config) { *c.ServiceSettings.EnableSelfServiceAccountDeletion = true })
	now := model.GetMillis()
	session, appErr := th.App.CreateSession(th.Context, &model.Session{UserId: user.Id, ExpiresAt: now + 600000})
	require.Nil(t, appErr)
	ctx := th.Context.WithSession(session).With(RequestContextWithMaster)
	proof, appErr := th.App.AuthorizeAccountDeletion(ctx, &model.AccountDeletionRequest{Password: password})
	require.Nil(t, appErr)
	user, appErr = th.App.GetUser(ctx, user.Id)
	require.Nil(t, appErr)
	now = model.GetMillis()
	require.NotEqual(t, string(hash), user.Password)
	require.True(t, proof.Matches(user, session, now, &th.App.Config().ServiceSettings))
	require.Equal(t, user.Id, proof.UserID())
	require.Equal(t, session.Id, proof.SessionID())
	require.False(t, proof.Matches(user, session, now+120000, &th.App.Config().ServiceSettings))
	require.False(t, proof.Matches(user, nil, now, &th.App.Config().ServiceSettings))
	raw, err := json.Marshal(proof)
	require.NoError(t, err)
	require.JSONEq(t, "{}", string(raw))
	require.Equal(t, proof.String(), fmt.Sprintf("%#v", proof))
	for _, mutate := range []func(*model.User){
		func(u *model.User) { u.Password += "x" },
		func(u *model.User) { u.MfaSecret += "x" },
		func(u *model.User) { u.MfaActive = !u.MfaActive },
		func(u *model.User) { u.AuthService = "saml" },
		func(u *model.User) { u.IsBot = true },
		func(u *model.User) { u.DeleteAt = now },
	} {
		changed := *user
		mutate(&changed)
		require.False(t, proof.Matches(&changed, session, now, &th.App.Config().ServiceSettings))
	}
	for name, mutate := range map[string]func(*model.Session){
		"PAT":           func(s *model.Session) { s.AddProp(model.SessionPropType, model.SessionTypeUserAccessToken) },
		"OAuth":         func(s *model.Session) { s.IsOAuth = true },
		"OAuth login":   func(s *model.Session) { s.AddProp(model.UserAuthServiceIsOAuth, "true") },
		"SAML":          func(s *model.Session) { s.AddProp(model.UserAuthServiceIsSaml, "true") },
		"Local":         func(s *model.Session) { s.Local = true },
		"bot":           func(s *model.Session) { s.AddProp(model.SessionPropIsBot, "true") },
		"cloud":         func(s *model.Session) { s.AddProp(model.SessionPropType, model.SessionTypeCloudKey) },
		"remote":        func(s *model.Session) { s.AddProp(model.SessionPropType, model.SessionTypeRemoteclusterToken) },
		"owner":         func(s *model.Session) { s.UserId = model.NewId() },
		"row":           func(s *model.Session) { s.Id = model.NewId() },
		"rotated token": func(s *model.Session) { s.Token = model.NewId() },
		"expiry":        func(s *model.Session) { s.ExpiresAt = now },
	} {
		t.Run(name, func(t *testing.T) {
			changed := session.DeepCopy()
			mutate(changed)
			require.False(t, proof.Matches(user, changed, now, &th.App.Config().ServiceSettings))
		})
	}
	require.NoError(t, th.Server.Store().Session().Remove(session.Id))
	_, appErr = th.App.AuthorizeAccountDeletion(ctx, &model.AccountDeletionRequest{Password: password})
	require.NotNil(t, appErr)
}

func TestAccountDeletionAuthorizationPrimarySessionType(t *testing.T) {
	th := Setup(t).InitBasic(t)
	user := th.CreateUser(t)
	th.App.UpdateConfig(func(c *model.Config) { *c.ServiceSettings.EnableSelfServiceAccountDeletion = true })
	for _, tc := range []struct {
		name  string
		oauth bool
		props model.StringMap
	}{
		{"PAT", false, model.StringMap{model.SessionPropType: model.SessionTypeUserAccessToken}},
		{"OAuth", true, nil},
		{"SAML", false, model.StringMap{model.UserAuthServiceIsSaml: "true"}},
		{"OAuth login", false, model.StringMap{model.UserAuthServiceIsOAuth: "true"}},
		{"bot", false, model.StringMap{model.SessionPropIsBot: "true"}},
		{"malformed SSO flag", false, model.StringMap{model.UserAuthServiceIsSaml: "unknown"}},
		{"cloud", false, model.StringMap{model.SessionPropType: model.SessionTypeCloudKey}},
		{"remote", false, model.StringMap{model.SessionPropType: model.SessionTypeRemoteclusterToken}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			session, err := th.Server.Store().Session().Save(th.Context, &model.Session{UserId: user.Id, ExpiresAt: model.GetMillis() + 600000, IsOAuth: tc.oauth, Props: tc.props})
			require.NoError(t, err)
			stale := session.DeepCopy()
			stale.IsOAuth = false
			stale.Props = nil
			_, appErr := th.App.AuthorizeAccountDeletion(th.Context.WithSession(stale), &model.AccountDeletionRequest{})
			require.NotNil(t, appErr)
			require.Equal(t, "api.context.get_session.app_error", appErr.Id)
		})
	}
}

type changeCredentialsAfterCheck struct {
	store.UserStore
	afterCheck func()
}

func (s *changeCredentialsAfterCheck) UpdateFailedPasswordAttempts(id string, attempts int) error {
	if attempts == 0 {
		s.afterCheck()
	}
	return s.UserStore.UpdateFailedPasswordAttempts(id, attempts)
}

func TestAccountDeletionAuthorizationUsesVerifiedSnapshot(t *testing.T) {
	th := Setup(t).InitBasic(t)
	original := th.Server.Store()
	user := th.CreateUser(t)
	password := model.NewTestPassword()
	require.Nil(t, th.App.UpdatePassword(th.Context, user, password))
	th.App.UpdateConfig(func(c *model.Config) { *c.ServiceSettings.EnableSelfServiceAccountDeletion = true })
	session, appErr := th.App.CreateSession(th.Context, &model.Session{UserId: user.Id, ExpiresAt: model.GetMillis() + 600000})
	require.Nil(t, appErr)
	ctx := th.Context.WithSession(session).With(RequestContextWithMaster)
	checked, appErr := th.App.GetUser(ctx, user.Id)
	require.Nil(t, appErr)
	users := &changeCredentialsAfterCheck{UserStore: original.User(), afterCheck: func() {
		require.NoError(t, original.User().UpdatePassword(user.Id, "replacement-hash"))
		require.NoError(t, original.User().UpdateMfaSecret(user.Id, "replacement-secret"))
		require.NoError(t, original.User().UpdateMfaActive(user.Id, true))
	}}
	th.Server.SetStore(&afterEligibilityStore{Store: original, users: users})
	t.Cleanup(func() { th.Server.SetStore(original) })
	proof, appErr := th.App.AuthorizeAccountDeletion(ctx, &model.AccountDeletionRequest{Password: password})
	require.Nil(t, appErr)
	current, appErr := th.App.GetUser(ctx, user.Id)
	require.Nil(t, appErr)
	require.True(t, proof.Matches(checked, session, model.GetMillis(), &th.App.Config().ServiceSettings))
	require.False(t, proof.Matches(current, session, model.GetMillis(), &th.App.Config().ServiceSettings))
}

func TestConfirmRegeneratedActiveMFASecret(t *testing.T) {
	th := Setup(t).InitBasic(t)
	user := th.CreateUser(t)
	th.App.UpdateConfig(func(c *model.Config) { *c.ServiceSettings.EnableMultifactorAuthentication = true })
	activate := func() {
		secret, appErr := th.App.GenerateMfaSecret(th.Context, user.Id)
		require.Nil(t, appErr)
		code := fmt.Sprintf("%06d", dgoogauth.ComputeCode(secret.Secret, time.Now().Unix()/30))
		require.Nil(t, th.App.ActivateMfa(th.Context, user.Id, code))
	}
	activate()
	activate()
}

func TestAccountDeletionAuthorizationSessionIdleTimeout(t *testing.T) {
	th := Setup(t).InitBasic(t)
	user := th.CreateUser(t)
	password := model.NewTestPassword()
	require.Nil(t, th.App.UpdatePassword(th.Context, user, password))
	th.App.UpdateConfig(func(c *model.Config) {
		*c.ServiceSettings.EnableSelfServiceAccountDeletion = true
		*c.ServiceSettings.SessionIdleTimeoutInMinutes = 1
		*c.ServiceSettings.ExtendSessionLengthWithActivity = false
	})
	session, appErr := th.App.CreateSession(th.Context, &model.Session{UserId: user.Id, ExpiresAt: model.GetMillis() + 600000})
	require.Nil(t, appErr)
	ctx := th.Context.WithSession(session).With(RequestContextWithMaster)
	user, appErr = th.App.GetUser(ctx, user.Id)
	require.Nil(t, appErr)
	req := &model.AccountDeletionRequest{Password: password}
	proof, appErr := th.App.AuthorizeAccountDeletion(ctx, req)
	require.Nil(t, appErr)
	boundary := session.LastActivityAt + time.Minute.Milliseconds()
	require.True(t, proof.Matches(user, session, boundary, &th.App.Config().ServiceSettings))
	require.False(t, proof.Matches(user, session, boundary+1, &th.App.Config().ServiceSettings))
	refreshed := session.DeepCopy()
	refreshed.LastActivityAt = boundary
	require.True(t, proof.Matches(user, refreshed, boundary+1, &th.App.Config().ServiceSettings))
	require.NoError(t, th.Server.Store().Session().UpdateLastActivityAt(session.Id, model.GetMillis()-120000))
	_, appErr = th.App.AuthorizeAccountDeletion(ctx, req)
	require.NotNil(t, appErr)
	th.App.UpdateConfig(func(c *model.Config) { *c.ServiceSettings.ExtendSessionLengthWithActivity = true })
	require.True(t, proof.Matches(user, session, boundary+1, &th.App.Config().ServiceSettings))
	_, appErr = th.App.AuthorizeAccountDeletion(ctx, req)
	require.Nil(t, appErr)
	th.App.UpdateConfig(func(c *model.Config) { *c.ServiceSettings.ExtendSessionLengthWithActivity = false })
	mobile, err := th.App.CreateSession(ctx, &model.Session{UserId: user.Id, ExpiresAt: session.ExpiresAt, Props: model.StringMap{model.UserAuthServiceIsMobile: "true"}})
	require.Nil(t, err)
	require.NoError(t, th.Server.Store().Session().UpdateLastActivityAt(mobile.Id, model.GetMillis()-120000))
	_, appErr = th.App.AuthorizeAccountDeletion(ctx.WithSession(mobile), req)
	require.Nil(t, appErr)
}
