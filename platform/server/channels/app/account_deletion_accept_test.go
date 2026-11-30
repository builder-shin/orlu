// Copyright (c) 2015-present Mattermost, Inc. All Rights Reserved.
// See LICENSE.txt for license information.

package app

import (
	"context"
	"database/sql"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/dgryski/dgoogauth"
	"github.com/gorilla/websocket"
	"github.com/stretchr/testify/require"

	"github.com/builder-shin/orlu/platform/server/channels/app/platform"
	channelDB "github.com/builder-shin/orlu/platform/server/channels/db"
	"github.com/builder-shin/orlu/platform/server/channels/store"
	"github.com/builder-shin/orlu/platform/server/channels/store/sqlstore"
	"github.com/builder-shin/orlu/platform/server/channels/store/storetest"
	"github.com/builder-shin/orlu/platform/server/public/model"
	"github.com/builder-shin/orlu/platform/server/public/shared/request"
)

func deletionProof(t *testing.T, th *TestHelper) (*model.User, *model.Session, model.AccountDeletionAuthorization) {
	t.Helper()
	user := th.CreateUser(t)
	password := model.NewTestPassword()
	require.Nil(t, th.App.UpdatePassword(th.Context, user, password))
	session, appErr := th.App.CreateSession(th.Context, &model.Session{UserId: user.Id, ExpiresAt: model.GetMillis() + 600000})
	require.Nil(t, appErr)
	proof, appErr := th.App.AuthorizeAccountDeletion(th.Context.WithSession(session), &model.AccountDeletionRequest{Password: password})
	require.Nil(t, appErr)
	return user, session, proof
}

func TestAccountDeletionConcurrentAccept(t *testing.T) {
	th := Setup(t).InitBasic(t)
	th.App.UpdateConfig(func(c *model.Config) { *c.ServiceSettings.EnableSelfServiceAccountDeletion = true })
	user, _, proof := deletionProof(t, th)
	_, _, other := deletionProof(t, th)
	accept := th.Server.Store().AccountDeletion()
	hash := strings.Repeat("a", 64)
	type result struct {
		op  *model.AccountDeletionProgress
		err error
	}
	done := make(chan result, 2)
	start := make(chan struct{})
	for range 2 {
		go func() { <-start; op, err := accept.Accept(th.Context, proof, hash); done <- result{op, err} }()
	}
	close(start)
	first, second := <-done, <-done
	require.NoError(t, first.err)
	require.NoError(t, second.err)
	require.Equal(t, first.op, second.op)
	require.Equal(t, user.Id, first.op.UserID)
	require.NotEmpty(t, first.op.Lease.JobID)
	again, err := accept.Accept(th.Context, proof, hash)
	require.NoError(t, err)
	require.Equal(t, first.op, again)
	_, err = accept.Accept(th.Context, proof, strings.Repeat("b", 64))
	require.Error(t, err)
	_, otherErr := accept.Accept(th.Context, other, hash)
	require.Equal(t, err, otherErr)
	var count int
	require.NoError(t, th.SQLStore.GetMaster().Get(&count, "SELECT count(*) FROM Jobs WHERE type='account_deletion'"))
	require.Equal(t, 1, count)
	claimed, err := accept.Claim(th.Context, first.op.Lease.JobID, model.NewId(), time.Minute)
	require.NoError(t, err)
	retry, err := accept.Accept(th.Context, proof, hash)
	require.NoError(t, err)
	require.Equal(t, model.AccountDeletionProcessing, retry.Status)
	require.Equal(t, claimed.Lease.JobID, retry.Lease.JobID)
	require.Empty(t, retry.Lease.Owner)
	require.NoError(t, accept.ScheduleRetry(th.Context, claimed.Lease, model.AccountDeletionErrorTransient, time.Minute))
	retry, err = accept.Accept(th.Context, proof, hash)
	require.NoError(t, err)
	require.Equal(t, "retrying", string(retry.Status))

}

func TestAccountDeletionAcceptRevokesCachedCredentials(t *testing.T) {
	th := Setup(t).InitBasic(t)
	th.App.UpdateConfig(func(c *model.Config) {
		*c.ServiceSettings.EnableSelfServiceAccountDeletion = true
		*c.ServiceSettings.EnableUserAccessTokens = true
	})
	user, session, proof := deletionProof(t, th)
	pat, ae := th.App.CreateUserAccessToken(th.Context, &model.UserAccessToken{UserId: user.Id, Description: "test"})
	require.Nil(t, ae)
	_, ae = th.App.GetSession(session.Token)
	require.Nil(t, ae)
	_, ae = th.App.GetSession(pat.Token)
	require.Nil(t, ae)
	op, err := th.App.acceptAccountDeletion(th.Context, proof, strings.Repeat("c", 64))
	require.NoError(t, err)
	require.NotNil(t, op)
	for _, token := range []string{pat.Token, session.Token} {
		_, ae = th.App.GetSession(token)
		require.NotNil(t, ae)
		require.Equal(t, 401, ae.StatusCode)
	}
}

func TestAccountDeletionRejectsStaleWebSocketUpgrade(t *testing.T) {
	th := Setup(t).InitBasic(t)
	th.App.UpdateConfig(func(c *model.Config) { *c.ServiceSettings.EnableSelfServiceAccountDeletion = true })
	_, session, proof := deletionProof(t, th)
	httpSession, ae := th.App.GetSession(session.Token)
	require.Nil(t, ae)

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ws, err := (&websocket.Upgrader{}).Upgrade(w, r, nil)
		if err == nil {
			defer ws.Close()
			_, _, _ = ws.ReadMessage()
		}
	}))
	defer server.Close()
	ws, _, err := websocket.DefaultDialer.Dial("ws://"+server.Listener.Addr().String(), nil)
	require.NoError(t, err)
	defer ws.Close()
	cfg := platform.WebConnConfig{WebSocket: ws, Session: *httpSession, ConnectionID: model.NewId()}
	_, err = th.App.acceptAccountDeletion(th.Context, proof, strings.Repeat("f", 64))
	require.NoError(t, err)
	ps := th.Server.Platform()
	wc := ps.NewWebConn(&cfg, th.App)
	err = ps.HubRegister(wc)
	if err == nil {
		go wc.Pump()
		defer wc.Close()
	}
	require.Error(t, err)
	require.False(t, ps.SessionIsRegistered(*httpSession))
	require.False(t, wc.IsBasicAuthenticated())
	require.False(t, wc.ShouldSendEvent(model.NewWebSocketEvent(model.WebsocketEventPosted, "", "", session.UserId, nil, "")))
}

func TestAccountDeletionAcceptCurrentCredentials(t *testing.T) {
	th := Setup(t).InitBasic(t)
	db := th.SQLStore.GetInternalMasterDB()
	for _, tc := range []struct{ name, sql string }{
		{"password", "UPDATE users SET password='changed' WHERE id=$1"},
		{"MFA", "UPDATE users SET mfaactive=true,mfasecret='changed' WHERE id=$1"},
		{"auth service", "UPDATE users SET authservice='saml' WHERE id=$1"},
		{"session type", "UPDATE sessions SET isoauth=true WHERE userid=$1"},
		{"system admin", "UPDATE users SET roles='system_admin' WHERE id=$1"},
		{"current idle policy", "UPDATE sessions SET lastactivityat=0 WHERE userid=$1"},
		{"expired proof", ""},
		{"disabled", ""},
		{"missing policy", ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			th.App.UpdateConfig(func(c *model.Config) {
				*c.ServiceSettings.EnableSelfServiceAccountDeletion = true
				*c.ServiceSettings.ExtendSessionLengthWithActivity = true
			})
			user, session, proof := deletionProof(t, th)
			if tc.sql != "" {
				_, err := db.Exec(tc.sql, user.Id)
				require.NoError(t, err)
			}
			switch tc.name {
			case "current idle policy":
				th.App.UpdateConfig(func(c *model.Config) {
					*c.ServiceSettings.ExtendSessionLengthWithActivity = false
					*c.ServiceSettings.SessionIdleTimeoutInMinutes = 1
				})
			case "disabled":
				th.App.UpdateConfig(func(c *model.Config) { *c.ServiceSettings.EnableSelfServiceAccountDeletion = false })
			case "missing policy":
				require.NoError(t, sqlstore.WithServiceSettings(nil)(th.SQLStore))
				t.Cleanup(func() {
					require.NoError(t, sqlstore.WithServiceSettings(func() *model.ServiceSettings { return &th.App.Config().ServiceSettings })(th.SQLStore))
				})
			case "expired proof":
				checked, err := th.Server.Store().User().Get(th.Context.With(RequestContextWithMaster), user.Id)
				require.NoError(t, err)
				var ok bool
				proof, ok = model.NewAccountDeletionAuthorization(checked, session, model.GetMillis()-120000, &th.App.Config().ServiceSettings)
				require.True(t, ok)
			}
			op, err := th.Server.Store().AccountDeletion().Accept(th.Context, proof, strings.Repeat("b", 64))
			require.ErrorIs(t, err, store.ErrAccountDeletionDenied)
			require.Nil(t, op)
			var deleted, jobs, sessions int64
			require.NoError(t, db.QueryRow("SELECT deleteat,(SELECT count(*) FROM jobs WHERE type='account_deletion'),(SELECT count(*) FROM sessions WHERE userid=$1) FROM users WHERE id=$1", user.Id).Scan(&deleted, &jobs, &sessions))
			require.Zero(t, deleted)
			require.Zero(t, jobs)
			require.Positive(t, sessions)
		})
	}
}

func TestAccountDeletionAcceptRollbackAndReadOnly(t *testing.T) {
	th := Setup(t).InitBasic(t)
	th.App.UpdateConfig(func(c *model.Config) { *c.ServiceSettings.EnableSelfServiceAccountDeletion = true })
	user, session, proof := deletionProof(t, th)
	dm, ae := th.App.GetOrCreateDirectChannel(th.Context, user.Id, th.BasicUser.Id)
	require.Nil(t, ae)
	group, ae := th.App.CreateGroupChannel(th.Context, []string{user.Id, th.BasicUser.Id, th.BasicUser2.Id}, user.Id)
	require.Nil(t, ae)
	history, err := th.Server.Store().Post().Save(th.Context, &model.Post{ChannelId: dm.Id, UserId: th.BasicUser.Id, Message: "retained conversation"})
	require.NoError(t, err)
	db := th.SQLStore.GetInternalMasterDB()
	_, err = db.Exec(`UPDATE channels SET props='{"existing":17}' WHERE id IN ($1,$2)`, dm.Id, group.Id)
	require.NoError(t, err)
	th.Server.Store().Channel().InvalidateChannel(dm.Id)
	th.Server.Store().Channel().InvalidateChannel(group.Id)
	t.Cleanup(func() {
		_, err := db.Exec("ALTER TABLE jobs DROP CONSTRAINT IF EXISTS reject_accept_test")
		require.NoError(t, err)
	})
	desktop := model.NewId()
	require.NoError(t, th.Server.Store().DesktopTokens().Insert(desktop, model.GetMillis(), user.Id))
	_, err = db.Exec("ALTER TABLE jobs ADD CONSTRAINT reject_accept_test CHECK(type <> 'account_deletion')")
	require.NoError(t, err)
	_, err = th.App.acceptAccountDeletion(th.Context, proof, strings.Repeat("d", 64))
	require.ErrorIs(t, err, store.ErrAccountDeletionFailed)
	var deleted int64
	require.NoError(t, db.QueryRow("SELECT deleteat FROM users WHERE id=$1", user.Id).Scan(&deleted))
	require.Zero(t, deleted)
	_, err = th.Server.Store().Session().Get(th.Context, session.Id)
	require.NoError(t, err)
	stillOwned, err := th.Server.Store().DesktopTokens().GetUserId(desktop, 0)
	require.NoError(t, err)
	require.Equal(t, user.Id, *stillOwned)
	channels := th.Server.Store().Channel()
	for _, id := range []string{dm.Id, group.Id} {
		c, err := channels.Get(id, true)
		require.NoError(t, err)
		require.Equal(t, float64(17), c.Props["existing"])
		require.NotContains(t, c.Props, "account_deletion_read_only")
	}
	_, err = db.Exec("ALTER TABLE jobs DROP CONSTRAINT reject_accept_test")
	require.NoError(t, err)
	// A deferred FK rejects COMMIT itself after every write succeeded.
	_, err = db.Exec("CREATE TABLE hold_accept_session(id varchar(26) REFERENCES sessions(id) DEFERRABLE INITIALLY DEFERRED)")
	require.NoError(t, err)
	t.Cleanup(func() { _, err := db.Exec("DROP TABLE IF EXISTS hold_accept_session"); require.NoError(t, err) })
	_, err = db.Exec("INSERT INTO hold_accept_session VALUES ($1)", session.Id)
	require.NoError(t, err)
	rejected, err := th.App.acceptAccountDeletion(th.Context, proof, strings.Repeat("d", 64))
	require.Nil(t, rejected)
	require.ErrorIs(t, err, store.ErrAccountDeletionFailed)
	_, err = th.Server.Store().Session().Get(th.Context, session.Id)
	require.NoError(t, err)
	_, err = db.Exec("DROP TABLE hold_accept_session")
	require.NoError(t, err)
	events, closeWS := connectFakeWebSocket(t, th, th.SystemAdminUser.Id, "", []model.WebsocketEventType{model.WebsocketEventUserUpdated})
	defer closeWS()
	op, err := th.App.acceptAccountDeletion(th.Context, proof, strings.Repeat("d", 64))
	require.NoError(t, err)
	select {
	case event := <-events:
		data, err := event.ToJSON()
		require.NoError(t, err)
		require.Contains(t, string(data), user.Id)
		require.NotContains(t, string(data), user.Username)
		require.NotContains(t, string(data), user.Email)
		require.NotContains(t, string(data), op.Lease.JobID)
		require.NotContains(t, string(data), strings.Repeat("d", 64))
	case <-time.After(5 * time.Second):
		t.Fatal("committed freeze did not publish user_updated")
	}
	require.NotContains(t, th.LogBuffer.String(), strings.Repeat("d", 64))
	var inAudit bool
	require.NoError(t, db.QueryRow(`SELECT EXISTS(SELECT FROM audits WHERE strpos(action || COALESCE(extrainfo,''),$1)>0 OR strpos(action || COALESCE(extrainfo,''),$2)>0)`, op.Lease.JobID, strings.Repeat("d", 64)).Scan(&inAudit))
	require.False(t, inAudit)
	read, appErr := th.App.GetPosts(th.Context.WithSession(&model.Session{UserId: th.BasicUser.Id}), dm.Id, 0, 20)
	require.Nil(t, appErr)
	require.Equal(t, history.Message, read.Posts[history.Id].Message)
	_, err = th.Server.Store().Job().Get(th.Context, op.Lease.JobID)
	require.True(t, store.IsErrNotFound(err))
	for _, id := range []string{dm.Id, group.Id} {
		c, err := channels.Get(id, true)
		require.NoError(t, err)
		require.Equal(t, float64(17), c.Props["existing"])
		require.Equal(t, true, c.Props["account_deletion_read_only"])
		_, err = channels.GetMember(th.Context, id, th.BasicUser.Id)
		require.NoError(t, err)
	}
	current, err := channels.Get(dm.Id, false)
	require.NoError(t, err)
	delete(current.Props, "account_deletion_read_only")
	_, err = channels.Update(th.Context, current)
	require.NoError(t, err)
	current, err = channels.Get(dm.Id, false)
	require.NoError(t, err)
	require.Equal(t, true, current.Props["account_deletion_read_only"])
	c, err := channels.Get(th.BasicChannel.Id, true)
	require.NoError(t, err)
	require.NotContains(t, c.Props, "account_deletion_read_only")
	// A downgrade may not erase active server-side read-only obligations.
	down, err := channelDB.Assets().ReadFile("migrations/postgres/000249_add_channel_props.down.sql")
	require.NoError(t, err)
	tx, err := db.Begin()
	require.NoError(t, err)
	defer tx.Rollback()
	_, err = tx.Exec(string(down))
	require.ErrorContains(t, err, "read-only")
	require.NoError(t, tx.Rollback())
	// Verify an empty-marker downgrade works, keeping the real fixture intact.
	tx, err = db.Begin()
	require.NoError(t, err)
	defer tx.Rollback()
	_, err = tx.Exec("UPDATE channels SET props=NULL")
	require.NoError(t, err)
	_, err = tx.Exec(string(down))
	require.NoError(t, err)
	require.NoError(t, tx.Rollback())

}

func TestAccountDeletionAcceptTokens(t *testing.T) {
	th := Setup(t).InitBasic(t)
	th.App.UpdateConfig(func(c *model.Config) { *c.ServiceSettings.EnableSelfServiceAccountDeletion = true })
	user, _, proof := deletionProof(t, th)
	st := th.Server.Store()
	db := th.SQLStore.GetInternalMasterDB()
	type capability struct {
		kind, extra string
		remove      bool
	}
	var saved []*model.Token
	fixtures := []capability{
		{model.TokenTypePasswordRecovery, model.MapToJSON(map[string]string{"UserId": user.Id, "Email": "old@example.com"}), true},
		{model.TokenTypeVerifyEmail, model.MapToJSON(map[string]string{"UserId": user.Id, "Email": "new@example.com"}), true},
		{model.TokenTypeSSOCodeExchange, model.MapToJSON(map[string]string{"user_id": user.Id, "state": "a"}), true},
		{model.TokenTypeGuestMagicLink, model.MapToJSON(map[string]string{"email": strings.ToUpper(user.Email)}), true},
		{model.TokenTypeGuestMagicLink, model.MapToJSON(map[string]string{"email": "former@example.com", "user_id": user.Id}), true},
		{model.TokenTypeGuestMagicLink, model.MapToJSON(map[string]string{"email": user.Email, "user_id": th.BasicUser.Id}), false},
		{model.TokenTypeGuestMagicLinkInvitation, model.MapToJSON(map[string]string{"email": user.Email, "senderId": th.BasicUser.Id}), true},
		{model.TokenTypeSaml, user.Email, true}, {model.TokenTypeOAuth, generateOAuthStateTokenExtra(user.Email, model.OAuthActionEmailToSSO, model.NewId()), true},
		{model.TokenTypeGuestMagicLinkInvitation, model.MapToJSON(map[string]string{"email": th.BasicUser.Email, "senderId": user.Id}), false},
		{model.TokenTypeVerifyEmail, model.MapToJSON(map[string]string{"UserId": th.BasicUser.Id, "Email": user.Email}), false},
		{model.TokenTypeOAuth, generateOAuthStateTokenExtra(th.BasicUser.Email, "", user.Email), false},
		{model.TokenTypeTeamInvitation, model.MapToJSON(map[string]string{"email": user.Email}), false}, {model.TokenTypeCWSAccess, "", false}, {model.TokenTypeSSOCodeExchange, "invalid-json", false},
	}
	for _, tc := range fixtures {
		token := model.NewToken(tc.kind, tc.extra)
		if token.Type == model.TokenTypeGuestMagicLink { // Historical rows include pre-binding and reassigned addresses.
			_, err := db.Exec("INSERT INTO tokens(token,createat,type,extra) VALUES($1,$2,$3,$4)", token.Token, token.CreateAt, token.Type, token.Extra)
			require.NoError(t, err)
		} else {
			require.NoError(t, st.Token().Save(token))
		}
		saved = append(saved, token)
	}
	access, refresh, code, webhook := model.NewId(), model.NewId(), model.NewId(), model.NewId()
	_, err := db.Exec("INSERT INTO oauthaccessdata(token,refreshtoken,userid,clientid) VALUES($1,$2,$3,$4)", access, refresh, user.Id, model.NewId())
	require.NoError(t, err)
	_, err = db.Exec("INSERT INTO oauthauthdata(code,userid) VALUES($1,$2)", code, user.Id)
	require.NoError(t, err)
	_, err = db.Exec("INSERT INTO commandwebhooks(id,userid) VALUES($1,$2)", webhook, user.Id)
	require.NoError(t, err)
	desktop := model.NewId()
	require.NoError(t, st.DesktopTokens().Insert(desktop, model.GetMillis(), user.Id))
	_, err = th.App.acceptAccountDeletion(th.Context, proof, strings.Repeat("e", 64))
	require.NoError(t, err)
	for i, tc := range fixtures {
		_, err := st.Token().GetByToken(saved[i].Token)
		if tc.remove {
			require.True(t, store.IsErrNotFound(err), tc.kind)
		} else {
			require.NoError(t, err)
		}
	}
	_, err = st.OAuth().GetAccessData(access)
	require.ErrorIs(t, err, sql.ErrNoRows)
	_, err = st.OAuth().GetAccessDataByRefreshToken(refresh)
	require.ErrorIs(t, err, sql.ErrNoRows)
	_, err = st.OAuth().GetAuthData(code)
	require.True(t, store.IsErrNotFound(err))
	_, err = st.CommandWebhook().Get(webhook)
	require.True(t, store.IsErrNotFound(err))
	_, err = st.DesktopTokens().GetUserId(desktop, 0)
	require.True(t, store.IsErrNotFound(err))
}

func TestAccountDeletionAcceptAdminWriterOrder(t *testing.T) {
	for _, kind := range []string{"role", "team", "guest", "bot", "custodian"} {
		for _, acceptFirst := range []bool{true, false} {
			order := "writer first"
			if acceptFirst {
				order = "accept first"
			}
			t.Run(kind+"/"+order, func(t *testing.T) {
				th := Setup(t).InitBasic(t)
				th.App.UpdateConfig(func(c *model.Config) { *c.ServiceSettings.EnableSelfServiceAccountDeletion = true })
				user, _, proof := deletionProof(t, th)
				st := th.Server.Store()
				db := th.SQLStore.GetInternalMasterDB()
				writerUser := user.Id
				var write func() error
				afterAccept := store.ErrAccountDeletionPending
				switch kind {
				case "role":
					write = func() error {
						u, err := st.User().Get(th.Context.With(RequestContextWithMaster), user.Id)
						if err != nil {
							return err
						}
						u.Roles = "system_user system_admin"
						_, err = st.User().Update(th.Context, u, true)
						return err
					}
				case "team":
					team := th.CreateTeam(t)
					for _, u := range []string{user.Id, th.BasicUser.Id} {
						_, err := st.Team().SaveMember(th.Context, &model.TeamMember{TeamId: team.Id, UserId: u, SchemeAdmin: true}, -1)
						require.NoError(t, err)
					}
					writerUser = th.BasicUser.Id
					afterAccept = store.ErrAccountDeletionAdminRequired
					write = func() error { return st.Team().RemoveMembers(th.Context, team.Id, []string{writerUser}) }
				case "guest":
					write = func() error { _, err := st.User().DemoteUserToGuest(th.Context, user.Id); return err }
				case "bot":
					write = func() error { _, _, err := st.Bot().ConvertFromUser(model.BotFromUser(user)); return err }
				case "custodian":
					// The only available human administrator would become a bot.
					_, err := db.Exec("UPDATE users SET roles='system_user' WHERE id<>$1", th.SystemAdminUser.Id)
					require.NoError(t, err)
					_, err = db.Exec("INSERT INTO commands(id,creatorid,deleteat) VALUES($1,$2,0)", model.NewId(), user.Id)
					require.NoError(t, err)
					writerUser = th.SystemAdminUser.Id
					afterAccept = store.ErrAccountDeletionAdminRequired
					write = func() error { _, _, err := st.Bot().ConvertFromUser(model.BotFromUser(th.SystemAdminUser)); return err }
				}
				gate, err := db.Begin()
				require.NoError(t, err)
				defer gate.Rollback()
				gateUser := writerUser
				if acceptFirst {
					gateUser = user.Id
				}
				var holder int
				require.NoError(t, gate.QueryRow("SELECT pg_backend_pid() FROM users WHERE id=$1 FOR UPDATE", gateUser).Scan(&holder))
				waiter := func(blocker int, event string) int {
					t.Helper()
					var pid int
					require.Eventually(t, func() bool {
						return db.QueryRow("SELECT pid FROM pg_stat_activity WHERE datname=current_database() AND $1=ANY(pg_blocking_pids(pid)) AND ($2='' OR wait_event=$2)", blocker, event).Scan(&pid) == nil
					}, 5*time.Second, 10*time.Millisecond)
					return pid
				}
				ac, wc := make(chan error, 1), make(chan error, 1)
				accept := func() { _, err := st.AccountDeletion().Accept(th.Context, proof, strings.Repeat("7", 64)); ac <- err }
				writer := func() { wc <- write() }
				if acceptFirst {
					go accept()
				} else {
					go writer()
				}
				first := waiter(holder, "")
				if acceptFirst {
					go writer()
				} else {
					go accept()
				}
				waiter(first, "advisory")
				require.NoError(t, gate.Commit())
				aerr, werr := <-ac, <-wc
				if acceptFirst {
					require.NoError(t, aerr)
					require.ErrorIs(t, werr, afterAccept)
				} else {
					require.NoError(t, werr)
					require.ErrorIs(t, aerr, store.ErrAccountDeletionDenied)
				}
			})
		}
	}
}

func TestAccountDeletionAcceptConsumesMFAOnce(t *testing.T) {
	th := Setup(t).InitBasic(t)
	th.App.UpdateConfig(func(c *model.Config) {
		*c.ServiceSettings.EnableSelfServiceAccountDeletion = true
		*c.ServiceSettings.EnableMultifactorAuthentication = true
	})
	user := th.CreateUser(t)
	password := model.NewTestPassword()
	require.Nil(t, th.App.UpdatePassword(th.Context, user, password))
	secret, ae := th.App.GenerateMfaSecret(th.Context, user.Id)
	require.Nil(t, ae)
	require.NoError(t, th.Server.Store().User().UpdateMfaActive(user.Id, true))
	session, ae := th.App.CreateSession(th.Context, &model.Session{UserId: user.Id, ExpiresAt: model.GetMillis() + 600000})
	require.Nil(t, ae)
	code := fmt.Sprintf("%06d", dgoogauth.ComputeCode(secret.Secret, time.Now().Unix()/30))
	proof, ae := th.App.AuthorizeAccountDeletion(th.Context.WithSession(session), &model.AccountDeletionRequest{Password: password, MFACode: code})
	require.Nil(t, ae)
	before, err := th.Server.Store().User().GetMfaUsedTimestamps(user.Id)
	require.NoError(t, err)
	require.Len(t, before, 1)
	op, err := th.App.acceptAccountDeletion(th.Context, proof, strings.Repeat("f", 64))
	require.NoError(t, err)
	require.NotNil(t, op)
	after, err := th.Server.Store().User().GetMfaUsedTimestamps(user.Id)
	require.NoError(t, err)
	require.Equal(t, before, after)
}

func TestAccountDeletionAcceptPolicyAfterSessionLock(t *testing.T) {
	th := Setup(t).InitBasic(t)
	th.App.UpdateConfig(func(c *model.Config) {
		*c.ServiceSettings.EnableSelfServiceAccountDeletion = true
		*c.ServiceSettings.ExtendSessionLengthWithActivity = true
	})
	_, session, proof := deletionProof(t, th)
	db := th.SQLStore.GetInternalMasterDB()
	gate, err := db.Begin()
	require.NoError(t, err)
	defer gate.Rollback()
	var holder int
	require.NoError(t, gate.QueryRow("UPDATE sessions SET lastactivityat=0 WHERE id=$1 RETURNING pg_backend_pid()", session.Id).Scan(&holder))
	done := make(chan error, 1)
	go func() {
		_, err := th.Server.Store().AccountDeletion().Accept(th.Context, proof, strings.Repeat("6", 64))
		done <- err
	}()
	require.Eventually(t, func() bool {
		var waiting bool
		return db.QueryRow("SELECT EXISTS(SELECT FROM pg_stat_activity WHERE datname=current_database() AND $1=ANY(pg_blocking_pids(pid)))", holder).Scan(&waiting) == nil && waiting
	}, 5*time.Second, 10*time.Millisecond)
	th.App.UpdateConfig(func(c *model.Config) {
		*c.ServiceSettings.ExtendSessionLengthWithActivity = false
		*c.ServiceSettings.SessionIdleTimeoutInMinutes = 1
	})
	require.NoError(t, gate.Commit())
	require.ErrorIs(t, <-done, store.ErrAccountDeletionDenied)
	var jobs int
	require.NoError(t, db.QueryRow("SELECT count(*) FROM jobs WHERE type='account_deletion'").Scan(&jobs))
	require.Zero(t, jobs)
}

// The replica has its own independent test database. A deliberately different
// activity timestamp identifies which snapshot normal authentication used.
func TestAccountDeletionAuthUsesPrimarySession(t *testing.T) {
	th := Setup(t).InitBasic(t)
	th.App.UpdateConfig(func(c *model.Config) {
		*c.ServiceSettings.EnableSelfServiceAccountDeletion = true
		*c.ServiceSettings.EnableUserAccessTokens = true
	})
	_, session, proof := deletionProof(t, th)
	pat, ae := th.App.CreateUserAccessToken(th.Context, &model.UserAccessToken{UserId: session.UserId, Description: "primary routing"})
	require.Nil(t, ae)
	replicaSettings := storetest.MakeSqlSettings(model.DatabaseDriverPostgres)
	defer storetest.CleanupSqlSettings(replicaSettings)
	replica, err := sqlstore.New(*replicaSettings, th.TestLogger, nil)
	require.NoError(t, err)
	defer replica.Close()
	shadow := session.DeepCopy()
	shadow.LastActivityAt = 1
	_, err = replica.GetInternalMasterDB().Exec(`INSERT INTO sessions(id,token,createat,expiresat,lastactivityat,userid,deviceid,voipdeviceid,roles,isoauth,expirednotify,props)
 VALUES($1,$2,$3,$4,$5,$6,'','',$7,false,false,'{}')`, shadow.Id, shadow.Token, shadow.CreateAt, shadow.ExpiresAt, shadow.LastActivityAt, shadow.UserId, shadow.Roles)
	require.NoError(t, err)
	_, err = replica.GetInternalMasterDB().Exec(`INSERT INTO useraccesstokens(id,userid,token,description,isactive,expiresat) VALUES($1,$2,$3,'replica',true,0)`, pat.Id, pat.UserId, pat.Token)
	require.NoError(t, err)
	primarySettings := th.App.Config().SqlSettings
	primarySettings.DataSourceReplicas = []string{*replicaSettings.DataSource}
	routed, err := sqlstore.New(primarySettings, th.TestLogger, nil, sqlstore.WithVerifiedDeletionNamespace(th.Server.Platform().GetConfigStore().TryLockAccountDeletion, deletionStoreTestNamespace), sqlstore.WithServiceSettings(func() *model.ServiceSettings { return &th.App.Config().ServiceSettings }))
	require.NoError(t, err)
	defer routed.Close()
	routed.UpdateLicense(&model.License{})
	require.NotSame(t, routed.GetMaster(), routed.GetReplica())
	base := th.Server.Store()
	th.Server.SetStore(routed)
	defer th.Server.SetStore(base)
	th.App.ClearSessionCacheForUser(session.UserId)
	current, appErr := th.App.GetSession(session.Token)
	require.Nil(t, appErr)
	require.Equal(t, session.LastActivityAt, current.LastActivityAt, "authentication must read the primary snapshot")
	_, err = th.App.acceptAccountDeletion(th.Context, proof, strings.Repeat("3", 64))
	require.NoError(t, err)
	var stale int
	require.NoError(t, replica.GetInternalMasterDB().QueryRow("SELECT count(*) FROM sessions WHERE id=$1", session.Id).Scan(&stale))
	require.Equal(t, 1, stale)
	_, appErr = th.App.GetSession(session.Token)
	require.NotNil(t, appErr)
	require.Equal(t, 401, appErr.StatusCode)
	_, err = routed.UserAccessToken().GetByToken(pat.Token)
	require.True(t, store.IsErrNotFound(err), "PAT bootstrap must read the primary")
	_, appErr = th.App.GetSession(pat.Token)
	require.NotNil(t, appErr)
}

type unavailableAuthStore struct {
	store.Store
	sessions unavailableSessionReads
	pats     *countedPATReads
}

func (s unavailableAuthStore) Session() store.SessionStore                 { return s.sessions }
func (s unavailableAuthStore) UserAccessToken() store.UserAccessTokenStore { return s.pats }

type unavailableSessionReads struct{ store.SessionStore }

func (unavailableSessionReads) Get(request.CTX, string) (*model.Session, error) {
	return nil, io.ErrUnexpectedEOF
}
func (unavailableSessionReads) CheckAuthentication(request.CTX, string, string, string) error {
	return io.ErrUnexpectedEOF
}

type countedPATReads struct {
	store.UserAccessTokenStore
	calls int
}

func (s *countedPATReads) GetByToken(token string) (*model.UserAccessToken, error) {
	s.calls++
	return s.UserAccessTokenStore.GetByToken(token)
}

func TestAccountDeletionAuthUnavailablePrimary(t *testing.T) {
	th := Setup(t).InitBasic(t)
	th.App.UpdateConfig(func(c *model.Config) { *c.ServiceSettings.EnableUserAccessTokens = true })
	session, ae := th.App.CreateSession(th.Context, &model.Session{UserId: th.BasicUser.Id, ExpiresAt: model.GetMillis() + 600000})
	require.Nil(t, ae)
	pat, ae := th.App.CreateUserAccessToken(th.Context, &model.UserAccessToken{UserId: th.BasicUser.Id, Description: "existing token"})
	require.Nil(t, ae)
	base := th.Server.Store()
	pats := &countedPATReads{UserAccessTokenStore: base.UserAccessToken()}
	th.Server.SetStore(unavailableAuthStore{base, unavailableSessionReads{base.Session()}, pats})
	defer th.Server.SetStore(base)
	for _, token := range []string{session.Token, pat.Token} {
		got, err := th.App.GetSession(token)
		require.Nil(t, got)
		require.NotNil(t, err)
		require.Equal(t, 401, err.StatusCode)
	}
	require.Zero(t, pats.calls, "a primary verification error must not authorize another credential path")
}

func TestDeletionStoreRequiresDeploymentEvidence(t *testing.T) {
	th := Setup(t).InitBasic(t)
	th.App.UpdateConfig(func(c *model.Config) { *c.ServiceSettings.EnableSelfServiceAccountDeletion = true })
	_, _, proof := deletionProof(t, th)
	isolated, err := sqlstore.New(th.App.Config().SqlSettings, th.TestLogger, nil, sqlstore.WithServiceSettings(func() *model.ServiceSettings { return &th.App.Config().ServiceSettings }))
	require.NoError(t, err)
	defer isolated.Close()
	_, err = isolated.AccountDeletion().Accept(th.Context, proof, strings.Repeat("d", 64))
	require.ErrorIs(t, err, store.ErrAccountDeletionDenied)
}

func TestDeletionAdmissionSerializesConfig(t *testing.T) {
	th := Setup(t).InitBasic(t)
	th.App.UpdateConfig(func(c *model.Config) { *c.ServiceSettings.EnableSelfServiceAccountDeletion = true })
	_, _, proof := deletionProof(t, th)
	entered, release := make(chan struct{}), make(chan struct{})
	require.NoError(t, sqlstore.WithVerifiedDeletionNamespace(th.Server.Platform().GetConfigStore().TryLockAccountDeletion, func() (*model.AccountFileNamespace, error) {
		close(entered)
		<-release
		return deletionStoreTestNamespace()
	})(th.SQLStore))
	defer func() {
		_ = sqlstore.WithVerifiedDeletionNamespace(th.Server.Platform().GetConfigStore().TryLockAccountDeletion, deletionStoreTestNamespace)(th.SQLStore)
	}()
	accepted := make(chan error, 1)
	go func() {
		_, err := th.SQLStore.AccountDeletion().Accept(th.Context, proof, strings.Repeat("d", 64))
		accepted <- err
	}()
	<-entered
	changed := make(chan struct{})
	go func() {
		th.App.UpdateConfig(func(c *model.Config) { *c.ConnectedWorkspacesSettings.EnableSharedChannels = true })
		close(changed)
	}()
	var early bool
	select {
	case <-changed:
		early = true
	case <-time.After(150 * time.Millisecond):
	}
	close(release)
	require.NoError(t, <-accepted)
	<-changed
	require.False(t, early, "configuration became effective before the in-flight admission committed")
	require.False(t, *th.App.Config().ConnectedWorkspacesSettings.EnableSharedChannels)
}

func TestDeletionAdmissionYieldsToMetadataAndConfig(t *testing.T) {
	th := Setup(t).InitBasic(t)
	th.App.UpdateConfig(func(c *model.Config) { *c.ServiceSettings.EnableSelfServiceAccountDeletion = true })
	_, session, proof := deletionProof(t, th)
	ctx, cancel := context.WithTimeout(t.Context(), 4*time.Second)
	defer cancel()
	r := th.Context.WithContext(ctx)
	d := th.Server.Store().AccountDeletion()
	db := th.SQLStore.GetInternalMasterDB()
	gate, err := db.BeginTx(ctx, nil)
	require.NoError(t, err)
	defer gate.Rollback()
	var holder int
	require.NoError(t, gate.QueryRowContext(ctx, "SELECT pg_backend_pid() FROM sessions WHERE id=$1 FOR UPDATE", session.Id).Scan(&holder))
	waiter := func(pid int) int {
		t.Helper()
		var writer int
		require.Eventually(t, func() bool {
			return db.QueryRowContext(ctx, "SELECT pid FROM pg_stat_activity WHERE datname=current_database() AND $1=ANY(pg_blocking_pids(pid)) LIMIT 1", pid).Scan(&writer) == nil
		}, time.Second, 10*time.Millisecond)
		return writer
	}
	result := make(chan error, 1)
	go func() { _, e := d.Accept(r, proof, strings.Repeat("a", 64)); result <- e }()
	admission := waiter(holder)
	metadata := make(chan struct{})
	go func() {
		unlock := th.Server.Platform().GetConfigStore().LockAccountDeletion()
		defer unlock()
		// Even an obsolete lease must acquire the real metadata/admin lock before it is rejected.
		_, _ = d.PurgeMetadataBatch(r, model.AccountDeletionLease{JobID: model.NewId(), Owner: model.NewId(), Generation: 1}, model.AccountFileNamespace{}, "")
		close(metadata)
	}()
	waiter(admission)
	changed := make(chan struct{})
	go func() {
		th.App.UpdateConfig(func(c *model.Config) { *c.ServiceSettings.EnableSelfServiceAccountDeletion = false })
		close(changed)
	}()
	require.Eventually(t, func() bool {
		unlock := th.Server.Platform().GetConfigStore().TryLockAccountDeletion()
		if unlock == nil {
			return true
		}
		unlock()
		return false
	}, time.Second, 10*time.Millisecond)
	require.NoError(t, gate.Commit())
	require.ErrorIs(t, <-result, store.ErrAccountDeletionDenied)
	<-metadata
	<-changed
	require.NoError(t, ctx.Err())
}
