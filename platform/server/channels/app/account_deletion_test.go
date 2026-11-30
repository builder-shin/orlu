// Copyright (c) 2015-present Mattermost, Inc. All Rights Reserved.
// See LICENSE.txt for license information.

package app

import (
	"encoding/json"
	"fmt"
	"net/http"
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

func TestAccountDeletionDeniedLeaveKeepsChannelMembership(t *testing.T) {
	th := Setup(t).InitBasic(t)
	db := th.App.Srv().Store().GetInternalMasterDB()
	id := model.NewId()
	_, err := db.Exec("INSERT INTO jobs(id,type,createat,status,data) VALUES($1,'account_deletion',1,'pending',jsonb_build_object('user_id',$2::text))", id, th.BasicUser.Id)
	require.NoError(t, err)
	t.Cleanup(func() { _, _ = db.Exec("DELETE FROM jobs WHERE id=$1", id) })
	appErr := th.App.LeaveTeam(th.Context, th.BasicTeam, th.BasicUser, th.BasicUser.Id)
	require.NotNil(t, appErr)
	appErr = th.App.LeaveChannel(th.Context, th.BasicChannel.Id, th.BasicUser.Id)
	require.NotNil(t, appErr)
	require.ErrorIs(t, appErr, store.ErrAccountDeletionPending)
	require.Equal(t, http.StatusBadRequest, appErr.StatusCode)
	require.Equal(t, "app.channel.remove_member.app_error", appErr.Id)
	var present bool
	require.NoError(t, db.QueryRow("SELECT EXISTS(SELECT FROM channelmembers WHERE channelid=$1 AND userid=$2)", th.BasicChannel.Id, th.BasicUser.Id).Scan(&present))
	require.True(t, present)
}

func TestAccountDeletionAdminAppRollback(t *testing.T) {
	th := Setup(t).InitBasic(t)
	db := th.App.Srv().Store().GetInternalMasterDB()
	exec := func(q string, args ...any) { t.Helper(); _, err := db.Exec(q, args...); require.NoError(t, err) }
	t.Run("guest session update", func(t *testing.T) {
		user := th.CreateUser(t)
		session, appErr := th.App.CreateSession(th.Context, &model.Session{UserId: user.Id, Roles: user.Roles, Props: model.StringMap{}})
		require.Nil(t, appErr)
		exec("ALTER TABLE sessions ADD CONSTRAINT test_guest_change CHECK ((props->>'is_guest') IS DISTINCT FROM 'true') NOT VALID")
		t.Cleanup(func() { exec("ALTER TABLE sessions DROP CONSTRAINT test_guest_change") })
		appErr = th.App.DemoteUserToGuest(th.Context, user)
		require.NotNil(t, appErr)
		require.ErrorContains(t, appErr, "test_guest_change")
		var roles string
		require.NoError(t, db.QueryRow("SELECT u.roles FROM users u JOIN sessions s ON u.id=s.userid AND u.roles=s.roles WHERE s.id=$1", session.Id).Scan(&roles))
		require.Equal(t, user.Roles, roles)
	})
	t.Run("bot conversion with session deletion failure", func(t *testing.T) {
		user := th.CreateUser(t)
		session, appErr := th.App.CreateSession(th.Context, &model.Session{UserId: user.Id, Roles: user.Roles, Props: model.StringMap{}})
		require.Nil(t, appErr)
		exec("CREATE TABLE test_keep_session(id varchar(26) REFERENCES sessions(id))")
		t.Cleanup(func() { exec("DROP TABLE test_keep_session") })
		exec("INSERT INTO test_keep_session VALUES($1)", session.Id)
		_, appErr = th.App.ConvertUserToBot(th.Context, user)
		require.NotNil(t, appErr)
		require.ErrorContains(t, appErr, "test_keep_session")
		var intact bool
		require.NoError(t, db.QueryRow("SELECT NOT EXISTS(SELECT FROM bots WHERE userid=$1) AND EXISTS(SELECT FROM sessions WHERE id=$2)", user.Id, session.Id).Scan(&intact))
		require.True(t, intact)
	})
	t.Run("bot to user final marker deletion", func(t *testing.T) {
		bot := th.CreateBot(t)
		exec("CREATE TABLE test_keep_bot(id varchar(26) REFERENCES bots(userid))")
		t.Cleanup(func() { exec("DROP TABLE test_keep_bot") })
		exec("INSERT INTO test_keep_bot VALUES($1)", bot.UserId)
		var old, current string
		snapshot := func(dest *string) {
			require.NoError(t, db.QueryRow("SELECT md5(ROW(roles,password,nickname)::text) FROM users WHERE id=$1", bot.UserId).Scan(dest))
		}
		session, sessionErr := th.App.CreateSession(th.Context, &model.Session{UserId: bot.UserId, Roles: model.SystemUserRoleId})
		require.Nil(t, sessionErr)
		snapshot(&old)
		_, appErr := th.App.ConvertBotToUser(th.Context, bot, &model.UserPatch{Nickname: new("updated"), Password: new(model.NewTestPassword())}, true)
		require.NotNil(t, appErr)
		require.ErrorContains(t, appErr, "test_keep_bot")
		snapshot(&current)
		require.Equal(t, old, current)
		var roles string
		require.NoError(t, db.QueryRow("SELECT roles FROM sessions WHERE id=$1", session.Id).Scan(&roles))
		require.Equal(t, session.Roles, roles)
	})
	t.Run("team sidebar cleanup", func(t *testing.T) {
		user := th.CreateUser(t)
		th.LinkUserToTeam(t, user, th.BasicTeam)
		th.AddUserToChannel(t, user, th.BasicChannel)
		category := model.NewId()
		exec("INSERT INTO sidebarcategories(id,teamid,userid) VALUES($1,$2,$3)", category, th.BasicTeam.Id, user.Id)
		exec("CREATE TABLE test_keep_sidebar(id varchar(128) REFERENCES sidebarcategories(id))")
		t.Cleanup(func() { exec("DROP TABLE test_keep_sidebar") })
		exec("INSERT INTO test_keep_sidebar VALUES($1)", category)
		appErr := th.App.LeaveTeam(th.Context, th.BasicTeam, user, user.Id)
		require.NotNil(t, appErr)
		require.ErrorContains(t, appErr, "test_keep_sidebar")
		var intact bool
		require.NoError(t, db.QueryRow("SELECT deleteat=0 AND EXISTS(SELECT FROM channelmembers WHERE channelid=$3 AND userid=$1) FROM teammembers WHERE userid=$1 AND teamid=$2", user.Id, th.BasicTeam.Id, th.BasicChannel.Id).Scan(&intact))
		require.True(t, intact)
	})
	t.Run("channel history", func(t *testing.T) {
		guest := th.CreateGuest(t)
		th.LinkUserToTeam(t, guest, th.BasicTeam)
		th.AddUserToChannel(t, guest, th.BasicChannel)
		exec("ALTER TABLE channelmemberhistory ADD CONSTRAINT test_channel_history CHECK (leavetime IS NULL) NOT VALID")
		t.Cleanup(func() { exec("ALTER TABLE channelmemberhistory DROP CONSTRAINT test_channel_history") })
		for _, user := range []*model.User{th.BasicUser, guest} {
			appErr := th.App.RemoveUserFromChannel(th.Context, user.Id, user.Id, th.BasicChannel)
			require.NotNil(t, appErr)
			require.ErrorContains(t, appErr, "test_channel_history")
			require.Equal(t, http.StatusInternalServerError, appErr.StatusCode)
			require.Equal(t, "app.channel_member_history.log_leave_event.internal_error", appErr.Id)
			var present bool
			require.NoError(t, db.QueryRow("SELECT EXISTS(SELECT FROM channelmembers WHERE userid=$1 AND channelid=$2)", user.Id, th.BasicChannel.Id).Scan(&present))
			require.True(t, present)
		}
	})
	t.Run("channel membership deletion", func(t *testing.T) {
		exec(`CREATE TABLE test_keep_channel_member(channelid varchar(26),userid varchar(26),FOREIGN KEY(channelid,userid) REFERENCES channelmembers(channelid,userid))`)
		t.Cleanup(func() { exec("DROP TABLE test_keep_channel_member") })
		exec("INSERT INTO test_keep_channel_member VALUES($1,$2)", th.BasicChannel.Id, th.BasicUser.Id)
		appErr := th.App.LeaveChannel(th.Context, th.BasicChannel.Id, th.BasicUser.Id)
		require.NotNil(t, appErr)
		require.ErrorContains(t, appErr, "test_keep_channel_member")
		require.Equal(t, http.StatusInternalServerError, appErr.StatusCode)
		require.Equal(t, "app.channel.remove_member.app_error", appErr.Id)
	})
	t.Run("thread membership deletion", func(t *testing.T) {
		postID := model.NewId()
		exec("INSERT INTO threads(postid,channelid) VALUES($1,$2)", postID, th.BasicChannel.Id)
		exec("INSERT INTO threadmemberships(postid,userid) VALUES($1,$2)", postID, th.BasicUser.Id)
		exec(`CREATE TABLE test_keep_thread_member(postid varchar(26),userid varchar(26),FOREIGN KEY(postid,userid) REFERENCES threadmemberships(postid,userid))`)
		t.Cleanup(func() { exec("DROP TABLE test_keep_thread_member") })
		exec("INSERT INTO test_keep_thread_member VALUES($1,$2)", postID, th.BasicUser.Id)
		appErr := th.App.LeaveChannel(th.Context, th.BasicChannel.Id, th.BasicUser.Id)
		require.NotNil(t, appErr)
		require.ErrorContains(t, appErr, "test_keep_thread_member")
		require.Equal(t, http.StatusInternalServerError, appErr.StatusCode)
		require.Equal(t, model.NoTranslation, appErr.Id)
	})
	t.Run("absent memberships", func(t *testing.T) {
		guest := th.CreateGuest(t)
		appErr := th.App.LeaveChannel(th.Context, th.BasicChannel.Id, guest.Id)
		require.NotNil(t, appErr)
		require.Equal(t, http.StatusNotFound, appErr.StatusCode)
		require.Equal(t, MissingChannelMemberError, appErr.Id)
		th.LinkUserToTeam(t, guest, th.BasicTeam)
		th.AddUserToChannel(t, guest, th.BasicChannel)
		exec("DELETE FROM teammembers WHERE teamid=$1 AND userid=$2", th.BasicTeam.Id, guest.Id)
		appErr = th.App.LeaveChannel(th.Context, th.BasicChannel.Id, guest.Id)
		require.NotNil(t, appErr)
		require.Equal(t, http.StatusBadRequest, appErr.StatusCode)
		require.Equal(t, "api.team.remove_user_from_team.missing.app_error", appErr.Id)
	})
}

func TestAccountDeletionAdminChannelRoleOrder(t *testing.T) {
	th := Setup(t).InitBasic(t)
	db := th.App.Srv().Store().GetInternalMasterDB()
	for _, promote := range []bool{true, false} {
		name := "demotion precedes final channel leave"
		if promote {
			name = "promotion precedes default channel leave"
		}
		t.Run(name, func(t *testing.T) {
			u := th.CreateUser(t)
			channel := th.BasicChannel
			if promote {
				_, err := th.App.Srv().Store().User().DemoteUserToGuest(th.Context, u.Id)
				require.NoError(t, err)
				var storeErr error
				channel, storeErr = th.App.Srv().Store().Channel().GetByName(th.BasicTeam.Id, model.DefaultChannelName, false)
				require.NoError(t, storeErr)
			}
			_, err := th.App.Srv().Store().Team().SaveMember(th.Context, &model.TeamMember{TeamId: th.BasicTeam.Id, UserId: u.Id, SchemeUser: !promote, SchemeGuest: promote}, -1)
			require.NoError(t, err)
			_, err = th.App.Srv().Store().Channel().SaveMember(th.Context, &model.ChannelMember{ChannelId: channel.Id, UserId: u.Id, NotifyProps: model.GetDefaultChannelNotifyProps(), SchemeUser: !promote, SchemeGuest: promote})
			require.NoError(t, err)
			gate, err := db.Begin()
			require.NoError(t, err)
			defer gate.Rollback()
			var pid int
			require.NoError(t, gate.QueryRow("SELECT pg_backend_pid() FROM teammembers WHERE teamid=$1 AND userid=$2 FOR UPDATE", th.BasicTeam.Id, u.Id).Scan(&pid))
			writer := make(chan error, 1)
			go func() {
				if promote {
					writer <- th.App.Srv().Store().User().PromoteGuestToUser(th.Context, u.Id)
					return
				}
				_, err := th.App.Srv().Store().User().DemoteUserToGuest(th.Context, u.Id)
				writer <- err
			}()
			blocked := func(holder int, event string) int {
				var waiting int
				require.Eventually(t, func() bool {
					return db.QueryRow("SELECT pid FROM pg_stat_activity WHERE datname=current_database() AND $1=ANY(pg_blocking_pids(pid)) AND ($2='' OR wait_event=$2)", holder, event).Scan(&waiting) == nil
				}, 5*time.Second, 10*time.Millisecond)
				return waiting
			}
			writerPID := blocked(pid, "")
			leave := make(chan *model.AppError, 1)
			go func() { leave <- th.App.LeaveChannel(th.Context, channel.Id, u.Id) }()
			blocked(writerPID, "advisory")
			require.NoError(t, gate.Commit())
			require.NoError(t, <-writer)
			appErr := <-leave
			var inTeam, inChannel bool
			require.NoError(t, db.QueryRow("SELECT deleteat=0,EXISTS(SELECT FROM channelmembers WHERE userid=$1 AND channelid=$3) FROM teammembers WHERE userid=$1 AND teamid=$2", u.Id, th.BasicTeam.Id, channel.Id).Scan(&inTeam, &inChannel))
			if promote {
				require.NotNil(t, appErr)
				require.Equal(t, http.StatusBadRequest, appErr.StatusCode)
				require.Equal(t, "api.channel.remove.default.app_error", appErr.Id)
				require.True(t, inTeam)
				require.True(t, inChannel)
			} else {
				require.Nil(t, appErr)
				require.False(t, inTeam)
				require.False(t, inChannel)
			}
		})
	}
}
