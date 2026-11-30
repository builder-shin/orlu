// Copyright (c) 2015-present Mattermost, Inc.
// See LICENSE.txt for license information.

package sqlstore

import (
	"os"
	"testing"

	"github.com/builder-shin/orlu/platform/server/public/model"
	"github.com/lib/pq"
	"github.com/stretchr/testify/require"
)

func TestAccountFilePurgeMigration(t *testing.T) {
	ss := openDeletionJobStore(t, deletionJobTestDB(t))
	up, err := os.ReadFile("../../db/migrations/postgres/000251_record_account_file_purge.up.sql")
	require.NoError(t, err)
	down, err := os.ReadFile("../../db/migrations/postgres/000251_record_account_file_purge.down.sql")
	require.NoError(t, err)
	tx, err := ss.GetMaster().DB().BeginTxx(t.Context(), nil)
	require.NoError(t, err)
	t.Cleanup(func() { _ = tx.Rollback() })
	id := model.NewId()
	_, err = tx.Exec("INSERT INTO accountdeletionfileitems(jobid,resourceid,slot,objectkey,storageid) VALUES($1,$1,'original','test','fixture')", id)
	require.NoError(t, err)
	_, err = tx.Exec("SAVEPOINT guarded")
	require.NoError(t, err)
	_, err = tx.Exec(string(down))
	var pg *pq.Error
	require.ErrorAs(t, err, &pg)
	require.Equal(t, "P0001", string(pg.Code))
	_, err = tx.Exec("ROLLBACK TO SAVEPOINT guarded")
	require.NoError(t, err)
	_, err = tx.Exec("DELETE FROM accountdeletionfileitems WHERE jobid=$1", id)
	require.NoError(t, err)
	_, err = tx.Exec(string(down))
	require.NoError(t, err)
	var gone bool
	require.NoError(t, tx.Get(&gone, "SELECT to_regclass('accountdeletionfileitems') IS NULL AND to_regprocedure('account_file_key(text)') IS NULL AND NOT EXISTS(SELECT FROM pg_attribute WHERE attrelid='fileinfo'::regclass AND attname='storageid' AND NOT attisdropped)"))
	require.True(t, gone)
	op, source, owner := model.NewId(), model.NewId(), model.NewId()
	_, err = tx.Exec("INSERT INTO accountfilewrites(id,fileid,ownerid,storageid,state,purpose,sourceownerid,actorid) VALUES($1,$1,$2,'fixture','discarding','archive-profile',$3,$3)", op, owner, source)
	require.NoError(t, err)
	ambiguous, report := model.NewId(), model.NewId()
	_, err = tx.Exec("INSERT INTO accountfilewrites(id,fileid,ownerid,storageid,state,purpose,reportpart) VALUES($1,$1,$3,'fixture','discarding','profile',NULL),($2,$2,$3,'fixture','discarding','report',1)", ambiguous, report, owner)
	require.NoError(t, err)
	_, err = tx.Exec(string(up))
	require.NoError(t, err)
	var normalized string
	require.NoError(t, tx.Get(&normalized, "SELECT account_file_key('./old/part/../file')"))
	require.Equal(t, "old/file", normalized)
	var reachable bool
	require.NoError(t, tx.Get(&reachable, "SELECT EXISTS(SELECT FROM accountfilewrites WHERE id=$1 AND sourceownerid=$2 AND actorid=$2 AND NOT previouslylinked)", op, source))
	require.True(t, reachable, "unpublished archive must remain bound to its source")
	require.NoError(t, tx.Get(&reachable, "SELECT EXISTS(SELECT FROM accountlegacyuploadpaths WHERE storageid='fixture' AND objectkey='managed-files/'||$1 AND ownerid=$2)", ambiguous, owner))
	require.True(t, reachable)
	require.NoError(t, tx.Get(&reachable, "SELECT previouslylinked FROM accountfilewrites WHERE id=$1", report))
	require.True(t, reachable)
	// Namespace-relative identities must agree with the actual backend join.
	for _, spelling := range []string{"x", "./x", "/x", "../files/x"} {
		require.NoError(t, tx.Get(&normalized, "SELECT account_file_key($1, 'files')", spelling))
		require.Equal(t, "x", normalized)
	}
	for _, spelling := range []string{"x", "/x"} {
		require.NoError(t, tx.Get(&normalized, "SELECT account_file_key($1, '.')", spelling))
		require.Equal(t, "x", normalized)
	}
	var escaped bool
	require.NoError(t, tx.Get(&escaped, "SELECT account_file_key('../elsewhere/x', 'files') IS NULL"))
	require.True(t, escaped)

}
