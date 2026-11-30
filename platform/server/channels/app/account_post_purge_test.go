// Copyright (c) 2015-present Mattermost, Inc. All Rights Reserved.
// See LICENSE.txt for license information.

package app

import (
	"context"
	"encoding/json"
	"fmt"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/builder-shin/orlu/platform/server/channels/store"
	"github.com/builder-shin/orlu/platform/server/channels/store/sqlstore"
	"github.com/builder-shin/orlu/platform/server/channels/store/storetest"
	"github.com/builder-shin/orlu/platform/server/public/model"
	"github.com/builder-shin/orlu/platform/server/public/shared/mlog"
)

func TestAccountPostPurgeRejectsRetiredTargets(t *testing.T) {
	th := Setup(t).InitBasic(t)
	post := th.CreatePost(t, th.BasicChannel)
	_, err := th.SQLStore.GetMaster().Exec("UPDATE posts SET deleteat=1 WHERE id=$1", post.Id)
	require.NoError(t, err)
	actor := th.BasicUser2.Id
	st := th.Server.Store()
	t.Run("reaction", func(t *testing.T) {
		_, err := st.Reaction().Save(&model.Reaction{PostId: post.Id, UserId: actor, EmojiName: "smile", ChannelId: post.ChannelId})
		require.Error(t, err)
	})
	t.Run("acknowledgement", func(t *testing.T) {
		_, err := st.PostAcknowledgement().SaveWithModel(&model.PostAcknowledgement{PostId: post.Id, UserId: actor, ChannelId: post.ChannelId})
		require.Error(t, err)
	})
	t.Run("receipt", func(t *testing.T) {
		_, err := st.ReadReceipt().Save(th.Context, &model.ReadReceipt{PostID: post.Id, UserID: actor})
		require.Error(t, err)
	})
	t.Run("reminder", func(t *testing.T) {
		err := st.Post().SetPostReminder(&model.PostReminder{PostId: post.Id, UserId: actor, TargetTime: model.GetMillis()})
		require.Error(t, err)
	})
}

func TestAccountPostPurgePreservesOtherAuthors(t *testing.T) {
	th, backend := setupManagedUpload(t)
	a, _, proof := deletionProof(t, th)
	st := th.Server.Store()
	b := th.BasicUser2
	save := func(user, root, msg string) *model.Post {
		p, err := st.Post().Save(th.Context, &model.Post{UserId: user, ChannelId: th.BasicChannel.Id, RootId: root, Message: msg})
		require.NoError(t, err)
		return p
	}
	root := save(a.Id, "", "private first version")
	updated := root.Clone()
	updated.Message = "private second version"
	_, err := st.Post().Update(th.Context, updated, root)
	require.NoError(t, err)
	reply := save(b.Id, root.Id, "independent reply quoting private first version")
	other := save(b.Id, "", "independent parent")
	gone := save(a.Id, other.Id, "private answer")
	_, err = st.Reaction().Save(&model.Reaction{PostId: root.Id, UserId: b.Id, EmojiName: "smile", ChannelId: root.ChannelId})
	require.NoError(t, err)
	_, err = st.Reaction().Save(&model.Reaction{PostId: other.Id, UserId: a.Id, EmojiName: "smile", ChannelId: other.ChannelId})
	require.NoError(t, err)
	cached, err := st.Reaction().GetForPost(other.Id, true)
	require.NoError(t, err)
	require.Len(t, cached, 1)
	_, ae := th.App.AddUserToChannel(th.Context, b, th.BasicChannel, false)
	require.Nil(t, ae)
	_, err = st.Thread().MaintainMembership(b.Id, root.Id, store.ThreadMembershipOpts{Following: true, UpdateFollowing: true})
	require.NoError(t, err)
	events, closeWS := connectFakeWebSocket(t, th, b.Id, "", []model.WebsocketEventType{model.WebsocketEventPostEdited, model.WebsocketEventPostDeleted, model.WebsocketEventThreadUpdated})
	defer closeWS()
	job, err := th.App.acceptAccountDeletion(th.Context, proof, strings.Repeat("6", 64))
	require.NoError(t, err)
	claim, err := st.AccountDeletion().Claim(th.Context, job.Lease.JobID, model.NewId(), time.Minute)
	require.NoError(t, err)
	ns := fileFixtureNamespace(t, backend)
	for done := false; !done; {
		done, err = th.App.purgeAccountFiles(th.Context, claim.Lease, ns)
		require.NoError(t, err)
	}
	for done := false; !done; {
		done, err = th.App.purgeAccountPosts(th.Context, claim.Lease, ns)
		require.NoError(t, err)
	}
	db := th.SQLStore.GetMaster()
	var count int
	require.NoError(t, db.Get(&count, "SELECT count(*) FROM posts WHERE userid=$1 OR originalid=$2", a.Id, root.Id))
	require.Zero(t, count, "owner's canonical and edit rows")
	anchor, err := st.Post().GetSingle(th.Context, root.Id, false)
	require.NoError(t, err)
	require.Equal(t, root.CreateAt, anchor.CreateAt)
	require.Equal(t, "account_deleted_root", anchor.Type)
	require.Empty(t, anchor.UserId)
	require.Empty(t, anchor.Message)
	require.Empty(t, anchor.GetProps())
	require.Empty(t, anchor.FileIds)
	require.False(t, anchor.HasReactions)
	for _, p := range []*model.Post{other, reply} {
		actual, err := st.Post().GetSingle(th.Context, p.Id, false)
		require.NoError(t, err)
		require.Equal(t, p.Message, actual.Message)
		require.Equal(t, p.RootId, actual.RootId)
		require.False(t, actual.HasReactions)
	}
	_, err = st.Post().GetSingle(th.Context, gone.Id, true)
	require.Error(t, err)
	require.NoError(t, db.Get(&count, "SELECT count(*) FROM reactions WHERE postid=$1 OR userid=$2", root.Id, a.Id))
	require.Zero(t, count)
	cached, err = st.Reaction().GetForPost(other.Id, true)
	require.NoError(t, err)
	require.Empty(t, cached)
	got := map[string]bool{}
	for len(got) < 4 {
		select {
		case e := <-events:
			var post model.Post
			if raw, ok := e.GetData()["post"].(string); ok {
				require.NoError(t, json.Unmarshal([]byte(raw), &post))
				require.NotContains(t, raw, "private second version")
				switch post.Id {
				case root.Id:
					require.NotNil(t, post.Metadata)
					require.Empty(t, post.UserId)
					require.Empty(t, post.Message)
					got["anchor"] = true
				case gone.Id:
					require.Empty(t, post.Message)
					require.Empty(t, post.UserId)
					got["delete"] = true
				case other.Id:
					require.Equal(t, other.Message, post.Message)
					require.NotNil(t, post.Metadata)
					got["refresh"] = true
				}
			}
			if raw, ok := e.GetData()["thread"].(string); ok {
				var thread model.ThreadResponse
				require.NoError(t, json.Unmarshal([]byte(raw), &thread))
				if thread.PostId == root.Id {
					require.Equal(t, int64(1), thread.ReplyCount)
					require.NotNil(t, thread.Post.Metadata)
					require.Empty(t, thread.Post.UserId)
					got["thread"] = true
				}
			}
		case <-time.After(3 * time.Second):
			t.Fatalf("missing websocket updates, received %v", got)
		}
	}

}

func TestAccountPostPurgeFilesAndLateLinks(t *testing.T) {
	th, b := setupManagedUpload(t)
	a, _, proof := deletionProof(t, th)
	st := th.Server.Store()
	bUser := th.BasicUser2.Id
	// Client-selected B FI ID equals A profile ResourceId. Its bytes and
	// relations survive even though F2 contains a completed row for this ID.
	var ids []string
	aFolder, bFolder := model.NewId(), model.NewId()
	aName := "/" + th.BasicChannel.Id + "/" + a.Id + "/" + aFolder + "/owner.txt"
	bName := "/" + th.BasicChannel.Id + "/" + bUser + "/" + bFolder + "/copy.txt"
	for _, f := range []*model.FileInfo{
		{Id: model.NewId(), CreatorId: a.Id, Name: "owner.txt", Size: 3},
		{Id: a.Id, CreatorId: bUser, Name: "copy.txt", Size: 3},
	} {
		f.Path = "fixture/" + f.Id
		if f.CreatorId == a.Id {
			f.Path = "teams/" + th.BasicTeam.Id + "/channels/" + th.BasicChannel.Id + "/users/" + a.Id + "/" + aFolder + "/owner.txt"
		}
		_, err := st.FileInfo().Save(th.Context, f)
		require.NoError(t, err)
		_, err = b.WriteFile(strings.NewReader("abc"), f.Path)
		require.NoError(t, err)
		t.Cleanup(func() { require.NoError(t, b.RemoveFile(f.Path)) })
		ids = append(ids, f.Id)
	}
	draft, err := st.Draft().Upsert(&model.Draft{ChannelId: th.BasicChannel.Id, UserId: bUser, Message: "B draft", FileIds: slices.Clone(ids)})
	require.NoError(t, err)
	scheduled, err := st.ScheduledPost().CreateScheduledPost(th.Context, &model.ScheduledPost{Draft: model.Draft{ChannelId: draft.ChannelId, UserId: draft.UserId, Message: draft.Message, FileIds: slices.Clone(draft.FileIds)}, ScheduledAt: model.GetMillis() + 600000})
	require.NoError(t, err)
	bookmark := model.NewId()
	keeper := model.NewId()
	for i, bookmarkID := range []string{bookmark, keeper} {
		_, err = th.SQLStore.GetMaster().Exec(`INSERT INTO channelbookmarks(id,channelid,ownerid,type,fileinfoid,displayname) VALUES($1,$2,$3,'file',$4,'shared name')`, bookmarkID, th.BasicChannel.Id, bUser, ids[i])
		require.NoError(t, err)
	}
	post, err := st.Post().Save(th.Context, &model.Post{ChannelId: th.BasicChannel.Id, UserId: bUser, FileIds: slices.Clone(ids), Filenames: []string{bName, aName}, Message: "keep"})
	require.NoError(t, err)
	var edits []*model.Post
	for _, mode := range []string{"app edit", "overwrite"} {
		p, err := st.Post().Save(th.Context, &model.Post{UserId: bUser, ChannelId: th.BasicChannel.Id, Message: mode, FileIds: model.StringArray{ids[1]}, Filenames: model.StringArray{bName, aName}})
		require.NoError(t, err)
		edits = append(edits, p)
	}
	job, err := th.App.acceptAccountDeletion(th.Context, proof, strings.Repeat("5", 64))
	require.NoError(t, err)
	claim, err := st.AccountDeletion().Claim(th.Context, job.Lease.JobID, model.NewId(), time.Minute)
	require.NoError(t, err)
	ns := fileFixtureNamespace(t, b)
	for done := false; !done; {
		done, err = th.App.purgeAccountFiles(th.Context, claim.Lease, ns)
		require.NoError(t, err)
	}
	// Each writer has read its original snapshot when it waits on B's user
	// row. The purge can finish against A while both normal editors wait.
	db := st.GetInternalMasterDB()
	gate, err := db.Begin()
	require.NoError(t, err)
	defer gate.Rollback()
	var holder int
	require.NoError(t, gate.QueryRow("SELECT pg_backend_pid() FROM users WHERE id=$1 FOR UPDATE", bUser).Scan(&holder))
	results := make(chan error, len(edits))
	for n, p := range edits {
		edit := p.Clone()
		edit.Message += " committed"
		go func() {
			if n == 0 {
				_, _, ae := th.App.UpdatePost(th.Context.WithSession(&model.Session{UserId: bUser}), edit, &model.UpdatePostOptions{SafeUpdate: true})
				if ae != nil {
					results <- ae
					return
				}
				results <- nil
			} else {
				_, _, err := st.Post().OverwriteMultiple(th.Context, []*model.Post{edit})
				results <- err
			}
		}()
	}
	require.Eventually(t, func() bool {
		var waiting int
		return db.QueryRow(`WITH RECURSIVE waits(pid) AS (
			SELECT pid FROM pg_stat_activity WHERE datname=current_database() AND $1=ANY(pg_blocking_pids(pid))
			UNION SELECT a.pid FROM pg_stat_activity a JOIN waits w ON w.pid=ANY(pg_blocking_pids(a.pid)) WHERE a.datname=current_database()
		) SELECT count(*) FROM waits`, holder).Scan(&waiting) == nil && waiting >= len(edits)
	}, 5*time.Second, 10*time.Millisecond)
	for done := false; !done; {
		done, err = th.App.purgeAccountPosts(th.Context, claim.Lease, ns)
		require.NoError(t, err)
	}
	require.NoError(t, gate.Commit())
	for range edits {
		require.NoError(t, <-results)
	}
	for _, p := range edits {
		got, err := st.Post().GetSingle(th.Context, p.Id, false)
		require.NoError(t, err)
		require.Equal(t, p.Message+" committed", got.Message)
		require.Equal(t, model.StringArray{bName}, got.Filenames)
		require.Equal(t, model.StringArray{ids[1]}, got.FileIds)
	}

	got, err := st.Post().GetSingle(th.Context, post.Id, false)
	require.NoError(t, err)
	require.Equal(t, model.StringArray{a.Id}, got.FileIds)
	require.Equal(t, model.StringArray{bName}, got.Filenames)
	draft, err = st.Draft().Get(bUser, th.BasicChannel.Id, "", false)
	require.NoError(t, err)
	require.Equal(t, model.StringArray{a.Id}, draft.FileIds)
	scheduled, err = st.ScheduledPost().Get(th.Context, scheduled.Id)
	require.NoError(t, err)
	require.Equal(t, model.StringArray{a.Id}, scheduled.FileIds)
	var count int
	require.NoError(t, th.SQLStore.GetMaster().Get(&count, `SELECT count(*) FROM channelbookmarks WHERE ownerid=$1 AND displayname='shared name' AND type='file' AND ((id=$2 AND fileinfoid IS NULL) OR (id=$3 AND fileinfoid=$4))`, bUser, bookmark, keeper, a.Id))
	require.Equal(t, 2, count)
	fi, err := st.FileInfo().GetFromMaster(a.Id)
	require.NoError(t, err)
	data, err := b.ReadFile(fi.Path)
	require.NoError(t, err)
	require.Equal(t, "abc", string(data))
	_, err = st.FileInfo().GetFromMaster(ids[0])
	require.Error(t, err)
	_, err = st.Post().Save(th.Context, &model.Post{ChannelId: th.BasicChannel.Id, UserId: bUser, Message: "late stale client", FileIds: ids})
	require.Error(t, err, "a stale request must not reintroduce the retired file relation")
}

func TestAccountPostPurgeCheckpointReclaimAndVolume(t *testing.T) {
	th, b := setupManagedUpload(t)
	a, _, proof := deletionProof(t, th)
	db := th.SQLStore.GetMaster()
	_, err := db.Exec(`INSERT INTO posts(id,userid,channelid,message,rootid,originalid,deleteat,createat,updateat) SELECT substr(md5(g::text||$1),1,26),$1,$2,'private','','',CASE WHEN g%3=0 THEN 1 ELSE 0 END,1,1 FROM generate_series(1,10021) g`, a.Id, th.BasicChannel.Id)
	require.NoError(t, err)
	job, err := th.App.acceptAccountDeletion(th.Context, proof, strings.Repeat("7", 64))
	require.NoError(t, err)
	d := th.Server.Store().AccountDeletion()
	claim, err := d.Claim(th.Context, job.Lease.JobID, model.NewId(), 2*time.Minute)
	require.NoError(t, err)
	ns := fileFixtureNamespace(t, b)
	_, err = d.PurgePostBatch(th.Context, claim.Lease, ns, "")
	require.Error(t, err)
	for done := false; !done; {
		done, err = th.App.purgeAccountFiles(th.Context, claim.Lease, ns)
		require.NoError(t, err)
	}
	phase, err := d.PurgePostBatch(th.Context, claim.Lease, ns, "")
	require.NoError(t, err)
	require.Empty(t, phase.Token)
	require.False(t, phase.Done)
	// Raise after all writes, during COMMIT. The next worker must see
	// neither an advanced cursor nor a partially removed batch.
	_, err = db.Exec(`CREATE FUNCTION reject_test_post_commit() RETURNS trigger LANGUAGE plpgsql AS $$ BEGIN RAISE EXCEPTION 'injected post commit error'; END $$`)
	require.NoError(t, err)
	_, err = db.Exec(`CREATE CONSTRAINT TRIGGER reject_test_post_commit AFTER UPDATE ON jobs DEFERRABLE INITIALLY DEFERRED FOR EACH ROW WHEN (jsonb_exists(NEW.data,'post_batch')) EXECUTE FUNCTION reject_test_post_commit()`)
	require.NoError(t, err)
	_, err = d.PurgePostBatch(th.Context, claim.Lease, ns, "")
	require.ErrorContains(t, err, "injected post commit error")
	var total int
	require.NoError(t, db.Get(&total, "SELECT count(*) FROM posts WHERE userid=$1", a.Id))
	require.Equal(t, 10021, total)
	_, err = db.Exec(`DROP TRIGGER reject_test_post_commit ON jobs`)
	require.NoError(t, err)
	_, err = db.Exec(`DROP FUNCTION reject_test_post_commit()`)
	require.NoError(t, err)
	first, err := d.PurgePostBatch(th.Context, claim.Lease, ns, "")
	require.NoError(t, err)
	require.NotEmpty(t, first.Posts)
	require.Less(t, len(first.Posts), 10021)
	_, err = db.Exec(`UPDATE jobs SET data=data||'{"lease_until":"0"}'::jsonb WHERE id=$1`, claim.Lease.JobID)
	require.NoError(t, err)
	next, err := d.Claim(th.Context, job.Lease.JobID, model.NewId(), 2*time.Minute)
	require.NoError(t, err)
	_, err = d.PurgePostBatch(th.Context, claim.Lease, ns, first.Token)
	require.Error(t, err)
	replay, err := d.PurgePostBatch(th.Context, next.Lease, ns, "")
	require.NoError(t, err)
	require.Equal(t, first, replay)
	count := 0
	for !replay.Done {
		count += len(replay.Posts)
		_, err = d.PurgePostBatch(th.Context, next.Lease, ns, replay.Token)
		require.NoError(t, err)
		replay, err = d.PurgePostBatch(th.Context, next.Lease, ns, "")
		require.NoError(t, err)
	}
	require.Equal(t, 10021, count)
	var remaining int
	require.NoError(t, db.Get(&remaining, `SELECT count(*) FROM posts WHERE userid=$1`, a.Id))
	require.Zero(t, remaining)
	var status string
	require.NoError(t, db.Get(&status, `SELECT status FROM jobs WHERE id=$1`, claim.Lease.JobID))
	require.Equal(t, "in_progress", status)
}

func TestAccountPostPurgeWriterCommitOrder(t *testing.T) {
	for _, kind := range []string{"reaction", "draft", "scheduled"} {
		for _, purgeFirst := range []bool{false, true} {
			t.Run(fmt.Sprintf("%s_purge_first_%t", kind, purgeFirst), func(t *testing.T) {
				th, backend := setupManagedUpload(t)
				a, _, proof := deletionProof(t, th)
				st := th.Server.Store()
				db := st.GetInternalMasterDB()
				_, err := db.Exec(`INSERT INTO posts(id,userid,channelid,message,rootid,originalid,deleteat,createat,updateat)
                SELECT substr(md5(g::text||$1),1,26),$1,$2,'private','','',0,1,1 FROM generate_series(1,129) g`, a.Id, th.BasicChannel.Id)
				require.NoError(t, err)
				job, err := th.App.acceptAccountDeletion(th.Context, proof, strings.Repeat("9", 64))
				require.NoError(t, err)
				d := st.AccountDeletion()
				claim, err := d.Claim(th.Context, job.Lease.JobID, model.NewId(), time.Minute)
				require.NoError(t, err)
				ns := fileFixtureNamespace(t, backend)
				for done := false; !done; {
					done, err = th.App.purgeAccountFiles(th.Context, claim.Lease, ns)
					require.NoError(t, err)
				}
				phase, err := d.PurgePostBatch(th.Context, claim.Lease, ns, "")
				require.NoError(t, err)
				require.Empty(t, phase.Token)
				first, err := d.PurgePostBatch(th.Context, claim.Lease, ns, "")
				require.NoError(t, err)
				_, err = d.PurgePostBatch(th.Context, claim.Lease, ns, first.Token)
				require.NoError(t, err)
				var target string
				require.NoError(t, db.QueryRow(`SELECT id FROM posts WHERE userid=$1 LIMIT 1`, a.Id).Scan(&target))
				gate, err := db.Begin()
				require.NoError(t, err)
				defer gate.Rollback()
				var holder int
				require.NoError(t, gate.QueryRow("SELECT pg_backend_pid()").Scan(&holder))
				table := map[string]string{"reaction": "reactions", "draft": "drafts", "scheduled": "scheduledposts"}[kind]
				if purgeFirst {
					table = "postacknowledgements"
				}
				_, err = gate.Exec("LOCK TABLE " + table + " IN SHARE MODE")
				require.NoError(t, err)
				waitBlocked := func(blocker int) int {
					t.Helper()
					var pid int
					require.Eventually(t, func() bool {
						return db.QueryRow("SELECT pid FROM pg_stat_activity WHERE datname=current_database() AND $1=ANY(pg_blocking_pids(pid)) LIMIT 1", blocker).Scan(&pid) == nil
					}, 5*time.Second, 10*time.Millisecond)
					return pid
				}
				pc, wc := make(chan error, 1), make(chan error, 1)
				purge := func() { _, e := d.PurgePostBatch(th.Context, claim.Lease, ns, ""); pc <- e }
				write := func() {
					var e error
					draft := model.Draft{UserId: th.BasicUser2.Id, ChannelId: th.BasicChannel.Id, RootId: target, Message: "keep this unpublished reply"}
					switch kind {
					case "reaction":
						_, e = st.Reaction().Save(&model.Reaction{UserId: th.BasicUser2.Id, PostId: target, ChannelId: th.BasicChannel.Id, EmojiName: "smile"})
					case "draft":
						_, e = st.Draft().Upsert(&draft)
					case "scheduled":
						_, e = st.ScheduledPost().CreateScheduledPost(th.Context, &model.ScheduledPost{Draft: model.Draft{ChannelId: draft.ChannelId, UserId: draft.UserId, RootId: draft.RootId, Message: draft.Message}, ScheduledAt: model.GetMillis() + 600000})
					}
					wc <- e
				}
				if purgeFirst {
					go purge()
					pid := waitBlocked(holder)
					go write()
					waitBlocked(pid)
				} else {
					go write()
					pid := waitBlocked(holder)
					go purge()
					waitBlocked(pid)
				}
				require.NoError(t, gate.Commit())
				require.NoError(t, <-pc)
				if purgeFirst {
					require.Error(t, <-wc)
				} else {
					require.NoError(t, <-wc)
				}
				var n int
				require.NoError(t, db.QueryRow("SELECT count(*) FROM reactions WHERE postid=$1", target).Scan(&n))
				require.Zero(t, n)
				if kind != "reaction" {
					table := map[string]string{"draft": "drafts", "scheduled": "scheduledposts"}[kind]
					require.NoError(t, db.QueryRow("SELECT count(*) FROM "+table+" WHERE rootid=$1 AND message=$2", target, "keep this unpublished reply").Scan(&n))
					if purgeFirst {
						require.Zero(t, n)
					} else {
						require.Equal(t, 1, n)
						root, err := st.Post().GetSingle(th.Context, target, false)
						require.NoError(t, err)
						require.Equal(t, model.PostTypeAccountDeletedRoot, root.Type)
					}
				}
			})
		}
	}
}

func TestAccountPostPurgeKeepsUnpostedReplies(t *testing.T) {
	th, b := setupManagedUpload(t)
	a, _, proof := deletionProof(t, th)
	st := th.Server.Store()
	user := th.BasicUser2.Id
	var roots []string
	for range 3 {
		root, err := st.Post().Save(th.Context, &model.Post{UserId: a.Id, ChannelId: th.BasicChannel.Id, Message: "owner"})
		require.NoError(t, err)
		roots = append(roots, root.Id)
	}
	for _, root := range []string{"", roots[0], roots[1]} {
		_, err := st.Draft().Upsert(&model.Draft{UserId: user, ChannelId: th.BasicChannel.Id, RootId: root, Message: "my draft " + root})
		require.NoError(t, err)
	}
	scheduled, err := st.ScheduledPost().CreateScheduledPost(th.Context, &model.ScheduledPost{Draft: model.Draft{UserId: user, ChannelId: th.BasicChannel.Id, RootId: roots[2], Message: "schedule privately in same thread"}, ScheduledAt: model.GetMillis() + 600000})
	require.NoError(t, err)
	hidden, err := st.Post().Save(th.Context, &model.Post{UserId: a.Id, ChannelId: th.BasicChannel.Id, Message: "hidden source"})
	require.NoError(t, err)
	hiddenReply, err := st.Post().Save(th.Context, &model.Post{UserId: user, ChannelId: th.BasicChannel.Id, RootId: hidden.Id, Message: "hidden reply"})
	require.NoError(t, err)
	_, err = th.SQLStore.GetMaster().Exec("UPDATE posts SET deleteat=42 WHERE id IN ($1,$2)", hidden.Id, hiddenReply.Id)
	require.NoError(t, err)
	job, err := th.App.acceptAccountDeletion(th.Context, proof, strings.Repeat("3", 64))
	require.NoError(t, err)
	d := st.AccountDeletion()
	claim, err := d.Claim(th.Context, job.Lease.JobID, model.NewId(), time.Minute)
	require.NoError(t, err)
	ns := fileFixtureNamespace(t, b)
	for done := false; !done; {
		done, err = th.App.purgeAccountFiles(th.Context, claim.Lease, ns)
		require.NoError(t, err)
	}
	for done := false; !done; {
		done, err = th.App.purgeAccountPosts(th.Context, claim.Lease, ns)
		require.NoError(t, err)
	}
	oldRoot, err := st.Post().GetSingle(th.Context, hidden.Id, true)
	require.NoError(t, err)
	require.Equal(t, int64(42), oldRoot.DeleteAt)
	require.Empty(t, oldRoot.Message)
	require.Equal(t, model.PostTypeAccountDeletedRoot, oldRoot.Type)
	oldReply, err := st.Post().GetSingle(th.Context, hiddenReply.Id, true)
	require.NoError(t, err)
	require.Equal(t, int64(42), oldReply.DeleteAt)
	require.Equal(t, hiddenReply.Message, oldReply.Message)
	for _, id := range roots {
		p, err := st.Post().GetSingle(th.Context, id, false)
		require.NoError(t, err)
		require.Equal(t, model.PostTypeAccountDeletedRoot, p.Type)
		require.Empty(t, p.UserId)
	}
	for _, id := range []string{"", roots[0], roots[1]} {
		draft, err := st.Draft().Get(user, th.BasicChannel.Id, id, false)
		require.NoError(t, err)
		require.Equal(t, "my draft "+id, draft.Message)
	}
	got, err := st.ScheduledPost().Get(th.Context, scheduled.Id)
	require.NoError(t, err)
	require.Equal(t, roots[2], got.RootId)
	require.Equal(t, scheduled.Message, got.Message)
}

func TestAccountPostPurgeRejectsStalePermalink(t *testing.T) {
	th := Setup(t).InitBasic(t)
	th.App.UpdateConfig(func(c *model.Config) { *c.ServiceSettings.EnablePermalinkPreviews = true })
	post := th.BasicPost
	url := th.App.GetSiteURL() + "/" + th.BasicTeam.Name + "/pl/" + post.Id
	// A reader began preparing this preview before the deletion, but writes
	// the old snapshot into the link cache after the invalidation.
	_, err := th.SQLStore.GetMaster().Exec("DELETE FROM posts WHERE id=$1", post.Id)
	require.NoError(t, err)
	ts := model.FloorToNearestHour(model.GetMillis())
	cacheLinkMetadata(th.Context, url, ts, nil, nil, &model.Permalink{PreviewPost: model.NewPreviewPost(post, th.BasicTeam, th.BasicChannel)})
	_, _, preview, _ := th.App.getLinkMetadata(th.Context, url, ts, false, "")
	require.Nil(t, preview)

	anchor, err := th.App.Srv().Store().Post().Save(th.Context, &model.Post{ChannelId: th.BasicChannel.Id, UserId: th.BasicUser.Id, Message: "pre-hide source"})
	require.NoError(t, err)
	url = th.App.GetSiteURL() + "/" + th.BasicTeam.Name + "/pl/" + anchor.Id
	_, err = th.SQLStore.GetMaster().Exec("UPDATE posts SET userid='',message='',type=$2 WHERE id=$1", anchor.Id, model.PostTypeAccountDeletedRoot)
	require.NoError(t, err)
	cacheLinkMetadata(th.Context, url, ts, nil, nil, &model.Permalink{PreviewPost: model.NewPreviewPost(anchor, th.BasicTeam, th.BasicChannel)})
	_, _, preview, _ = th.App.getLinkMetadata(th.Context, url, ts, false, "")
	require.Nil(t, preview)
}

func TestPurgeThreadPublicationUsesPrimary(t *testing.T) {
	_, _, primary, search := setupStores(t)
	replicaSettings := storetest.MakeSqlSettings(model.DatabaseDriverPostgres)
	t.Cleanup(func() { storetest.CleanupSqlSettings(replicaSettings) })
	logger := mlog.CreateConsoleTestLogger(t)
	replica, err := sqlstore.New(*replicaSettings, logger, nil)
	require.NoError(t, err)
	t.Cleanup(replica.Close)
	settings := *primary
	settings.DataSourceReplicas = []string{*replicaSettings.DataSource}
	routed, err := sqlstore.New(settings, logger, nil)
	require.NoError(t, err)
	th := setupTestHelper(routed, routed, &settings, search, false, true, nil, nil, t).InitBasic(t)
	ch := th.CreatePrivateChannel(t, th.BasicTeam)
	b := th.BasicUser2
	_, ae := th.App.AddUserToChannel(th.Context, b, ch, false)
	require.Nil(t, ae)
	st := th.Server.Store()
	root, err := st.Post().Save(th.Context, &model.Post{ChannelId: ch.Id, UserId: b.Id, Message: "current root"})
	require.NoError(t, err)
	_, err = st.Post().Save(th.Context, &model.Post{ChannelId: ch.Id, UserId: b.Id, RootId: root.Id, Message: "current reply"})
	require.NoError(t, err)
	outsider := th.CreateUser(t)
	for _, u := range []*model.User{b, outsider} {
		_, err = st.Thread().MaintainMembership(u.Id, root.Id, store.ThreadMembershipOpts{Following: true, UpdateFollowing: true})
		require.NoError(t, err)
	}
	allowed, _ := th.App.HasPermissionToReadChannel(th.Context, b.Id, ch)
	require.True(t, allowed)
	allowed, _ = th.App.HasPermissionToReadChannel(th.Context, outsider.Id, ch)
	require.False(t, allowed)
	_, err = th.SQLStore.GetMaster().Exec("UPDATE posts SET userid='',message='',type=$2 WHERE id=$1", root.Id, model.PostTypeAccountDeletedRoot)
	require.NoError(t, err)
	var replicaPost string
	require.NoError(t, th.SQLStore.GetMaster().Get(&replicaPost, `SELECT (to_jsonb(p)||jsonb_build_object('userid',$2::text,'type','','message','replica marker'))::text FROM posts p WHERE id=$1`, root.Id, b.Id))
	_, err = replica.GetMaster().Exec(`INSERT INTO posts SELECT * FROM jsonb_populate_record(NULL::posts,$1::jsonb)`, replicaPost)
	require.NoError(t, err)
	_, err = replica.GetMaster().Exec(`INSERT INTO threads(postid,channelid,replycount,lastreplyat,participants,threadteamid,threaddeleteat) VALUES($1,$2,0,0,'[]',$3,0)`, root.Id, ch.Id, ch.TeamId)
	require.NoError(t, err)
	events, closeWS := connectFakeWebSocket(t, th, b.Id, "", []model.WebsocketEventType{model.WebsocketEventThreadUpdated})
	defer closeWS()
	denied, closeDenied := connectFakeWebSocket(t, th, outsider.Id, "", []model.WebsocketEventType{model.WebsocketEventThreadUpdated})
	defer closeDenied()
	routed.UpdateLicense(&model.License{})
	defer routed.UpdateLicense(nil)
	require.NotSame(t, routed.GetMaster(), routed.GetReplica())
	t.Run("safety page and since select the authoritative source", func(t *testing.T) {
		for _, enabled := range []bool{false, true} {
			th.App.UpdateConfig(func(c *model.Config) { *c.ServiceSettings.EnableBasicSafety = enabled })
			for _, crt := range []bool{false, true} {
				page, ae := th.App.GetPostsPage(th.Context, model.GetPostsOptions{ChannelId: ch.Id, UserId: b.Id, PerPage: 30, CollapsedThreads: crt})
				require.Nil(t, ae)
				diff, ae := th.App.GetPostsSince(th.Context, model.GetPostsSinceOptions{ChannelId: ch.Id, UserId: b.Id, Time: 1, CollapsedThreads: crt})
				require.Nil(t, ae)
				for _, result := range []*model.PostList{page, diff} {
					require.Contains(t, result.Posts, root.Id)
					if enabled {
						require.Equal(t, model.PostTypeAccountDeletedRoot, result.Posts[root.Id].Type)
						require.Empty(t, result.Posts[root.Id].Message)
					} else {
						require.Equal(t, "replica marker", result.Posts[root.Id].Message)
					}
				}
			}
		}
	})
	shadow, err := routed.Thread().GetThreadForUser(th.Context, &model.ThreadMembership{PostId: root.Id, UserId: b.Id, Following: true}, false, false)
	require.NoError(t, err)
	require.Equal(t, "replica marker", shadow.Post.Message)
	require.Empty(t, shadow.Participants)
	require.NoError(t, th.App.publishAccountPurgeThread(th.Context.With(RequestContextWithMaster), root.Id, ch.Id, th.App.publishPostPurgeEvent))
	select {
	case e := <-events:
		var thread model.ThreadResponse
		require.NoError(t, json.Unmarshal([]byte(e.GetData()["thread"].(string)), &thread))
		require.Equal(t, model.PostTypeAccountDeletedRoot, thread.Post.Type)
		require.Empty(t, thread.Post.Message)
		require.Empty(t, thread.Post.UserId)
		require.Len(t, thread.Participants, 1)
		require.Equal(t, b.Id, thread.Participants[0].Id)
	case <-time.After(2 * time.Second):
		t.Fatal("primary follower did not receive the current thread")
	}
	select {
	case <-denied:
		t.Fatal("non-member received a private thread")
	case <-time.After(100 * time.Millisecond):
	}
}

func TestPostEditKeepsCurrentLegacyFiles(t *testing.T) {
	th := Setup(t).InitBasic(t)
	st := th.Server.Store()
	for _, mode := range []string{"update", "overwrite"} {
		t.Run(mode, func(t *testing.T) {
			old, err := st.Post().Save(th.Context, &model.Post{ChannelId: th.BasicChannel.Id, UserId: th.BasicUser.Id, Message: "before"})
			require.NoError(t, err)
			edit := old.Clone()
			edit.Message = "after"
			tx, err := st.GetInternalMasterDB().Begin()
			require.NoError(t, err)
			defer tx.Rollback()
			var holder int
			require.NoError(t, tx.QueryRow("SELECT pg_backend_pid()").Scan(&holder))
			path := "/" + old.ChannelId + "/" + old.UserId + "/" + model.NewId() + "/copy.txt"
			_, err = tx.Exec("UPDATE posts SET filenames=$2 WHERE id=$1", old.Id, model.StringArray{path})
			require.NoError(t, err)
			done := make(chan error, 1)
			go func() {
				var err error
				if mode == "update" {
					_, err = st.Post().Update(th.Context, edit, old)
				} else {
					_, _, err = st.Post().OverwriteMultiple(th.Context, []*model.Post{edit})
				}
				done <- err
			}()
			require.Eventually(t, func() bool {
				var blocked bool
				return st.GetInternalMasterDB().QueryRow("SELECT EXISTS(SELECT FROM pg_stat_activity WHERE datname=current_database() AND $1=ANY(pg_blocking_pids(pid)))", holder).Scan(&blocked) == nil && blocked
			}, 3*time.Second, 10*time.Millisecond)
			require.NoError(t, tx.Commit())
			require.NoError(t, <-done)
			current, err := st.Post().GetSingle(th.Context, old.Id, false)
			require.NoError(t, err)
			require.Equal(t, edit.Message, current.Message)
			require.Equal(t, model.StringArray{path}, current.Filenames)
			require.Equal(t, current.Filenames, edit.Filenames)
		})
	}
	t.Run("explicit legacy conversion", func(t *testing.T) {
		before, err := st.Post().Save(th.Context, &model.Post{ChannelId: th.BasicChannel.Id, UserId: th.BasicUser.Id, Message: "convert", Filenames: model.StringArray{"legacy"}})
		require.NoError(t, err)
		converted := before.Clone()
		converted.Filenames = model.StringArray{}
		after, err := st.Post().Update(th.Context, converted, before)
		require.NoError(t, err)
		require.Empty(t, after.Filenames)
		got, err := st.Post().GetSingle(th.Context, before.Id, false)
		require.NoError(t, err)
		require.Empty(t, got.Filenames)
		_, err = st.Post().Update(th.Context, converted, before)
		var conflict *store.ErrConflict
		require.ErrorAs(t, err, &conflict)
	})
}

func TestPurgePostTargetWaitAllowsReclaim(t *testing.T) {
	th, backend := setupManagedUpload(t)
	a, _, proof := deletionProof(t, th)
	st := th.Server.Store()
	target, err := st.Post().Save(th.Context, &model.Post{UserId: a.Id, ChannelId: th.BasicChannel.Id, Message: "target"})
	require.NoError(t, err)
	job, err := th.App.acceptAccountDeletion(th.Context, proof, strings.Repeat("5", 64))
	require.NoError(t, err)
	d := st.AccountDeletion()
	claim, err := d.Claim(th.Context, job.Lease.JobID, model.NewId(), time.Minute)
	require.NoError(t, err)
	ns := fileFixtureNamespace(t, backend)
	for done := false; !done; {
		done, err = th.App.purgeAccountFiles(th.Context, claim.Lease, ns)
		require.NoError(t, err)
	}
	db := st.GetInternalMasterDB()
	tx, err := db.Begin()
	require.NoError(t, err)
	defer tx.Rollback()
	var holder int
	require.NoError(t, tx.QueryRow("SELECT pg_backend_pid() FROM posts WHERE id=$1 FOR UPDATE", target.Id).Scan(&holder))
	// Completing the relations phase must not take the held owned-post lock.
	phaseCtx, cancelPhase := context.WithTimeout(th.Context.Context(), 2*time.Second)
	defer cancelPhase()
	phase, err := d.PurgePostBatch(th.Context.WithContext(phaseCtx), claim.Lease, ns, "")
	require.NoError(t, err)
	require.False(t, phase.Done)
	require.Empty(t, phase.Token)
	var related bool
	require.NoError(t, db.QueryRow("SELECT (data->>'post_relations_clean')::boolean FROM jobs WHERE id=$1", job.Lease.JobID).Scan(&related))
	require.True(t, related)

	done := make(chan error, 1)
	go func() { _, err := d.PurgePostBatch(th.Context, claim.Lease, ns, ""); done <- err }()
	require.Eventually(t, func() bool {
		var blocked bool
		return db.QueryRow("SELECT EXISTS(SELECT FROM pg_stat_activity WHERE datname=current_database() AND $1=ANY(pg_blocking_pids(pid)))", holder).Scan(&blocked) == nil && blocked
	}, 3*time.Second, 10*time.Millisecond)
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	_, err = db.ExecContext(ctx, "UPDATE jobs SET data=data||'{\"lease_until\":\"0\"}'::jsonb WHERE id=$1", job.Lease.JobID)
	require.NoError(t, err, "a target wait must leave the job available")
	next, err := d.Claim(th.Context, job.Lease.JobID, model.NewId(), time.Minute)
	require.NoError(t, err)
	require.NoError(t, tx.Commit())
	require.ErrorIs(t, <-done, store.ErrAccountDeletionLeaseLost)
	post, err := st.Post().GetSingle(th.Context, target.Id, false)
	require.NoError(t, err)
	require.Equal(t, target.Message, post.Message)
	batch, err := d.PurgePostBatch(th.Context, next.Lease, ns, "")
	require.NoError(t, err)
	require.Len(t, batch.Posts, 1)
}

func TestPurgeThreadAudienceReadScopes(t *testing.T) {
	th := Setup(t).InitBasic(t)
	ch := th.CreateChannel(t, th.BasicTeam)
	member, teammate, outsider := th.BasicUser, th.BasicUser2, th.CreateUser(t)
	_, ae := th.App.AddUserToChannel(th.Context, member, ch, false)
	require.Nil(t, ae)
	st := th.Server.Store()
	root, err := st.Post().Save(th.Context, &model.Post{ChannelId: ch.Id, UserId: member.Id, Message: "root"})
	require.NoError(t, err)
	_, err = st.Post().Save(th.Context, &model.Post{ChannelId: ch.Id, RootId: root.Id, UserId: member.Id, Message: "reply"})
	require.NoError(t, err)
	users := []*model.User{member, teammate, outsider, th.SystemAdminUser}
	for _, u := range users {
		_, err = st.Thread().MaintainMembership(u.Id, root.Id, store.ThreadMembershipOpts{Following: true, UpdateFollowing: true})
		require.NoError(t, err)
	}
	for _, compliance := range []bool{false, true} {
		th.App.UpdateConfig(func(c *model.Config) { *c.ComplianceSettings.Enable = compliance })
		recipients, err := st.AccountDeletion().PurgeThreadAudience(th.Context, root.Id, ch, !compliance)
		require.NoError(t, err)
		for _, u := range users {
			want, _ := th.App.HasPermissionToReadChannel(th.Context, u.Id, ch)
			got := slices.ContainsFunc(recipients, func(m *model.ThreadMembership) bool { return m.UserId == u.Id })
			require.Equal(t, want, got, "recipient %s compliance %t", u.Id, compliance)
		}
	}
}

// Compare the normal read decision and the actual thread event on the same
// subscription. A second event on that connection marks the end of publication.
func checkPurgeThreadRecipient(t *testing.T, th *TestHelper, ch *model.Channel, follower *model.User) func(want bool) {
	t.Helper()
	st := th.Server.Store()
	root, err := st.Post().Save(th.Context, &model.Post{ChannelId: ch.Id, UserId: th.BasicUser.Id, Message: "thread fixture"})
	require.NoError(t, err)
	_, err = st.Post().Save(th.Context, &model.Post{ChannelId: ch.Id, RootId: root.Id, UserId: th.BasicUser.Id, Message: "reply fixture"})
	require.NoError(t, err)
	_, err = st.Thread().MaintainMembership(follower.Id, root.Id, store.ThreadMembershipOpts{Following: true, UpdateFollowing: true})
	require.NoError(t, err)
	events, closeWS := connectFakeWebSocket(t, th, follower.Id, "", []model.WebsocketEventType{model.WebsocketEventThreadUpdated})
	t.Cleanup(closeWS)

	return func(want bool) {
		t.Helper()
		allowed, _ := th.App.HasPermissionToReadChannel(th.Context, follower.Id, ch)
		require.Equal(t, want, allowed)
		public := (ch.Type == model.ChannelTypeOpen || ch.Type == model.ChannelTypeOpenBoard) && !*th.App.Config().ComplianceSettings.Enable
		members, err := st.AccountDeletion().PurgeThreadAudience(th.Context, root.Id, ch, public)
		require.NoError(t, err)
		require.Equal(t, allowed, slices.ContainsFunc(members, func(m *model.ThreadMembership) bool { return m.UserId == follower.Id }), "purge recipients must match the ordinary read decision")

		require.NoError(t, th.App.publishAccountPurgeThread(th.Context, root.Id, ch.Id, th.App.publishPostPurgeEvent))
		end := model.NewWebSocketEvent(model.WebsocketEventThreadUpdated, ch.TeamId, "", follower.Id, nil, "")
		end.Add("test_end", true)
		th.App.Publish(end)
		count := 0
		timeout := time.After(3 * time.Second)
		for {
			select {
			case event := <-events:
				if event.GetData()["test_end"] == true {
					expected := 0
					if want {
						expected = 1
					}
					require.Equal(t, expected, count)
					return
				}
				var thread model.ThreadResponse
				require.NoError(t, json.Unmarshal([]byte(event.GetData()["thread"].(string)), &thread))
				require.Equal(t, root.Id, thread.PostId)
				require.Equal(t, root.Message, thread.Post.Message)
				count++
			case <-timeout:
				t.Fatal("websocket did not finish processing the publication")
			}
		}
	}
}

func TestPurgeThreadAudienceLegacyMembership(t *testing.T) {
	th := Setup(t).InitBasic(t)
	st := th.Server.Store()
	ch := th.CreatePrivateChannel(t, th.BasicTeam)
	user := th.BasicUser2
	_, ae := th.App.AddUserToChannel(th.Context, user, ch, false)
	require.Nil(t, ae)
	scheme, err := st.Scheme().Save(&model.Scheme{Name: model.NewId(), DisplayName: "Legacy test scheme", Scope: model.SchemeScopeTeam})
	require.NoError(t, err)
	db := th.SQLStore.GetMaster()
	_, err = db.Exec("UPDATE teams SET schemeid=$1 WHERE id=$2", scheme.Id, ch.TeamId)
	require.NoError(t, err)
	_, err = db.Exec("UPDATE roles SET permissions='' WHERE name=$1", scheme.DefaultChannelUserRole)
	require.NoError(t, err)
	_, err = db.Exec("UPDATE channelmembers SET roles=$1,schemeuser=false,schemeadmin=false,schemeguest=false WHERE channelid=$2 AND userid=$3", model.ChannelUserRoleId, ch.Id, user.Id)
	require.NoError(t, err)
	st.Channel().ClearMembersForUserCache()
	check := checkPurgeThreadRecipient(t, th, ch, user)
	check(true)
	_, err = db.Exec("UPDATE channelmembers SET roles='' WHERE channelid=$1 AND userid=$2", ch.Id, user.Id)
	require.NoError(t, err)
	st.Channel().ClearMembersForUserCache()
	check(false)
}

func TestPurgeThreadAudienceBackingChannel(t *testing.T) {
	th := Setup(t).InitBasic(t)
	st := th.Server.Store()
	user := th.BasicUser2
	role, err := st.Role().Save(&model.Role{Name: model.NewId(), DisplayName: "Test team role", Permissions: []string{model.PermissionReadChannelContent.Id, model.PermissionReadPublicChannel.Id}})
	require.NoError(t, err)
	_, err = th.SQLStore.GetMaster().Exec("UPDATE teammembers SET roles=$1 WHERE teamid=$2 AND userid=$3", role.Name, th.BasicTeam.Id, user.Id)
	require.NoError(t, err)
	t.Run("space", func(t *testing.T) {
		ch, err := st.Channel().Save(th.Context, &model.Channel{TeamId: th.BasicTeam.Id, Type: model.ChannelTypeSpace, Name: model.NewId(), DisplayName: "Space test"}, -1)
		require.NoError(t, err)
		checkPurgeThreadRecipient(t, th, ch, user)(false)
	})

	t.Run("open board", func(t *testing.T) {
		kanban := model.KanbanProps{GroupBy: model.KanbanGroupBy{FieldID: model.NewId(), Columns: []model.KanbanColumn{{ID: model.NewId(), Name: "Todo", OptionIDs: []string{model.NewId()}}}}}
		props, err := kanban.ToProps()
		require.NoError(t, err)
		view := &model.View{CreatorId: th.BasicUser.Id, Type: model.ViewTypeKanban, Title: "Board", Props: props}
		board, _, err := st.Channel().SaveBoardChannel(th.Context, &model.Channel{TeamId: th.BasicTeam.Id, Type: model.ChannelTypeOpenBoard, Name: model.NewId(), DisplayName: "Board test"}, -1, view)
		require.NoError(t, err)
		check := checkPurgeThreadRecipient(t, th, board, user)
		check(true)
		th.App.UpdateConfig(func(c *model.Config) { *c.ComplianceSettings.Enable = true })
		check(false)
	})
}
