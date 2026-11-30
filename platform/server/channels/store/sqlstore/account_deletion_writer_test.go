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

func TestAccountDeletionOrdinaryWriters(t *testing.T) {
	ss := openDeletionJobStore(t, deletionJobTestDB(t))
	rctx := request.TestContext(t)
	bound, inactive, missing := model.NewId(), model.NewId(), model.NewId()
	_, err := ss.GetInternalMasterDB().Exec("INSERT INTO users(id,email,deleteat) VALUES ($1,$3,1),($2,$4,1)", bound, inactive, bound+"@example.com", inactive+"@example.com")
	require.NoError(t, err)
	require.NoError(t, insertDeletionJob(ss, model.NewId(), model.JobTypeAccountDeletion, bound, deletionReceiptHash()))
	postID := model.NewId()
	_, err = ss.GetInternalMasterDB().Exec("INSERT INTO posts(id,channelid,userid,deleteat,rootid,originalid) VALUES ($1,$2,$3,0,'','')", postID, model.NewId(), inactive)
	require.NoError(t, err)
	for _, tc := range []struct {
		name  string
		write func(string) error
	}{
		{"audit", func(id string) error {
			return ss.Audit().Save(&model.Audit{UserId: id, Action: "test"})
		}},
		{"draft", func(id string) error {
			_, err := ss.Draft().Upsert(&model.Draft{UserId: id, ChannelId: model.NewId(), Message: "sample"})
			return err
		}},
		{"scheduled", func(id string) error {
			_, err := ss.ScheduledPost().CreateScheduledPost(rctx, &model.ScheduledPost{Draft: model.Draft{UserId: id, ChannelId: model.NewId(), Message: "sample"}})
			return err
		}},
		{"preference", func(id string) error {
			return ss.Preference().Save(model.Preferences{{UserId: id, Category: "test", Name: "test", Value: "test"}})
		}},
		{"status", func(id string) error {
			return ss.Status().SaveOrUpdate(&model.Status{UserId: id, Status: model.StatusOffline})
		}},
		{"file", func(id string) error {
			_, err := ss.FileInfo().Save(rctx, &model.FileInfo{CreatorId: id, Path: "files/sample", Name: "sample"})
			return err
		}},
		{"terms", func(id string) error {
			_, err := ss.UserTermsOfService().Save(&model.UserTermsOfService{UserId: id, TermsOfServiceId: model.NewId()})
			return err
		}},
		{"notify", func(id string) error { return ss.User().UpdateNotifyProps(id, map[string]string{"test": "test"}) }},
		{"mfa", func(id string) error { return ss.User().UpdateMfaActive(id, false) }},
		{"receipt", func(id string) error {
			_, err := ss.ReadReceipt().Save(rctx, &model.ReadReceipt{UserID: id, PostID: postID})
			return err
		}},
		{"session", func(id string) error { _, err := ss.Session().Save(rctx, &model.Session{UserId: id}); return err }},
		{"pat", func(id string) error {
			_, err := ss.UserAccessToken().Save(&model.UserAccessToken{UserId: id, Token: model.NewId()})
			return err
		}},
		{"desktop", func(id string) error { return ss.DesktopTokens().Insert(model.NewId(), model.GetMillis(), id) }},
		{"access", func(id string) error {
			_, err := ss.OAuth().SaveAccessData(&model.AccessData{ClientId: model.NewId(), UserId: id, Token: model.NewId(), RedirectUri: "https://example.com"})
			return err
		}},
		{"code", func(id string) error {
			_, err := ss.OAuth().SaveAuthData(&model.AuthData{Code: model.NewId(), ClientId: model.NewId(), UserId: id, RedirectUri: "https://example.com"})
			return err
		}},
		{"command", func(id string) error {
			_, err := ss.CommandWebhook().Save(&model.CommandWebhook{UserId: id, CommandId: model.NewId(), ChannelId: model.NewId()})
			return err
		}},
		{"reset", func(id string) error {
			return ss.Token().Save(model.NewToken(model.TokenTypePasswordRecovery, `{"UserId":"`+id+`","Email":"new@example.com"}`))
		}},
		{"exchange", func(id string) error {
			return ss.Token().Save(model.NewToken(model.TokenTypeSSOCodeExchange, `{"user_id":"`+id+`"}`))
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			require.NoError(t, tc.write(inactive))
			require.Error(t, tc.write(bound), "bound owner")
			require.Error(t, tc.write(missing), "missing owner")
		})
	}
}

func TestAccountDeletionPostWriter(t *testing.T) {
	ss := openDeletionJobStore(t, deletionJobTestDB(t))
	db := ss.GetInternalMasterDB()
	rctx := request.TestContext(t)
	author, channel := model.NewId(), model.NewId()
	_, err := db.Exec("INSERT INTO users(id,deleteat) VALUES ($1,0)", author)
	require.NoError(t, err)
	_, err = db.Exec("INSERT INTO channels(id,teamid,deleteat) VALUES ($1,'',0)", channel)
	require.NoError(t, err)
	save := func(root string) (*model.Post, error) {
		return ss.Post().Save(rctx, &model.Post{UserId: author, ChannelId: channel, RootId: root, Message: "original"})
	}
	t.Run("missing root", func(t *testing.T) { _, err := save(model.NewId()); require.Error(t, err) })
	root, err := save("")
	require.NoError(t, err)
	t.Run("history failure rolls back content", func(t *testing.T) {
		_, err := db.Exec("ALTER TABLE posts ADD CONSTRAINT fixture_history CHECK (originalid='')")
		require.NoError(t, err)
		defer db.Exec("ALTER TABLE posts DROP CONSTRAINT fixture_history")
		updated := root.Clone()
		updated.Message = "changed"
		_, err = ss.Post().Update(rctx, updated, root.Clone())
		require.Error(t, err)
		var body string
		require.NoError(t, db.QueryRow("SELECT message FROM posts WHERE id=$1", root.Id).Scan(&body))
		require.Equal(t, "original", body)
	})
	t.Run("source of prior edit", func(t *testing.T) {
		old := root.Clone()
		old.Message = "stale"
		updated := root.Clone()
		updated.Message = "new text"
		_, err := ss.Post().Update(rctx, updated, old)
		require.NoError(t, err)
		var history string
		require.NoError(t, db.QueryRow("SELECT message FROM posts WHERE originalid=$1", root.Id).Scan(&history))
		require.Equal(t, "original", history)
	})
	t.Run("bound authors", func(t *testing.T) {
		require.NoError(t, insertDeletionJob(ss, model.NewId(), model.JobTypeAccountDeletion, author, deletionReceiptHash()))
		_, err := save("")
		require.Error(t, err)
		_, err = ss.Post().Overwrite(rctx, root.Clone())
		require.Error(t, err)
		_, err = ss.Post().Update(rctx, root.Clone(), root.Clone())
		require.Error(t, err)
	})
}

func TestAccountDeletionReplyPurgeOrder(t *testing.T) {
	ss := openDeletionJobStore(t, deletionJobTestDB(t))
	db := ss.GetInternalMasterDB()
	rctx := request.TestContext(t)
	channel, owner, other := model.NewId(), model.NewId(), model.NewId()
	_, err := db.Exec("INSERT INTO channels(id,teamid,deleteat) VALUES ($1,'',0)", channel)
	require.NoError(t, err)
	_, err = db.Exec("INSERT INTO users(id,deleteat) VALUES ($1,0),($2,0)", owner, other)
	require.NoError(t, err)
	for _, purgeFirst := range []bool{false, true} {
		root, err := ss.Post().Save(rctx, &model.Post{UserId: owner, ChannelId: channel, Message: "root"})
		require.NoError(t, err)
		gate, err := db.Begin()
		require.NoError(t, err)
		defer gate.Rollback()
		var holder int
		require.NoError(t, gate.QueryRow("SELECT pg_backend_pid()").Scan(&holder))
		blocked := func(blocker int) int {
			t.Helper()
			var pid int
			require.Eventually(t, func() bool {
				return db.QueryRow("SELECT pid FROM pg_stat_activity WHERE datname=current_database() AND $1=ANY(pg_blocking_pids(pid))", blocker).Scan(&pid) == nil
			}, 5*time.Second, 10*time.Millisecond)
			return pid
		}
		if purgeFirst {
			_, err = gate.Exec("DELETE FROM posts WHERE id=$1", root.Id)
		} else {
			_, err = gate.Exec("LOCK TABLE threads IN SHARE MODE")
		}
		require.NoError(t, err)
		reply := make(chan error, 1)
		go func() {
			_, err := ss.Post().Save(rctx, &model.Post{UserId: other, ChannelId: channel, RootId: root.Id, Message: "reply"})
			reply <- err
		}()
		writer := blocked(holder)
		if purgeFirst {
			require.NoError(t, gate.Commit())
			require.Error(t, <-reply)
			continue
		}
		seen := make(chan bool, 1)
		go func() {
			tx, err := db.Begin()
			if err != nil {
				seen <- false
				return
			}
			defer tx.Rollback()
			if _, err = tx.Exec("SELECT id FROM posts WHERE id=$1 FOR UPDATE", root.Id); err != nil {
				seen <- false
				return
			}
			var keep bool
			err = tx.QueryRow("SELECT EXISTS(SELECT FROM posts WHERE rootid=$1 AND userid=$2 AND originalid='')", root.Id, other).Scan(&keep)
			seen <- err == nil && keep
		}()
		blocked(writer)
		require.NoError(t, gate.Commit())
		require.NoError(t, <-reply)
		require.True(t, <-seen)
	}
}

func TestAccountDeletionTokenKnownRecipient(t *testing.T) {
	ss := openDeletionJobStore(t, deletionJobTestDB(t))
	rctx := request.TestContext(t)
	original, replacement := model.NewId(), model.NewId()
	email := model.NewId() + "@example.com"
	_, err := ss.GetInternalMasterDB().Exec("INSERT INTO users(id,email) VALUES ($1,$2),($3,$4)", original, "changed@example.com", replacement, email)
	require.NoError(t, err)
	for _, token := range []*model.Token{
		model.NewToken(model.TokenTypeGuestMagicLink, model.MapToJSON(map[string]string{"email": email})),
		model.NewToken(model.TokenTypeSaml, email),
		model.NewToken(model.TokenTypeOAuth, email+":email_to_sso:cookie"),
	} {
		require.Error(t, ss.Token().SaveForUser(rctx, token, original))
		require.NoError(t, ss.Token().SaveForUser(rctx, token, replacement))
	}
}

func TestAccountDeletionFileCallback(t *testing.T) {
	ss := openDeletionJobStore(t, deletionJobTestDB(t))
	rctx := request.TestContext(t)
	owner := model.NewId()
	db := ss.GetInternalMasterDB()
	_, err := db.Exec("INSERT INTO users(id,deleteat) VALUES ($1,0)", owner)
	require.NoError(t, err)
	file, err := ss.FileInfo().Save(rctx, &model.FileInfo{CreatorId: owner, Path: "old/sample", Name: "sample"})
	require.NoError(t, err)
	require.NoError(t, ss.FileInfo().SetMiniPreview(rctx, file, []byte{1}))
	_, err = db.Exec("UPDATE fileinfo SET path='new/sample' WHERE id=$1", file.Id)
	require.NoError(t, err)
	require.Error(t, ss.FileInfo().SetMiniPreview(rctx, file, []byte{2}))
	require.Error(t, ss.FileInfo().SetContent(rctx, file, "old extraction"))
	_, err = db.Exec("DELETE FROM fileinfo WHERE id=$1", file.Id)
	require.NoError(t, err)
	require.Error(t, ss.FileInfo().SetMiniPreview(rctx, file, []byte{3}))
	var count int
	require.NoError(t, db.QueryRow("SELECT count(*) FROM fileinfo WHERE id=$1", file.Id).Scan(&count))
	require.Zero(t, count)
	for _, sentinel := range []string{model.UploadNoUserID, model.BookmarkFileOwner} {
		_, err = ss.FileInfo().Save(rctx, &model.FileInfo{CreatorId: sentinel, Path: "local/sample", Name: "sample"})
		require.NoError(t, err)
	}
}

func TestAccountDeletionStructuredUsers(t *testing.T) {
	ss := openDeletionJobStore(t, deletionJobTestDB(t))
	owner := model.NewId()
	_, err := ss.GetInternalMasterDB().Exec("INSERT INTO users(id,deleteat) VALUES ($1,1)", owner)
	require.NoError(t, err)
	require.NoError(t, insertDeletionJob(ss, model.NewId(), model.JobTypeAccountDeletion, owner, deletionReceiptHash()))
	group, field, target := model.NewId(), model.NewId(), model.NewId()
	_, err = ss.GetInternalMasterDB().Exec("INSERT INTO posts(id,channelid,userid,deleteat,rootid,originalid) VALUES ($1,$2,$3,0,'','')", target, model.NewId(), model.NewId())
	require.NoError(t, err)
	_, err = ss.GetInternalMasterDB().Exec("INSERT INTO propertyfields(id,groupid,name,type,attrs,createat,updateat,deleteat) VALUES ($1,$2,'assigned','user','{}',1,1,0)", field, group)
	require.NoError(t, err)
	_, err = ss.PropertyValue().Create(&model.PropertyValue{TargetType: model.PropertyValueTargetTypePost, TargetID: target, GroupID: group, FieldID: field, Value: []byte(`"` + owner + `"`)})
	require.Error(t, err)
	_, err = ss.GetInternalMasterDB().Exec("UPDATE propertyfields SET type='text' WHERE id=$1", field)
	require.NoError(t, err)
	_, err = ss.PropertyValue().Create(&model.PropertyValue{TargetType: model.PropertyValueTargetTypePost, TargetID: target, GroupID: group, FieldID: field, Value: []byte(`"` + owner + `"`)})
	require.NoError(t, err)
}

func TestAccountDeletionDerivedAndMaintenanceWriters(t *testing.T) {
	ss := openDeletionJobStore(t, deletionJobTestDB(t))
	ctx := request.TestContext(t)
	db := ss.GetInternalMasterDB()
	remote, bot := model.NewId(), model.NewId()
	_, err := db.Exec("INSERT INTO users(id,remoteid,deleteat) VALUES ($1,$2,1),($3,NULL,0)", remote, model.NewId(), bot)
	require.NoError(t, err)
	_, err = db.Exec("INSERT INTO bots(userid,ownerid,deleteat) VALUES ($1,'sample.plugin',0)", bot)
	require.NoError(t, err)
	for _, id := range []string{remote, bot} {
		require.NoError(t, ss.Status().SaveOrUpdate(&model.Status{UserId: id, Status: model.StatusOnline}))
	}
	var file *model.FileInfo
	for _, creator := range []string{model.UploadNoUserID, model.BookmarkFileOwner, remote} {
		file, err = ss.FileInfo().Save(ctx, &model.FileInfo{CreatorId: creator, Name: "sample", Path: "files/sample"})
		require.NoError(t, err)
	}
	attachment := &model.SharedChannelAttachment{FileId: file.Id, RemoteId: model.NewId()}
	_, err = ss.SharedChannel().UpsertAttachment(attachment)
	require.NoError(t, err)
	post, err := ss.Post().Save(ctx, &model.Post{UserId: remote, ChannelId: model.NewId(), Message: "sample"})
	require.NoError(t, err)
	tmp := &model.TemporaryPost{ID: post.Id, Type: model.PostTypeDefault, ExpireAt: model.GetMillis() + 60000, Message: "sample"}
	_, err = ss.TemporaryPost().Save(ctx, tmp)
	require.NoError(t, err)
	require.NoError(t, insertDeletionJob(ss, model.NewId(), model.JobTypeAccountDeletion, remote, deletionReceiptHash()))
	_, err = ss.SharedChannel().UpsertAttachment(attachment)
	require.Error(t, err)
	_, err = ss.TemporaryPost().Save(ctx, tmp)
	require.Error(t, err)
	require.NoError(t, ss.Status().ResetAll())
	bound, err := ss.Status().Get(remote)
	require.NoError(t, err)
	require.Equal(t, model.StatusOnline, bound.Status)
	other, err := ss.Status().Get(bot)
	require.NoError(t, err)
	require.Equal(t, model.StatusOffline, other.Status)
	_, err = ss.Job().Save(&model.Job{Id: model.NewId(), Type: model.JobTypeExportUsersToCSV, Status: model.JobStatusPending, Data: model.StringMap{"requesting_user_id": remote}})
	require.ErrorIs(t, err, store.ErrAccountDeletionPending)
}

func TestAccountDeletionReviewedWriters(t *testing.T) {
	ss := openDeletionJobStore(t, deletionJobTestDB(t))
	db, rctx := ss.GetInternalMasterDB(), request.TestContext(t)
	owner, other, team := model.NewId(), model.NewId(), model.NewId()
	_, err := db.Exec("INSERT INTO users(id,deleteat) VALUES($1,0),($2,0)", owner, other)
	require.NoError(t, err)
	channel, err := ss.Channel().Save(rctx, &model.Channel{CreatorId: owner, TeamId: team, Name: "review", DisplayName: "Review", Type: model.ChannelTypeOpen}, -1)
	require.NoError(t, err)
	root, err := ss.Post().Save(rctx, &model.Post{UserId: other, ChannelId: channel.Id, Message: "root"})
	require.NoError(t, err)
	reply := func(id string) error {
		_, err := ss.Post().Save(rctx, &model.Post{UserId: id, ChannelId: channel.Id, RootId: root.Id, Message: "reply"})
		return err
	}
	require.NoError(t, reply(owner))
	_, err = db.Exec("DELETE FROM threads WHERE postid=$1", root.Id)
	require.NoError(t, err)
	require.NoError(t, ss.ChannelMemberHistory().LogJoinEvent(owner, channel.Id, 1))
	cats := make([]*model.SidebarCategoryWithChannels, 0, 2)
	for _, id := range []string{other, owner} {
		_, err := ss.Channel().CreateInitialSidebarCategories(rctx, id, team)
		require.NoError(t, err)
		category, err := ss.Channel().CreateSidebarCategory(id, team, &model.SidebarCategoryWithChannels{SidebarCategory: model.SidebarCategory{UserId: id, TeamId: team, Type: model.SidebarCategoryCustom, DisplayName: "Original"}})
		require.NoError(t, err)
		category.DisplayName = "Updated"
		cats = append(cats, category)
	}
	require.NoError(t, insertDeletionJob(ss, model.NewId(), model.JobTypeAccountDeletion, owner, deletionReceiptHash()))
	t.Run("category scope", func(t *testing.T) {
		_, _, err := ss.Channel().UpdateSidebarCategories(other, team, cats)
		require.Error(t, err)
		_, _, err = ss.Channel().UpdateSidebarCategories(other, model.NewId(), cats[:1])
		require.Error(t, err)
		var count int
		require.NoError(t, db.QueryRow("SELECT count(*) FROM sidebarcategories WHERE id IN ($1,$2) AND displayname='Original'", cats[0].Id, cats[1].Id).Scan(&count))
		require.Equal(t, 2, count)
		updated, _, err := ss.Channel().UpdateSidebarCategories(other, team, cats[:1])
		require.NoError(t, err)
		require.Equal(t, "Updated", updated[0].DisplayName)
	})
	t.Run("leave", func(t *testing.T) {
		require.Error(t, ss.ChannelMemberHistory().LogLeaveEvent(rctx, owner, channel.Id, 2))
		var open bool
		require.NoError(t, db.QueryRow("SELECT leavetime IS NULL FROM channelmemberhistory WHERE userid=$1 AND channelid=$2", owner, channel.Id).Scan(&open))
		require.True(t, open)
	})
	t.Run("shared metadata", func(t *testing.T) {
		channel.Header = "new header"
		updated, err := ss.Channel().Update(rctx, channel)
		require.NoError(t, err)
		require.Equal(t, owner, updated.CreatorId)
		require.Equal(t, "new header", updated.Header)
	})
	t.Run("participant rebuild", func(t *testing.T) {
		require.NoError(t, reply(other))
		thread, err := ss.Thread().Get(root.Id)
		require.NoError(t, err)
		require.NotContains(t, thread.Participants, owner)
		require.Contains(t, thread.Participants, other)
		require.EqualValues(t, 2, thread.ReplyCount)
	})
}

func TestAccountDeletionLargeMaintenance(t *testing.T) {
	ss := openDeletionJobStore(t, deletionJobTestDB(t))
	db := ss.GetInternalMasterDB()
	_, err := db.Exec("INSERT INTO users(id,deleteat) SELECT lpad(to_hex(i),26,'0'),0 FROM generate_series(1,65536) i")
	require.NoError(t, err)
	_, err = db.Exec("INSERT INTO status(userid,status,manual) SELECT id,'online',false FROM users")
	require.NoError(t, err)
	require.NoError(t, ss.Status().ResetAll())
	var count int
	require.NoError(t, db.QueryRow("SELECT COUNT(*) FROM status WHERE status='offline'").Scan(&count))
	require.Equal(t, 65536, count)
	_, err = db.Exec("UPDATE status SET status='dnd',prevstatus='online',dndendtime=1,lastactivityat=0")
	require.NoError(t, err)
	reset, err := ss.Status().UpdateExpiredDNDStatuses()
	require.NoError(t, err)
	require.Len(t, reset, 65536)
	_, err = db.Exec("INSERT INTO scheduledposts(id,userid,channelid,scheduledat,errorcode,repeattype) SELECT id,id,$1,1,'','' FROM users", model.NewId())
	require.NoError(t, err)
	require.NoError(t, ss.ScheduledPost().UpdateOldScheduledPosts(request.TestContext(t), 2))
	require.NoError(t, db.QueryRow("SELECT count(*) FROM scheduledposts WHERE errorcode=$1", model.ScheduledPostErrorUnableToSend).Scan(&count))
	require.Equal(t, 65536, count)
}

func TestAccountDeletionRebuiltThreadOwnerOrder(t *testing.T) {
	ss := openDeletionJobStore(t, deletionJobTestDB(t))
	db, rctx := ss.GetInternalMasterDB(), request.TestContext(t)
	former, writer, channel := model.NewId(), model.NewId(), model.NewId()
	_, err := db.Exec("INSERT INTO users(id,deleteat) VALUES($1,0),($2,0)", former, writer)
	require.NoError(t, err)
	_, err = db.Exec("INSERT INTO channels(id,teamid,deleteat) VALUES($1,'',0)", channel)
	require.NoError(t, err)
	root, err := ss.Post().Save(rctx, &model.Post{UserId: writer, ChannelId: channel, Message: "root"})
	require.NoError(t, err)
	reply := func(id string) error {
		_, err := ss.Post().Save(rctx, &model.Post{UserId: id, ChannelId: channel, RootId: root.Id, Message: "reply"})
		return err
	}
	require.NoError(t, reply(former))
	_, err = db.Exec("DELETE FROM threads WHERE postid=$1", root.Id)
	require.NoError(t, err)
	freeze, err := db.Begin()
	require.NoError(t, err)
	defer freeze.Rollback()
	var pid int
	require.NoError(t, freeze.QueryRow("SELECT pg_backend_pid()").Scan(&pid))
	_, err = freeze.Exec("UPDATE users SET deleteat=1 WHERE id=$1", former)
	require.NoError(t, err)
	done := make(chan error, 1)
	go func() { done <- reply(writer) }()
	require.Eventually(t, func() bool {
		var waiting bool
		return db.QueryRow("SELECT EXISTS(SELECT FROM pg_stat_activity WHERE datname=current_database() AND $1=ANY(pg_blocking_pids(pid)))", pid).Scan(&waiting) == nil && waiting
	}, 5*time.Second, 10*time.Millisecond)
	// The reply is waiting for a historical user and cannot own its root yet.
	var locked string
	require.NoError(t, freeze.QueryRow("SELECT id FROM posts WHERE id=$1 FOR UPDATE NOWAIT", root.Id).Scan(&locked))
	_, err = freeze.Exec("INSERT INTO jobs(id,type,createat,status,data) VALUES($1,$2,1,'pending',jsonb_build_object('user_id',$3::text))", model.NewId(), model.JobTypeAccountDeletion, former)
	require.NoError(t, err)
	require.NoError(t, freeze.Commit())
	require.NoError(t, <-done)
	thread, err := ss.Thread().Get(root.Id)
	require.NoError(t, err)
	require.EqualValues(t, 2, thread.ReplyCount)
	require.Equal(t, model.StringArray{writer}, thread.Participants)
}
