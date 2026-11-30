// Copyright (c) 2015-present Mattermost, Inc. All Rights Reserved.
// See LICENSE.txt for license information.

package sqlstore

import (
	"testing"
	"unicode"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/builder-shin/orlu/platform/server/channels/store/storetest"
	"github.com/builder-shin/orlu/platform/server/public/model"
	"github.com/builder-shin/orlu/platform/server/public/shared/mlog"
	"github.com/builder-shin/orlu/platform/server/public/shared/request"
)

func TestAccountDeletionResourceCustodianAndLegacyRoles(t *testing.T) {
	if testing.Short() {
		t.Skip("requires PostgreSQL")
	}
	// Custodian eligibility depends on every active administrator in the database.
	settings, err := makeSqlSettings(model.DatabaseDriverPostgres)
	require.NoError(t, err)
	t.Cleanup(func() { storetest.CleanupSqlSettings(settings) })
	ss, err := New(*settings, mlog.CreateTestLogger(t), nil)
	require.NoError(t, err)
	t.Cleanup(ss.Close)
	rctx := request.TestContext(t)
	ownerID, adminID := model.NewId(), model.NewId()
	exec := func(query string, args ...any) {
		t.Helper()
		_, err := ss.GetMaster().Exec(query, args...)
		require.NoError(t, err)
	}
	check := func(want ...string) {
		t.Helper()
		blockers, err := ss.User().GetAccountDeletionBlockers(rctx, ownerID, true)
		require.NoError(t, err)
		assert.ElementsMatch(t, want, blockers)
	}

	exec("INSERT INTO users(id,roles,password,deleteat) VALUES ($1,'system_user','local',0), ($2,'system_user system_admin','local',1)", ownerID, adminID)
	check()
	// Role validation and session permissions both tokenize with strings.Fields.
	for r := rune(0); r <= unicode.MaxRune; r++ {
		if unicode.IsSpace(r) {
			exec("UPDATE users SET roles=$2 WHERE id=$1", ownerID, "system_user"+string(r)+"system_admin")
			check("system_admin")
		}
	}
	exec("UPDATE users SET roles=$2 WHERE id=$1", ownerID, "system_user\u200bsystem_admin")
	check()
	exec("UPDATE users SET roles='system_user' WHERE id=$1", ownerID)
	exec("UPDATE users SET roles=$2 WHERE id=$1", adminID, "system_user\u00a0system_admin")
	for _, tc := range []struct{ table, key, insert string }{
		{"bots", "userid", "INSERT INTO bots(userid,ownerid,deleteat) VALUES ($1,$2,0)"},
		{"incomingwebhooks", "id", "INSERT INTO incomingwebhooks(id,userid,deleteat) VALUES ($1,$2,0)"},
		{"commands", "id", "INSERT INTO commands(id,creatorid,deleteat) VALUES ($1,$2,0)"},
		{"channelbookmarks", "id", "INSERT INTO channelbookmarks(id,ownerid,channelid,deleteat) VALUES ($1,$2,'channel',0)"},
	} {
		id := model.NewId()
		exec(tc.insert, id, ownerID)
		check("no_resource_custodian")
		exec("UPDATE users SET deleteat=0 WHERE id=$1", adminID)
		check()
		exec("UPDATE users SET deleteat=1 WHERE id=$1", adminID)
		exec("UPDATE "+tc.table+" SET deleteat=1 WHERE "+tc.key+"=$1", id)
		if tc.table == "bots" {
			check("no_resource_custodian")
			exec("UPDATE users SET deleteat=0 WHERE id=$1", adminID)
			check()
			exec("UPDATE users SET deleteat=1 WHERE id=$1", adminID)
			exec("DELETE FROM bots WHERE userid=$1", id)
		}
		check()
	}
	outgoingID := model.NewId()
	exec("INSERT INTO outgoingwebhooks(id,creatorid,deleteat) VALUES ($1,$2,0)", outgoingID, ownerID)
	check("no_resource_custodian", "outgoing_webhook")
	exec("UPDATE outgoingwebhooks SET deleteat=1 WHERE id=$1", outgoingID)
	check("no_resource_custodian")
	exec("DELETE FROM outgoingwebhooks WHERE id=$1", outgoingID)
	contact := model.NewId() + "@example.org"
	exec("UPDATE users SET email=$2 WHERE id=$1", ownerID, contact)
	ambiguous := model.NewId()
	exec("INSERT INTO teams(id,email,deleteat) VALUES($1,$2,0)", ambiguous, contact)
	check("shared_team_contact")
	exec("DELETE FROM teams WHERE id=$1", ambiguous)
	exec("INSERT INTO pluginkeyvaluestore(pluginid,pkey,pvalue) VALUES('github','uncategorized',$1)", []byte{1})
	check("unclassified_github")
	exec("DELETE FROM pluginkeyvaluestore WHERE pluginid='github' AND pkey='uncategorized'")
	exec("UPDATE users SET authservice='saml' WHERE id=$1", ownerID)
	check("unsupported_auth")
	exec("UPDATE users SET authservice='email' WHERE id=$1", ownerID)
	check()
	teamID := model.NewId()
	exec("INSERT INTO teams(id,deleteat) VALUES ($1,0)", teamID)
	exec("INSERT INTO teammembers(teamid,userid,roles,deleteat) VALUES ($1,$2,$4,0),($1,$3,$5,0)", teamID, ownerID, adminID, "team_user\u2028team_admin", "team_user\tteam_admin")
	check("last_team_admin")
	exec("UPDATE users SET deleteat=0 WHERE id=$1", adminID)
	check()
	exec("UPDATE teammembers SET deleteat=1 WHERE teamid=$1 AND userid=$2", teamID, adminID)
	check("last_team_admin")
	exec("UPDATE teams SET deleteat=1 WHERE id=$1", teamID)
	check()
}

func TestMfaUsedTimestampsReadsPrimary(t *testing.T) {
	if testing.Short() {
		t.Skip("requires PostgreSQL")
	}
	logger := mlog.CreateTestLogger(t)
	primary, err := makeSqlSettings(model.DatabaseDriverPostgres)
	require.NoError(t, err)
	t.Cleanup(func() { storetest.CleanupSqlSettings(primary) })
	replica, err := makeSqlSettings(model.DatabaseDriverPostgres)
	require.NoError(t, err)
	t.Cleanup(func() { storetest.CleanupSqlSettings(replica) })
	lagging, err := New(*replica, logger, nil)
	require.NoError(t, err)
	t.Cleanup(lagging.Close)
	primary.DataSourceReplicas = []string{*replica.DataSource}
	ss, err := New(*primary, logger, nil)
	require.NoError(t, err)
	t.Cleanup(ss.Close)
	ss.UpdateLicense(&model.License{})
	require.NotSame(t, ss.GetReplica(), ss.GetMaster())

	id := model.NewId()
	for _, db := range []*SqlStore{ss, lagging} {
		_, err = db.GetMaster().Exec("INSERT INTO users(id) VALUES ($1)", id)
		require.NoError(t, err)
		require.NoError(t, db.User().StoreMfaUsedTimestamps(id, []int{11}))
	}
	require.NoError(t, ss.User().StoreMfaUsedTimestamps(id, []int{11, 12}))
	ts, err := ss.User().GetMfaUsedTimestamps(id)
	require.NoError(t, err)
	require.Equal(t, []int{11, 12}, ts)
}

func TestDeletionSQLBoundToRuntime(t *testing.T) {
	cfg := deletionJobTestDB(t)
	for _, kind := range []string{"primary", "replica", "search", "trace"} {
		t.Run(kind, func(t *testing.T) {
			start := *cfg
			switch kind {
			case "replica":
				start.DataSourceReplicas = []string{*cfg.DataSource}
			case "search":
				start.DataSourceSearchReplicas = []string{*cfg.DataSource}
			case "trace":
				start.Trace = new(true)
			}
			ss, err := New(start, mlog.CreateTestLogger(t), nil, SkipMigrations())
			require.NoError(t, err)
			defer ss.Close()
			require.Equal(t, kind == "primary", ss.SupportsAccountDeletionSQL(cfg))
			changed := *cfg
			changed.DataSource = new("fixture-changed-primary")
			require.False(t, ss.SupportsAccountDeletionSQL(&changed))
		})
	}
}
