// Copyright (c) 2015-present Mattermost, Inc. All Rights Reserved.
// See LICENSE.txt for license information.

package sqlstore

import (
	"errors"
	"fmt"
	"testing"
	"time"

	"github.com/dgryski/dgoogauth"
	"github.com/stretchr/testify/require"

	"github.com/builder-shin/orlu/platform/server/platform/shared/mfa"
	"github.com/builder-shin/orlu/platform/server/public/model"
	"github.com/builder-shin/orlu/platform/server/public/shared/request"
)

// Verify that a statement waiting on a real concurrent update compares the
// committed credential state before modifying it.
func TestAccountDeletionCredentialWrites(t *testing.T) {
	ss := openDeletionJobStore(t, deletionJobTestDB(t))
	db := ss.GetInternalMasterDB()
	users := ss.User()
	rctx := request.TestContext(t)
	userRow, err := users.Save(rctx, &model.User{Email: model.NewId() + "@example.com"})
	require.NoError(t, err)
	id := userRow.Id
	require.NoError(t, users.UpdatePassword(id, "legacy"))

	// Keep the row locked until both connections have reached PostgreSQL.
	// The timing is observed from pg_stat_activity, not inferred from sleeps.
	runContenders := func(prepare string, contenders ...func() (bool, error)) int {
		t.Helper()
		tx, err := db.Begin()
		require.NoError(t, err)
		defer tx.Rollback()
		_, err = tx.Exec(prepare, id)
		require.NoError(t, err)
		var holder int
		require.NoError(t, tx.QueryRow("SELECT pg_backend_pid()").Scan(&holder))
		type result struct {
			ok  bool
			err error
		}
		results := make(chan result, len(contenders))
		for _, contender := range contenders {
			go func() {
				ok, err := contender()
				results <- result{ok, err}
			}()
		}
		require.Eventually(t, func() bool {
			var n int
			// All contenders use the isolated test DB. A queued waiter may
			// itself block the next waiter on the same tuple.
			err := db.QueryRow("SELECT count(*) FROM pg_stat_activity WHERE datname=current_database() AND pid<>$1 AND cardinality(pg_blocking_pids(pid))>0", holder).Scan(&n)
			return err == nil && n == len(contenders)
		}, 5*time.Second, 10*time.Millisecond)
		require.NoError(t, tx.Commit())
		winners := 0
		for range contenders {
			r := <-results
			require.NoError(t, r.err)
			if r.ok {
				winners++
			}
		}
		return winners
	}
	require.Equal(t, 0, runContenders("UPDATE users SET password='reset' WHERE id=$1", func() (bool, error) {
		return users.MigratePasswordHash(id, "legacy", "new", "")
	}))
	var hash string
	require.NoError(t, db.QueryRow("SELECT password FROM users WHERE id=$1", id).Scan(&hash))
	require.Equal(t, "reset", hash)

	// A profile edit may have read the earlier user state before reaching
	// its UPDATE. It must leave concurrent security writes in place.
	require.Equal(t, 1, runContenders(`UPDATE users SET password='changed', mfasecret='new-secret', mfaactive=true,
		mfausedtimestamps='["11"]', failedattempts=3 WHERE id=$1`, func() (bool, error) {
		userRow.FirstName = "Test"
		_, err := users.Update(rctx, userRow, false)
		return err == nil, err
	}))
	current, err := users.Get(rctx, id)
	require.NoError(t, err)
	require.Equal(t, "changed", current.Password)
	require.True(t, current.MfaActive)
	require.Equal(t, "new-secret", current.MfaSecret)
	require.Equal(t, model.StringArray{"11"}, current.MfaUsedTimestamps)
	require.Equal(t, 3, current.FailedAttempts)
	require.NoError(t, users.UpdateMfaActive(id, false))
	const secret = "JBSWY3DPEHPK3PXP"
	require.NoError(t, users.UpdateMfaSecret(id, secret))
	step := time.Now().Unix() / 30
	code := fmt.Sprintf("%06d", dgoogauth.ComputeCode(secret, step))
	verifier := mfa.New(users)
	activate := func() (bool, error) {
		err := verifier.Activate(secret, id, code)
		if errors.Is(err, mfa.InvalidToken) {
			return false, nil
		}
		return err == nil, err
	}
	require.Equal(t, 1, runContenders("SELECT id FROM users WHERE id=$1 FOR UPDATE", activate, activate))
	user := &model.User{Id: id, MfaSecret: secret, MfaActive: true}
	validate := func(step int64) func() (bool, error) {
		code := fmt.Sprintf("%06d", dgoogauth.ComputeCode(secret, step))
		return func() (bool, error) { return verifier.ValidateToken(user, code) }
	}
	ok, err := validate(step)()
	require.NoError(t, err)
	require.False(t, ok)
	// Use the current and next steps to keep both in-window across a tick.
	require.NoError(t, users.StoreMfaUsedTimestamps(id, []int{int(step) - 10}))
	require.Equal(t, 2, runContenders("SELECT id FROM users WHERE id=$1 FOR UPDATE", validate(step), validate(step+1)))
	ts, err := users.GetMfaUsedTimestamps(id)
	require.NoError(t, err)
	require.ElementsMatch(t, []int{int(step), int(step + 1)}, ts)
	require.NoError(t, users.StoreMfaUsedTimestamps(id, []int{}))
	require.Equal(t, 1, runContenders("SELECT id FROM users WHERE id=$1 FOR UPDATE", validate(step), validate(step)))
	require.NoError(t, users.StoreMfaUsedTimestamps(id, []int{}))
	require.Equal(t, 0, runContenders("UPDATE users SET mfaactive=false WHERE id=$1", validate(step)))
	require.NoError(t, users.UpdateMfaActive(id, true))
	require.Equal(t, 0, runContenders("UPDATE users SET mfasecret='replaced' WHERE id=$1", validate(step)))
}
