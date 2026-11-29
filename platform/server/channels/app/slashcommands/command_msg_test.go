// Copyright (c) 2015-present Mattermost, Inc. All Rights Reserved.
// See LICENSE.txt for license information.

package slashcommands

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/builder-shin/orlu/platform/server/public/model"
	"github.com/builder-shin/orlu/platform/server/public/shared/i18n"
)

func TestMsgProvider(t *testing.T) {
	th := setup(t).initBasic(t)

	team := th.createTeam(t)
	th.linkUserToTeam(t, th.BasicUser, team)
	th.linkUserToTeam(t, th.BasicUser2, team)
	cmd := &msgProvider{}

	th.removePermissionFromRole(t, model.PermissionCreateDirectChannel.Id, model.SystemUserRoleId)

	// Check without permission to create a DM channel.
	resp := cmd.DoCommand(th.App, th.Context, &model.CommandArgs{
		T:       i18n.IdentityTfunc(),
		SiteURL: "http://test.url",
		TeamId:  team.Id,
		UserId:  th.BasicUser.Id,
	}, "@"+th.BasicUser2.Username+" hello")

	channelName := model.GetDMNameFromIds(th.BasicUser.Id, th.BasicUser2.Id)
	assert.Equal(t, "api.command_msg.permission.app_error", resp.Text)
	assert.Equal(t, "", resp.GotoLocation)

	th.addPermissionToRole(t, model.PermissionCreateDirectChannel.Id, model.SystemUserRoleId)

	// Check with permission to create a DM channel.
	resp = cmd.DoCommand(th.App, th.Context, &model.CommandArgs{
		T:       i18n.IdentityTfunc(),
		SiteURL: "http://test.url",
		TeamId:  team.Id,
		UserId:  th.BasicUser.Id,
	}, "@"+th.BasicUser2.Username+" hello")

	assert.Equal(t, "", resp.Text)
	assert.Equal(t, "http://test.url/"+team.Name+"/channels/"+channelName, resp.GotoLocation)

	// Check without permission to post to an existing DM channel.
	resp = cmd.DoCommand(th.App, th.Context, &model.CommandArgs{
		T:       i18n.IdentityTfunc(),
		SiteURL: "http://test.url",
		TeamId:  team.Id,
		UserId:  th.BasicUser.Id,
	}, "@"+th.BasicUser2.Username+" hello")

	assert.Equal(t, "", resp.Text)
	assert.Equal(t, "http://test.url/"+team.Name+"/channels/"+channelName, resp.GotoLocation)

	// Check that a guest user cannot message a user who is not in a channel/team with him
	guest := th.createGuest(t)
	user := th.createUser(t)

	th.linkUserToTeam(t, user, team)
	th.linkUserToTeam(t, guest, th.BasicTeam)
	th.addUserToChannel(t, guest, th.BasicChannel)

	resp = cmd.DoCommand(th.App, th.Context, &model.CommandArgs{
		T:       i18n.IdentityTfunc(),
		SiteURL: "http://test.url",
		TeamId:  th.BasicTeam.Id,
		UserId:  guest.Id,
	}, "@"+user.Username+" hello")

	assert.Equal(t, "api.command_msg.missing.app_error", resp.Text)
	assert.Equal(t, "", resp.GotoLocation)

	// Check that a guest user can message a user who is in a channel/team with him
	th.linkUserToTeam(t, user, th.BasicTeam)
	th.addUserToChannel(t, user, th.BasicChannel)

	resp = cmd.DoCommand(th.App, th.Context, &model.CommandArgs{
		T:       i18n.IdentityTfunc(),
		SiteURL: "http://test.url",
		TeamId:  th.BasicTeam.Id,
		UserId:  guest.Id,
	}, "@"+user.Username+" hello")

	channelName = model.GetDMNameFromIds(guest.Id, user.Id)

	assert.Equal(t, "", resp.Text)
	assert.Equal(t, "http://test.url/"+th.BasicTeam.Name+"/channels/"+channelName, resp.GotoLocation)
}

func TestMsgCommandUsesCurrentTeam(t *testing.T) {
	th := setup(t).initBasic(t)

	team2 := th.createTeam(t)
	th.linkUserToTeam(t, th.BasicUser, team2)
	th.linkUserToTeam(t, th.BasicUser2, team2)

	resp := (&msgProvider{}).DoCommand(th.App, th.Context, &model.CommandArgs{
		T:       i18n.IdentityTfunc(),
		SiteURL: "http://test.url",
		TeamId:  team2.Id,
		UserId:  th.BasicUser.Id,
	}, "@"+th.BasicUser2.Username+" hello")
	assert.Equal(t, "", resp.Text)

	name := model.GetDMNameFromIds(th.BasicUser.Id, th.BasicUser2.Id)
	ch, err := th.App.Srv().Store().Channel().GetDirectOrGroupByName(team2.Id, name)
	require.NoError(t, err)
	assert.Equal(t, team2.Id, ch.TeamId)
}

func TestMsgCommandRefusesReadOnlyTeamDM(t *testing.T) {
	th := setup(t).initBasic(t)

	team2 := th.createTeam(t)
	th.linkUserToTeam(t, th.BasicUser, team2)
	th.linkUserToTeam(t, th.BasicUser2, team2)

	args := &model.CommandArgs{
		T:       i18n.IdentityTfunc(),
		SiteURL: "http://test.url",
		TeamId:  team2.Id,
		UserId:  th.BasicUser.Id,
	}
	resp := (&msgProvider{}).DoCommand(th.App, th.Context, args, "@"+th.BasicUser2.Username+" before")
	require.Equal(t, "", resp.Text)

	ch, err := th.App.Srv().Store().Channel().GetDirectOrGroupByName(team2.Id, model.GetDMNameFromIds(th.BasicUser.Id, th.BasicUser2.Id))
	require.NoError(t, err)

	// BasicUser2 leaves team2, so the team2 DM becomes read-only.
	require.Nil(t, th.App.RemoveUserFromTeam(th.Context, team2.Id, th.BasicUser2.Id, ""))

	resp = (&msgProvider{}).DoCommand(th.App, th.Context, args, "@"+th.BasicUser2.Username+" after")
	assert.Equal(t, "api.post.create_post.can_not_post_in_restricted_dm.error", resp.Text)

	posts, appErr := th.App.GetPosts(th.Context, ch.Id, 0, 60)
	require.Nil(t, appErr)
	for _, p := range posts.Posts {
		assert.NotEqual(t, "after", p.Message)
	}
}
