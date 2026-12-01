// Copyright (c) 2015-present Mattermost, Inc. All Rights Reserved.
// See LICENSE.txt for license information.

package sqlstore

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/builder-shin/orlu/platform/server/channels/store"
	"github.com/builder-shin/orlu/platform/server/channels/store/storetest"
	"github.com/builder-shin/orlu/platform/server/public/model"
	"github.com/builder-shin/orlu/platform/server/public/shared/request"
)

func TestPreferenceStore(t *testing.T) {
	StoreTestWithSqlStore(t, storetest.TestPreferenceStore)
}

func TestDeleteUnusedFeatures(t *testing.T) {
	StoreTest(t, func(t *testing.T, rctx request.CTX, ss store.Store) {
		userId1 := model.NewId()
		userId2 := model.NewId()
		category := model.PreferenceCategoryAdvancedSettings
		feature1 := "feature1"
		feature2 := "feature2"

		features := model.Preferences{
			{
				UserId:   userId1,
				Category: category,
				Name:     store.FeatureTogglePrefix + feature1,
				Value:    "true",
			},
			{
				UserId:   userId2,
				Category: category,
				Name:     store.FeatureTogglePrefix + feature1,
				Value:    "false",
			},
			{
				UserId:   userId1,
				Category: category,
				Name:     store.FeatureTogglePrefix + feature2,
				Value:    "false",
			},
			{
				UserId:   userId2,
				Category: category,
				Name:     store.FeatureTogglePrefix + feature2,
				Value:    "true",
			},
		}

		err := ss.Preference().Save(features)
		require.NoError(t, err)

		ss.Preference().(*SqlPreferenceStore).deleteUnusedFeatures()

		//make sure features with value "false" have actually been deleted from the database
		var val int64
		if err := ss.Preference().(*SqlPreferenceStore).GetReplica().Get(&val, `SELECT COUNT(*)
                            FROM Preferences
                    WHERE Category = ?
                    AND Value = ?
                    AND Name LIKE '`+store.FeatureTogglePrefix+`%'`, model.PreferenceCategoryAdvancedSettings, "false"); err != nil {
			require.NoError(t, err)
		} else if val != 0 {
			require.Fail(t, "Found %d features with value 'false', expected all to be deleted", val)
		}
		//
		// make sure features with value "true" remain saved
		if err := ss.Preference().(*SqlPreferenceStore).GetReplica().Get(&val, `SELECT COUNT(*)
                            FROM Preferences
                    WHERE Category = ?
                    AND Value = ?
                    AND Name LIKE '`+store.FeatureTogglePrefix+`%'`, model.PreferenceCategoryAdvancedSettings, "true"); err != nil {
			require.NoError(t, err)
		} else if val == 0 {
			require.Fail(t, "Found %d features with value 'true', expected to find at least %d features", val, 2)
		}
	})
}

func TestDirectShowPreferenceDeletionAdmission(t *testing.T) {
	ss := openDeletionJobStore(t, deletionJobTestDB(t))
	ctx := t.Context()
	r := request.TestContext(t)
	db := ss.GetMaster().DB()
	newUser := func() string {
		u, err := ss.User().Save(r, &model.User{Username: model.NewId(), Email: model.NewId() + "@example.org"})
		require.NoError(t, err)
		return u.Id
	}
	bot, peer, other := newUser(), newUser(), newUser()
	_, err := db.Exec("INSERT INTO bots(userid,ownerid) VALUES($1,$2)", bot, other)
	require.NoError(t, err)
	direct := func(id string) model.Preference {
		return model.Preference{UserId: bot, Category: model.PreferenceCategoryDirectChannelShow, Name: id, Value: "true"}
	}
	require.NoError(t, ss.Preference().Save(model.Preferences{direct(other)}))
	// An ordinarily deactivated user still exists and their history remains usable.
	_, err = db.Exec("UPDATE users SET deleteat=1 WHERE id=$1", other)
	require.NoError(t, err)
	historical := direct(other)
	historical.Value = "false"
	require.NoError(t, ss.Preference().Save(model.Preferences{historical}))
	tx, err := db.BeginTxx(ctx, nil)
	require.NoError(t, err)
	defer tx.Rollback()
	_, err = tx.Exec("SELECT id FROM users WHERE id=$1 FOR UPDATE", peer)
	require.NoError(t, err)
	var holder int
	require.NoError(t, tx.Get(&holder, "SELECT pg_backend_pid()"))
	ordinary := model.Preference{UserId: bot, Category: "ordinary", Name: peer, Value: "unrelated"}
	result := make(chan error, 1)
	go func() { result <- ss.Preference().Save(model.Preferences{ordinary, direct(peer)}) }()
	require.Eventually(t, func() bool {
		var b bool
		return db.Get(&b, "SELECT EXISTS(SELECT FROM pg_stat_activity WHERE datname=current_database() AND $1=ANY(pg_blocking_pids(pid)))", holder) == nil && b
	}, 3*time.Second, 10*time.Millisecond)
	_, err = tx.Exec("INSERT INTO jobs(id,type,status,data) VALUES($1,'account_deletion','pending',jsonb_build_object('user_id',$2::text))", model.NewId(), peer)
	require.NoError(t, err)
	require.NoError(t, tx.Commit())
	require.ErrorIs(t, <-result, store.ErrAccountDeletionPending)
	var n int
	require.NoError(t, db.Get(&n, "SELECT count(*) FROM preferences WHERE userid=$1 AND name=$2", bot, peer))
	require.Zero(t, n, "the preference batch remains atomic")
	require.NoError(t, ss.Preference().Save(model.Preferences{ordinary}))
	got, err := ss.Preference().Get(bot, historical.Category, other)
	require.NoError(t, err)
	require.Equal(t, historical, *got)
}
