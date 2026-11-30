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

func TestSafetyReportRetentionAndAccountDeletion(t *testing.T) {
	ss := openDeletionJobStore(t, deletionJobTestDB(t))
	db := ss.GetMaster().DB()
	st := ss.Safety()
	r := request.TestContext(t)
	user := func() *model.User {
		u, err := ss.User().Save(r, &model.User{Email: model.NewId() + "@example.com", Username: model.NewId()})
		require.NoError(t, err)
		return u
	}
	reporter, target, reviewer := user(), user(), user()
	channel, post := model.NewId(), model.NewId()
	_, err := db.Exec("INSERT INTO posts(id,channelid,userid,message,createat,updateat,deleteat,type) VALUES($1,$2,$3,'source',10,10,0,'')", post, channel, target.Id)
	require.NoError(t, err)
	in := model.SafetyReportInput{PostID: post, ReadChannelID: channel, Reason: "rights", Comment: "reporter words"}
	report, err := st.SaveReport(r, reporter.Id, in)
	require.NoError(t, err)
	_, err = db.Exec("UPDATE safetyreports SET reviewerid=$2,result='operator words',normalizedupdateat=12 WHERE id=$1", report.ID, reviewer.Id)
	require.NoError(t, err)
	// The deletion transaction holds the same exclusive owner lock as Accept.
	freeze, err := db.BeginTxx(t.Context(), nil)
	require.NoError(t, err)
	defer freeze.Rollback()
	_, err = freeze.Exec("SELECT id FROM users WHERE id=$1 FOR UPDATE", target.Id)
	require.NoError(t, err)
	started := make(chan struct{})
	finished := make(chan error, 1)
	go func() {
		close(started)
		_, saveErr := st.SaveReport(r, reviewer.Id, in)
		finished <- saveErr
	}()
	<-started
	select {
	case <-finished:
		t.Fatal("report crossed the target owner lock")
	case <-time.After(30 * time.Millisecond):
	}
	_, err = freeze.Exec("INSERT INTO jobs(id,type,status,data) VALUES($1,'account_deletion','pending',jsonb_build_object('user_id',$2::text))", model.NewId(), target.Id)
	require.NoError(t, err)
	require.NoError(t, freeze.Commit())
	require.ErrorIs(t, <-finished, store.ErrAccountDeletionPending)
	purge := func(id string) {
		tx, err := db.BeginTxx(t.Context(), nil)
		require.NoError(t, err)
		defer tx.Rollback()
		require.NoError(t, purgeSafetyReports(t.Context(), tx, id))
		require.NoError(t, tx.Commit())
	}
	purge(target.Id)
	anonymized, err := st.GetReport(r, reporter.Id, report.ID)
	require.NoError(t, err)
	require.Empty(t, anonymized.TargetID)
	require.Empty(t, anonymized.PostID)
	require.Zero(t, anonymized.ReportedUpdateAt)
	var normalized int64
	require.NoError(t, db.Get(&normalized, "SELECT normalizedupdateat FROM safetyreports WHERE id=$1", report.ID))
	require.Zero(t, normalized)
	require.Equal(t, in.Comment, anonymized.Comment)
	purge(reviewer.Id)
	anonymized, err = st.GetReport(r, reporter.Id, report.ID)
	require.NoError(t, err)
	require.Empty(t, anonymized.ReviewerID)
	require.Empty(t, anonymized.Result)
	require.Equal(t, in.Comment, anonymized.Comment)
	purge(reporter.Id)
	_, err = st.GetReport(r, reporter.Id, report.ID)
	require.True(t, store.IsErrNotFound(err))

	now := model.GetMillis()
	cutoff := now - int64((30*24*time.Hour)/time.Millisecond)
	ids := []string{model.NewId(), model.NewId(), model.NewId(), model.NewId()}
	for i, closed := range []int64{cutoff - 1, cutoff, cutoff + 60000, 0} {
		_, err := db.Exec("INSERT INTO safetyreports(id,reporterid,reason,status,createat,closedat,reportedupdateat) VALUES($1,$2,'other',CASE WHEN $3::bigint=0 THEN 'pending' ELSE 'closed' END,1,$3,1)", ids[i], reporter.Id, closed)
		require.NoError(t, err)
	}
	count, err := st.CleanupReports(r, 1)
	require.NoError(t, err)
	require.EqualValues(t, 1, count)
	count, err = st.CleanupReports(r, 10)
	require.NoError(t, err)
	require.EqualValues(t, 1, count)
	var remain []string
	require.NoError(t, db.Select(&remain, "SELECT id FROM safetyreports"))
	require.ElementsMatch(t, ids[2:], remain)
}

func TestSafetyReportSubmissionLimits(t *testing.T) {
	ss := openDeletionJobStore(t, deletionJobTestDB(t))
	db := ss.GetMaster().DB()
	r := request.TestContext(t)
	reporter, err := ss.User().Save(r, &model.User{Email: model.NewId() + "@example.com", Username: model.NewId()})
	require.NoError(t, err)
	target, err := ss.User().Save(r, &model.User{Email: model.NewId() + "@example.com", Username: model.NewId()})
	require.NoError(t, err)
	channel := model.NewId()
	input := func() model.SafetyReportInput {
		p := model.NewId()
		_, err := db.Exec("INSERT INTO posts(id,channelid,userid,message,createat,updateat,deleteat,type) VALUES($1,$2,$3,'source',10,10,0,'')", p, channel, target.Id)
		require.NoError(t, err)
		return model.SafetyReportInput{PostID: p, ReadChannelID: channel, Reason: "other"}
	}
	duplicate := input()
	start := make(chan struct{})
	type attempt struct {
		report *model.SafetyReport
		err    error
	}
	reports := make(chan attempt, 8)
	for range 8 {
		go func() {
			<-start
			rep, err := ss.Safety().SaveReport(r, reporter.Id, duplicate)
			reports <- attempt{rep, err}
		}()
	}
	close(start)
	var first string
	for range 8 {
		result := <-reports
		require.NoError(t, result.err)
		if first == "" {
			first = result.report.ID
		}
		require.Equal(t, first, result.report.ID)
	}
	for range 4 {
		_, err := ss.Safety().SaveReport(r, reporter.Id, input())
		require.NoError(t, err)
	}
	_, err = ss.Safety().SaveReport(r, reporter.Id, input())
	require.ErrorIs(t, err, store.ErrSafetyRateLimited)
	dup, err := ss.Safety().SaveReport(r, reporter.Id, duplicate)
	require.NoError(t, err)
	require.Equal(t, first, dup.ID)
	for range 3 {
		_, err = db.Exec("UPDATE safetyreports SET createat=" + deletionNow + "-3600000")
		require.NoError(t, err)
		for range 5 {
			_, err := ss.Safety().SaveReport(r, reporter.Id, input())
			require.NoError(t, err)
		}
	}
	_, err = db.Exec("UPDATE safetyreports SET createat=" + deletionNow + "-3600000")
	require.NoError(t, err)
	_, err = ss.Safety().SaveReport(r, reporter.Id, input())
	require.ErrorIs(t, err, store.ErrSafetyRateLimited)
}

func TestSafetyReportPendingHideParticipantReplay(t *testing.T) {
	ss := openDeletionJobStore(t, deletionJobTestDB(t))
	ctx := t.Context()
	tx, err := ss.GetMaster().DB().BeginTxx(ctx, nil)
	require.NoError(t, err)
	defer tx.Rollback()
	reporter, target, reviewer, post, id, token := model.NewId(), model.NewId(), model.NewId(), model.NewId(), model.NewId(), model.NewId()
	_, err = tx.Exec(`INSERT INTO safetyreports (id,reporterid,targetid,reviewerid,postid,reportedupdateat,reason,comment,createat,pendingaction,pendingresult,pendinghide)
		VALUES($1,$2,$3,$4,$5,11,'rights','own words',1,'hide_post','public outcome',jsonb_build_object('Batch',jsonb_build_object('Token',$6::text)))`, id, reporter, target, reviewer, post, token)
	require.NoError(t, err)
	checkpoints := []*model.AccountMetadataPurgeBatch{}
	for _, owner := range []string{reporter, target, reviewer} {
		batch := &model.AccountMetadataPurgeBatch{}
		require.NoError(t, nextSafetyHideCheckpoint(ctx, tx, owner, batch))
		require.Equal(t, token, batch.SafetyHide.Batch.Token)
		require.Equal(t, id, batch.SafetyReportID)
		require.NoError(t, purgeSafetyReports(ctx, tx, owner))
		checkpoints = append(checkpoints, batch)
	}
	var found bool
	require.NoError(t, tx.Get(&found, "SELECT pendinghide IS NOT NULL AND reporterid=$2 AND targetid=$3 AND reviewerid=$4 FROM safetyreports WHERE id=$1", id, reporter, target, reviewer))
	require.True(t, found)
	wrong := &model.AccountMetadataPurgeBatch{SafetyReportID: id, SafetyHideToken: model.NewId()}
	require.Error(t, loadSafetyHideCheckpoint(ctx, tx, wrong))
	require.Error(t, finishSafetyHide(ctx, tx, id, wrong.SafetyHideToken))
	require.NoError(t, finishSafetyHide(ctx, tx, id, checkpoints[1].SafetyHideToken))
	// The reviewer's job sees the earlier acknowledgement. After reporter
	// deletion, a third job can replay the same private checkpoint as well.
	checkpoints[2].SafetyHide = nil
	require.NoError(t, loadSafetyHideCheckpoint(ctx, tx, checkpoints[2]))
	require.Nil(t, checkpoints[2].SafetyHide)
	require.NoError(t, purgeSafetyReports(ctx, tx, reporter))
	checkpoints[0].SafetyHide = nil
	require.NoError(t, loadSafetyHideCheckpoint(ctx, tx, checkpoints[0]))
	require.Nil(t, checkpoints[0].SafetyHide)
}
