// Copyright (c) 2015-present Mattermost, Inc. All Rights Reserved.
// See LICENSE.txt for license information.

package sqlstore

import (
	"database/sql"
	"errors"

	"github.com/lib/pq"

	"github.com/builder-shin/orlu/platform/server/channels/store"
	"github.com/builder-shin/orlu/platform/server/public/model"
	"github.com/builder-shin/orlu/platform/server/public/shared/request"
)

type SqlHuddleStore struct{ *SqlStore }

const (
	huddleFields     = "id,channelid,teamid,creatorid,postid,createat,endat"
	participantField = "huddleid,userid,sfusessionid,joinat,leaveat,lastseenat,muted,tracks,sfumids"
)

func huddleConflict(err error) error {
	var pqErr *pq.Error
	if errors.As(err, &pqErr) && pqErr.Code == "23505" {
		return store.NewErrConflict("Huddle", err, "")
	}
	return err
}

func huddleNotFound(err error, id string) error {
	if errors.Is(err, sql.ErrNoRows) {
		return store.NewErrNotFound("Huddle", id)
	}
	return err
}

func (s *SqlHuddleStore) Start(r request.CTX, h *model.Huddle) (*model.Huddle, error) {
	if h.Id == "" {
		h.Id = model.NewId()
	}
	if h.CreateAt == 0 {
		h.CreateAt = model.GetMillis()
	}
	h.EndAt = 0
	_, err := s.GetMaster().DB().ExecContext(r.Context(),
		"INSERT INTO huddles("+huddleFields+") VALUES($1,$2,$3,$4,$5,$6,0)",
		h.Id, h.ChannelId, h.TeamId, h.CreatorId, h.PostId, h.CreateAt)
	if err != nil {
		return nil, huddleConflict(err)
	}
	return h, nil
}

func (s *SqlHuddleStore) Get(r request.CTX, id string) (*model.Huddle, error) {
	var h model.Huddle
	if err := s.GetMaster().DB().GetContext(r.Context(), &h, "SELECT "+huddleFields+" FROM huddles WHERE id=$1", id); err != nil {
		return nil, huddleNotFound(err, id)
	}
	return &h, nil
}

func (s *SqlHuddleStore) GetActiveForChannel(r request.CTX, channelID string) (*model.Huddle, error) {
	var h model.Huddle
	if err := s.GetMaster().DB().GetContext(r.Context(), &h, "SELECT "+huddleFields+" FROM huddles WHERE channelid=$1 AND endat=0", channelID); err != nil {
		return nil, huddleNotFound(err, channelID)
	}
	return &h, nil
}

func (s *SqlHuddleStore) GetActiveForUserChannels(r request.CTX, userID string) ([]*model.HuddleWithParticipants, error) {
	var hs []*model.Huddle
	err := s.GetMaster().DB().SelectContext(r.Context(), &hs,
		"SELECT h.id,h.channelid,h.teamid,h.creatorid,h.postid,h.createat,h.endat FROM huddles h JOIN channelmembers cm ON cm.channelid=h.channelid AND cm.userid=$1 WHERE h.endat=0 ORDER BY h.createat, h.id", userID)
	if err != nil {
		return nil, err
	}
	out := make([]*model.HuddleWithParticipants, 0, len(hs))
	byID := make(map[string]*model.HuddleWithParticipants, len(hs))
	ids := make([]string, 0, len(hs))
	for _, h := range hs {
		hw := &model.HuddleWithParticipants{Huddle: h, Participants: []*model.HuddleParticipant{}}
		out = append(out, hw)
		byID[h.Id] = hw
		ids = append(ids, h.Id)
	}
	if len(ids) == 0 {
		return out, nil
	}
	var ps []*model.HuddleParticipant
	if err := s.GetMaster().DB().SelectContext(r.Context(), &ps,
		"SELECT "+participantField+" FROM huddleparticipants WHERE huddleid=ANY($1) AND leaveat=0 ORDER BY joinat, userid", pq.Array(ids)); err != nil {
		return nil, err
	}
	for _, p := range ps {
		byID[p.HuddleId].Participants = append(byID[p.HuddleId].Participants, p)
	}
	return out, nil
}

func (s *SqlHuddleStore) SetPostId(r request.CTX, huddleID, postID string) error {
	_, err := s.GetMaster().DB().ExecContext(r.Context(), "UPDATE huddles SET postid=$2 WHERE id=$1", huddleID, postID)
	return err
}

func (s *SqlHuddleStore) End(r request.CTX, huddleID string, endAt int64) (bool, error) {
	res, err := s.GetMaster().DB().ExecContext(r.Context(), "UPDATE huddles SET endat=$2 WHERE id=$1 AND endat=0", huddleID, endAt)
	if err != nil {
		return false, err
	}
	n, err := res.RowsAffected()
	return n > 0, err
}

func (s *SqlHuddleStore) Join(r request.CTX, p *model.HuddleParticipant) error {
	if p.Tracks == nil {
		p.Tracks = model.StringInterface{}
	}
	if p.SfuMids == nil {
		p.SfuMids = model.StringArray{}
	}
	p.LeaveAt = 0
	_, err := s.GetMaster().DB().ExecContext(r.Context(),
		"INSERT INTO huddleparticipants("+participantField+") VALUES($1,$2,$3,$4,0,$5,$6,$7,$8)",
		p.HuddleId, p.UserId, p.SfuSessionId, p.JoinAt, p.LastSeenAt, p.Muted, p.Tracks, p.SfuMids)
	return huddleConflict(err)
}

func (s *SqlHuddleStore) Leave(r request.CTX, huddleID, userID string, at int64) (bool, error) {
	res, err := s.GetMaster().DB().ExecContext(r.Context(), "UPDATE huddleparticipants SET leaveat=$3 WHERE huddleid=$1 AND userid=$2 AND leaveat=0", huddleID, userID, at)
	if err != nil {
		return false, err
	}
	n, err := res.RowsAffected()
	return n > 0, err
}

func (s *SqlHuddleStore) GetParticipant(r request.CTX, huddleID, userID string) (*model.HuddleParticipant, error) {
	var p model.HuddleParticipant
	if err := s.GetMaster().DB().GetContext(r.Context(), &p, "SELECT "+participantField+" FROM huddleparticipants WHERE huddleid=$1 AND userid=$2 AND leaveat=0", huddleID, userID); err != nil {
		return nil, huddleNotFound(err, userID)
	}
	return &p, nil
}

func (s *SqlHuddleStore) GetActiveParticipantForUser(r request.CTX, userID string) (*model.HuddleParticipant, error) {
	var p model.HuddleParticipant
	if err := s.GetMaster().DB().GetContext(r.Context(), &p, "SELECT "+participantField+" FROM huddleparticipants WHERE userid=$1 AND leaveat=0", userID); err != nil {
		return nil, huddleNotFound(err, userID)
	}
	return &p, nil
}

func (s *SqlHuddleStore) GetParticipants(r request.CTX, huddleID string) ([]*model.HuddleParticipant, error) {
	ps := []*model.HuddleParticipant{}
	err := s.GetMaster().DB().SelectContext(r.Context(), &ps, "SELECT "+participantField+" FROM huddleparticipants WHERE huddleid=$1 AND leaveat=0 ORDER BY joinat, userid", huddleID)
	return ps, err
}

func (s *SqlHuddleStore) CountParticipants(r request.CTX, huddleID string) (int64, error) {
	var n int64
	err := s.GetMaster().DB().GetContext(r.Context(), &n, "SELECT count(*) FROM huddleparticipants WHERE huddleid=$1 AND leaveat=0", huddleID)
	return n, err
}

// CountDistinctParticipants counts every user who ever joined the huddle, including those who left.
func (s *SqlHuddleStore) CountDistinctParticipants(r request.CTX, huddleID string) (int64, error) {
	var n int64
	err := s.GetMaster().DB().GetContext(r.Context(), &n, "SELECT count(DISTINCT userid) FROM huddleparticipants WHERE huddleid=$1", huddleID)
	return n, err
}

func (s *SqlHuddleStore) UpdateParticipant(r request.CTX, p *model.HuddleParticipant) error {
	if p.Tracks == nil {
		p.Tracks = model.StringInterface{}
	}
	if p.SfuMids == nil {
		p.SfuMids = model.StringArray{}
	}
	res, err := s.GetMaster().DB().ExecContext(r.Context(), "UPDATE huddleparticipants SET muted=$3,tracks=$4,sfumids=$5 WHERE huddleid=$1 AND userid=$2 AND leaveat=0", p.HuddleId, p.UserId, p.Muted, p.Tracks, p.SfuMids)
	if err != nil {
		return err
	}
	if n, err := res.RowsAffected(); err != nil {
		return err
	} else if n == 0 {
		return store.NewErrNotFound("HuddleParticipant", p.UserId)
	}
	return nil
}

func (s *SqlHuddleStore) Touch(r request.CTX, huddleID, userID string, at int64) error {
	_, err := s.GetMaster().DB().ExecContext(r.Context(), "UPDATE huddleparticipants SET lastseenat=$3 WHERE huddleid=$1 AND userid=$2 AND leaveat=0", huddleID, userID, at)
	return err
}

func (s *SqlHuddleStore) GetStaleParticipants(r request.CTX, before int64, limit int) ([]*model.HuddleParticipant, error) {
	ps := []*model.HuddleParticipant{}
	err := s.GetMaster().DB().SelectContext(r.Context(), &ps, "SELECT "+participantField+" FROM huddleparticipants WHERE leaveat=0 AND lastseenat<$1 ORDER BY lastseenat LIMIT $2", before, limit)
	return ps, err
}

// GetEmptyActive returns running huddles created before the cutoff that nobody is in.
func (s *SqlHuddleStore) GetEmptyActive(r request.CTX, before int64, limit int) ([]*model.Huddle, error) {
	hs := []*model.Huddle{}
	err := s.GetMaster().DB().SelectContext(r.Context(), &hs,
		"SELECT "+huddleFields+" FROM huddles h WHERE endat=0 AND createat<$1 AND NOT EXISTS (SELECT 1 FROM huddleparticipants p WHERE p.huddleid=h.id AND p.leaveat=0) ORDER BY createat LIMIT $2", before, limit)
	return hs, err
}
