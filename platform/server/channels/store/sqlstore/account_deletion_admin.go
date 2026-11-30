// Copyright (c) 2015-present Mattermost, Inc. All Rights Reserved.
// See LICENSE.txt for license information.

package sqlstore

import (
	"database/sql"

	"github.com/lib/pq"

	"github.com/builder-shin/orlu/platform/server/channels/store"
)

// This two-int PostgreSQL advisory key belongs to the account-deletion admin
// set ("ORLU", 1). Under READ COMMITTED, statements following acquisition see
// the preceding writer's commit, even when they waited for it.
const deletionAdminLock = "SELECT pg_advisory_xact_lock(1330793557, 1)"

func lockAccountDeletionAdmins(tx *sqlxTxWrapper) error {
	_, err := tx.Exec(deletionAdminLock)
	return err
}

func (s *SqlStore) beginAdminChange(userIDs ...string) (*sqlxTxWrapper, error) {
	tx, err := s.GetMaster().BeginWithIsolation(&sql.TxOptions{Isolation: sql.LevelReadCommitted})
	if err != nil {
		return nil, err
	}
	if err = lockAccountDeletionAdmins(tx); err == nil {
		err = lockAdminChangeUsers(tx, userIDs)
	}
	if err != nil {
		tx.Rollback()
		return nil, err
	}
	return tx, nil
}

// Check the binding even for imports whose user row does not yet exist.
// Multiple users are always locked in primary-key order, before memberships.
func lockAdminChangeUsers(tx *sqlxTxWrapper, ids []string) error {
	if len(ids) == 0 {
		return nil
	}
	if _, err := tx.Exec("SELECT id FROM users WHERE id=ANY($1) ORDER BY id FOR UPDATE", pq.Array(ids)); err != nil {
		return err
	}
	var bound bool
	if err := tx.Get(&bound, "SELECT EXISTS (SELECT FROM jobs WHERE "+deletionJobType+" AND data->>'user_id'=ANY($1))", pq.Array(ids)); err != nil {
		return err
	}
	if bound {
		return store.ErrAccountDeletionPending
	}
	return nil
}

// Frozen identities must not hold up a page of unrelated role cleanup.
const deletionUnboundUser = "NOT EXISTS (SELECT FROM jobs WHERE " + deletionJobType + " AND data->>'user_id'=users.id)"
const deletionUnboundMember = "NOT EXISTS (SELECT FROM jobs WHERE " + deletionJobType + " AND data->>'user_id'=teammembers.userid)"

// Resolve set-based mutations only after acquiring the admin lock.
func lockAdminChangeTargets(tx *sqlxTxWrapper, selection Builder) error {
	var ids []string
	if err := tx.SelectBuilder(&ids, selection); err != nil {
		return err
	}
	return lockAdminChangeUsers(tx, ids)
}

func commitAdminChange(tx *sqlxTxWrapper) error {
	if err := checkAdminChange(tx); err != nil {
		return err
	}
	return tx.Commit()
}

func checkAdminChange(tx *sqlxTxWrapper) error {
	// A frozen user keeps its admin membership until the private purge removes
	// it. Ordinary membership writers cannot erase that evidence. Archived teams
	// impose no duty until restored. Other teams may legitimately have no admin.
	const query = deletionAdmins + `
 SELECT EXISTS (SELECT FROM (SELECT data->>'user_id' AS id FROM jobs
     WHERE ` + deletionJobType + ` AND data->>'user_id' IS NOT NULL) u
     WHERE EXISTS (SELECT FROM admin_memberships mine WHERE mine.userid=u.id
       AND NOT EXISTS (SELECT FROM team_admins other WHERE other.teamid=mine.teamid AND other.userid<>u.id))
       OR (` + deletionNeedsCustodian + `))`
	var missing bool
	if err := tx.Get(&missing, query, deletionRoleSeparators); err != nil {
		return err
	}
	if missing {
		return store.ErrAccountDeletionAdminRequired
	}
	return nil
}

// Admission requires a deployment with no remote integrations. Serialize the
// three insert paths for those tables with admission, including other creators.
func (s *SqlStore) beginDeletionRemoteWrite(owner string) (*sqlxTxWrapper, error) {
	tx, err := s.beginAdminChange()
	if err != nil {
		return nil, err
	}
	var pending bool
	if err = tx.Get(&pending, "SELECT EXISTS(SELECT FROM jobs WHERE "+deletionJobType+" AND status IN ('pending','in_progress'))"); err == nil {
		if pending {
			err = store.ErrAccountDeletionPending
		} else {
			err = tx.lockWriteOwners(owner)
		}
	}
	if err != nil {
		tx.Rollback()
		return nil, err
	}
	return tx, nil
}
