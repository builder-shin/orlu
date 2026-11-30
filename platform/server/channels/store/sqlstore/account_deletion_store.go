// Copyright (c) 2015-present Mattermost, Inc. All Rights Reserved.
// See LICENSE.txt for license information.

package sqlstore

import (
	"database/sql"
	"errors"

	"github.com/builder-shin/orlu/platform/server/channels/store"
	"github.com/builder-shin/orlu/platform/server/public/model"
	"github.com/builder-shin/orlu/platform/server/public/shared/request"
)

// Read eligibility in one primary snapshot. Role checks include pre-scheme team memberships.
func (s *SqlUserStore) GetAccountDeletionBlockers(rctx request.CTX, userID string, mfaEnabled bool) ([]string, error) {
	// strings.Fields uses Unicode White_Space. Use the same separators under
	// the C collation so role checks do not depend on the database locale.
	const roleSeparators = "[\t\n\v\f\r \u0085\u00a0\u1680\u2000-\u200a\u2028\u2029\u202f\u205f\u3000]+"
	const query = `
		WITH active_humans AS NOT MATERIALIZED (
			SELECT u.id, u.roles FROM users u
			WHERE u.deleteat = 0 AND COALESCE(u.remoteid, '') = ''
			AND NOT EXISTS (SELECT 1 FROM bots b WHERE b.userid = u.id)
		), team_admins AS NOT MATERIALIZED (
			SELECT tm.teamid, tm.userid FROM teammembers tm
			JOIN teams t ON t.id = tm.teamid AND t.deleteat = 0
			JOIN active_humans h ON h.id = tm.userid
			WHERE tm.deleteat = 0 AND (tm.schemeadmin OR 'team_admin' = ANY(regexp_split_to_array(tm.roles COLLATE "C", $3)))
		)
		SELECT 'system_admin' = ANY(regexp_split_to_array(COALESCE(u.roles, '') COLLATE "C", $3)),
			EXISTS (
				SELECT 1 FROM team_admins mine WHERE mine.userid = u.id
				AND NOT EXISTS (SELECT 1 FROM team_admins other WHERE other.teamid = mine.teamid AND other.userid <> u.id)
			),
			COALESCE(u.authservice, '') NOT IN ('', 'email') OR COALESCE(u.password, '') = ''
				OR NOT EXISTS (SELECT 1 FROM active_humans h WHERE h.id = u.id)
				OR (COALESCE(u.mfaactive, false) AND NOT $2),
			NOT EXISTS (SELECT 1 FROM active_humans h WHERE h.id <> u.id AND 'system_admin' = ANY(regexp_split_to_array(h.roles COLLATE "C", $3)))
				AND (EXISTS (SELECT 1 FROM bots WHERE ownerid = u.id)
					OR EXISTS (SELECT 1 FROM incomingwebhooks WHERE userid = u.id AND deleteat = 0)
					OR EXISTS (SELECT 1 FROM outgoingwebhooks WHERE creatorid = u.id AND deleteat = 0)
					OR EXISTS (SELECT 1 FROM commands WHERE creatorid = u.id AND deleteat = 0)
					OR EXISTS (SELECT 1 FROM channelbookmarks WHERE ownerid = u.id AND deleteat = 0))
		FROM users u WHERE u.id = $1 AND u.deleteat = 0`
	var systemAdmin, lastTeamAdmin, unsupportedAuth, noCustodian bool
	err := s.GetMaster().QueryRowContext(rctx.Context(), query, userID, mfaEnabled, roleSeparators).Scan(&systemAdmin, &lastTeamAdmin, &unsupportedAuth, &noCustodian)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, store.NewErrNotFound("User", userID)
	}
	if err != nil {
		return nil, err
	}

	blockers := []string{}
	if systemAdmin {
		blockers = append(blockers, model.AccountDeletionSystemAdmin)
	}
	if lastTeamAdmin {
		blockers = append(blockers, model.AccountDeletionLastTeamAdmin)
	}
	if unsupportedAuth {
		blockers = append(blockers, model.AccountDeletionUnsupportedAuth)
	}
	if noCustodian {
		blockers = append(blockers, model.AccountDeletionNoResourceCustodian)
	}
	return blockers, nil
}
