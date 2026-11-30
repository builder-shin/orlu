// Copyright (c) 2015-present Mattermost, Inc. All Rights Reserved.
// See LICENSE.txt for license information.

package sqlstore

import (
	"context"
	"database/sql"
	"errors"

	"github.com/jmoiron/sqlx"
	"github.com/lib/pq"

	"github.com/builder-shin/orlu/platform/server/channels/store"
	"github.com/builder-shin/orlu/platform/server/public/model"
	"github.com/builder-shin/orlu/platform/server/public/shared/request"
)

const sharedBlockChannels = `SELECT c.id FROM channels c JOIN channelmembers a ON a.channelid=c.id
 JOIN channelmembers b ON b.channelid=c.id WHERE a.userid=$1 AND b.userid=$2 AND c.type IN ('D','G') AND c.deleteat=0`

func (s *SqlSafetyStore) SharedBlockChannels(r request.CTX, ownerID, targetID string) ([]string, error) {
	var ids []string
	err := s.GetMaster().DB().SelectContext(r.Context(), &ids, sharedBlockChannels, ownerID, targetID)
	return ids, err
}

func (s *SqlSafetyStore) SetUserBlock(r request.CTX, ownerID, targetID string, enabled, admin bool, readable []string) error {
	ctx, cancel := context.WithTimeout(r.Context(), s.GetMaster().queryTimeout)
	defer cancel()
	for {
		err := s.setUserBlockOnce(r.WithContext(ctx), ownerID, targetID, enabled, admin, readable)
		var busy busyThreadMove
		if !errors.As(err, &busy) {
			return err
		}
		// MoveThread's child writes need the user and channel rows. Wait without
		// a transaction and repeat admission after the move is finished.
		if err := s.waitForThreadMove(ctx, int64(busy)); err != nil {
			return err
		}
	}
}

func (s *SqlSafetyStore) setUserBlockOnce(r request.CTX, ownerID, targetID string, enabled, admin bool, readable []string) error {
	return s.withWriteOwners(r, nil, func(ctx context.Context, tx *sqlx.Tx) error {
		if !enabled {
			if err := lockSafetyOwners(ctx, tx, ownerID); err != nil {
				return err
			}
			_, err := tx.ExecContext(ctx, "DELETE FROM preferences WHERE userid=$1 AND category=$2 AND name=$3", ownerID, model.PreferenceCategoryBlockedUser, targetID)
			return err
		}
		if err := lockSafetyOwners(ctx, tx, ownerID, targetID); err != nil {
			return err
		}
		var allowed bool
		err := tx.GetContext(ctx, &allowed, `SELECT EXISTS(SELECT FROM users owner JOIN users target ON target.id=$2 WHERE owner.id=$1
			AND owner.deleteat=0 AND target.deleteat=0 AND owner.id<>target.id AND coalesce(target.remoteid,'')=''
			AND NOT EXISTS(SELECT FROM bots WHERE userid=target.id)
			AND (($3 AND 'system_admin'=ANY(regexp_split_to_array(owner.roles COLLATE "C",$5))) OR EXISTS (
				SELECT FROM teammembers a JOIN teammembers b USING(teamid) JOIN teams t ON t.id=a.teamid
				WHERE a.userid=$1 AND b.userid=$2 AND a.deleteat=0 AND b.deleteat=0 AND t.deleteat=0)
			OR EXISTS (`+sharedBlockChannels+` AND c.id=ANY($4))))`, ownerID, targetID, admin, pq.Array(readable), deletionRoleSeparators)
		if err != nil {
			return err
		}
		if !allowed {
			return store.NewErrNotFound("User", "")
		}
		// User locks also serialize creation of additional team-scoped DMs for this pair.
		dmName := model.GetDMNameFromIds(ownerID, targetID)
		var busyKey int64
		err = tx.GetContext(ctx, &busyKey, `WITH keys AS MATERIALIZED (SELECT DISTINCT `+threadMoveKey+` AS key
			FROM channels c WHERE c.type='D' AND c.name=$1 ORDER BY key)
			SELECT key FROM keys WHERE NOT pg_try_advisory_xact_lock(key) LIMIT 1`, dmName)
		if err == nil {
			return busyThreadMove(busyKey)
		}
		if !errors.Is(err, sql.ErrNoRows) {
			return err
		}
		// Some integration posts use a custodian as author. Serialize those writers
		// on the same DM channel lock even when their owner is not a participant.
		if _, err = tx.ExecContext(ctx, "SELECT id FROM channels WHERE type='D' AND name=$1 ORDER BY id FOR NO KEY UPDATE", dmName); err != nil {
			return err
		}
		_, err = tx.ExecContext(ctx, `INSERT INTO preferences(userid,category,name,value) VALUES($1,$2,$3,'true')
			ON CONFLICT (userid,category,name) DO UPDATE SET value='true'`, ownerID, model.PreferenceCategoryBlockedUser, targetID)
		return err
	})
}

// nil others lists all matching relationships. Read from primary so a queued
// dispatch observes a block acknowledged by another server.
func (s *SqlSafetyStore) BlockRelations(r request.CTX, userID string, others []string, incoming bool) ([]string, error) {
	key, peer := "userid", "name"
	if incoming {
		key, peer = peer, key
	}
	q := "SELECT " + peer + " FROM preferences WHERE " + key + "=$1 AND category=$2 AND value='true'"
	args := []any{userID, model.PreferenceCategoryBlockedUser}
	if others != nil {
		q += " AND " + peer + "=ANY($3)"
		args = append(args, pq.Array(others))
	}
	ids := []string{}
	err := s.GetMaster().DB().SelectContext(r.Context(), &ids, q+" ORDER BY "+peer, args...)
	return ids, err
}

// Participant locks serialize new conversations with block changes.
func checkNewConversationBlocks(ctx context.Context, tx *sqlx.Tx, ids []string) error {
	var denied bool
	err := tx.GetContext(ctx, &denied, "SELECT EXISTS(SELECT FROM preferences WHERE userid=ANY($1) AND name=ANY($1) AND category=$2 AND value='true')", pq.Array(ids), model.PreferenceCategoryBlockedUser)
	if err == nil && denied {
		return store.ErrUserBlock
	}
	return err
}

// Call after the writer's user lock, before making content visible. Both
// participants are locked by SetUserBlock, including when a DM is teamless.
func checkDirectPublish(ctx context.Context, tx *sqlx.Tx, channels []string) error {
	var denied bool
	err := tx.GetContext(ctx, &denied, `SELECT EXISTS(SELECT FROM channels c
		JOIN preferences p ON (p.userid=split_part(c.name,'__',1) AND p.name=split_part(c.name,'__',2)
		 OR p.userid=split_part(c.name,'__',2) AND p.name=split_part(c.name,'__',1))
		WHERE c.id=ANY($1) AND c.type='D' AND p.category=$2 AND p.value='true')`, pq.Array(channels), model.PreferenceCategoryBlockedUser)
	if err == nil && denied {
		return store.ErrUserBlock
	}
	return err
}
