// Copyright (c) 2015-present Mattermost, Inc. All Rights Reserved.
// See LICENSE.txt for license information.

package teams

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/builder-shin/orlu/platform/server/public/model"
)

func TestCreateTeam(t *testing.T) {
	th := Setup(t)

	id := model.NewId()
	team := &model.Team{
		DisplayName: "dn_" + id,
		Name:        "name" + id,
		Email:       "success+" + id + "@simulator.amazonses.com",
		Type:        model.TeamOpen,
	}

	_, err := th.service.CreateTeam(th.Context, team)
	require.NoError(t, err, "Should create a new team")

	_, err = th.service.CreateTeam(th.Context, team)
	require.Error(t, err, "Should not create a new team - team already exist")
}

func TestCreateTeamWithExperimentalDefaultChannels(t *testing.T) {
	th := Setup(t)
	th.UpdateConfig(func(cfg *model.Config) {
		cfg.TeamSettings.ExperimentalDefaultChannels = []string{"channel-1", "channel-2"}
	})

	id := model.NewId()
	team := &model.Team{
		DisplayName: "dn_" + id,
		Name:        "name" + id,
		Email:       "success+" + id + "@simulator.amazonses.com",
		Type:        model.TeamOpen,
	}

	_, err := th.service.CreateTeam(th.Context, team)
	require.NoError(t, err, "Should create a new team")

	createdTeam, err := th.service.GetTeam(team.Id)
	require.NoError(t, err)
	require.Equal(t, createdTeam.Name, "name"+id)

	channels, err := th.service.channelStore.GetAll(team.Id)
	require.NoError(t, err)
	require.Len(t, channels, 3)

	ch, err := th.service.channelStore.GetByName(team.Id, "town-square", false)
	require.NoError(t, err)
	require.NotNil(t, ch)

	ch, err = th.service.channelStore.GetByName(team.Id, "channel-1", false)
	require.NoError(t, err)
	require.NotNil(t, ch)
	require.Equal(t, ch.DisplayName, "channel-1")

	ch, err = th.service.channelStore.GetByName(team.Id, "channel-2", false)
	require.NoError(t, err)
	require.NotNil(t, ch)
	require.Equal(t, ch.DisplayName, "channel-2")
}

func TestJoinUserToTeam(t *testing.T) {
	th := Setup(t)

	id := model.NewId()
	team := &model.Team{
		DisplayName: "dn_" + id,
		Name:        "name" + id,
		Email:       "success+" + id + "@simulator.amazonses.com",
		Type:        model.TeamOpen,
	}

	_, err := th.service.CreateTeam(th.Context, team)
	require.NoError(t, err, "Should create a new team")

	maxUsersPerTeam := th.service.config().TeamSettings.MaxUsersPerTeam
	defer func() {
		th.UpdateConfig(func(cfg *model.Config) { cfg.TeamSettings.MaxUsersPerTeam = maxUsersPerTeam })
		th.DeleteTeam(team)
	}()
	one := 1
	th.UpdateConfig(func(cfg *model.Config) { cfg.TeamSettings.MaxUsersPerTeam = &one })

	t.Run("new join", func(t *testing.T) {
		user := model.User{Email: strings.ToLower(model.NewId()) + "success+test@example.com", Nickname: "Darth Vader", Username: "vader" + model.NewId(), Password: model.NewTestPassword(), AuthService: ""}
		ruser := th.CreateUser(&user)
		defer th.DeleteUser(&user)

		_, alreadyAdded, err := th.service.JoinUserToTeam(th.Context, team, ruser)
		require.False(t, alreadyAdded, "Should return already added equal to false")
		require.NoError(t, err)
	})

	t.Run("join when you are a member", func(t *testing.T) {
		user := model.User{Email: strings.ToLower(model.NewId()) + "success+test@example.com", Nickname: "Darth Vader", Username: "vader" + model.NewId(), Password: model.NewTestPassword(), AuthService: ""}
		ruser := th.CreateUser(&user)
		defer th.DeleteUser(&user)

		_, _, err := th.service.JoinUserToTeam(th.Context, team, ruser)
		require.NoError(t, err)

		_, alreadyAdded, err := th.service.JoinUserToTeam(th.Context, team, ruser)
		require.True(t, alreadyAdded, "Should return already added")
		require.NoError(t, err)
	})

	t.Run("re-join after leaving", func(t *testing.T) {
		user := model.User{Email: strings.ToLower(model.NewId()) + "success+test@example.com", Nickname: "Darth Vader", Username: "vader" + model.NewId(), Password: model.NewTestPassword(), AuthService: ""}
		ruser := th.CreateUser(&user)
		defer th.DeleteUser(&user)

		member, _, err := th.service.JoinUserToTeam(th.Context, team, ruser)
		require.NoError(t, err)
		_, _, err = th.service.RemoveTeamMember(th.Context, member, "")
		require.NoError(t, err)

		_, alreadyAdded, err := th.service.JoinUserToTeam(th.Context, team, ruser)
		require.False(t, alreadyAdded, "Should return already added equal to false")
		require.NoError(t, err)
	})

	t.Run("guest with the team email does not become team admin", func(t *testing.T) {
		user := model.User{Email: team.Email, Nickname: "Guest Vader", Username: "vader" + model.NewId(), Password: model.NewTestPassword(), Roles: model.SystemGuestRoleId, AuthService: ""}
		ruser := th.CreateUser(&user)
		defer th.DeleteUser(&user)

		member, _, err := th.service.JoinUserToTeam(th.Context, team, ruser)
		require.NoError(t, err)
		require.True(t, member.SchemeGuest)
		require.False(t, member.SchemeUser)
		require.False(t, member.SchemeAdmin)

		_, _, err = th.service.RemoveTeamMember(th.Context, member, "")
		require.NoError(t, err)

		member, _, err = th.service.JoinUserToTeam(th.Context, team, ruser)
		require.NoError(t, err)
		require.True(t, member.SchemeGuest)
		require.False(t, member.SchemeUser)
		require.False(t, member.SchemeAdmin)
	})

	t.Run("regular user with the team email becomes team admin", func(t *testing.T) {
		user := model.User{Email: team.Email, Nickname: "Darth Vader", Username: "vader" + model.NewId(), Password: model.NewTestPassword(), AuthService: ""}
		ruser := th.CreateUser(&user)
		defer th.DeleteUser(&user)

		member, _, err := th.service.JoinUserToTeam(th.Context, team, ruser)
		require.NoError(t, err)
		require.False(t, member.SchemeGuest)
		require.True(t, member.SchemeUser)
		require.True(t, member.SchemeAdmin)
	})

	t.Run("new join with limit problem", func(t *testing.T) {
		user1 := model.User{Email: strings.ToLower(model.NewId()) + "success+test@example.com", Nickname: "Darth Vader", Username: "vader" + model.NewId(), Password: model.NewTestPassword(), AuthService: ""}
		ruser1 := th.CreateUser(&user1)
		user2 := model.User{Email: strings.ToLower(model.NewId()) + "success+test@example.com", Nickname: "Darth Vader", Username: "vader" + model.NewId(), Password: model.NewTestPassword(), AuthService: ""}
		ruser2 := th.CreateUser(&user2)

		defer th.DeleteUser(&user1)
		defer th.DeleteUser(&user2)

		_, _, err := th.service.JoinUserToTeam(th.Context, team, ruser1)
		require.NoError(t, err)

		_, _, err = th.service.JoinUserToTeam(th.Context, team, ruser2)
		require.Error(t, err, "Should fail")
	})

	t.Run("re-join after leaving with limit problem", func(t *testing.T) {
		user1 := model.User{Email: strings.ToLower(model.NewId()) + "success+test@example.com", Nickname: "Darth Vader", Username: "vader" + model.NewId(), Password: model.NewTestPassword(), AuthService: ""}
		ruser1 := th.CreateUser(&user1)

		user2 := model.User{Email: strings.ToLower(model.NewId()) + "success+test@example.com", Nickname: "Darth Vader", Username: "vader" + model.NewId(), Password: model.NewTestPassword(), AuthService: ""}
		ruser2 := th.CreateUser(&user2)

		defer th.DeleteUser(&user1)
		defer th.DeleteUser(&user2)

		member, _, err := th.service.JoinUserToTeam(th.Context, team, ruser1)
		require.NoError(t, err)
		_, _, err = th.service.RemoveTeamMember(th.Context, member, "")
		require.NoError(t, err)
		_, _, err = th.service.JoinUserToTeam(th.Context, team, ruser2)
		require.NoError(t, err)

		_, _, err = th.service.JoinUserToTeam(th.Context, team, ruser1)
		require.Error(t, err, "Should fail")
	})
}

type leaveEventObserver func(*model.WebSocketEvent)

func (observe leaveEventObserver) Publish(event *model.WebSocketEvent) { observe(event) }

func TestAccountDeletionLeaveEventsFollowPreferenceCleanup(t *testing.T) {
	th := Setup(t)
	db := th.dbStore.GetInternalMasterDB()
	userID, teamID := model.NewId(), model.NewId()
	member := &model.TeamMember{TeamId: teamID, UserId: userID}
	exec := func(query string, args ...any) {
		t.Helper()
		_, err := db.Exec(query, args...)
		require.NoError(t, err)
	}
	exec("INSERT INTO users(id,updateat) VALUES($1,1)", userID)
	exec("INSERT INTO teammembers(teamid,userid,deleteat) VALUES($1,$2,0)", teamID, userID)
	exec("INSERT INTO preferences(userid,category,name) VALUES($1,$2,'test')", userID, teamID)
	exec(`CREATE TABLE test_leave_preference(userid varchar(26),category varchar(32),name varchar(32),
 FOREIGN KEY(userid,category,name) REFERENCES preferences(userid,category,name))`)
	exec("INSERT INTO test_leave_preference VALUES($1,$2,'test')", userID, teamID)
	count := 0
	th.service.wh = leaveEventObserver(func(ev *model.WebSocketEvent) {
		require.Equal(t, model.WebsocketEventLeaveTeam, ev.EventType())
		var committed bool
		require.NoError(t, db.QueryRow(`SELECT tm.deleteat>0 AND u.updateat>1 AND NOT EXISTS
 (SELECT FROM preferences WHERE userid=u.id AND category=tm.teamid)
 FROM teammembers tm JOIN users u ON u.id=tm.userid WHERE u.id=$1 AND tm.teamid=$2`, userID, teamID).Scan(&committed))
		require.True(t, committed)
		count++
	})
	_, left, err := th.service.RemoveTeamMember(th.Context, member, "")
	require.ErrorContains(t, err, "test_leave_preference")
	require.False(t, left)
	require.Zero(t, count)
	var original bool
	require.NoError(t, db.QueryRow("SELECT u.updateat=1 AND tm.deleteat=0 FROM users u JOIN teammembers tm ON tm.userid=u.id WHERE u.id=$1 AND tm.teamid=$2", userID, teamID).Scan(&original))
	require.True(t, original)
	exec("DROP TABLE test_leave_preference")
	_, left, err = th.service.RemoveTeamMember(th.Context, member, "")
	require.NoError(t, err)
	require.True(t, left)
	require.Equal(t, 2, count)
}
