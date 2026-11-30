// Copyright (c) 2015-present Mattermost, Inc. All Rights Reserved.
// See LICENSE.txt for license information.

package sqlstore

import (
	"os"
	"strings"
	"testing"
	"time"

	"github.com/lib/pq"
	"github.com/stretchr/testify/require"

	"github.com/builder-shin/orlu/platform/server/channels/store"
	"github.com/builder-shin/orlu/platform/server/public/model"
	"github.com/builder-shin/orlu/platform/server/public/shared/request"
)

func TestDeletionInvitationIssuerAndRecipient(t *testing.T) {
	ss := openDeletionJobStore(t, deletionJobTestDB(t))
	r := request.TestContext(t)
	a, err := ss.User().Save(r, &model.User{Email: model.NewId() + "@example.com"})
	require.NoError(t, err)
	b, err := ss.User().Save(r, &model.User{Email: model.NewId() + "@example.com"})
	require.NoError(t, err)
	require.NoError(t, insertDeletionJob(ss, model.NewId(), model.JobTypeAccountDeletion, a.Id, deletionReceiptHash()))
	for _, kind := range []string{model.TokenTypeTeamInvitation, model.TokenTypeGuestInvitation, model.TokenTypeGuestMagicLinkInvitation} {
		t.Run(kind, func(t *testing.T) {
			invite := func(sender, recipient string) error {
				return ss.Token().Save(model.NewToken(kind, model.MapToJSON(map[string]string{"teamId": model.NewId(), "senderId": sender, "email": recipient})))
			}
			require.ErrorIs(t, invite(a.Id, b.Email), store.ErrAccountDeletionPending)
			require.ErrorIs(t, invite(b.Id, a.Email), store.ErrAccountDeletionPending)
			require.NoError(t, invite(b.Id, "unregistered@example.com"))
		})
	}
}

func TestDeletionGitHubV3Ownership(t *testing.T) {
	ss := openDeletionJobStore(t, deletionJobTestDB(t))
	ctx := t.Context()
	tx, err := ss.GetMaster().DB().BeginTxx(ctx, nil)
	require.NoError(t, err)
	defer tx.Rollback()
	a, b, bot := model.NewId(), model.NewId(), model.NewId()
	_, err = tx.Exec("INSERT INTO bots(userid,ownerid) VALUES($1,$2)", bot, b)
	require.NoError(t, err)
	add := func(key, value string) {
		_, err := tx.Exec("INSERT INTO pluginkeyvaluestore(pluginid,pkey,pvalue) VALUES('github',$1,$2)", key, []byte(value))
		require.NoError(t, err)
	}
	add("mmi_botid", bot)
	add("mm34646_token_reset_done", "done")
	for _, v := range []struct{ uid, nonce string }{{a, "aaaaaaaaaaaaaaa"}, {a, "bbbbbbbbbbbbbbb"}, {b, "ccccccccccccccc"}} {
		add("githuboauthkey_"+v.nonce, model.MapToJSON(map[string]string{"user_id": v.uid, "token": v.nonce}))
	}
	add("_flow-"+a+"-setup", `{"StepName":"oauth","AppState":{}}`)
	require.NoError(t, purgeGitHubMetadata(ctx, tx, a, "old-username"))
	var keys []string
	require.NoError(t, tx.Select(&keys, "SELECT pkey FROM pluginkeyvaluestore WHERE pluginid='github'"))
	require.ElementsMatch(t, []string{"mmi_botid", "mm34646_token_reset_done", "githuboauthkey_ccccccccccccccc"}, keys)
	add("githuboauthkey_aaaaaaaaaaaaaaa", `{"token":"different","user_id":"sensitive-example"}`)
	err = purgeGitHubMetadata(ctx, tx, a, "old-username")
	require.Error(t, err)
	require.NotContains(t, err.Error(), "sensitive-example")
	_, err = tx.Exec("DELETE FROM pluginkeyvaluestore WHERE pkey='githuboauthkey_aaaaaaaaaaaaaaa'")
	require.NoError(t, err)
	add("_flow-"+a+"-setup", model.MapToJSON(map[string]string{}))
	_, err = tx.Exec("UPDATE pluginkeyvaluestore SET pvalue=$1 WHERE pkey=$2", []byte(`{"StepName":"pending","AppState":{"DelegatedFrom":"`+b+`"}}`), "_flow-"+a+"-setup")
	require.NoError(t, err)
	add("_flow-"+b+"-setup", `{"StepName":"wait","AppState":{"DelegatedTo":"old-username","Keep":1}}`)
	require.NoError(t, purgeGitHubMetadata(ctx, tx, a, "old-username"))
	var raw []byte
	require.NoError(t, tx.Get(&raw, "SELECT pvalue FROM pluginkeyvaluestore WHERE pkey=$1", "_flow-"+b+"-setup"))
	require.JSONEq(t, `{"StepName":"wait","AppState":{"Keep":1}}`, string(raw))
	for _, value := range []string{`{"USER_ID":"` + a + `","token":"aaaaaaaaaaaaaaa"}`, `{"user_id":"` + a + `","user_id":"` + b + `","token":"aaaaaaaaaaaaaaa"}`, `{"user_id":"` + a + `","token":"aaaaaaaaaaaaaaa","private_allowed":null}`} {
		add("githuboauthkey_aaaaaaaaaaaaaaa", value)
		require.ErrorIs(t, purgeGitHubMetadata(ctx, tx, a, "old-username"), errUnknownGitHubMetadata)
		_, err = tx.Exec("DELETE FROM pluginkeyvaluestore WHERE pkey='githuboauthkey_aaaaaaaaaaaaaaa'")
		require.NoError(t, err)
	}
}

func TestDeletionMetadataDrainsOwnedRows(t *testing.T) {
	ss := openDeletionJobStore(t, deletionJobTestDB(t))
	ctx := t.Context()
	tx, err := ss.GetMaster().DB().BeginTxx(ctx, nil)
	require.NoError(t, err)
	defer tx.Rollback()
	a, b := model.NewId(), model.NewId()
	_, err = tx.Exec("INSERT INTO preferences(userid,category,name,value) SELECT $1,'test',n::text,'private' FROM generate_series(1,10001) n", a)
	require.NoError(t, err)
	_, err = tx.Exec("INSERT INTO preferences(userid,category,name,value) VALUES($1,'direct_channel_show',$2,'true')", b, a)
	require.NoError(t, err)
	for i := 0; i < 100; i++ {
		changed, err := purgeOwnedMetadata(ctx, tx, a)
		require.NoError(t, err)
		if !changed {
			break
		}
	}
	var count int
	require.NoError(t, tx.Get(&count, "SELECT count(*) FROM preferences WHERE userid=$1", a))
	require.Zero(t, count)
	require.NoError(t, tx.Get(&count, "SELECT count(*) FROM preferences WHERE userid=$1 AND name=$2", b, a))
	require.Equal(t, 1, count)
}

func TestDeletionMetadataFinalizeReplay(t *testing.T) {
	ss := openDeletionJobStore(t, deletionJobTestDB(t))
	r := request.TestContext(t)
	a, err := ss.User().Save(r, &model.User{Email: model.NewId() + "@example.com", Username: model.NewId()})
	require.NoError(t, err)
	db := ss.GetMaster().DB()
	ownedReport, otherReport := model.NewId(), model.NewId()
	_, err = db.Exec("INSERT INTO safetyreports(id,reporterid,targetid,reviewerid,postid,reportedupdateat,reason,comment,result,createat) VALUES($1,$2,'','','',0,'other','delete own','',1),($3,$4,$2,$2,$5,42,'rights','independent words','delete result',1)", ownedReport, a.Id, otherReport, model.NewId(), model.NewId())
	require.NoError(t, err)

	_, err = db.Exec("UPDATE users SET deleteat=1 WHERE id=$1", a.Id)
	require.NoError(t, err)
	id, hash := model.NewId(), deletionReceiptHash()
	require.NoError(t, insertDeletionJob(ss, id, model.JobTypeAccountDeletion, a.Id, hash))
	d := ss.AccountDeletion().(*SqlAccountDeletionStore)
	l, err := d.Claim(r, id, model.NewId(), time.Minute)
	require.NoError(t, err)
	ns := model.AccountFileNamespace{StorageID: strings.Repeat("a", 64)}
	_, err = d.PurgeMetadataBatch(r, l.Lease, ns, "")
	require.Error(t, err)
	_, err = db.Exec(`UPDATE jobs SET data=data||jsonb_build_object('file_storage',$2::text,'file_clean','true','post_clean','true','post_relations_clean','true') WHERE id=$1`, id, ns.StorageID)
	require.NoError(t, err)
	_, err = d.PurgeMetadataBatch(r, l.Lease, ns, "")
	require.Error(t, err, "phase markers without physical evidence cannot be finalized")
	_, err = db.Exec(`INSERT INTO accountdeletionfileitems(jobid,resourceid,slot,objectkey,storageid,done) VALUES($1,$2::text,'profile','users/'||$2::text||'/profile.png',$3,true)`, id, a.Id, ns.StorageID)
	require.NoError(t, err)
	_, err = d.PurgeMetadataBatch(r, l.Lease, ns, "")
	require.Error(t, err, "membership evidence may already be gone from an old job without a bot DM proof")
	_, err = db.Exec("UPDATE jobs SET data=data||jsonb_build_object('bot_dm_checked','true') WHERE id=$1", id)
	require.NoError(t, err)
	// Surviving blockers need a replayable owner-only preference deletion.
	blockOwner := model.NewId()
	_, err = db.Exec("INSERT INTO preferences(userid,category,name,value) VALUES($1,'blocked_user',$2,'true'),($1,'ordinary',$2,'true')", blockOwner, a.Id)
	require.NoError(t, err)
	blockBatch, err := d.PurgeMetadataBatch(r, l.Lease, ns, "")
	require.NoError(t, err)
	require.Equal(t, []string{blockOwner}, blockBatch.BlockOwners)
	repeated, err := d.PurgeMetadataBatch(r, l.Lease, ns, "")
	require.NoError(t, err)
	require.Equal(t, blockBatch, repeated)
	_, err = d.PurgeMetadataBatch(r, l.Lease, ns, blockBatch.Token)
	require.NoError(t, err)
	var surviving int
	require.NoError(t, db.Get(&surviving, "SELECT count(*) FROM preferences WHERE userid=$1 AND name=$2 AND category='ordinary'", blockOwner, a.Id))
	require.Equal(t, 1, surviving)
	// The request stopped after the hide transaction, before any notification.
	// The reporter's existing deletion job must replay it before erasing the report.
	workToken := model.NewId()
	_, err = db.Exec(`UPDATE safetyreports SET pendingaction='hide_post',pendingresult='private operator words',pendinghide=jsonb_build_object('Batch',jsonb_build_object('Token',$2::text)) WHERE id=$1`, ownedReport, workToken)
	require.NoError(t, err)
	work, err := d.PurgeMetadataBatch(r, l.Lease, ns, "")
	require.NoError(t, err)
	require.False(t, work.Final)
	require.Equal(t, ownedReport, work.SafetyReportID)
	require.Equal(t, workToken, work.SafetyHide.Batch.Token)
	var checkpoint string
	require.NoError(t, db.Get(&checkpoint, "SELECT data->>'metadata_batch' FROM jobs WHERE id=$1", id))
	require.NotContains(t, checkpoint, "private operator words")
	require.NotContains(t, checkpoint, "delete own")
	replayed, err := d.PurgeMetadataBatch(r, l.Lease, ns, model.NewId())
	require.NoError(t, err)
	require.Equal(t, work, replayed)
	require.Error(t, d.FinalizeDeletion(r, l.Lease, work.Token))
	_, err = d.PurgeMetadataBatch(r, l.Lease, ns, work.Token)
	require.NoError(t, err)
	var hidden bool
	require.NoError(t, db.Get(&hidden, "SELECT closedat>0 AND outcome='content_hidden' AND result='private operator words' AND pendinghide IS NULL FROM safetyreports WHERE id=$1", ownedReport))
	require.True(t, hidden)
	// An error at COMMIT must roll back the User deletion, inventory
	// removal, and notification checkpoint together.
	_, err = db.Exec(`CREATE FUNCTION fail_metadata_commit() RETURNS trigger LANGUAGE plpgsql AS $$BEGIN RAISE EXCEPTION 'fixture deferred failure'; END$$`)
	require.NoError(t, err)
	_, err = db.Exec(`CREATE CONSTRAINT TRIGGER fail_metadata_commit AFTER DELETE ON users DEFERRABLE INITIALLY DEFERRED FOR EACH ROW EXECUTE FUNCTION fail_metadata_commit()`)
	require.NoError(t, err)
	_, err = d.PurgeMetadataBatch(r, l.Lease, ns, "")
	require.ErrorContains(t, err, "fixture deferred failure")
	var preserved bool
	require.NoError(t, db.Get(&preserved, `SELECT EXISTS(SELECT FROM users WHERE id=$1) AND EXISTS(SELECT FROM accountdeletionfileitems WHERE jobid=$2)
        AND EXISTS(SELECT FROM jobs WHERE id=$2 AND status='in_progress' AND NOT data ? 'metadata_batch')`, a.Id, id))
	require.True(t, preserved)
	_, err = db.Exec("DROP TRIGGER fail_metadata_commit ON users")
	require.NoError(t, err)
	var batch *model.AccountMetadataPurgeBatch
	for i := 0; i < 20; i++ {
		batch, err = d.PurgeMetadataBatch(r, l.Lease, ns, "")
		require.NoError(t, err)
		if batch.Final {
			break
		}
		if batch.Token != "" {
			_, err = d.PurgeMetadataBatch(r, l.Lease, ns, batch.Token)
			require.NoError(t, err)
		}
	}
	require.True(t, batch.Final)
	var safe bool
	require.NoError(t, db.Get(&safe, "SELECT NOT EXISTS(SELECT FROM safetyreports WHERE id=$1) AND EXISTS(SELECT FROM safetyreports WHERE id=$2 AND targetid='' AND postid='' AND reviewerid='' AND result='' AND reportedupdateat=0 AND comment='independent words')", ownedReport, otherReport))
	require.True(t, safe)
	require.NotEmpty(t, batch.Token)
	var n int
	require.NoError(t, db.Get(&n, "SELECT count(*) FROM users WHERE id=$1", a.Id))
	require.Zero(t, n)
	status, err := d.LookupReceipt(r, hash)
	require.NoError(t, err)
	require.Equal(t, model.AccountDeletionProcessing, status.Status)
	_, err = db.Exec(`UPDATE jobs SET data=data||'{"lease_until":"0"}'::jsonb WHERE id=$1`, id)
	require.NoError(t, err)
	next, err := d.Claim(r, id, model.NewId(), time.Minute)
	require.NoError(t, err)
	replay, err := d.PurgeMetadataBatch(r, next.Lease, ns, "")
	require.NoError(t, err)
	require.Equal(t, batch, replay)
	require.Error(t, d.FinalizeDeletion(r, l.Lease, batch.Token))
	_, err = db.Exec("UPDATE jobs SET data=data-'bot_dm_checked' WHERE id=$1", id)
	require.NoError(t, err)
	require.Error(t, d.FinalizeDeletion(r, next.Lease, batch.Token))
	_, err = db.Exec("UPDATE jobs SET data=data||jsonb_build_object('bot_dm_checked','true') WHERE id=$1", id)
	require.NoError(t, err)
	lateHook := model.NewId()
	_, err = db.Exec("INSERT INTO outgoingwebhooks(id,creatorid,deleteat) VALUES($1,$2,1)", lateHook, a.Id)
	require.NoError(t, err)
	require.Error(t, d.FinalizeDeletion(r, next.Lease, batch.Token))
	_, err = db.Exec("DELETE FROM outgoingwebhooks WHERE id=$1", lateHook)
	require.NoError(t, err)
	require.Error(t, d.FinalizeDeletion(r, next.Lease, batch.Token), "finalization requires current independent evidence")
	ss.verifiedDeletionNamespaceFn = func() (*model.AccountFileNamespace, error) { return &ns, nil }
	_, err = db.Exec("UPDATE jobs SET data=data||jsonb_build_object('accepted_storage',$2::text,'accepted_prefix','wrong') WHERE id=$1", id, ns.StorageID)
	require.NoError(t, err)
	require.Error(t, d.FinalizeDeletion(r, next.Lease, batch.Token), "a different namespace cannot finalize")
	_, err = db.Exec("UPDATE jobs SET data=data||jsonb_build_object('accepted_prefix',$2::text) WHERE id=$1", id, ns.Prefix)
	require.NoError(t, err)
	_, err = db.Exec("UPDATE safetyreports SET reviewerid=$2 WHERE id=$1", otherReport, a.Id)
	require.NoError(t, err)
	require.Error(t, d.FinalizeDeletion(r, next.Lease, batch.Token), "a remaining report identity cannot be acknowledged")
	_, err = db.Exec("UPDATE safetyreports SET reviewerid='' WHERE id=$1", otherReport)
	require.NoError(t, err)
	_, err = db.Exec("INSERT INTO preferences(userid,category,name,value) VALUES($1,'blocked_user',$2,'true')", blockOwner, a.Id)
	require.NoError(t, err)
	require.Error(t, d.FinalizeDeletion(r, next.Lease, batch.Token))
	_, err = db.Exec("DELETE FROM preferences WHERE userid=$1 AND category='blocked_user'", blockOwner)
	require.NoError(t, err)
	require.NoError(t, d.FinalizeDeletion(r, next.Lease, batch.Token))
	status, err = d.LookupReceipt(r, hash)
	require.NoError(t, err)
	require.Equal(t, model.AccountDeletionCompleted, status.Status)
	var receiptOnly bool
	require.NoError(t, db.Get(&receiptOnly, "SELECT data=jsonb_build_object('receipt_hash',$2::text,'requested_at','777') FROM jobs WHERE id=$1", id, hash))
	require.True(t, receiptOnly)
	newUser, err := ss.User().Save(r, &model.User{Email: a.Email, Username: a.Username})
	require.NoError(t, err)
	require.NotEqual(t, a.Id, newUser.Id)
	nExpired, err := d.PruneExpiredReceipts(r)
	require.NoError(t, err)
	require.Zero(t, nExpired)
	_, err = db.Exec("UPDATE jobs SET lastactivityat=1 WHERE id=$1", id)
	require.NoError(t, err)
	nExpired, err = d.PruneExpiredReceipts(r)
	require.NoError(t, err)
	require.EqualValues(t, 1, nExpired)
	_, err = d.LookupReceipt(r, hash)
	require.True(t, store.IsErrNotFound(err))
}

func TestDeletionPreservesOtherInvitation(t *testing.T) {
	ss := openDeletionJobStore(t, deletionJobTestDB(t))
	ctx := t.Context()
	tx, err := ss.GetMaster().DB().BeginTxx(ctx, nil)
	require.NoError(t, err)
	defer tx.Rollback()
	a := &model.User{Id: model.NewId(), Email: "a@example.org"}
	b := model.NewId()
	token := model.NewToken(model.TokenTypeGuestInvitation, model.MapToJSON(map[string]string{"email": "b@example.org", "senderId": a.Id, "teamId": b, "channels": model.NewId(), "guest": "true"}))
	_, err = tx.Exec("INSERT INTO tokens(token,type,extra,createat) VALUES($1,$2,$3,$4)", token.Token, token.Type, token.Extra, token.CreateAt)
	require.NoError(t, err)
	require.NoError(t, purgeRemainingInvitations(ctx, tx, a))
	var extra string
	require.NoError(t, tx.Get(&extra, "SELECT extra FROM tokens WHERE token=$1", token.Token))
	slots := model.MapFromJSON(strings.NewReader(extra))
	require.Equal(t, "b@example.org", slots["email"])
	require.Equal(t, b, slots["teamId"])
	require.Empty(t, slots["senderId"])
	require.Empty(t, slots["channels"])
}

func TestDeletionRemovesOnlyTypedFileMetadata(t *testing.T) {
	ss := openDeletionJobStore(t, deletionJobTestDB(t))
	ctx := t.Context()
	tx, err := ss.GetMaster().DB().BeginTxx(ctx, nil)
	require.NoError(t, err)
	defer tx.Rollback()
	a, b, job, owned, other := model.NewId(), model.NewId(), model.NewId(), model.NewId(), model.NewId()
	for _, slot := range []struct{ id, kind string }{{owned, "original"}, {a, "profile"}, {other, "posted"}} {
		_, err = tx.Exec("INSERT INTO accountdeletionfileitems(jobid,resourceid,slot,storageid,objectkey,done) VALUES($1,$2::text,$3,'fixture',$2::text,true)", job, slot.id, slot.kind)
		require.NoError(t, err)
		_, err = tx.Exec("INSERT INTO sharedchannelattachments(id,fileid,remoteid) VALUES($1,$2,$3)", model.NewId(), slot.id, b)
		require.NoError(t, err)
	}
	require.NoError(t, purgeFileMetadata(ctx, tx, a, job))
	var remaining []string
	require.NoError(t, tx.Select(&remaining, "SELECT fileid FROM sharedchannelattachments"))
	require.ElementsMatch(t, []string{a, other}, remaining)
}

func TestDeletionPreservesSharedPropertyDefinitions(t *testing.T) {
	ss := openDeletionJobStore(t, deletionJobTestDB(t))
	tx, err := ss.GetMaster().DB().BeginTxx(t.Context(), nil)
	require.NoError(t, err)
	defer tx.Rollback()
	a, b, admin, g := model.NewId(), model.NewId(), model.NewId(), model.NewId()
	_, err = tx.Exec("INSERT INTO propertygroups(id,name) VALUES($1,'fixture')", g)
	require.NoError(t, err)
	multi, text, person, entity := model.NewId(), model.NewId(), model.NewId(), model.NewId()
	for _, f := range []struct{ id, kind, target, targetid string }{{multi, "multiuser", "system", ""}, {text, "text", "channel", entity}, {person, "text", "user", a}} {
		_, err = tx.Exec(`INSERT INTO propertyfields(id,name,type,targettype,targetid,objecttype,groupid,createdby,attrs,createat,updateat,deleteat)
             VALUES($1,$1,$2,$3,$4,'post',$5,$6::text,jsonb_build_object('owners',jsonb_build_array(jsonb_build_object('type','user','id',$6::text,'scopes',jsonb_build_array('edit')))),1,1,0)`, f.id, f.kind, f.target, f.targetid, g, a)
		require.NoError(t, err)
	}
	for _, v := range []struct{ f, raw string }{{multi, `["` + b + `","` + a + `"]`}, {text, `"` + a + `"`}, {person, `"owned"`}} {
		_, err = tx.Exec("INSERT INTO propertyvalues(id,fieldid,groupid,targettype,targetid,value,createat,updateat,deleteat) VALUES($1,$2,$3,'post',$4,$5,1,1,0)", model.NewId(), v.f, g, entity, v.raw)
		require.NoError(t, err)
	}
	require.NoError(t, purgePropertyMetadata(t.Context(), tx, a, admin))
	var out string
	require.NoError(t, tx.Get(&out, "SELECT value::text FROM propertyvalues WHERE fieldid=$1", multi))
	require.JSONEq(t, `["`+b+`"]`, out)
	require.NoError(t, tx.Get(&out, "SELECT value::text FROM propertyvalues WHERE fieldid=$1", text))
	require.JSONEq(t, `"`+a+`"`, out)
	var n int
	require.NoError(t, tx.Get(&n, "SELECT count(*) FROM propertyfields WHERE id=$1 OR (createdby IS NOT NULL AND id=ANY($2))", person, pq.Array([]string{multi, text})))
	require.Zero(t, n)
	require.NoError(t, tx.Get(&out, "SELECT attrs->'owners'->0->>'id' FROM propertyfields WHERE id=$1", multi))
	require.Equal(t, admin, out)
}

func TestHandedOffWebhookMigrationDowngrade(t *testing.T) {
	ss := openDeletionJobStore(t, deletionJobTestDB(t))
	db := ss.GetMaster().DB()
	down, err := os.ReadFile("../../db/migrations/postgres/000252_restrict_handed_off_webhooks.down.sql")
	require.NoError(t, err)
	id := model.NewId()
	_, err = db.Exec("INSERT INTO incomingwebhooks(id,custodyrestricted) VALUES($1,true)", id)
	require.NoError(t, err)
	_, err = db.Exec(string(down))
	require.ErrorContains(t, err, "handed-off incoming webhooks require restricted execution")
	var restricted bool
	require.NoError(t, db.Get(&restricted, "SELECT custodyrestricted FROM incomingwebhooks WHERE id=$1", id))
	require.True(t, restricted)
	_, err = db.Exec("DELETE FROM incomingwebhooks WHERE id=$1", id)
	require.NoError(t, err)
	tx, err := db.Begin()
	require.NoError(t, err)
	defer tx.Rollback()
	_, err = tx.Exec(string(down))
	require.NoError(t, err)
}

func TestDeletionHoldsOnlyUnclassifiedBotDMs(t *testing.T) {
	ss := openDeletionJobStore(t, deletionJobTestDB(t))
	r := request.TestContext(t)
	a, err := ss.User().Save(r, &model.User{Username: model.NewId(), Email: model.NewId() + "@example.org"})
	require.NoError(t, err)
	db := ss.GetMaster().DB()
	run := func(query string, args ...any) {
		_, err := db.Exec(query, args...)
		require.NoError(t, err)
	}
	dm, bot, human, post, file, id := model.NewId(), model.NewId(), model.NewId(), model.NewId(), model.NewId(), model.NewId()
	run("UPDATE users SET deleteat=1 WHERE id=$1", a.Id)
	run("INSERT INTO bots(userid,ownerid) VALUES($1,$2)", bot, human)
	run("INSERT INTO channels(id,type,name) VALUES($1,'D',$2)", dm, model.GetDMNameFromIds(a.Id, bot))
	run("INSERT INTO channelmembers(channelid,userid) VALUES($1,$2),($1,$3)", dm, a.Id, bot)
	run("INSERT INTO posts(id,userid,channelid) VALUES($1,$2,$3)", post, bot, dm)
	require.NoError(t, insertDeletionJob(ss, id, model.JobTypeAccountDeletion, a.Id, deletionReceiptHash()))
	d := ss.AccountDeletion()
	claim, err := d.Claim(r, id, model.NewId(), time.Minute)
	require.NoError(t, err)
	ns := model.AccountFileNamespace{StorageID: strings.Repeat("a", 64)}
	prepare := func() error {
		_, err := d.PrepareFilePurge(r, claim.Lease, ns, ns)
		return err
	}
	require.ErrorIs(t, prepare(), store.ErrAccountDeletionConflict)
	var count int
	require.NoError(t, db.Get(&count, "SELECT count(*) FROM accountdeletionfileitems WHERE jobid=$1", id))
	require.Zero(t, count)
	run("UPDATE posts SET userid=$1 WHERE id=$2", a.Id, post)
	journal := model.NewId()
	run("INSERT INTO accountfilewrites(id,ownerid,fileid,storageid,state,channelid) VALUES($1,$2,$3,$4,'reserved',$5)", journal, bot, model.NewId(), ns.StorageID, dm)
	require.ErrorIs(t, prepare(), store.ErrAccountDeletionConflict)
	run("DELETE FROM accountfilewrites WHERE id=$1", journal)

	run("INSERT INTO fileinfo(id,creatorid,postid) VALUES($1,$2,$3)", file, bot, post)
	require.ErrorIs(t, prepare(), store.ErrAccountDeletionConflict)
	run("UPDATE fileinfo SET postid='',channelid='' WHERE id=$1", file)
	run("UPDATE posts SET fileids=$1 WHERE id=$2", `["`+file+`"]`, post)
	require.ErrorIs(t, prepare(), store.ErrAccountDeletionConflict)
	run("INSERT INTO channelmembers(channelid,userid) VALUES($1,$2)", dm, human)
	ownHook, otherHook := model.NewId(), model.NewId()
	run("INSERT INTO outgoingwebhooks(id,creatorid,deleteat) VALUES($1,$2,0),($3,$4,0)", ownHook, a.Id, otherHook, human)
	require.ErrorIs(t, prepare(), store.ErrAccountDeletionConflict)
	run("UPDATE outgoingwebhooks SET deleteat=1 WHERE id=$1", ownHook)
	require.NoError(t, prepare())
	var checked bool
	require.NoError(t, db.Get(&checked, "SELECT data->>'bot_dm_checked'='true' FROM jobs WHERE id=$1", id))
	require.True(t, checked)
	run("UPDATE jobs SET data=data-'bot_dm_checked' WHERE id=$1", id)
	require.ErrorIs(t, prepare(), store.ErrAccountDeletionConflict)
}

func TestDeletionUnclassifiedRecapPreservesSource(t *testing.T) {
	ss := openDeletionJobStore(t, deletionJobTestDB(t))
	ctx := t.Context()
	tx, err := ss.GetMaster().DB().BeginTxx(ctx, nil)
	require.NoError(t, err)
	defer tx.Rollback()
	a, b, post, channel, recap := model.NewId(), model.NewId(), model.NewId(), model.NewId(), model.NewId()
	_, err = tx.Exec("INSERT INTO posts(id,userid,channelid) VALUES($1,$2,$3)", post, a, channel)
	require.NoError(t, err)
	_, err = tx.Exec("INSERT INTO recaps(id,userid,title,createat,updateat,deleteat,totalmessagecount,status) VALUES($1,$2,'snapshot',1,1,0,1,'completed')", recap, b)
	require.NoError(t, err)
	_, err = tx.Exec("INSERT INTO recapchannels(id,recapid,channelid,channelname,createat,sourcepostids) VALUES($1,$2,$3,'fixture',1,'unknown historical encoding')", model.NewId(), recap, channel)
	require.NoError(t, err)
	require.ErrorIs(t, purgePostRelations(ctx, tx, a, model.NewId(), "import", &model.AccountPostPurgeBatch{}), store.ErrAccountDeletionConflict)
	var preserved bool
	require.NoError(t, tx.Get(&preserved, "SELECT EXISTS(SELECT FROM posts WHERE id=$1 AND userid=$2)", post, a))
	require.True(t, preserved)
}

func TestDeletionGroupMembershipAndTitles(t *testing.T) {
	ss := openDeletionJobStore(t, deletionJobTestDB(t))
	ctx := t.Context()
	tx, err := ss.GetMaster().DB().BeginTxx(ctx, nil)
	require.NoError(t, err)
	defer tx.Rollback()
	a, b, c := &model.User{Id: model.NewId(), Username: "first"}, &model.User{Id: model.NewId(), Username: "second"}, &model.User{Id: model.NewId(), Username: "third"}
	for _, u := range []*model.User{a, b, c} {
		_, err = tx.Exec("INSERT INTO users(id,username) VALUES($1,$2)", u.Id, u.Username)
		require.NoError(t, err)
	}
	auto, custom := model.NewId(), model.NewId()
	for _, v := range []struct{ id, title string }{{auto, model.GetGroupDisplayNameFromUsers([]*model.User{a, b, c}, true)}, {custom, "Project updates"}} {
		_, err = tx.Exec("INSERT INTO channels(id,type,displayname) VALUES($1,'G',$2)", v.id, v.title)
		require.NoError(t, err)
		_, err = tx.Exec("INSERT INTO channelmembers(channelid,userid) VALUES($1,$2),($1,$3),($1,$4)", v.id, a.Id, b.Id, c.Id)
		require.NoError(t, err)
	}
	batch := &model.AccountMetadataPurgeBatch{}
	require.NoError(t, purgeMembershipChannels(ctx, tx, a, batch))
	require.ElementsMatch(t, []string{auto, custom}, batch.Channels)
	var title string
	require.NoError(t, tx.Get(&title, "SELECT displayname FROM channels WHERE id=$1", auto))
	require.Equal(t, model.GetGroupDisplayNameFromUsers([]*model.User{b, c}, true), title)
	require.NoError(t, tx.Get(&title, "SELECT displayname FROM channels WHERE id=$1", custom))
	require.Equal(t, "Project updates", title)
	var remaining []string
	require.NoError(t, tx.Select(&remaining, "SELECT userid FROM channelmembers WHERE channelid=$1", auto))
	require.ElementsMatch(t, []string{b.Id, c.Id}, remaining)
}
