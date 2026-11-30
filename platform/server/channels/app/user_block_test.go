// Copyright (c) 2015-present Mattermost, Inc. All Rights Reserved.
// See LICENSE.txt for license information.

package app

import (
	"bufio"
	"context"
	"encoding/json"
	"net"
	"net/http"
	"net/http/httptest"
	"net/textproto"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/builder-shin/orlu/platform/server/channels/app/email"
	"github.com/builder-shin/orlu/platform/server/channels/app/platform"
	"github.com/builder-shin/orlu/platform/server/channels/store"
	"github.com/builder-shin/orlu/platform/server/public/model"
)

func TestUserBlockQueuedDispatch(t *testing.T) {
	th := Setup(t).InitBasic(t)
	r := th.Context
	a, b, c := th.BasicUser, th.BasicUser2, th.CreateUser(t)
	makePost := func(user *model.User, message string) *model.Post {
		return &model.Post{Id: model.NewId(), UserId: user.Id, ChannelId: th.BasicChannel.Id, CreateAt: model.GetMillis(), Message: message}
	}
	blockedPost, allowedPost := makePost(a, "privatequartzmarker"), makePost(c, "sharedtopazmarker")
	handler := &testPushNotificationHandler{t: t, behavior: "simple"}
	proxy := httptest.NewServer(http.HandlerFunc(handler.handleReq))
	defer proxy.Close()
	host, port, messages := userBlockSMTP(t)
	th.App.UpdateConfig(func(cfg *model.Config) {
		*cfg.EmailSettings.PushNotificationServer = proxy.URL
		*cfg.EmailSettings.SendEmailNotifications = true
		*cfg.EmailSettings.SMTPServer = host
		*cfg.EmailSettings.SMTPPort = port
		*cfg.EmailSettings.EnableSMTPAuth = false
		*cfg.EmailSettings.ConnectionSecurity = ""
		*cfg.EmailSettings.EnableEmailBatching = false
	})
	_, appErr := th.App.CreateSession(r, &model.Session{UserId: b.Id, DeviceId: model.PushNotifyAppleReactNative + ":test", ExpiresAt: model.GetMillis() + 60000})
	require.Nil(t, appErr)
	// Queue two pending pushes and two emails before the recipient blocks A.
	hub := PushNotificationsHub{app: th.App, notificationsChan: make(chan PushNotification, 2), buffer: 2, stopChan: make(chan struct{}), wg: &sync.WaitGroup{}, semaWg: &sync.WaitGroup{}, sema: make(chan struct{}, 1)}
	mailer := email.NewEmailBatchingJob(th.App.Srv().EmailService.(*email.Service), 4)
	for _, p := range []*model.Post{blockedPost, allowedPost} {
		hub.notificationsChan <- PushNotification{notificationType: notificationTypeMessage, post: p, user: b, channel: th.BasicChannel, channelName: th.BasicChannel.DisplayName, explicitMention: true}
		require.True(t, mailer.Add(b, p, th.BasicTeam))
	}
	require.NoError(t, th.App.Srv().Store().Preference().Save(model.Preferences{{UserId: b.Id, Category: model.PreferenceCategoryNotifications, Name: model.PreferenceNameEmailInterval, Value: "-1"}}))
	require.NoError(t, th.App.Srv().Store().Safety().SetUserBlock(r, b.Id, a.Id, true, false, nil))
	go hub.start(r)
	hub.stop()
	sent := handler.notifications()
	require.Len(t, sent, 1)
	require.Equal(t, allowedPost.Id, sent[0].PostId)
	mailer.CheckPendingEmails()
	body := userBlockMail(t, messages)
	require.Contains(t, body, "sharedtopazmarker")
	require.NotContains(t, body, "privatequartzmarker")

	// Immediate email dispatch uses a different goroutine and mail entry point.
	for _, pair := range []struct {
		post *model.Post
		user *model.User
	}{{blockedPost, a}, {allowedPost, c}} {
		_, err := th.App.sendNotificationEmail(r, &PostNotification{Post: pair.post, Sender: pair.user, Channel: th.BasicChannel}, b, th.BasicTeam, nil)
		require.NoError(t, err)
	}
	body = userBlockMail(t, messages)
	require.Contains(t, body, "sharedtopazmarker")
	select {
	case <-messages:
		t.Fatal("unexpected blocked mail")
	case <-time.After(200 * time.Millisecond):
	}
}

func userBlockMail(t *testing.T, messages <-chan string) string {
	t.Helper()
	select {
	case body := <-messages:
		return body
	case <-time.After(5 * time.Second):
		t.Fatal("missing email")
	}
	return ""
}

// Loopback SMTP capture only accepts a message after its terminating dot.
func userBlockSMTP(t *testing.T) (string, string, <-chan string) {
	t.Helper()
	l, err := net.Listen("tcp", "127.0.0.1:0")
	require.NoError(t, err)
	t.Cleanup(func() { _ = l.Close() })
	msg := make(chan string, 8)
	go func() {
		for {
			conn, err := l.Accept()
			if err != nil {
				return
			}
			go func() {
				defer conn.Close()
				_ = conn.SetDeadline(time.Now().Add(10 * time.Second))
				r := textproto.NewReader(bufio.NewReader(conn))
				w := textproto.NewWriter(bufio.NewWriter(conn))
				if w.PrintfLine("220 localhost ESMTP") != nil {
					return
				}
				for {
					line, err := r.ReadLine()
					if err != nil {
						return
					}
					switch {
					case strings.HasPrefix(line, "DATA"):
						if w.PrintfLine("354 send data") != nil {
							return
						}
						body, err := r.ReadDotBytes()
						if err != nil {
							return
						}
						msg <- string(body)
					case strings.HasPrefix(line, "QUIT"):
						_ = w.PrintfLine("221 bye")
						return
					}
					if w.PrintfLine("250 OK") != nil {
						return
					}
				}
			}()
		}
	}()
	host, port, err := net.SplitHostPort(l.Addr().String())
	require.NoError(t, err)
	return host, port, msg
}

func TestUserBlockScheduledWebhookAndPersistentRetry(t *testing.T) {
	th := Setup(t).InitBasic(t)
	a, b, c := th.BasicUser, th.BasicUser2, th.CreateUser(t)
	r := th.Context
	th.LinkUserToTeam(t, c, th.BasicTeam)
	for _, u := range []*model.User{b, c} {
		_, appErr := th.App.AddUserToChannel(r, u, th.BasicChannel, false)
		require.Nil(t, appErr)
	}
	th.App.Srv().SetLicense(getLicWithSkuShortName(model.LicenseShortSkuProfessional))
	th.App.UpdateConfig(func(cfg *model.Config) { *cfg.ServiceSettings.EnableIncomingWebhooks = true })
	dm, appErr := th.App.GetOrCreateDirectChannelInTeam(r, th.BasicTeam.Id, a.Id, b.Id)
	require.Nil(t, appErr)
	scheduled, err := th.Server.Store().ScheduledPost().CreateScheduledPost(r, &model.ScheduledPost{Draft: model.Draft{UserId: a.Id, ChannelId: dm.Id, Message: "due now"}, ScheduledAt: model.GetMillis() - 1000})
	require.NoError(t, err)
	hook, appErr := th.App.CreateIncomingWebhookForChannel(a.Id, th.BasicChannel, &model.IncomingWebhook{ChannelId: th.BasicChannel.Id})
	require.Nil(t, appErr)
	post, _, appErr := th.App.CreatePost(r, &model.Post{UserId: a.Id, ChannelId: th.BasicChannel.Id, CreateAt: time.Now().Add(-time.Hour).UnixMilli(), Message: "@" + b.Username + " @" + c.Username, Metadata: &model.PostMetadata{Priority: &model.PostPriority{Priority: new(model.PostPriorityUrgent), PersistentNotifications: new(true)}}}, th.BasicChannel, model.CreatePostFlags{})
	require.Nil(t, appErr)

	require.NoError(t, th.Server.Store().Safety().SetUserBlock(r, b.Id, a.Id, true, false, nil))
	appErr = th.App.HandleIncomingWebhook(r, hook.Id, &model.IncomingWebhookRequest{ChannelName: "@" + b.Username, Text: "blocked webhook"})
	require.NotNil(t, appErr)
	require.Equal(t, "app.user_block.direct_unavailable", appErr.Id)
	th.App.ProcessScheduledPosts(r)
	after, err := th.Server.Store().ScheduledPost().Get(r, scheduled.Id)
	require.NoError(t, err)
	require.Equal(t, model.ScheduledPostErrorCodeRestrictedDM, after.ErrorCode)
	history, appErr := th.App.GetPosts(r, dm.Id, 0, 100)
	require.Nil(t, appErr)
	for _, p := range history.Posts {
		require.NotEqual(t, "blocked webhook", p.Message)
		require.NotEqual(t, scheduled.Message, p.Message)
	}
	bEvents, closeB := connectFakeWebSocket(t, th, b.Id, "", []model.WebsocketEventType{model.WebsocketEventPersistentNotificationTriggered})
	defer closeB()
	cEvents, closeC := connectFakeWebSocket(t, th, c.Id, "", []model.WebsocketEventType{model.WebsocketEventPersistentNotificationTriggered})
	defer closeC()
	require.Eventually(t, func() bool {
		if err := th.App.SendPersistentNotifications(); err != nil {
			return false
		}
		select {
		case event := <-cEvents:
			return strings.Contains(event.GetData()["post"].(string), post.Id)
		case <-time.After(80 * time.Millisecond):
			return false
		}
	}, 5*time.Second, 100*time.Millisecond)
	select {
	case <-bEvents:
		t.Fatal("blocked persistent notification delivered")
	case <-time.After(100 * time.Millisecond):
	}
	_, appErr = th.App.SaveAcknowledgementForPost(r, post.Id, b.Id)
	require.Nil(t, appErr)
	_, err = th.Server.Store().PostPersistentNotification().GetSingle(post.Id)
	require.True(t, store.IsErrNotFound(err), "explicit acknowledgement stops retries for the other recipient")
}

func TestUserBlockThreadMove(t *testing.T) {
	th := Setup(t).InitBasic(t)
	th.App.UpdateConfig(func(c *model.Config) { *c.WranglerSettings.MoveThreadFromDirectMessageChannelEnable = true })
	r, a, b := th.Context, th.BasicUser, th.BasicUser2
	dm, ae := th.App.GetOrCreateDirectChannelInTeam(r, th.BasicTeam.Id, a.Id, b.Id)
	require.Nil(t, ae)
	db := th.SQLStore.GetInternalMasterDB()
	set := func(enabled bool) error {
		return th.Server.Store().Safety().SetUserBlock(r, b.Id, a.Id, enabled, false, nil)
	}
	t.Run("blocked endpoint retains source and destination", func(t *testing.T) {
		defer func() { require.NoError(t, set(false)) }()
		for _, endpoints := range [][2]*model.Channel{{dm, th.BasicChannel}, {th.BasicChannel, dm}} {
			src, dst := endpoints[0], endpoints[1]
			// Create the historical thread while there is no block.
			require.NoError(t, set(false))
			root := th.CreatePost(t, src)
			reply, err := th.Server.Store().Post().Save(r, &model.Post{ChannelId: src.Id, RootId: root.Id, UserId: a.Id, Message: model.NewId()})
			require.NoError(t, err)
			require.NoError(t, set(true))
			moveErr := th.App.MoveThread(r, root.Id, src.Id, dst.Id, a)
			require.NotNil(t, moveErr)
			assert.Equal(t, "app.user_block.direct_unavailable", moveErr.Id)
			var live, copies int
			require.NoError(t, db.QueryRow("SELECT count(*) FROM posts WHERE id IN ($1,$2) AND deleteat=0", root.Id, reply.Id).Scan(&live))
			assert.Equal(t, 2, live)
			require.NoError(t, db.QueryRow("SELECT count(*) FROM posts WHERE channelid=$1 AND message IN ($2,$3)", dst.Id, root.Message, reply.Message).Scan(&copies))
			assert.Zero(t, copies)
		}
	})
	t.Run("block waits for existing move", func(t *testing.T) {
		root := th.CreatePost(t, dm)
		ctx, cancel := context.WithTimeout(t.Context(), 15*time.Second)
		defer cancel()
		gate, err := db.BeginTx(ctx, nil)
		require.NoError(t, err)
		defer gate.Rollback()
		var holder int
		require.NoError(t, gate.QueryRow("SELECT pg_backend_pid()").Scan(&holder))
		_, err = gate.Exec("LOCK TABLE posts IN ACCESS EXCLUSIVE MODE")
		require.NoError(t, err)
		moves := make(chan *model.AppError, 1)
		go func() { moves <- th.App.MoveThread(r, root.Id, dm.Id, th.BasicChannel.Id, a) }()
		// Wait until this DM's guard is held and the mover is at its first read.
		waitForWaiter := func(blockingPID int) int {
			t.Helper()
			var waiter int
			require.Eventually(t, func() bool {
				return db.QueryRow("SELECT pid FROM pg_stat_activity WHERE datname=current_database() AND $1=ANY(pg_blocking_pids(pid)) LIMIT 1", blockingPID).Scan(&waiter) == nil
			}, 5*time.Second, 5*time.Millisecond)
			return waiter
		}
		waitForWaiter(holder)
		require.Eventually(t, func() bool {
			var held bool
			err := db.QueryRow(`SELECT EXISTS(SELECT FROM pg_locks WHERE locktype='advisory' AND granted AND objsubid=1
				AND database=(SELECT oid FROM pg_database WHERE datname=current_database())
				AND ((classid::bigint << 32) | objid::bigint)=hashtextextended('orlu:thread-move:' || $1,0))`, dm.Id).Scan(&held)
			return err == nil && held
		}, 5*time.Second, 5*time.Millisecond)

		// Queue the PUT and a probe on the same user row in that order. Once
		// the probe acquires it, the PUT has released its physical locks. A
		// busy move must make it roll back instead of committing the block.
		users, err := db.BeginTx(ctx, nil)
		require.NoError(t, err)
		defer users.Rollback()
		var userHolder int
		require.NoError(t, users.QueryRow("SELECT pg_backend_pid()").Scan(&userHolder))
		_, err = users.Exec("SELECT id FROM users WHERE id=$1 FOR UPDATE", b.Id)
		require.NoError(t, err)
		blocks := make(chan error, 1)
		go func() { blocks <- set(true) }()
		putPID := waitForWaiter(userHolder)
		probe, err := db.BeginTx(ctx, nil)
		require.NoError(t, err)
		defer probe.Rollback()
		locked := make(chan error, 1)
		go func() {
			_, e := probe.ExecContext(ctx, "SELECT id FROM users WHERE id=$1 FOR UPDATE", b.Id)
			locked <- e
		}()
		waitForWaiter(putPID)
		require.NoError(t, users.Commit())
		require.NoError(t, <-locked)
		var visible bool
		require.NoError(t, probe.QueryRow("SELECT EXISTS(SELECT FROM preferences WHERE userid=$1 AND category='blocked_user' AND name=$2)", b.Id, a.Id).Scan(&visible))
		assert.False(t, visible)
		require.NoError(t, probe.Rollback())
		require.NoError(t, gate.Commit())
		require.Nil(t, <-moves)
		require.NoError(t, <-blocks)
		var copies int
		require.NoError(t, db.QueryRow("SELECT count(*) FROM posts WHERE channelid=$1 AND message=$2 AND deleteat=0", th.BasicChannel.Id, root.Message).Scan(&copies))
		require.Equal(t, 1, copies)
	})
}

type userBlockHubGate struct {
	platform.SuiteIFace
	started, release chan struct{}
}

func (gate *userBlockHubGate) RolesGrantPermission(roles []string, permission string) bool {
	if permission == "test_user_block_queue_gate" {
		close(gate.started)
		<-gate.release
		return false
	}
	return gate.SuiteIFace.RolesGrantPermission(roles, permission)
}

func TestUserBlockQueuedWebSocket(t *testing.T) {
	th := Setup(t).InitBasic(t)
	r, a, b, c := th.Context, th.BasicUser, th.BasicUser2, th.CreateUser(t)
	th.LinkUserToTeam(t, c, th.BasicTeam)
	for _, u := range []*model.User{b, c} {
		_, ae := th.App.AddUserToChannel(r, u, th.BasicChannel, false)
		require.Nil(t, ae)
	}
	kinds := []model.WebsocketEventType{model.WebsocketEventPosted, model.WebsocketEventPersistentNotificationTriggered}
	gate := &userBlockHubGate{th.App, make(chan struct{}), make(chan struct{})}
	bEvents, closeB := connectFakeWebSocketWithSuite(t, th, &model.Session{UserId: b.Id}, "", kinds, gate)
	defer closeB()
	cEvents, closeC := connectFakeWebSocket(t, th, c.Id, "", kinds)
	defer closeC()
	release := sync.OnceFunc(func() { close(gate.release) })
	defer release()
	barrier := model.NewWebSocketEvent(model.WebsocketEventTyping, "", "", b.Id, nil, "")
	barrier.GetBroadcast().RequiredPermissions = []string{"test_user_block_queue_gate"}
	th.App.Publish(barrier)
	select {
	case <-gate.started:
	case <-time.After(5 * time.Second):
		t.Fatal("hub gate not reached")
	}

	post := &model.Post{Id: model.NewId(), CreateAt: model.GetMillis(), ChannelId: th.BasicChannel.Id, UserId: a.Id, Message: "@" + b.Username + " @" + c.Username}
	posted := model.NewWebSocketEvent(model.WebsocketEventPosted, th.BasicTeam.Id, th.BasicChannel.Id, "", nil, "")
	body, err := post.ToJSON()
	require.NoError(t, err)
	posted.Add("post", body)
	useAddMentionsHook(posted, model.StringArray{b.Id, c.Id})
	ctx, cancel := context.WithCancel(r.Context())
	defer cancel()
	require.Nil(t, th.App.publishWebsocketEventForPost(r.WithContext(ctx), post, posted))
	mentions := &MentionResults{Mentions: map[string]MentionType{b.Id: KeywordMention, c.Id: KeywordMention}}
	require.NoError(t, th.App.sendPersistentNotifications(post, th.BasicChannel, th.BasicTeam, mentions, model.UserMap{a.Id: a, b.Id: b, c.Id: c}, nil))
	cancel()
	require.NoError(t, th.Server.Store().Safety().SetUserBlock(r, b.Id, a.Id, true, false, nil))
	release()
	next := func(events <-chan *model.WebSocketEvent) *model.WebSocketEvent {
		t.Helper()
		select {
		case ev := <-events:
			return ev
		case <-time.After(5 * time.Second):
			t.Fatal("missing websocket event")
			return nil
		}
	}
	for _, tc := range []struct {
		events <-chan *model.WebSocketEvent
		silent bool
	}{{bEvents, true}, {cEvents, false}} {
		ev := next(tc.events)
		require.Equal(t, model.WebsocketEventPosted, ev.EventType())
		var got model.Post
		require.NoError(t, json.Unmarshal([]byte(ev.GetData()["post"].(string)), &got))
		require.Equal(t, post.Message, got.Message)
		assert.Equal(t, tc.silent, got.IsNotificationSuppressed())
		if !tc.silent {
			assert.JSONEq(t, model.ArrayToJSON([]string{c.Id}), ev.GetData()["mentions"].(string))
		}
		if tc.silent {
			assert.Equal(t, "[]", ev.GetData()["mentions"])
			assert.Equal(t, true, got.GetProp(model.PostPropsMentionHighlightDisabled))
		}
	}
	require.Equal(t, model.WebsocketEventPersistentNotificationTriggered, next(cEvents).EventType())
	select {
	case <-bEvents:
		t.Fatal("blocked persistent notification delivered after hub gate")
	case <-time.After(100 * time.Millisecond):
	}
}
