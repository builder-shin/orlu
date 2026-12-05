// Copyright (c) 2015-present Mattermost, Inc. All Rights Reserved.
// See LICENSE.txt for license information.

package app

import (
	"errors"
	"net/http"
	"sync"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/builder-shin/orlu/platform/server/public/model"
)

func huddlePosts(t *testing.T, th *TestHelper, channelID string) []*model.Post {
	t.Helper()
	list, appErr := th.App.GetPostsPage(th.Context, model.GetPostsOptions{ChannelId: channelID, PerPage: 200})
	require.Nil(t, appErr)
	var out []*model.Post
	for _, p := range list.Posts {
		if p.Type == model.PostTypeHuddle {
			out = append(out, p)
		}
	}
	return out
}

func TestJoinHuddleCreatesHuddleAndPost(t *testing.T) {
	mainHelper.Parallel(t)
	th := Setup(t).InitBasic(t)
	fake := setupHuddle(th)

	res, appErr := th.App.JoinHuddle(th.Context, th.BasicUser.Id, th.BasicChannel.Id)
	require.Nil(t, appErr)
	require.NotNil(t, res.Huddle)
	assert.Equal(t, th.BasicChannel.Id, res.Huddle.ChannelId)
	assert.Equal(t, th.BasicTeam.Id, res.Huddle.TeamId)
	require.Len(t, res.IceServers, 1)
	require.Len(t, res.Participants, 1)
	assert.Equal(t, th.BasicUser.Id, res.Participants[0].UserId)
	assert.Contains(t, fake.Calls, "NewSession")

	posts := huddlePosts(t, th, th.BasicChannel.Id)
	require.Len(t, posts, 1)
	assert.Equal(t, res.Huddle.Id, posts[0].GetProp("huddle_id"))
	assert.Equal(t, posts[0].Id, res.Huddle.PostId)

	h, err := th.App.Srv().Store().Huddle().GetActiveForChannel(th.Context, th.BasicChannel.Id)
	require.NoError(t, err)
	assert.Equal(t, res.Huddle.Id, h.Id)
	assert.Equal(t, posts[0].Id, h.PostId)

	mine, appErr := th.App.GetMyHuddles(th.Context, th.BasicUser.Id)
	require.Nil(t, appErr)
	require.Len(t, mine, 1)
	assert.Equal(t, h.Id, mine[0].Huddle.Id)
}

func TestJoinHuddleConcurrentStart(t *testing.T) {
	mainHelper.Parallel(t)
	th := Setup(t).InitBasic(t)
	setupHuddle(th)
	th.AddUserToChannel(t, th.BasicUser2, th.BasicChannel)

	users := []string{th.BasicUser.Id, th.BasicUser2.Id}
	ids := make([]string, len(users))
	errs := make([]*model.AppError, len(users))
	var wg sync.WaitGroup
	for i, u := range users {
		wg.Add(1)
		go func() {
			defer wg.Done()
			res, appErr := th.App.JoinHuddle(th.Context, u, th.BasicChannel.Id)
			errs[i] = appErr
			if res != nil {
				ids[i] = res.Huddle.Id
			}
		}()
	}
	wg.Wait()
	require.Nil(t, errs[0])
	require.Nil(t, errs[1])
	assert.Equal(t, ids[0], ids[1])
	assert.Len(t, huddlePosts(t, th, th.BasicChannel.Id), 1)
}

func TestJoinHuddleLeavesPreviousHuddle(t *testing.T) {
	mainHelper.Parallel(t)
	th := Setup(t).InitBasic(t)
	setupHuddle(th)
	other := th.CreateChannel(t, th.BasicTeam)

	a, appErr := th.App.JoinHuddle(th.Context, th.BasicUser.Id, th.BasicChannel.Id)
	require.Nil(t, appErr)
	b, appErr := th.App.JoinHuddle(th.Context, th.BasicUser.Id, other.Id)
	require.Nil(t, appErr)
	require.NotEqual(t, a.Huddle.Id, b.Huddle.Id)

	h, err := th.App.Srv().Store().Huddle().Get(th.Context, a.Huddle.Id)
	require.NoError(t, err)
	assert.Greater(t, h.EndAt, int64(0))
}

func TestJoinHuddleRejectsNonMember(t *testing.T) {
	mainHelper.Parallel(t)
	th := Setup(t).InitBasic(t)
	setupHuddle(th)

	_, appErr := th.App.JoinHuddle(th.Context, th.BasicUser2.Id, th.BasicChannel.Id)
	require.NotNil(t, appErr)
	assert.Equal(t, http.StatusForbidden, appErr.StatusCode)
}

func TestJoinHuddleFull(t *testing.T) {
	mainHelper.Parallel(t)
	th := Setup(t).InitBasic(t)
	setupHuddle(th)
	th.App.UpdateConfig(func(cfg *model.Config) { cfg.ServiceSettings.HuddleMaxParticipants = model.NewPointer(1) })
	th.AddUserToChannel(t, th.BasicUser2, th.BasicChannel)

	_, appErr := th.App.JoinHuddle(th.Context, th.BasicUser.Id, th.BasicChannel.Id)
	require.Nil(t, appErr)
	_, appErr = th.App.JoinHuddle(th.Context, th.BasicUser2.Id, th.BasicChannel.Id)
	require.NotNil(t, appErr)
	assert.Equal(t, http.StatusForbidden, appErr.StatusCode)
	assert.Equal(t, "app.huddle.full", appErr.Id)
}

func TestLeaveHuddleEndsWhenEmpty(t *testing.T) {
	mainHelper.Parallel(t)
	th := Setup(t).InitBasic(t)
	setupHuddle(th)
	th.AddUserToChannel(t, th.BasicUser2, th.BasicChannel)

	res, appErr := th.App.JoinHuddle(th.Context, th.BasicUser.Id, th.BasicChannel.Id)
	require.Nil(t, appErr)
	_, appErr = th.App.JoinHuddle(th.Context, th.BasicUser2.Id, th.BasicChannel.Id)
	require.Nil(t, appErr)

	require.Nil(t, th.App.LeaveHuddle(th.Context, th.BasicUser.Id, res.Huddle.Id))
	h, err := th.App.Srv().Store().Huddle().Get(th.Context, res.Huddle.Id)
	require.NoError(t, err)
	assert.Zero(t, h.EndAt, "one participant still in the huddle")

	require.Nil(t, th.App.LeaveHuddle(th.Context, th.BasicUser2.Id, res.Huddle.Id))
	h, err = th.App.Srv().Store().Huddle().Get(th.Context, res.Huddle.Id)
	require.NoError(t, err)
	assert.Greater(t, h.EndAt, int64(0))

	post, appErr := th.App.GetSinglePost(th.Context, h.PostId, false)
	require.Nil(t, appErr)
	assert.NotNil(t, post.GetProp("end_at"))
	assert.EqualValues(t, 2, post.GetProp("participant_count"))

	// Leaving twice is a no-op.
	require.Nil(t, th.App.LeaveHuddle(th.Context, th.BasicUser2.Id, res.Huddle.Id))
}

func TestHuddleSweeperRemovesStaleParticipants(t *testing.T) {
	mainHelper.Parallel(t)
	th := Setup(t).InitBasic(t)
	setupHuddle(th)

	res, appErr := th.App.JoinHuddle(th.Context, th.BasicUser.Id, th.BasicChannel.Id)
	require.Nil(t, appErr)
	now := model.GetMillis()
	require.NoError(t, th.App.Srv().Store().Huddle().Touch(th.Context, res.Huddle.Id, th.BasicUser.Id, now-50000))

	th.App.sweepHuddles(th.Context, now)

	_, err := th.App.Srv().Store().Huddle().GetParticipant(th.Context, res.Huddle.Id, th.BasicUser.Id)
	require.Error(t, err)
	h, err := th.App.Srv().Store().Huddle().Get(th.Context, res.Huddle.Id)
	require.NoError(t, err)
	assert.Greater(t, h.EndAt, int64(0))
}

func TestJoinHuddleDisabled(t *testing.T) {
	mainHelper.Parallel(t)
	th := Setup(t).InitBasic(t)

	_, appErr := th.App.JoinHuddle(th.Context, th.BasicUser.Id, th.BasicChannel.Id)
	require.NotNil(t, appErr)
	assert.Equal(t, http.StatusNotImplemented, appErr.StatusCode)
	assert.Equal(t, "app.huddle.disabled", appErr.Id)
}

func TestJoinHuddleSFUFailureLeavesNoHuddleOrPost(t *testing.T) {
	mainHelper.Parallel(t)
	th := Setup(t).InitBasic(t)
	fake := setupHuddle(th)
	fake.Err = errors.New("cloudflare down")

	for range 2 {
		_, appErr := th.App.JoinHuddle(th.Context, th.BasicUser.Id, th.BasicChannel.Id)
		require.NotNil(t, appErr)
	}
	_, err := th.App.Srv().Store().Huddle().GetActiveForChannel(th.Context, th.BasicChannel.Id)
	require.Error(t, err)
	assert.Empty(t, huddlePosts(t, th, th.BasicChannel.Id))
}

func TestRemoveUserFromChannelLeavesHuddle(t *testing.T) {
	mainHelper.Parallel(t)
	th := Setup(t).InitBasic(t)
	setupHuddle(th)
	th.AddUserToChannel(t, th.BasicUser2, th.BasicChannel)

	res, appErr := th.App.JoinHuddle(th.Context, th.BasicUser.Id, th.BasicChannel.Id)
	require.Nil(t, appErr)
	_, appErr = th.App.JoinHuddle(th.Context, th.BasicUser2.Id, th.BasicChannel.Id)
	require.Nil(t, appErr)

	require.Nil(t, th.App.RemoveUserFromChannel(th.Context, th.BasicUser2.Id, th.BasicUser.Id, th.BasicChannel))
	_, err := th.App.Srv().Store().Huddle().GetParticipant(th.Context, res.Huddle.Id, th.BasicUser2.Id)
	require.Error(t, err, "removed user is out of the huddle right away")

	// Leaving the channel yourself goes through the same path and ends the now empty huddle.
	require.Nil(t, th.App.LeaveChannel(th.Context, th.BasicChannel.Id, th.BasicUser.Id))
	h, err := th.App.Srv().Store().Huddle().Get(th.Context, res.Huddle.Id)
	require.NoError(t, err)
	assert.Greater(t, h.EndAt, int64(0))
}

func TestHuddleSweeperEndsEmptyHuddle(t *testing.T) {
	mainHelper.Parallel(t)
	th := Setup(t).InitBasic(t)
	setupHuddle(th)
	now := model.GetMillis()
	hs := th.App.Srv().Store().Huddle()

	// Crashed between Start and Join: an active huddle nobody is in.
	old, err := hs.Start(th.Context, &model.Huddle{ChannelId: th.BasicChannel.Id, TeamId: th.BasicTeam.Id, CreatorId: th.BasicUser.Id, CreateAt: now - 60000})
	require.NoError(t, err)
	other := th.CreateChannel(t, th.BasicTeam)
	fresh, err := hs.Start(th.Context, &model.Huddle{ChannelId: other.Id, TeamId: th.BasicTeam.Id, CreatorId: th.BasicUser.Id, CreateAt: now})
	require.NoError(t, err)

	th.App.sweepHuddles(th.Context, now)

	h, err := hs.Get(th.Context, old.Id)
	require.NoError(t, err)
	assert.Greater(t, h.EndAt, int64(0))
	h, err = hs.Get(th.Context, fresh.Id)
	require.NoError(t, err)
	assert.Zero(t, h.EndAt, "a huddle just started is left alone")
}
