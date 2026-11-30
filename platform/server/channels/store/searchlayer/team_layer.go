// Copyright (c) 2015-present Mattermost, Inc. All Rights Reserved.
// See LICENSE.txt for license information.

package searchlayer

import (
	store "github.com/builder-shin/orlu/platform/server/channels/store"
	model "github.com/builder-shin/orlu/platform/server/public/model"
	"github.com/builder-shin/orlu/platform/server/public/shared/request"
)

type SearchTeamStore struct {
	store.TeamStore
	rootStore *SearchStore
}

func (s SearchTeamStore) SaveMember(rctx request.CTX, teamMember *model.TeamMember, maxUsersPerTeam int) (*model.TeamMember, error) {
	member, err := s.TeamStore.SaveMember(rctx, teamMember, maxUsersPerTeam)
	if err == nil {
		// Nothing to do if search engine is not active
		if s.rootStore.searchEngine.ActiveEngine() != "database" && s.rootStore.searchEngine.ActiveEngine() != "none" {
			s.rootStore.indexUserFromID(rctx, member.UserId)
			s.rootStore.indexChannelsForTeam(rctx, member.TeamId)
		}
	}
	return member, err
}

func (s SearchTeamStore) UpdateMember(rctx request.CTX, teamMember *model.TeamMember) (*model.TeamMember, error) {
	member, err := s.TeamStore.UpdateMember(rctx, teamMember)
	if err == nil {
		s.rootStore.indexUserFromID(rctx, member.UserId)
	}
	return member, err
}

func (s SearchTeamStore) LeaveTeam(rctx request.CTX, teamID, userID, channelID string) ([]string, bool, error) {
	ids, left, err := s.TeamStore.LeaveTeam(rctx, teamID, userID, channelID)
	if err != nil {
		return nil, false, err
	}
	if engine := s.rootStore.searchEngine.ActiveEngine(); engine != "database" && engine != "none" {
		s.rootStore.indexUserFromID(rctx, userID)
		for _, id := range ids {
			if channel, err := s.rootStore.channel.ChannelStore.Get(id, true); err == nil {
				s.rootStore.channel.indexChannel(rctx, channel)
			}
		}
	}
	return ids, left, nil
}

func (s SearchTeamStore) RemoveMember(rctx request.CTX, teamId string, userId string) error {
	err := s.TeamStore.RemoveMember(rctx, teamId, userId)
	if err == nil {
		// Nothing to do if search engine is not active
		if s.rootStore.searchEngine.ActiveEngine() != "database" && s.rootStore.searchEngine.ActiveEngine() != "none" {
			s.rootStore.indexUserFromID(rctx, userId)
			s.rootStore.indexChannelsForTeam(rctx, teamId)
		}
	}
	return err
}

func (s SearchTeamStore) RemoveAllMembersByUser(rctx request.CTX, userId string) error {
	if s.rootStore.searchEngine.ActiveEngine() != "database" && s.rootStore.searchEngine.ActiveEngine() != "none" {
		memberships, err := s.TeamStore.GetTeamsForUser(rctx, userId, "", true)
		if err != nil {
			return err
		}
		for _, membership := range memberships {
			s.rootStore.indexChannelsForTeam(rctx, membership.TeamId)
		}
	}

	err := s.TeamStore.RemoveAllMembersByUser(rctx, userId)
	if err == nil {
		if s.rootStore.searchEngine.ActiveEngine() != "database" && s.rootStore.searchEngine.ActiveEngine() != "none" {
			s.rootStore.indexUserFromID(rctx, userId)
		}
	}
	return err
}
