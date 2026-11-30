// Copyright (c) 2015-present Mattermost, Inc. All Rights Reserved.
// See LICENSE.txt for license information.

package sqlstore

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/builder-shin/orlu/platform/server/channels/store"
	"github.com/builder-shin/orlu/platform/server/public/model"
	"github.com/builder-shin/orlu/platform/server/public/shared/request"
)

func TestUserBlockFreezeAndAdmission(t *testing.T) {
	ss := openDeletionJobStore(t, deletionJobTestDB(t))
	r := request.TestContext(t)
	db := ss.GetMaster().DB()
	makeUser := func() *model.User {
		u, err := ss.User().Save(r, &model.User{Email: model.NewId() + "@example.com", Username: model.NewId()})
		require.NoError(t, err)
		return u
	}
	a, b := makeUser(), makeUser()
	_, err := db.Exec("UPDATE users SET roles='system_admin' WHERE id=$1", a.Id)
	require.NoError(t, err)
	st := ss.Safety()
	// Block-first is visible to the transaction admitting the next DM.
	require.NoError(t, st.SetUserBlock(r, a.Id, b.Id, true, true, nil))
	_, err = ss.Channel().CreateDirectChannel(r, a, b)
	require.ErrorIs(t, err, store.ErrUserBlock)
	require.NoError(t, st.SetUserBlock(r, a.Id, b.Id, false, false, nil))
	dm, err := ss.Channel().CreateDirectChannel(r, a, b)
	require.NoError(t, err)
	tx, err := db.BeginTxx(t.Context(), nil)
	require.NoError(t, err)
	defer tx.Rollback()
	_, err = tx.Exec("SELECT id FROM channels WHERE id=$1 FOR NO KEY UPDATE", dm.Id)
	require.NoError(t, err)
	block := make(chan error, 1)
	go func() { block <- st.SetUserBlock(r, a.Id, b.Id, true, true, nil) }()
	select {
	case <-block:
		t.Fatal("existing channel writer was not serialized")
	case <-time.After(30 * time.Millisecond):
	}
	require.NoError(t, tx.Commit())
	require.NoError(t, <-block)
	_, err = ss.Post().Save(r, &model.Post{UserId: b.Id, ChannelId: dm.Id, Message: "held"})
	require.ErrorIs(t, err, store.ErrUserBlock)
	freeze, err := db.BeginTxx(t.Context(), nil)
	require.NoError(t, err)
	defer freeze.Rollback()
	_, err = freeze.Exec("SELECT id FROM users WHERE id=$1 FOR UPDATE", b.Id)
	require.NoError(t, err)
	go func() { block <- st.SetUserBlock(r, a.Id, b.Id, true, true, nil) }()
	select {
	case <-block:
		t.Fatal("block crossed account freeze lock")
	case <-time.After(30 * time.Millisecond):
	}
	_, err = freeze.Exec("INSERT INTO jobs(id,type,status,data) VALUES($1,'account_deletion','pending',jsonb_build_object('user_id',$2::text))", model.NewId(), b.Id)
	require.NoError(t, err)
	require.NoError(t, freeze.Commit())
	require.ErrorIs(t, <-block, store.ErrAccountDeletionPending)
	require.NoError(t, st.SetUserBlock(r, a.Id, b.Id, false, false, nil))
	require.ErrorIs(t, st.SetUserBlock(r, b.Id, a.Id, true, false, nil), store.ErrAccountDeletionPending)
}
