// Copyright (c) 2015-present Mattermost, Inc. All Rights Reserved.
// See LICENSE.txt for license information.

package app

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/lib/pq"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/builder-shin/orlu/platform/server/channels/store"
	"github.com/builder-shin/orlu/platform/server/public/model"
	"github.com/builder-shin/orlu/platform/server/public/shared/request"
)

func TestDeletionConversationAdmission(t *testing.T) {
	th := Setup(t).InitBasic(t)
	th.App.UpdateConfig(func(c *model.Config) {
		*c.ServiceSettings.EnableSelfServiceAccountDeletion = true
		*c.TeamSettings.RestrictDirectMessage = model.DirectMessageAny
		*c.ServiceSettings.EnableIncomingWebhooks = true
	})
	a, _, proof := deletionProof(t, th)
	b := th.BasicUser
	th.LinkUserToTeam(t, a, th.BasicTeam)
	rctx := th.Context.WithSession(&model.Session{UserId: b.Id})
	dm, ae := th.App.GetOrCreateDirectChannelInTeam(rctx, th.BasicTeam.Id, a.Id, b.Id)
	require.Nil(t, ae)
	group, ae := th.App.CreateGroupChannelInTeam(rctx, th.BasicTeam.Id, []string{a.Id, b.Id, th.BasicUser2.Id}, b.Id)
	require.Nil(t, ae)
	hook, ae := th.App.CreateIncomingWebhookForChannel(b.Id, th.BasicChannel, &model.IncomingWebhook{ChannelId: th.BasicChannel.Id})
	require.Nil(t, ae)
	st := th.Server.Store()
	post, err := st.Post().Save(rctx, &model.Post{UserId: b.Id, ChannelId: dm.Id, Message: "history"})
	require.NoError(t, err)
	reply, err := st.Post().Save(rctx, &model.Post{UserId: b.Id, ChannelId: dm.Id, RootId: post.Id, Message: "prior reply"})
	require.NoError(t, err)
	file, err := st.FileInfo().Save(rctx, &model.FileInfo{CreatorId: b.Id, ChannelId: dm.Id, PostId: post.Id, Path: "files/history", Name: "history"})
	require.NoError(t, err)
	pending, err := st.ScheduledPost().CreateScheduledPost(rctx, &model.ScheduledPost{Draft: model.Draft{UserId: b.Id, ChannelId: dm.Id, Message: "old schedule"}, ScheduledAt: model.GetMillis() - 100})
	require.NoError(t, err)
	journal := st.AccountFileWrite()
	op, err := journal.Reserve(rctx, b.Id, model.NewId(), strings.Repeat("a", 64))
	require.NoError(t, err)
	require.NoError(t, journal.Bind(rctx, op, "upload-id"))
	upload, ae := th.App.CreateUploadSession(rctx, &model.UploadSession{Id: model.NewId(), Type: model.UploadTypeAttachment, ChannelId: dm.Id, UserId: b.Id, Filename: "session.txt", FileSize: 4})
	require.Nil(t, ae)
	stored, err := journal.Reserve(rctx, b.Id, model.NewId(), strings.Repeat("a", 64))
	require.NoError(t, err)
	require.NoError(t, journal.Bind(rctx, stored, "before-marker"))
	require.NoError(t, journal.Seal(rctx, stored, dm.Id, []model.AccountFilePart{{Number: 1, ETag: "earlier", Size: 1}}))
	require.NoError(t, journal.MarkStored(rctx, stored))
	_, err = th.App.acceptAccountDeletion(rctx, proof, strings.Repeat("6", 64))
	require.NoError(t, err)
	marked, err := st.Channel().Get(dm.Id, false)
	require.NoError(t, err)
	marked.Props[model.ChannelPropAccountDeletionReadOnly] = false
	canonical, err := st.Channel().Update(rctx, marked)
	require.NoError(t, err)
	require.Equal(t, true, canonical.Props[model.ChannelPropAccountDeletionReadOnly])
	for _, c := range []*model.Channel{dm, group} {
		restricted, ae := th.App.CheckIfChannelIsRestrictedDM(rctx, c)
		require.Nil(t, ae)
		assert.True(t, restricted)
		teams, ae := th.App.GetDirectOrGroupMessageMembersCommonTeamsAsUser(rctx, c.Id)
		require.Nil(t, ae)
		assert.Empty(t, teams)
	}
	db := th.SQLStore.GetInternalMasterDB()
	_, err = db.Exec("DELETE FROM channelmembers WHERE userid=$1", a.Id)
	require.NoError(t, err)
	_, err = db.Exec("DELETE FROM users WHERE id=$1", a.Id)
	require.NoError(t, err)
	for _, c := range []*model.Channel{dm, group} {
		restricted, ae := th.App.CheckIfChannelIsRestrictedDM(rctx, c)
		require.Nil(t, ae)
		assert.True(t, restricted)
	}
	ae = th.App.HandleIncomingWebhook(rctx, hook.Id, &model.IncomingWebhookRequest{Text: "late webhook", ChannelName: "#" + group.Name})
	require.NotNil(t, ae)
	require.Equal(t, "api.post.create_post.can_not_post_in_restricted_dm.error", ae.Id)
	_, ae = th.App.GetChannel(rctx, dm.Id)
	require.Nil(t, ae)
	read, ae := th.App.GetPosts(rctx, dm.Id, 0, 20)
	require.Nil(t, ae)
	require.Equal(t, post.Message, read.Posts[post.Id].Message)
	require.Equal(t, reply.Message, read.Posts[reply.Id].Message)
	info, err := st.FileInfo().Get(file.Id)
	require.NoError(t, err)
	require.Equal(t, file.Path, info.Path)
	_, _, ae = th.App.CreatePostAsUser(rctx, &model.Post{UserId: b.Id, ChannelId: dm.Id, Message: "late message"}, "", true)
	assert.NotNil(t, ae)
	lateBytes := bytes.NewReader([]byte("late"))
	_, ae = th.App.UploadData(rctx, upload, lateBytes)
	require.NotNil(t, ae)
	assert.Equal(t, "app.upload.create.cannot_upload_to_restricted_dm.error", ae.Id)
	assert.Equal(t, 4, lateBytes.Len())
	queued, err := st.ScheduledPost().Get(rctx, pending.Id)
	require.NoError(t, err)
	assert.Equal(t, model.ScheduledPostErrorCodeRestrictedDM, queued.ErrorCode)
	member, err := st.Channel().GetMember(rctx, group.Id, b.Id)
	require.NoError(t, err)
	member.SchemeAdmin = !member.SchemeAdmin
	for name, write := range map[string]func() error{
		"publish stored file": func() error {
			return journal.CommitFileInfo(rctx, stored, &model.FileInfo{Id: stored.FileID, CreatorId: b.Id, Path: stored.Key, ChannelId: dm.Id, Name: "late", Size: 1})
		},
		"delete conversation": func() error { return st.Post().PermanentDeleteByChannel(rctx, group.Id) },
		"member role":         func() error { _, e := st.Channel().UpdateMember(rctx, member); return e },
		"role sync":           func() error { _, e := st.Channel().UpdateMembersRole(group.Id, []string{b.Id}); return e },
		"archive":             func() error { return st.Channel().Delete(group.Id, model.GetMillis()) },
		"remove member":       func() error { return st.Channel().RemoveMember(rctx, group.Id, b.Id) },
		"seal": func() error {
			return journal.Seal(rctx, op, dm.Id, []model.AccountFilePart{{Number: 1, ETag: "local", Size: 1}})
		},
		"file detach": func() error { return st.FileInfo().DeleteForPostByIds(rctx, post.Id, []string{file.Id}) },
		"ack": func() error {
			_, err := st.PostAcknowledgement().SaveWithModel(&model.PostAcknowledgement{PostId: post.Id, UserId: b.Id, ChannelId: dm.Id})
			return err
		},
		"bookmark": func() error {
			_, err := st.ChannelBookmark().Save(&model.ChannelBookmark{ChannelId: dm.Id, OwnerId: b.Id, DisplayName: "new", Type: model.ChannelBookmarkLink, LinkUrl: "https://example.com"}, false)
			return err
		},
		"post": func() error {
			_, e := st.Post().Save(rctx, &model.Post{UserId: b.Id, ChannelId: dm.Id, Message: "new"})
			return e
		},
		"reply": func() error {
			_, e := st.Post().Save(rctx, &model.Post{UserId: b.Id, ChannelId: dm.Id, RootId: post.Id, Message: "new reply"})
			return e
		},
		"edit": func() error {
			p := post.Clone()
			p.Message = "edit"
			_, e := st.Post().Update(rctx, p, post.Clone())
			return e
		},
		"reaction": func() error {
			_, e := st.Reaction().Save(&model.Reaction{UserId: b.Id, PostId: post.Id, ChannelId: dm.Id, EmojiName: "smile"})
			return e
		},
		"draft": func() error {
			_, e := st.Draft().Upsert(&model.Draft{UserId: b.Id, ChannelId: dm.Id, Message: "new"})
			return e
		},
		"schedule": func() error {
			_, e := st.ScheduledPost().CreateScheduledPost(rctx, &model.ScheduledPost{Draft: model.Draft{UserId: b.Id, ChannelId: dm.Id, Message: "new"}})
			return e
		},
		"file": func() error {
			_, e := st.FileInfo().Save(rctx, &model.FileInfo{CreatorId: b.Id, ChannelId: dm.Id, Name: "new", Path: "files/new"})
			return e
		},
		"delete": func() error { return st.Post().Delete(rctx, reply.Id, model.GetMillis(), b.Id) },
	} {
		t.Run(name, func(t *testing.T) { assert.ErrorIs(t, write(), store.ErrConversationReadOnly) })
	}
	unrelated, ae := th.App.GetOrCreateDirectChannel(rctx, b.Id, th.CreateBot(t).UserId)
	require.Nil(t, ae)
	_, err = st.Post().Save(rctx, &model.Post{UserId: b.Id, ChannelId: unrelated.Id, Message: "unrelated"})
	require.NoError(t, err)
}

func TestDeletionChannelCanonicalProperties(t *testing.T) {
	th := Setup(t).InitBasic(t)
	c := &model.Channel{TeamId: th.BasicTeam.Id, Name: model.NewId(), DisplayName: "canonical", Type: model.ChannelTypeOpen, CreatorId: th.BasicUser.Id, Props: model.StringInterface{"account_deletion_read_only": true}}
	created, ae := th.App.CreateChannel(th.Context, c, true)
	require.Nil(t, ae)
	assert.NotContains(t, created.Props, "account_deletion_read_only")
	events, closeWS := connectFakeWebSocket(t, th, th.BasicUser.Id, "", []model.WebsocketEventType{model.WebsocketEventChannelUpdated})
	defer closeWS()
	created = created.DeepCopy()
	created.AddProp("account_deletion_read_only", true)
	updated, ae := th.App.UpdateChannel(th.Context, created)
	require.Nil(t, ae)
	assert.NotContains(t, updated.Props, "account_deletion_read_only")
	select {
	case event := <-events:
		var sent model.Channel
		require.NoError(t, json.Unmarshal([]byte(event.GetData()["channel"].(string)), &sent))
		require.Equal(t, updated.Id, sent.Id)
		require.NotContains(t, sent.Props, "account_deletion_read_only")
	case <-time.After(5 * time.Second):
		t.Fatal("missing channel_updated")
	}
	for _, cache := range []bool{true, false} {
		fetched, e := th.Server.Store().Channel().Get(updated.Id, cache)
		require.NoError(t, e)
		require.NotContains(t, fetched.Props, "account_deletion_read_only")
	}
}

func TestDeletionConversationCommitOrder(t *testing.T) {
	th := Setup(t).InitBasic(t)
	th.App.UpdateConfig(func(c *model.Config) { *c.ServiceSettings.EnableSelfServiceAccountDeletion = true })
	st, db := th.Server.Store(), th.SQLStore.GetInternalMasterDB()
	for tableIndex, table := range []string{"drafts", "posts", "fileinfo"} {
		for _, markerFirst := range []bool{true, false} {
			t.Run(fmt.Sprintf("%s/markerFirst=%t", table, markerFirst), func(t *testing.T) {
				a, _, proof := deletionProof(t, th)
				dm, ae := th.App.GetOrCreateDirectChannel(th.Context, a.Id, th.BasicUser.Id)
				require.Nil(t, ae)
				gate, err := db.Begin()
				require.NoError(t, err)
				defer gate.Rollback()
				var holder int
				require.NoError(t, gate.QueryRow("SELECT pg_backend_pid()").Scan(&holder))
				if markerFirst {
					_, err = gate.Exec("LOCK TABLE jobs IN SHARE MODE")
				} else {
					_, err = gate.Exec("LOCK TABLE " + table + " IN SHARE MODE")
				}
				require.NoError(t, err)
				waitForBlock := func(pid int) int {
					t.Helper()
					var waiting int
					require.Eventually(t, func() bool {
						return db.QueryRow("SELECT pid FROM pg_stat_activity WHERE datname=current_database() AND $1=ANY(pg_blocking_pids(pid)) LIMIT 1", pid).Scan(&waiting) == nil
					}, 5*time.Second, 10*time.Millisecond)
					return waiting
				}
				ac, wc := make(chan error, 1), make(chan error, 1)
				accept := func() {
					hash := fmt.Sprintf("%064x", 2*tableIndex+1)
					if markerFirst {
						hash = fmt.Sprintf("%064x", 2*tableIndex+2)
					}
					_, e := st.AccountDeletion().Accept(th.Context, proof, hash)
					ac <- e
				}
				write := func() {
					var e error
					switch table {
					case "posts":
						_, e = st.Post().Save(th.Context, &model.Post{UserId: th.BasicUser.Id, ChannelId: dm.Id, Message: "during accept"})
					case "fileinfo":
						_, e = st.FileInfo().Save(th.Context, &model.FileInfo{CreatorId: th.BasicUser.Id, ChannelId: dm.Id, Path: "during/accept", Name: "file"})
					case "drafts":
						_, e = st.Draft().Upsert(&model.Draft{UserId: th.BasicUser.Id, ChannelId: dm.Id, Message: "during accept"})
					}
					wc <- e
				}
				if markerFirst {
					go accept()
					pid := waitForBlock(holder)
					go write()
					waitForBlock(pid)
				} else {
					go write()
					pid := waitForBlock(holder)
					go accept()
					waitForBlock(pid)
				}
				require.NoError(t, gate.Commit())
				require.NoError(t, <-ac)
				if markerFirst {
					require.ErrorIs(t, <-wc, store.ErrConversationReadOnly)
				} else {
					require.NoError(t, <-wc)
				}
				var count int
				require.NoError(t, db.QueryRow("SELECT COUNT(*) FROM "+table+" WHERE channelid=$1", dm.Id).Scan(&count))
				if markerFirst {
					require.Zero(t, count)
				} else {
					require.Equal(t, 1, count)
				}
			})
		}
	}
}

func TestDeletionConversationCountersCommitWithPost(t *testing.T) {
	th := Setup(t).InitBasic(t)
	dm, ae := th.App.GetOrCreateDirectChannel(th.Context, th.BasicUser.Id, th.BasicUser2.Id)
	require.Nil(t, ae)
	db := th.SQLStore.GetInternalMasterDB()
	_, err := db.Exec("ALTER TABLE channels ADD CONSTRAINT prevent_test_counter CHECK (id<>'" + dm.Id + "' OR totalmsgcount=0) NOT VALID")
	require.NoError(t, err)
	t.Cleanup(func() {
		_, err := db.Exec("ALTER TABLE channels DROP CONSTRAINT prevent_test_counter")
		require.NoError(t, err)
	})
	post := &model.Post{UserId: th.BasicUser.Id, ChannelId: dm.Id, Message: "counter rollback"}
	_, err = th.Server.Store().Post().Save(th.Context, post)
	assert.Error(t, err)
	var count int
	require.NoError(t, db.QueryRow("SELECT count(*) FROM posts WHERE id=$1", post.Id).Scan(&count))
	assert.Zero(t, count)
}

func TestDeletionConversationFixOne(t *testing.T) {
	th := Setup(t).InitBasic(t)
	th.App.UpdateConfig(func(c *model.Config) {
		*c.ServiceSettings.EnableSelfServiceAccountDeletion = true
		*c.WranglerSettings.MoveThreadFromDirectMessageChannelEnable = true
		*c.TeamSettings.RestrictDirectMessage = model.DirectMessageAny
	})
	th.Server.SetLicense(getLicWithSkuShortName(model.LicenseShortSkuProfessional))
	a, _, proof := deletionProof(t, th)
	b, st, ctx := th.BasicUser, th.Server.Store(), th.Context
	th.LinkUserToTeam(t, a, th.BasicTeam)
	dm, ae := th.App.GetOrCreateDirectChannelInTeam(ctx, th.BasicTeam.Id, a.Id, b.Id)
	require.Nil(t, ae)
	gm, ae := th.App.CreateGroupChannelInTeam(ctx, th.BasicTeam.Id, []string{a.Id, b.Id, th.BasicUser2.Id}, b.Id)
	require.Nil(t, ae)
	p, err := st.Post().Save(ctx, &model.Post{UserId: b.Id, ChannelId: dm.Id, Message: model.NewId()})
	require.NoError(t, err)
	group := th.CreateGroup(t)
	linked, err := st.Group().CreateGroupSyncable(model.NewGroupChannel(group.Id, gm.Id, true))
	require.NoError(t, err)
	var completed, recurring []*model.ScheduledPost
	for _, ch := range []*model.Channel{dm, th.BasicChannel} {
		for _, repeat := range []bool{false, true} {
			sp := &model.ScheduledPost{Draft: model.Draft{UserId: b.Id, ChannelId: ch.Id, Message: model.NewId()}, ScheduledAt: model.GetMillis() - 500}
			if repeat {
				sp.RepeatType = model.ScheduledPostRepeatTypeWeekly
				sp.RepeatTimezone = "UTC"
			}
			sp, err = st.ScheduledPost().CreateScheduledPost(ctx, sp)
			require.NoError(t, err)
			out, err := th.App.postScheduledPost(ctx, sp)
			require.NoError(t, err)
			require.Equal(t, scheduledPostPosted, out)
			if repeat {
				sp.ScheduledAt, err = sp.ComputeNextScheduledAt(model.GetMillis())
				require.NoError(t, err)
				recurring = append(recurring, sp)
			} else {
				completed = append(completed, sp)
			}
		}
	}

	db := th.SQLStore.GetInternalMasterDB()
	file, err := st.FileInfo().Save(ctx, &model.FileInfo{CreatorId: b.Id, Path: model.NewId(), Name: "history"})
	require.NoError(t, err)
	_, err = db.Exec(`CREATE FUNCTION pause_file_deletion() RETURNS trigger LANGUAGE plpgsql AS $$ BEGIN PERFORM pg_advisory_xact_lock(932721); RETURN NULL; END $$;
		CREATE TRIGGER pause_file_deletion BEFORE DELETE ON fileinfo FOR EACH STATEMENT EXECUTE FUNCTION pause_file_deletion()`)
	require.NoError(t, err)
	defer db.Exec("DROP TRIGGER pause_file_deletion ON fileinfo; DROP FUNCTION pause_file_deletion()")
	gate, err := db.Begin()
	require.NoError(t, err)
	defer gate.Rollback()
	var pid int
	require.NoError(t, gate.QueryRow("SELECT pg_backend_pid() FROM pg_advisory_xact_lock(932721)").Scan(&pid))
	done := make(chan error, 1)
	go func() { done <- st.FileInfo().PermanentDelete(ctx, file.Id) }()
	require.Eventually(t, func() bool {
		var blocked bool
		return db.QueryRow("SELECT EXISTS(SELECT FROM pg_stat_activity WHERE datname=current_database() AND $1=ANY(pg_blocking_pids(pid)))", pid).Scan(&blocked) == nil && blocked
	}, 5*time.Second, 10*time.Millisecond)
	require.NoError(t, st.FileInfo().AttachToPost(ctx, file.Id, p.Id, dm.Id, b.Id))
	_, err = th.App.acceptAccountDeletion(ctx, proof, strings.Repeat("9", 64))
	require.NoError(t, err)
	require.NoError(t, gate.Commit())
	t.Run("file reattached during delete", func(t *testing.T) {
		assert.ErrorIs(t, <-done, store.ErrFileWriteFenced)
		got, e := st.FileInfo().Get(file.Id)
		require.NoError(t, e)
		assert.Equal(t, p.Id, got.PostId)
	})
	t.Run("primary type", func(t *testing.T) {
		restricted, e := th.App.CheckIfChannelIsRestrictedDM(ctx, &model.Channel{Id: dm.Id, Type: model.ChannelTypeOpen})
		require.Nil(t, e)
		assert.True(t, restricted)
		// Prime the cache with an open channel, then change only its primary row.
		open := th.CreateChannel(t, th.BasicTeam)
		_, e = th.App.GetChannel(ctx, open.Id)
		require.Nil(t, e)
		_, err := db.Exec(`UPDATE channels SET type='G',props='{"account_deletion_read_only":true}'::jsonb WHERE id=$1`, open.Id)
		require.NoError(t, err)
		teams, e := th.App.GetDirectOrGroupMessageMembersCommonTeams(ctx, open.Id)
		require.Nil(t, e)
		require.Empty(t, teams)

	})
	t.Run("group links", func(t *testing.T) {
		other := th.CreateGroup(t)
		_, e := th.App.UpsertGroupSyncable(model.NewGroupChannel(other.Id, gm.Id, true))
		assert.NotNil(t, e)
		_, err := st.Group().GetGroupSyncable(other.Id, th.BasicTeam.Id, model.GroupSyncableTypeTeam)
		assert.Error(t, err)
		linked.AutoAdd = false
		_, err = st.Group().UpdateGroupSyncable(linked)
		assert.ErrorIs(t, err, store.ErrConversationReadOnly)
		_, err = st.Group().DeleteGroupSyncable(group.Id, gm.Id, model.GroupSyncableTypeChannel)
		assert.ErrorIs(t, err, store.ErrConversationReadOnly)
		_, err = st.Group().CreateGroupSyncable(model.NewGroupChannel(th.CreateGroup(t).Id, gm.Id, true))
		assert.ErrorIs(t, err, store.ErrConversationReadOnly)
		_, e = th.App.UpsertGroupSyncable(model.NewGroupTeam(group.Id, th.BasicTeam.Id, true))
		require.Nil(t, e)
		_, e = th.App.DeleteGroupSyncable(group.Id, th.BasicTeam.Id, model.GroupSyncableTypeTeam)
		require.Nil(t, e)
		history, err := st.Group().GetGroupSyncable(group.Id, gm.Id, model.GroupSyncableTypeChannel)
		require.NoError(t, err)
		require.Zero(t, history.DeleteAt)
		require.True(t, history.AutoAdd)

	})
	t.Run("mixed channel finalization", func(t *testing.T) {
		events, closeWS := connectFakeWebSocket(t, th, b.Id, "", []model.WebsocketEventType{model.WebsocketScheduledPostUpdated, model.WebsocketScheduledPostDeleted})
		defer closeWS()
		finalErr := th.App.handleSuccessfulScheduledPosts(ctx, completed, recurring)
		require.ErrorIs(t, finalErr, store.ErrConversationReadOnly)
		expected := map[string]model.WebsocketEventType{completed[1].Id: model.WebsocketScheduledPostDeleted, recurring[1].Id: model.WebsocketScheduledPostUpdated}
		for len(expected) > 0 {
			select {
			case ev := <-events:
				var sent model.ScheduledPost
				require.NoError(t, json.Unmarshal([]byte(ev.GetData()["scheduledPost"].(string)), &sent))
				require.Equal(t, expected[sent.Id], ev.EventType())
				delete(expected, sent.Id)
			case <-time.After(5 * time.Second):
				t.Fatal("missing scheduled post completion event")
			}
		}
		th.App.ProcessScheduledPosts(ctx)
		for _, sp := range []*model.ScheduledPost{completed[1], recurring[1]} {
			var count int
			require.NoError(t, db.QueryRow("SELECT count(*) FROM posts WHERE channelid=$1 AND message=$2", th.BasicChannel.Id, sp.Message).Scan(&count))
			assert.Equal(t, 1, count)
		}
	})
	t.Run("marked source move", func(t *testing.T) {
		err := th.App.MoveThread(ctx, p.Id, dm.Id, th.BasicChannel.Id, b)
		require.NotNil(t, err)
		var count int
		require.NoError(t, db.QueryRow("SELECT count(*) FROM posts WHERE channelid=$1 AND message=$2", th.BasicChannel.Id, p.Message).Scan(&count))
		assert.Zero(t, count)
	})
}

// Observe the lock graph instead of relying on the relative timing of HTTP or goroutines.
func TestDeletionThreadMoveCommitOrder(t *testing.T) {
	th := Setup(t).InitBasic(t)
	th.App.UpdateConfig(func(c *model.Config) {
		*c.ServiceSettings.EnableSelfServiceAccountDeletion = true
		*c.WranglerSettings.MoveThreadFromDirectMessageChannelEnable = true
	})
	db, st, b, ctx := th.SQLStore.GetInternalMasterDB(), th.Server.Store(), th.BasicUser, th.Context
	for i, mode := range []string{"accept first", "move first", "credentials revoked while waiting", "guard connection lost", "move request canceled"} {
		t.Run(mode, func(t *testing.T) {
			a, _, proof := deletionProof(t, th)
			th.LinkUserToTeam(t, a, th.BasicTeam)
			ch, ae := th.App.GetOrCreateDirectChannelInTeam(ctx, th.BasicTeam.Id, a.Id, b.Id)
			require.Nil(t, ae)
			p, err := st.Post().Save(ctx, &model.Post{UserId: b.Id, ChannelId: ch.Id, Message: model.NewId()})
			require.NoError(t, err)
			gate, err := db.Begin()
			require.NoError(t, err)
			defer gate.Rollback()
			var pid int
			require.NoError(t, gate.QueryRow("SELECT pg_backend_pid()").Scan(&pid))
			waitForBlocked := func(holder int) int {
				t.Helper()
				var waiter int
				require.Eventually(t, func() bool {
					return db.QueryRow("SELECT pid FROM pg_stat_activity WHERE datname=current_database() AND $1=ANY(pg_blocking_pids(pid)) LIMIT 1", holder).Scan(&waiter) == nil
				}, 5*time.Second, 10*time.Millisecond)
				return waiter
			}
			moves, accepts := make(chan *model.AppError, 1), make(chan error, 1)
			moveCtx, cancelMove := context.WithCancel(ctx.Context())
			defer cancelMove()
			move := func() { moves <- th.App.MoveThread(ctx.WithContext(moveCtx), p.Id, ch.Id, th.BasicChannel.Id, b) }
			accept := func() { _, e := th.App.acceptAccountDeletion(ctx, proof, fmt.Sprintf("%064x", 100+i)); accepts <- e }
			if i == 0 {
				_, err = gate.Exec("LOCK TABLE jobs IN SHARE MODE")
				require.NoError(t, err)
				go accept()
				acceptPid := waitForBlocked(pid)
				go move()
				waitForBlocked(acceptPid)
			} else {
				_, err = gate.Exec("LOCK TABLE posts IN SHARE MODE")
				require.NoError(t, err)
				go move()
				waitForBlocked(pid)
				if i >= 3 {
					if i == 3 {
						// Select the coordination backend by database and both halves of
						// this fixture's full 64-bit advisory key.
						var terminated bool
						require.NoError(t, db.QueryRow(`SELECT pg_terminate_backend(pid) FROM pg_locks
						WHERE locktype='advisory' AND granted AND objsubid=1 AND database=(SELECT oid FROM pg_database WHERE datname=current_database())
						AND ((classid::bigint << 32) | objid::bigint)=hashtextextended('orlu:thread-move:' || $1,0)`, ch.Id).Scan(&terminated))
						require.True(t, terminated)
					} else {
						cancelMove()
					}
					go accept()
					// The in-flight child still holds the physical source row. Accept
					// must wait until that child sees the lost guard and rolls back.
					var child int
					require.NoError(t, db.QueryRow("SELECT pid FROM pg_stat_activity WHERE datname=current_database() AND $1=ANY(pg_blocking_pids(pid)) LIMIT 1", pid).Scan(&child))
					waitForBlocked(child)
				} else {
					var since time.Time
					require.NoError(t, db.QueryRow("SELECT clock_timestamp()").Scan(&since))
					go accept()
					require.Eventually(t, func() bool {
						var seen bool
						return db.QueryRow(`SELECT EXISTS(SELECT FROM pg_stat_activity WHERE datname=current_database()
					AND query_start>=$1 AND query='SELECT pg_try_advisory_xact_lock($1::bigint)')`, since).Scan(&seen) == nil && seen
					}, 5*time.Second, 5*time.Millisecond)
					// NOWAIT also proves Accept dropped its physical user/session locks.
					probe, err := db.Begin()
					require.NoError(t, err)
					defer probe.Rollback()
					_, err = probe.Exec("SELECT id FROM users WHERE id=$1 FOR UPDATE NOWAIT", a.Id)
					require.NoError(t, err)
					_, err = probe.Exec("SELECT id FROM sessions WHERE id=$1 FOR UPDATE NOWAIT", proof.SessionID())
					require.NoError(t, err)
					if i == 2 {
						_, err = probe.Exec("DELETE FROM sessions WHERE id=$1", proof.SessionID())
						require.NoError(t, err)
					}
					require.NoError(t, probe.Commit())
				}
			}
			require.NoError(t, gate.Commit())
			moveErr, acceptErr := <-moves, <-accepts
			if i == 0 {
				require.NotNil(t, moveErr)
				require.Equal(t, 400, moveErr.StatusCode)
			} else if i >= 3 {
				require.NotNil(t, moveErr)
			} else {
				require.Nil(t, moveErr)
			}
			if i == 2 {
				require.ErrorIs(t, acceptErr, store.ErrAccountDeletionDenied)
			} else {
				require.NoError(t, acceptErr)
			}
			// A retry after completion or denial must never copy the thread a second time.
			retry := th.App.MoveThread(ctx, p.Id, ch.Id, th.BasicChannel.Id, b)
			require.NotNil(t, retry)
			var targetCount int
			require.NoError(t, db.QueryRow("SELECT count(*) FROM posts WHERE channelid=$1 AND message=$2", th.BasicChannel.Id, p.Message).Scan(&targetCount))
			if i == 0 || i >= 3 {
				assert.Zero(t, targetCount)
			} else {
				assert.Equal(t, 1, targetCount)
			}
			var deleted, marked, bound bool
			require.NoError(t, db.QueryRow(`SELECT p.deleteat<>0,COALESCE(c.props @> '{"account_deletion_read_only":true}',false),
			EXISTS(SELECT FROM jobs WHERE type='account_deletion' AND data->>'user_id'=$2) FROM posts p JOIN channels c ON c.id=p.channelid WHERE p.id=$1`, p.Id, a.Id).Scan(&deleted, &marked, &bound))
			assert.Equal(t, i == 1 || i == 2, deleted)
			assert.Equal(t, i != 2, marked)
			assert.Equal(t, i != 2, bound)
			var unlocked bool
			require.NoError(t, db.QueryRow("SELECT pg_try_advisory_xact_lock(hashtextextended('orlu:thread-move:' || $1,0))", ch.Id).Scan(&unlocked))
			assert.True(t, unlocked)
		})
	}
}

type pausedMoveFileCleanup struct {
	store.FileInfoStore
	id                        atomic.Pointer[string]
	started, resume, finished chan struct{}
}

func (s *pausedMoveFileCleanup) DeleteForPost(rctx request.CTX, id string) (string, error) {
	if expected := s.id.Load(); expected != nil && id == *expected {
		close(s.started)
		<-s.resume
		defer close(s.finished)
	}
	return s.FileInfoStore.DeleteForPost(rctx, id)
}

type moveFileCleanupStore struct {
	store.Store
	files *pausedMoveFileCleanup
}

func (s moveFileCleanupStore) FileInfo() store.FileInfoStore { return s.files }

func TestDeletionThreadMoveAttachmentCleanup(t *testing.T) {
	if testing.Short() {
		t.SkipNow()
	}
	base, sqlDB, settings, search := setupStores(t)
	gate := &pausedMoveFileCleanup{FileInfoStore: base.FileInfo(), started: make(chan struct{}), resume: make(chan struct{}), finished: make(chan struct{})}
	th := setupTestHelper(moveFileCleanupStore{base, gate}, sqlDB, settings, search, false, true, nil, nil, t).InitBasic(t)
	th.App.UpdateConfig(func(c *model.Config) { *c.WranglerSettings.MoveThreadFromDirectMessageChannelEnable = true })
	ctx, b := th.Context, th.BasicUser
	source, ae := th.App.GetOrCreateDirectChannelInTeam(ctx, th.BasicTeam.Id, b.Id, th.BasicUser2.Id)
	require.Nil(t, ae)

	type attachment struct {
		post *model.Post
		file *model.FileInfo
		data []byte
	}
	var original []attachment
	root := ""
	for _, name := range []string{"parent", "reply"} {
		data := []byte("test bytes " + name)
		info, ae := th.App.UploadFile(ctx, data, source.Id, name+".txt")
		require.Nil(t, ae)
		post, _, ae := th.App.CreatePost(ctx, &model.Post{UserId: b.Id, ChannelId: source.Id, RootId: root, Message: model.NewId(), FileIds: []string{info.Id}}, source, model.CreatePostFlags{})
		require.Nil(t, ae)
		root = post.Id
		original = append(original, attachment{post, info, data})
	}
	_, ae = th.App.SaveReactionForPost(ctx, &model.Reaction{UserId: b.Id, PostId: original[1].post.Id, EmojiName: "smile"})
	require.Nil(t, ae)
	gate.id.Store(&original[0].post.Id)
	moved := make(chan *model.AppError, 1)
	go func() { moved <- th.App.MoveThread(ctx, original[0].post.Id, source.Id, th.BasicChannel.Id, b) }()
	select {
	case <-gate.started:
	case <-time.After(5 * time.Second):
		close(gate.resume)
		t.Fatal("source file cleanup did not start")
	}
	select {
	case e := <-moved:
		assert.Fail(t, "move returned before source cleanup")
		moved <- e
	case <-time.After(200 * time.Millisecond):
	}
	close(gate.resume)
	require.Nil(t, <-moved)
	<-gate.finished
	for i, entry := range original {
		var deleted int64
		db := th.SQLStore.GetInternalMasterDB()
		require.NoError(t, db.QueryRow("SELECT deleteat FROM fileinfo WHERE id=$1", entry.file.Id).Scan(&deleted))
		assert.Positive(t, deleted)
		var copied string
		require.NoError(t, db.QueryRow("SELECT f.id FROM fileinfo f JOIN posts p ON p.id=f.postid WHERE p.channelid=$1 AND p.message=$2 AND f.deleteat=0", th.BasicChannel.Id, entry.post.Message).Scan(&copied))
		require.NotEqual(t, entry.file.Id, copied)
		data, ae := th.App.GetFile(ctx, copied)
		require.Nil(t, ae)
		assert.Equal(t, entry.data, data)
		if i == 1 {
			var reactions int
			require.NoError(t, db.QueryRow("SELECT count(*) FROM reactions r JOIN fileinfo f ON f.postid=r.postid WHERE f.id=$1 AND r.userid=$2 AND r.emojiname='smile' AND r.deleteat=0", copied, b.Id).Scan(&reactions))
			require.Equal(t, 1, reactions)
		}
	}
}

func TestDeletionThreadMoveReactionGuard(t *testing.T) {
	th := Setup(t).InitBasic(t)
	th.App.UpdateConfig(func(c *model.Config) {
		*c.ServiceSettings.EnableSelfServiceAccountDeletion = true
		*c.WranglerSettings.MoveThreadFromDirectMessageChannelEnable = true
	})
	st, db, b, ctx := th.Server.Store(), th.SQLStore.GetInternalMasterDB(), th.BasicUser, th.Context
	for i, mode := range []string{"lost connection", "canceled request"} {
		t.Run(mode, func(t *testing.T) {
			owner, _, proof := deletionProof(t, th)
			th.LinkUserToTeam(t, owner, th.BasicTeam)
			src, ae := th.App.GetOrCreateDirectChannelInTeam(ctx, th.BasicTeam.Id, b.Id, owner.Id)
			require.Nil(t, ae)
			p, err := st.Post().Save(ctx, &model.Post{UserId: b.Id, ChannelId: src.Id, Message: model.NewId()})
			require.NoError(t, err)
			_, ae = th.App.SaveReactionForPost(ctx, &model.Reaction{UserId: b.Id, PostId: p.Id, EmojiName: "smile"})
			require.Nil(t, ae)
			gate, err := db.Begin()
			require.NoError(t, err)
			defer gate.Rollback()
			var pid int
			require.NoError(t, gate.QueryRow("SELECT pg_backend_pid()").Scan(&pid))
			_, err = gate.Exec("LOCK TABLE reactions IN SHARE MODE")
			require.NoError(t, err)
			moveCtx, cancel := context.WithCancel(ctx.Context())
			defer cancel()
			moved := make(chan *model.AppError, 1)
			go func() { moved <- th.App.MoveThread(ctx.WithContext(moveCtx), p.Id, src.Id, th.BasicChannel.Id, b) }()
			var child int
			require.Eventually(t, func() bool {
				return db.QueryRow(`SELECT pid FROM pg_stat_activity WHERE datname=current_database()
			AND $1=ANY(pg_blocking_pids(pid)) AND query ILIKE '%insert into%reactions%'`, pid).Scan(&child) == nil
			}, 5*time.Second, 10*time.Millisecond)
			var target string
			var before int64
			var hadReaction bool
			require.NoError(t, db.QueryRow("SELECT id,updateat,hasreactions FROM posts WHERE channelid=$1 AND message=$2", th.BasicChannel.Id, p.Message).Scan(&target, &before, &hadReaction))
			if i == 0 {
				var killed bool
				require.NoError(t, db.QueryRow(`SELECT pg_terminate_backend(pid) FROM pg_locks WHERE locktype='advisory' AND granted AND objsubid=1
			AND database=(SELECT oid FROM pg_database WHERE datname=current_database()) AND ((classid::bigint<<32)|objid::bigint)=hashtextextended('orlu:thread-move:' || $1,0)`, src.Id).Scan(&killed))
				require.True(t, killed)
			} else {
				cancel()
			}
			accepted := make(chan error, 1)
			go func() {
				_, err := th.App.acceptAccountDeletion(ctx, proof, fmt.Sprintf("%064x", 200+i))
				accepted <- err
			}()
			var waited bool
			require.Eventually(t, func() bool {
				var marked bool
				err := db.QueryRow(`SELECT EXISTS(SELECT FROM pg_stat_activity WHERE datname=current_database() AND $1=ANY(pg_blocking_pids(pid))),
				EXISTS(SELECT FROM channels WHERE id=$2 AND props @> '{"account_deletion_read_only":true}')`, child, src.Id).Scan(&waited, &marked)
				return err == nil && (waited || marked)
			}, 5*time.Second, 10*time.Millisecond)
			assert.True(t, waited, "Accept must wait for the in-flight reaction child")
			require.NoError(t, gate.Commit())
			require.NotNil(t, <-moved)
			require.NoError(t, <-accepted)
			var count int
			var after int64
			var hasReaction bool
			require.NoError(t, db.QueryRow("SELECT updateat,hasreactions,(SELECT count(*) FROM reactions WHERE postid=$1) FROM posts WHERE id=$1", target).Scan(&after, &hasReaction, &count))
			assert.Zero(t, count)
			assert.Equal(t, before, after)
			assert.Equal(t, hadReaction, hasReaction)
		})
	}
}

func TestDeletionThreadMoveAttachmentCleanupFailure(t *testing.T) {
	th := Setup(t).InitBasic(t)
	th.Server.SetLicense(getLicWithSkuShortName(model.LicenseShortSkuProfessional))
	th.App.UpdateConfig(func(c *model.Config) {
		*c.WranglerSettings.MoveThreadFromDirectMessageChannelEnable = true
		*c.ServiceSettings.PostPriority = true
		*c.ServiceSettings.AllowPersistentNotifications = true
	})
	ctx, actor, admin := th.Context, th.BasicUser, th.SystemAdminUser
	th.LinkUserToTeam(t, admin, th.BasicTeam)
	source, ae := th.App.GetOrCreateDirectChannelInTeam(ctx, th.BasicTeam.Id, actor.Id, admin.Id)
	require.Nil(t, ae)
	makePost := func(root, name string) (*model.Post, *model.FileInfo) {
		t.Helper()
		file, ae := th.App.UploadFile(ctx, []byte(name), source.Id, name+".txt")
		require.Nil(t, ae)
		post, _, ae := th.App.CreatePost(ctx, &model.Post{UserId: actor.Id, ChannelId: source.Id, RootId: root, Message: name, FileIds: []string{file.Id}}, source, model.CreatePostFlags{})
		require.Nil(t, ae)
		return post, file
	}
	root, rootFile := makePost("", "root")
	reply, replyFile := makePost(root.Id, "reply")
	db := th.SQLStore.GetInternalMasterDB()
	_, err := db.Exec("INSERT INTO persistentnotifications(postid,createat,lastsentat,deleteat,sentcount) VALUES($1,$2,0,0,0)", root.Id, model.GetMillis())
	require.NoError(t, err)
	// Reject only this source attachment's soft delete. Every other store operation stays real.
	_, err = db.Exec(`CREATE FUNCTION fail_root_attachment_cleanup() RETURNS trigger LANGUAGE plpgsql AS $$
		BEGIN RAISE EXCEPTION 'root file cleanup failed'; END $$;
		CREATE TRIGGER fail_root_attachment_cleanup BEFORE UPDATE ON fileinfo FOR EACH ROW
		WHEN (OLD.id=` + pq.QuoteLiteral(rootFile.Id) + ` AND NEW.deleteat>OLD.deleteat)
		EXECUTE FUNCTION fail_root_attachment_cleanup()`)
	require.NoError(t, err)
	t.Cleanup(func() {
		_, err := db.Exec("DROP TRIGGER fail_root_attachment_cleanup ON fileinfo; DROP FUNCTION fail_root_attachment_cleanup()")
		assert.NoError(t, err)
	})
	// A page of 30 uses the real last-posts cache.
	before, ae := th.App.GetPosts(ctx, source.Id, 0, 30)
	require.Nil(t, ae)
	require.Contains(t, before.Posts, root.Id)
	require.Contains(t, before.Posts, reply.Id)
	memberEvents, closeMember := connectFakeWebSocket(t, th, actor.Id, "", []model.WebsocketEventType{model.WebsocketEventPostDeleted})
	defer closeMember()
	adminEvents, closeAdmin := connectFakeWebSocketWithSession(t, th, &model.Session{UserId: admin.Id, Roles: admin.Roles}, "", []model.WebsocketEventType{model.WebsocketEventPostDeleted})
	defer closeAdmin()
	ae = th.App.MoveThread(ctx, root.Id, source.Id, th.BasicChannel.Id, actor)
	require.NotNil(t, ae)
	var cause *pq.Error
	require.ErrorAs(t, ae, &cause)
	require.Equal(t, "root file cleanup failed", cause.Message)
	var rootDeleted, replyDeleted, rootFileDeleted, replyFileDeleted, replyCleanupCommitted, notificationLive bool
	require.NoError(t, db.QueryRow(`SELECT r.deleteat>0,p.deleteat>0,f.deleteat>0,g.deleteat>0,g.xmin<>p.xmin,
		EXISTS(SELECT FROM persistentnotifications n WHERE n.postid=r.id AND n.deleteat=0)
		FROM posts r,posts p,fileinfo f,fileinfo g WHERE r.id=$1 AND p.id=$2 AND f.id=$3 AND g.id=$4`, root.Id, reply.Id, rootFile.Id, replyFile.Id).Scan(&rootDeleted, &replyDeleted, &rootFileDeleted, &replyFileDeleted, &replyCleanupCommitted, &notificationLive))
	assert.True(t, rootDeleted)
	assert.True(t, replyDeleted)
	assert.False(t, rootFileDeleted)
	assert.True(t, replyFileDeleted)
	// Post.Delete tombstones reply files in the same transaction as the reply.
	// A different xmin proves the per-post cleanup committed a second UPDATE.
	assert.True(t, replyCleanupCommitted)
	assert.False(t, notificationLive)
	after, ae := th.App.GetPosts(ctx, source.Id, 0, 30)
	require.Nil(t, ae)
	assert.NotContains(t, after.Posts, root.Id)
	assert.NotContains(t, after.Posts, reply.Id)
	for _, subscriber := range []struct {
		events <-chan *model.WebSocketEvent
		admin  bool
	}{{memberEvents, false}, {adminEvents, true}} {
		select {
		case event := <-subscriber.events:
			var deleted model.Post
			require.NoError(t, json.Unmarshal([]byte(event.GetData()["post"].(string)), &deleted))
			assert.Equal(t, root.Id, deleted.Id)
			if subscriber.admin {
				assert.Equal(t, actor.Id, event.GetData()["delete_by"])
			} else {
				assert.Nil(t, event.GetData()["delete_by"])
			}
		case <-time.After(2 * time.Second):
			t.Errorf("missing post_deleted event for admin=%t", subscriber.admin)
		}
	}
}

func TestDeletionBotAttachmentAdmission(t *testing.T) {
	th := Setup(t).InitBasic(t)
	th.App.UpdateConfig(func(c *model.Config) { *c.ServiceSettings.EnableSelfServiceAccountDeletion = true })
	r, st, db := th.Context, th.Server.Store(), th.SQLStore.GetMaster().DB()
	for _, writerFirst := range []bool{true, false} {
		t.Run(fmt.Sprintf("writerFirst=%v", writerFirst), func(t *testing.T) {
			a, session, proof := deletionProof(t, th)
			bot, ae := th.App.CreateBot(r, &model.Bot{Username: "bot" + model.NewId(), OwnerId: a.Id})
			require.Nil(t, ae)
			d, ae := th.App.GetOrCreateDirectChannel(r, a.Id, bot.UserId)
			require.Nil(t, ae)
			other, ae := th.App.GetOrCreateDirectChannel(r, th.BasicUser2.Id, bot.UserId)
			require.Nil(t, ae)
			fi, err := st.FileInfo().Save(r, &model.FileInfo{CreatorId: bot.UserId, Path: "legacy/" + model.NewId(), Name: "kept.txt"})
			require.NoError(t, err)
			dest := &model.Post{ChannelId: other.Id, UserId: bot.UserId, Message: "outside"}
			if writerFirst {
				dest.FileIds = model.StringArray{fi.Id}
			}
			dest, err = st.Post().Save(r, dest)
			require.NoError(t, err)
			hash := strings.Repeat("7", 64)
			waiter := func(holder int) int {
				t.Helper()
				var pid int
				require.Eventually(t, func() bool {
					return db.Get(&pid, "SELECT pid FROM pg_stat_activity WHERE datname=current_database() AND $1=ANY(pg_blocking_pids(pid)) LIMIT 1", holder) == nil
				}, 5*time.Second, 10*time.Millisecond)
				return pid
			}
			if writerFirst {
				// Finish the pending source write only after admission reaches the
				// channel lock. This fixture never creates a real external account.
				tx, err := db.BeginTxx(t.Context(), nil)
				require.NoError(t, err)
				defer tx.Rollback()
				_, err = tx.Exec("SELECT id FROM channels WHERE id=$1 FOR NO KEY UPDATE", d.Id)
				require.NoError(t, err)
				var holder int
				require.NoError(t, tx.Get(&holder, "SELECT pg_backend_pid()"))
				done := make(chan error, 1)
				go func() { _, e := st.AccountDeletion().Accept(r, proof, hash); done <- e }()
				waiter(holder)
				_, err = tx.Exec("INSERT INTO posts(id,channelid,userid,fileids) VALUES($1,$2,$3,$4)", model.NewId(), d.Id, bot.UserId, model.ArrayToJSON([]string{fi.Id}))
				require.NoError(t, err)
				require.NoError(t, tx.Commit())
				require.ErrorIs(t, <-done, store.ErrAccountDeletionDenied)
				var intact bool
				require.NoError(t, db.Get(&intact, `SELECT EXISTS(SELECT FROM sessions WHERE id=$1) AND EXISTS(SELECT FROM users WHERE id=$2 AND deleteat=0)
					AND NOT EXISTS(SELECT FROM jobs WHERE data->>'user_id'=$2) AND NOT EXISTS(SELECT FROM channels WHERE id=$3 AND props @> '{"account_deletion_read_only":true}')`, session.Id, a.Id, d.Id))
				require.True(t, intact)
				return
			}
			origin, err := st.Post().Save(r, &model.Post{ChannelId: d.Id, UserId: bot.UserId, FileIds: model.StringArray{fi.Id}, Message: "source"})
			require.NoError(t, err)
			gate, err := db.BeginTxx(t.Context(), nil)
			require.NoError(t, err)
			defer gate.Rollback()
			_, err = gate.Exec("LOCK TABLE jobs IN SHARE MODE")
			require.NoError(t, err)
			var holder int
			require.NoError(t, gate.Get(&holder, "SELECT pg_backend_pid()"))
			accepted, attached := make(chan error, 1), make(chan error, 1)
			var job *model.AccountDeletionProgress
			go func() {
				var e error
				job, e = st.AccountDeletion().Accept(r, proof, strings.Repeat("8", 64))
				accepted <- e
			}()
			freezer := waiter(holder)
			go func() { attached <- st.FileInfo().AttachToPost(r, fi.Id, dest.Id, other.Id, bot.UserId) }()
			waiter(freezer)
			require.NoError(t, gate.Commit())
			require.NoError(t, <-accepted)
			require.Error(t, <-attached)

			var pinned bool
			require.NoError(t, db.Get(&pinned, "SELECT postid=$2 AND channelid=$3 FROM fileinfo WHERE id=$1", fi.Id, origin.Id, d.Id))
			require.True(t, pinned)
			claim, err := st.AccountDeletion().Claim(r, job.Lease.JobID, model.NewId(), time.Minute)
			require.NoError(t, err)
			ns := model.AccountFileNamespace{StorageID: strings.Repeat("a", 64)}
			_, err = st.AccountDeletion().PrepareFilePurge(r, claim.Lease, ns, ns)
			require.NoError(t, err)
			require.NoError(t, db.Get(&pinned, "SELECT EXISTS(SELECT FROM accountdeletionfileitems WHERE jobid=$1 AND resourceid=$2 AND slot='original')", job.Lease.JobID, fi.Id))
			require.True(t, pinned)
		})
	}
}
