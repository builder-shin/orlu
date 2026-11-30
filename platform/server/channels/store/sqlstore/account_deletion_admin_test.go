// Copyright (c) 2015-present Mattermost, Inc. All Rights Reserved.
// See LICENSE.txt for license information.

package sqlstore

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/builder-shin/orlu/platform/server/channels/store"
	"github.com/builder-shin/orlu/platform/server/public/model"
	"github.com/builder-shin/orlu/platform/server/public/shared/request"
)

func TestAccountDeletionAdminPendingWrites(t *testing.T) {
	ss := openDeletionJobStore(t, deletionJobTestDB(t))
	rctx := request.TestContext(t)
	create := func() *model.User {
		id := model.NewId()
		u, err := ss.User().Save(rctx, &model.User{Username: id, Email: id + "@example.com", Password: "password", Roles: "system_user"})
		require.NoError(t, err)
		u.DeleteAt = 123
		_, err = ss.User().Update(rctx, u, true)
		require.NoError(t, err)
		return u
	}
	bound, ordinary := create(), create()
	jobID := model.NewId()
	require.NoError(t, insertDeletionJob(ss, jobID, model.JobTypeAccountDeletion, bound.Id, deletionReceiptHash()))
	t.Run("ordinary inactive restoration", func(t *testing.T) {
		ordinary.DeleteAt = 0
		_, err := ss.User().Update(rctx, ordinary, true)
		require.NoError(t, err)
	})
	t.Run("bound account restoration", func(t *testing.T) {
		bound.DeleteAt = 0
		_, err := ss.User().Update(rctx, bound, true)
		require.ErrorIs(t, err, store.ErrAccountDeletionPending)
	})
	t.Run("bound membership", func(t *testing.T) {
		_, err := ss.Team().SaveMember(rctx, &model.TeamMember{TeamId: model.NewId(), UserId: bound.Id, SchemeAdmin: true}, -1)
		require.ErrorIs(t, err, store.ErrAccountDeletionPending)
	})
	t.Run("bound bot conversion", func(t *testing.T) {
		_, err := ss.Bot().Save(&model.Bot{UserId: bound.Id, Username: bound.Username, OwnerId: ordinary.Id})
		require.Error(t, err)
	})
	t.Run("bulk authentication reset and guest promotion", func(t *testing.T) {
		_, err := ss.GetInternalMasterDB().Exec("UPDATE users SET authservice='ldap',authdata=id WHERE id IN ($1,$2)", ordinary.Id, bound.Id)
		require.NoError(t, err)
		n, err := ss.User().ResetAuthDataToEmailForUsers("ldap", []string{ordinary.Id, bound.Id}, true, false)
		require.ErrorIs(t, err, store.ErrAccountDeletionPending)
		require.Zero(t, n)
		var unchanged bool
		require.NoError(t, ss.GetInternalMasterDB().QueryRow("SELECT authdata=id FROM users WHERE id=$1", ordinary.Id).Scan(&unchanged))
		require.True(t, unchanged)
		require.ErrorIs(t, ss.User().PromoteGuestToUser(rctx, bound.Id), store.ErrAccountDeletionPending)
	})
	t.Run("binding survives status changes until final scrub", func(t *testing.T) {
		_, err := ss.GetInternalMasterDB().Exec("UPDATE jobs SET status='success' WHERE id=$1", jobID)
		require.NoError(t, err)
		require.ErrorIs(t, ss.User().UpdatePassword(bound.Id, "changed"), store.ErrAccountDeletionPending)
		_, err = ss.GetInternalMasterDB().Exec("UPDATE jobs SET data=data-'user_id' WHERE id=$1", jobID)
		require.NoError(t, err)
		require.NoError(t, ss.User().UpdatePassword(bound.Id, "changed"))
	})
}

func TestAccountDeletionAdminOrder(t *testing.T) {
	for _, acceptFirst := range []bool{true, false} {
		name := "writer first"
		if acceptFirst {
			name = "accept first"
		}
		t.Run(name, func(t *testing.T) {
			ss := openDeletionJobStore(t, deletionJobTestDB(t))
			ctx := request.TestContext(t)
			db := ss.GetInternalMasterDB()
			owner, other, team := model.NewId(), model.NewId(), model.NewId()
			_, err := db.Exec("INSERT INTO users(id,deleteat,password,roles) VALUES ($1,0,'local','system_user'),($2,0,'local','system_user')", owner, other)
			require.NoError(t, err)
			_, err = db.Exec("INSERT INTO teams(id,deleteat) VALUES($1,0)", team)
			require.NoError(t, err)
			_, err = db.Exec("INSERT INTO teammembers(teamid,userid,deleteat,roles,schemeadmin) VALUES($1,$2,0,$4,false),($1,$3,0,'',true)", team, owner, other, "team_user\u00a0team_admin")
			require.NoError(t, err)
			waiter := func(holder int, waitEvent string) int {
				t.Helper()
				var pid int
				require.Eventually(t, func() bool {
					return db.QueryRow("SELECT pid FROM pg_stat_activity WHERE datname=current_database() AND $1=ANY(pg_blocking_pids(pid)) AND ($2='' OR wait_event=$2)", holder, waitEvent).Scan(&pid) == nil
				}, 5*time.Second, 10*time.Millisecond)
				return pid
			}
			writer := make(chan error, 1)
			demote := func() { writer <- ss.Team().RemoveMembers(ctx, team, []string{other}) }
			beginAccept := func() (*sqlxTxWrapper, error) {
				tx, err := ss.GetMaster().Begin()
				if err != nil {
					return nil, err
				}
				if err = lockAccountDeletionAdmins(tx); err == nil {
					_, err = tx.Exec("SELECT id FROM users WHERE id=$1 FOR UPDATE", owner)
				}
				if err != nil {
					tx.Rollback()
					return nil, err
				}
				return tx, nil
			}
			if acceptFirst {
				tx, err := beginAccept()
				require.NoError(t, err)
				defer tx.Rollback()
				blockers, err := accountDeletionBlockers(ctx.Context(), tx.tx, owner, true)
				require.NoError(t, err)
				require.Empty(t, blockers)
				var holder int
				require.NoError(t, tx.Get(&holder, "SELECT pg_backend_pid()"))
				go demote()
				waiter(holder, "advisory")
				_, err = tx.Exec("UPDATE users SET deleteat=123 WHERE id=$1", owner)
				require.NoError(t, err)
				_, err = tx.Exec(`INSERT INTO jobs(id,type,createat,status,data) VALUES($1,'account_deletion',1,'in_progress',jsonb_build_object('user_id',$2::text,'phase','frozen'))`, model.NewId(), owner)
				require.NoError(t, err)
				require.NoError(t, tx.Commit())
				require.ErrorIs(t, <-writer, store.ErrAccountDeletionAdminRequired)
				var count int
				require.NoError(t, db.QueryRow("SELECT count(*) FROM teammembers WHERE userid=$1", other).Scan(&count))
				require.Equal(t, 1, count)
				return
			}
			// Hold just the target Users row, as a concurrent file owner writer can.
			// The real membership writer acquires the global lock before waiting on it.
			gate, err := db.Begin()
			require.NoError(t, err)
			defer gate.Rollback()
			var holder int
			require.NoError(t, gate.QueryRow("SELECT pg_backend_pid() FROM users WHERE id=$1 FOR UPDATE", other).Scan(&holder))
			go demote()
			writerPID := waiter(holder, "")
			type result struct {
				blockers []string
				err      error
			}
			accepted := make(chan result, 1)
			go func() {
				tx, err := beginAccept()
				if err != nil {
					accepted <- result{nil, err}
					return
				}
				defer tx.Rollback()
				blockers, err := accountDeletionBlockers(ctx.Context(), tx.tx, owner, true)
				accepted <- result{blockers, err}
			}()
			waiter(writerPID, "advisory")
			require.NoError(t, gate.Commit())
			require.NoError(t, <-writer)
			resultAfterWrite := <-accepted
			require.NoError(t, resultAfterWrite.err)
			require.Equal(t, []string{"last_team_admin"}, resultAfterWrite.blockers)
		})
	}
}

func TestAccountDeletionAdminRollback(t *testing.T) {
	ss := openDeletionJobStore(t, deletionJobTestDB(t))
	ctx := request.TestContext(t)
	create := func(roles string) *model.User {
		t.Helper()
		id := model.NewId()
		user, err := ss.User().Save(ctx, &model.User{Email: id + "@example.com", Username: id, Roles: roles, Password: "password"})
		require.NoError(t, err)
		return user
	}
	owner, other, ordinary := create("system_user"), create("system_user system_admin"), create("system_user")
	team, channel := model.NewId(), model.NewId()
	db := ss.GetInternalMasterDB()
	exec := func(q string, args ...any) { t.Helper(); _, err := db.Exec(q, args...); require.NoError(t, err) }
	exec("INSERT INTO teams(id,deleteat) VALUES($1,0)", team)
	exec("INSERT INTO teammembers(teamid,userid,schemeadmin,deleteat) VALUES($1,$2,true,0),($1,$3,true,0),($1,$4,false,0)", team, owner.Id, other.Id, ordinary.Id)
	exec("INSERT INTO channelmembers(channelid,userid,schemeadmin) VALUES($1,$2,true)", channel, other.Id)
	exec("UPDATE users SET deleteat=123 WHERE id=$1", owner.Id)
	require.NoError(t, insertDeletionJob(ss, model.NewId(), model.JobTypeAccountDeletion, owner.Id, deletionReceiptHash()))
	// Use a real resource even when the owner's team is archived.
	exec("INSERT INTO commands(id,creatorid,deleteat) VALUES($1,$2,0)", model.NewId(), owner.Id)
	t.Run("guest conversion rolls back all three tables", func(t *testing.T) {
		_, err := ss.User().DemoteUserToGuest(ctx, other.Id)
		require.ErrorIs(t, err, store.ErrAccountDeletionAdminRequired)
		var intact bool
		require.NoError(t, db.QueryRow(`SELECT u.roles='system_user system_admin' AND tm.schemeadmin AND cm.schemeadmin
   FROM users u JOIN teammembers tm ON tm.userid=u.id JOIN channelmembers cm ON cm.userid=u.id WHERE u.id=$1`, other.Id).Scan(&intact))
		require.True(t, intact)
	})
	t.Run("bulk membership update rolls back earlier row", func(t *testing.T) {
		_, err := ss.Team().UpdateMultipleMembers([]*model.TeamMember{
			{TeamId: team, UserId: ordinary.Id, SchemeGuest: true}, {TeamId: team, UserId: other.Id, SchemeUser: true},
		})
		require.ErrorIs(t, err, store.ErrAccountDeletionAdminRequired)
		var intact bool
		require.NoError(t, db.QueryRow("SELECT NOT COALESCE(schemeguest,false) FROM teammembers WHERE teamid=$1 AND userid=$2", team, ordinary.Id).Scan(&intact))
		require.True(t, intact)
	})
	t.Run("bot conversion rolls back external credentials", func(t *testing.T) {
		exec("UPDATE users SET authservice='saml',authdata='valid',password='' WHERE id=$1", other.Id)
		_, _, err := ss.Bot().ConvertFromUser(model.BotFromUser(other))
		require.ErrorIs(t, err, store.ErrAccountDeletionAdminRequired)
		var intact bool
		require.NoError(t, db.QueryRow("SELECT authservice='saml' AND authdata='valid' AND NOT EXISTS (SELECT FROM bots WHERE userid=$1) FROM users WHERE id=$1", other.Id).Scan(&intact))
		require.True(t, intact)
	})

	t.Run("archived team keeps only resource obligation", func(t *testing.T) {
		exec("UPDATE teams SET deleteat=1 WHERE id=$1", team)
		other.DeleteAt = 456
		_, err := ss.User().Update(ctx, other, true)
		require.ErrorIs(t, err, store.ErrAccountDeletionAdminRequired)
		replacement := create("system_user system_admin")
		require.NotEmpty(t, replacement.Id)
		_, err = ss.User().Update(ctx, other, true)
		require.NoError(t, err)
	})
}

func TestAccountDeletionAdminRoleAndBotAtomicity(t *testing.T) {
	ss := openDeletionJobStore(t, deletionJobTestDB(t))
	ctx := request.TestContext(t)
	db := ss.GetInternalMasterDB()
	u, err := ss.User().Save(ctx, &model.User{Username: model.NewId(), Email: model.NewId() + "@example.com", Roles: "system_user", Password: "password"})
	require.NoError(t, err)
	var current string
	t.Run("role and session form one change", func(t *testing.T) {
		_, err := db.Exec("INSERT INTO sessions(id,userid,roles) VALUES($1,$2,'system_user')", model.NewId(), u.Id)
		require.NoError(t, err)
		_, err = db.Exec("ALTER TABLE sessions ADD CONSTRAINT admin_test_session_role CHECK(roles='system_user')")
		require.NoError(t, err)
		t.Cleanup(func() {
			_, err := db.Exec("ALTER TABLE sessions DROP CONSTRAINT admin_test_session_role")
			require.NoError(t, err)
		})
		u.Roles = "system_user system_admin"
		_, err = ss.User().Update(ctx, u, true)
		require.Error(t, err)
		require.NoError(t, db.QueryRow("SELECT roles FROM users WHERE id=$1", u.Id).Scan(&current))
		require.Equal(t, "system_user", current)
	})
	t.Run("reapplying the current role repairs stale sessions", func(t *testing.T) {
		sid := model.NewId()
		_, err := db.Exec("INSERT INTO sessions(id,userid,roles) VALUES($1,$2,'system_user system_admin')", sid, u.Id)
		require.NoError(t, err)
		u.Roles = "system_user"
		_, err = ss.User().Update(ctx, u, true)
		require.NoError(t, err)
		require.NoError(t, db.QueryRow("SELECT roles FROM sessions WHERE id=$1", sid).Scan(&current))
		require.Equal(t, "system_user", current)
	})
	t.Run("conversion clears external auth in its transaction", func(t *testing.T) {
		_, err := db.Exec("UPDATE users SET authservice='saml',authdata='existing',roles='system_user' WHERE id=$1", u.Id)
		require.NoError(t, err)
		_, _, err = ss.Bot().ConvertFromUser(model.BotFromUser(u))
		require.NoError(t, err)
		require.NoError(t, db.QueryRow("SELECT authservice FROM users WHERE id=$1", u.Id).Scan(&current))
		require.Empty(t, current)
	})
}

func TestAccountDeletionLeaveRollsBackChannelFailure(t *testing.T) {
	ss := openDeletionJobStore(t, deletionJobTestDB(t))
	db := ss.GetInternalMasterDB()
	team, channel, user := model.NewId(), model.NewId(), model.NewId()
	exec := func(q string, args ...any) { t.Helper(); _, err := db.Exec(q, args...); require.NoError(t, err) }
	exec("INSERT INTO users(id,deleteat) VALUES($1,0)", user)
	exec("INSERT INTO teams(id,deleteat) VALUES($1,0)", team)
	exec("INSERT INTO teammembers(teamid,userid,deleteat) VALUES($1,$2,0)", team, user)
	exec("INSERT INTO channels(id,teamid,type) VALUES($1,$2,'P')", channel, team)
	exec("INSERT INTO channelmembers(channelid,userid) VALUES($1,$2)", channel, user)
	// Reject deletion during the real membership cascade.
	exec(`CREATE TABLE keep_test_membership(channelid varchar(26),userid varchar(26),
 FOREIGN KEY(channelid,userid) REFERENCES channelmembers(channelid,userid))`)
	exec("INSERT INTO keep_test_membership VALUES($1,$2)", channel, user)
	ids, _, err := ss.Team().LeaveTeam(request.TestContext(t), team, user, "")
	require.Error(t, err)
	require.Empty(t, ids)
	var intact bool
	require.NoError(t, db.QueryRow(`SELECT tm.deleteat=0 AND EXISTS(SELECT FROM channelmembers WHERE channelid=$3 AND userid=$1)
 FROM teammembers tm WHERE tm.userid=$1 AND tm.teamid=$2`, user, team, channel).Scan(&intact))
	require.True(t, intact)
	// A failure in the later team UPDATE must restore the already deleted channel.
	exec("DROP TABLE keep_test_membership")
	exec("ALTER TABLE teammembers ADD CHECK (deleteat=0)")
	ids, _, err = ss.Team().LeaveTeam(request.TestContext(t), team, user, "")
	require.Error(t, err)
	require.Empty(t, ids)
	require.NoError(t, db.QueryRow(`SELECT tm.deleteat=0 AND EXISTS(SELECT FROM channelmembers WHERE channelid=$3 AND userid=$1)
 FROM teammembers tm WHERE tm.userid=$1 AND tm.teamid=$2`, user, team, channel).Scan(&intact))
	require.True(t, intact)
}

func TestAccountDeletionLastAdminConcurrentRoleWrites(t *testing.T) {
	ss := openDeletionJobStore(t, deletionJobTestDB(t))
	ctx := request.TestContext(t)
	users := make([]*model.User, 0, 2)
	for range 2 {
		id := model.NewId()
		u, err := ss.User().Save(ctx, &model.User{Username: id, Email: id + "@example.com", Roles: "system_user system_admin"})
		require.NoError(t, err)
		users = append(users, u)
	}
	start := make(chan struct{})
	done := make(chan error, 2)
	for _, u := range users {
		go func() { <-start; u.Roles = "system_user"; _, err := ss.User().Update(ctx, u, true); done <- err }()
	}
	close(start)
	first, second := <-done, <-done
	if first != nil {
		first, second = second, first
	}
	require.NoError(t, first)
	require.ErrorIs(t, second, store.ErrLastSystemAdmin)
	var count int
	require.NoError(t, ss.GetInternalMasterDB().QueryRow("SELECT count(*) FROM users WHERE roles='system_user system_admin'").Scan(&count))
	require.Equal(t, 1, count)
}

func TestAccountDeletionAdminConversionSessionPolicy(t *testing.T) {
	ss := openDeletionJobStore(t, deletionJobTestDB(t))
	ctx := request.TestContext(t)
	db := ss.GetInternalMasterDB()
	user, err := ss.User().Save(ctx, &model.User{Username: model.NewId(), Email: model.NewId() + "@example.com", Roles: model.SystemUserRoleId, Password: "password"})
	require.NoError(t, err)
	session := func(oauth bool) *model.Session {
		t.Helper()
		sess, err := ss.Session().Save(ctx, &model.Session{UserId: user.Id, Roles: user.Roles, IsOAuth: oauth, Props: model.StringMap{"retain": "value"}})
		require.NoError(t, err)
		if oauth {
			_, err = ss.OAuth().SaveAccessData(&model.AccessData{ClientId: model.NewId(), UserId: user.Id, Token: sess.Token, RefreshToken: model.NewId(), RedirectUri: "https://example.com/oauth"})
			require.NoError(t, err)
		}
		return sess
	}
	oauthCount := func(token string) int {
		t.Helper()
		var n int
		require.NoError(t, db.QueryRow("SELECT count(*) FROM oauthaccessdata WHERE token=$1", token).Scan(&n))
		return n
	}
	first := session(true)
	_, revoked, err := ss.Bot().ConvertFromUser(model.BotFromUser(user))
	require.NoError(t, err)
	require.Len(t, revoked, 1)
	require.Equal(t, first.Id, revoked[0].Id)
	require.Zero(t, oauthCount(first.Token))

	for _, terminate := range []bool{true, false} {
		keep, other := session(true), session(true)
		current, err := ss.User().Get(ctx, user.Id)
		require.NoError(t, err)
		require.True(t, current.IsBot)
		options := store.BotToUserOptions{PasswordHash: "new-hash", SetSystemAdmin: true, TerminateSessions: terminate, KeepSessionID: keep.Id}
		update, revoked, err := ss.User().ConvertBotToUser(ctx, current, &model.UserPatch{Nickname: new("human")}, options)
		require.NoError(t, err)
		require.False(t, update.New.IsBot)
		require.True(t, update.New.IsSystemAdmin())
		require.Equal(t, "human", update.New.Nickname)
		kept, err := ss.Session().Get(ctx, keep.Id)
		require.NoError(t, err)
		require.Equal(t, update.New.Roles, kept.Roles)
		require.Equal(t, "value", kept.Props["retain"])
		require.Equal(t, 1, oauthCount(keep.Token))
		if terminate {
			require.Len(t, revoked, 1)
			require.Equal(t, other.Id, revoked[0].Id)
			require.Zero(t, oauthCount(other.Token))
			_, _, err = ss.Bot().ConvertFromUser(model.BotFromUser(user))
			require.NoError(t, err)
		} else {
			require.Empty(t, revoked)
			require.Equal(t, 1, oauthCount(other.Token))
			remaining, err := ss.Session().Get(ctx, other.Id)
			require.NoError(t, err)
			require.Equal(t, update.New.Roles, remaining.Roles)
		}
	}
}
