// Copyright (c) 2015-present Mattermost, Inc. All Rights Reserved.
// See LICENSE.txt for license information.

package sqlstore

import (
	"github.com/builder-shin/orlu/platform/server/channels/store"
	"github.com/builder-shin/orlu/platform/server/public/model"
	"github.com/builder-shin/orlu/platform/server/public/shared/request"
	"github.com/lib/pq"
)

// Create the title, memberships and join history in the same transaction. The
// profile snapshot used by the caller may predate a rename or deletion.
func (s SqlChannelStore) CreateGroupChannel(r request.CTX, requested *model.Channel, users []*model.User, opts ...model.ChannelOption) (*model.Channel, error) {
	group := requested.DeepCopy()
	expected := model.GetGroupDisplayNameFromUsers(users, true)
	for _, opt := range opts {
		opt(group)
	}
	if group.Type != model.ChannelTypeGroup || group.DeleteAt != 0 {
		return nil, store.NewErrInvalidInput("Channel", "Type", group.Type)
	}
	ids := make([]string, 0, len(users))
	for _, u := range users {
		ids = append(ids, u.Id)
	}
	tx, err := s.GetMaster().Begin()
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()
	if err = tx.lockWriteOwners(ids...); err != nil {
		return nil, err
	}
	var current []*model.User
	if err = tx.Select(&current, "SELECT id,username,roles FROM users WHERE id=ANY($1) ORDER BY id", pq.Array(ids)); err != nil {
		return nil, err
	}
	if group.DisplayName == expected {
		group.DisplayName = model.GetGroupDisplayNameFromUsers(current, true)
	}
	saved, err := s.saveChannelT(tx, group, 0)
	if err != nil {
		return saved, err
	}
	if err := checkNewConversationBlocks(r.Context(), tx.tx, ids); err != nil {
		return nil, err
	}

	members := make([]*model.ChannelMember, 0, len(current))
	for _, u := range current {
		members = append(members, &model.ChannelMember{ChannelId: saved.Id, UserId: u.Id, NotifyProps: model.GetDefaultChannelNotifyProps(), SchemeGuest: u.IsGuest(), SchemeUser: !u.IsGuest()})
	}
	if _, err = s.saveMultipleMembers(tx, members); err != nil {
		return nil, err
	}
	if _, err = tx.Exec("INSERT INTO channelmemberhistory(userid,channelid,jointime) SELECT unnest($1::varchar[]),$2,$3", pq.Array(ids), saved.Id, model.GetMillis()); err != nil {
		return nil, err
	}
	if err = tx.Commit(); err != nil {
		return nil, err
	}
	return saved, nil
}

// The user and administrator lock are already held. Lock groups in a stable
// order and read other members without acquiring another user's row lock.
func renameDefaultGroupTitles(tx *sqlxTxWrapper, userID, before, after string) ([]string, error) {
	var groups []struct{ ID, DisplayName string }
	if err := tx.Select(&groups, `SELECT c.id,COALESCE(c.displayname,'') AS displayname FROM channels c JOIN channelmembers m ON m.channelid=c.id
 WHERE c.type='G' AND m.userid=$1 ORDER BY c.id FOR NO KEY UPDATE OF c`, userID); err != nil {
		return nil, err
	}
	var changed []string
	for _, g := range groups {
		var members []*model.User
		if err := tx.Select(&members, `SELECT u.id,u.username FROM users u JOIN channelmembers m ON m.userid=u.id WHERE m.channelid=$1`, g.ID); err != nil {
			return nil, err
		}
		var renamed *model.User
		for _, u := range members {
			if u.Id == userID {
				renamed = u
				break
			}
		}
		if renamed == nil {
			continue
		}
		renamed.Username = before
		if g.DisplayName != model.GetGroupDisplayNameFromUsers(members, true) {
			continue
		}
		renamed.Username = after
		title := model.GetGroupDisplayNameFromUsers(members, true)
		if title == g.DisplayName {
			continue
		}
		if _, err := tx.Exec("UPDATE channels SET displayname=$2,updateat=GREATEST(COALESCE(updateat,0)+1,"+deletionNow+") WHERE id=$1", g.ID, title); err != nil {
			return nil, err
		}
		changed = append(changed, g.ID)
	}
	return changed, nil
}
