// Copyright (c) 2015-present Mattermost, Inc. All Rights Reserved.
// See LICENSE.txt for license information.

package app

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/builder-shin/orlu/platform/server/public/model"
	"github.com/stretchr/testify/require"
)

func TestSafetyFilterPublishingPaths(t *testing.T) {
	th := Setup(t).InitBasic(t)
	r := th.Context
	th.App.UpdateConfig(func(c *model.Config) { *c.ServiceSettings.EnableBasicSafety = true })
	post := func(msg string) *model.Post {
		return &model.Post{ChannelId: th.BasicChannel.Id, UserId: th.BasicUser.Id, Message: msg}
	}
	blocked := func(t *testing.T, e *model.AppError) {
		t.Helper()
		require.NotNil(t, e)
		require.Equal(t, "app.safety_filter.blocked", e.Id)
	}
	const phrase = "너를 계속 괴롭히겠다"
	t.Run("create", func(t *testing.T) {
		p, _, e := th.App.CreatePost(r, post("Ｉ WILL\tKEEP HARASSING YOU!"), th.BasicChannel, model.CreatePostFlags{})
		blocked(t, e)
		require.Nil(t, p)
	})
	t.Run("only server resolved preview may be published", func(t *testing.T) {
		p := post("no link")
		p.Metadata = &model.PostMetadata{Embeds: []*model.PostEmbed{{Type: model.PostEmbedLink, URL: "https://blocked.example.test"}}}
		shown, _, e := th.App.SendEphemeralPostChecked(r, th.BasicUser.Id, p.Clone())
		require.Nil(t, e)
		require.Empty(t, shown.Metadata.Embeds)
		stored, _, e := th.App.CreatePost(r, p, th.BasicChannel, model.CreatePostFlags{})
		require.Nil(t, e)
		require.Empty(t, stored.Metadata.Embeds)
	})
	t.Run("ordinary language and boundary", func(t *testing.T) {
		_, _, e := th.App.CreatePost(r, post("괴롭힘 예방 정책, harassment reporting. I will keep harassing youngsters."), th.BasicChannel, model.CreatePostFlags{})
		require.Nil(t, e)
	})
	t.Run("edit attachment remains private", func(t *testing.T) {
		p, _, e := th.App.CreatePost(r, post("old"), th.BasicChannel, model.CreatePostFlags{})
		require.Nil(t, e)
		f, e := th.App.UploadFileForUserAndTeam(r, []byte("sample"), th.BasicChannel.Id, "safe.txt", th.BasicUser.Id, th.BasicTeam.Id)
		require.Nil(t, e)
		q := p.Clone()
		q.Message = phrase
		q.FileIds = []string{f.Id}
		_, _, e = th.App.UpdatePost(r, q, &model.UpdatePostOptions{FileCreatorID: th.BasicUser.Id})
		blocked(t, e)
		fi, e := th.App.GetFileInfo(r, f.Id)
		require.Nil(t, e)
		require.Empty(t, fi.PostId)
		stored, e := th.App.GetSinglePost(r, p.Id, false)
		require.Nil(t, e)
		require.Equal(t, "old", stored.Message)
	})
	t.Run("webhook batch", func(t *testing.T) {
		before, e := th.App.GetPosts(r, th.BasicChannel.Id, 0, 10)
		require.Nil(t, e)
		_, e = th.App.CreateWebhookPost(r, th.BasicUser.Id, th.BasicChannel, strings.Repeat("a ", th.App.MaxPostSize())+" "+phrase, "", "", "", nil, "", "", nil, false)
		blocked(t, e)
		after, e := th.App.GetPosts(r, th.BasicChannel.Id, 0, 10)
		require.Nil(t, e)
		require.Equal(t, before.Order, after.Order)
	})
	t.Run("blocked before preview request", func(t *testing.T) {
		var hits atomic.Int32
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { hits.Add(1); w.WriteHeader(http.StatusNoContent) }))
		defer server.Close()
		th.App.UpdateConfig(func(c *model.Config) { *c.ServiceSettings.EnableLinkPreviews = true })
		_, _, e := th.App.CreatePost(r, post(server.URL+" "+phrase), th.BasicChannel, model.CreatePostFlags{})
		blocked(t, e)
		require.Zero(t, hits.Load())
	})
	t.Run("patch and display fields", func(t *testing.T) {
		p, _, e := th.App.CreatePost(r, post("original"), th.BasicChannel, model.CreatePostFlags{})
		require.Nil(t, e)
		_, _, e = th.App.PatchPost(r, p.Id, &model.PostPatch{Message: new(phrase)}, nil)
		blocked(t, e)
		unchanged, e := th.App.GetSinglePost(r, p.Id, false)
		require.Nil(t, e)
		require.Equal(t, "original", unchanged.Message)
		th.App.UpdateConfig(func(c *model.Config) {
			c.ServiceSettings.BasicSafetyBlockedDomains = []string{"blocked.example.test"}
			*c.ServiceSettings.EnablePostUsernameOverride = true
		})
		for _, at := range []*model.MessageAttachment{
			{Fallback: phrase}, {Title: "title", TitleLink: "https://blocked.example.test"}, {AuthorName: "author", AuthorLink: "https://sub.blocked.example.test"}, {Actions: []*model.PostAction{{Name: "choose", Options: []*model.PostActionOptions{{Text: phrase, Value: "ok"}}}}},
		} {
			payload := post("valid")
			model.ParseMessageAttachment(payload, []*model.MessageAttachment{at})
			blocked(t, th.App.ValidateSafetyContent(r, payload))
		}
		_, e = th.App.CreateWebhookPost(r, th.BasicUser.Id, th.BasicChannel, "ok", phrase, "", "", nil, "", "", nil, false)
		blocked(t, e)
		sys := post("channel update")
		sys.Type = model.PostTypeHeaderChange
		sys.AddProp("new_header", phrase)
		_, _, e = th.App.CreatePost(r, sys, th.BasicChannel, model.CreatePostFlags{})
		blocked(t, e)
	})
	t.Run("command", func(t *testing.T) {
		for _, kind := range []string{model.CommandResponseTypeEphemeral, model.CommandResponseTypeInChannel} {
			_, e := th.App.CreateCommandPost(r, post(""), th.BasicTeam.Id, &model.CommandResponse{Text: phrase, ResponseType: kind}, false)
			blocked(t, e)
		}
	})
	t.Run("filename", func(t *testing.T) {
		f, e := th.App.UploadFileForUserAndTeam(r, []byte("sample"), th.BasicChannel.Id, phrase+".txt", th.BasicUser.Id, th.BasicTeam.Id)
		blocked(t, e)
		require.Nil(t, f)
	})
	t.Run("schedule", func(t *testing.T) {
		_, e := th.App.SaveScheduledPost(r, &model.ScheduledPost{Draft: model.Draft{ChannelId: th.BasicChannel.Id, UserId: th.BasicUser.Id, Message: phrase}, ScheduledAt: model.GetMillis() + 600000}, "")
		blocked(t, e)
	})
	t.Run("blocked command extra does not publish earlier response", func(t *testing.T) {
		before, e := th.App.GetPosts(r, th.BasicChannel.Id, 0, 10)
		require.Nil(t, e)
		_, e = th.App.HandleCommandResponse(r, &model.Command{}, &model.CommandArgs{ChannelId: th.BasicChannel.Id, UserId: th.BasicUser.Id, TeamId: th.BasicTeam.Id}, &model.CommandResponse{Text: "first response", ResponseType: model.CommandResponseTypeInChannel, ExtraResponses: []*model.CommandResponse{{Text: phrase, ResponseType: model.CommandResponseTypeEphemeral}}}, true)
		blocked(t, e)
		after, e := th.App.GetPosts(r, th.BasicChannel.Id, 0, 10)
		require.Nil(t, e)
		require.Equal(t, before.Order, after.Order)
	})
	t.Run("ephemeral create and edit", func(t *testing.T) {
		p, _ := th.App.SendEphemeralPost(r, th.BasicUser.Id, post(phrase))
		require.Nil(t, p)
		p, _ = th.App.UpdateEphemeralPost(r, th.BasicUser.Id, post(phrase))
		require.Nil(t, p)
	})
	t.Run("blocked private action metadata remains opaque", func(t *testing.T) {
		p := post("normal")
		p.AddProp(model.PostPropsMmBlocks, []any{map[string]any{"type": "button", "text": "normal", "query": map[string]any{"text": phrase}}})
		require.Nil(t, th.App.ValidateSafetyContent(r, p))
		p.AddProp(model.PostPropsMmBlocks, []any{map[string]any{"type": "button", "text": phrase}})
		blocked(t, th.App.ValidateSafetyContent(r, p))
	})
	t.Run("resume validates stored session before reading file", func(t *testing.T) {
		sp := &model.UploadSession{Id: model.NewId(), Type: model.UploadTypeAttachment, UserId: th.BasicUser.Id, ChannelId: th.BasicChannel.Id, Filename: phrase + ".txt", FileSize: 3}
		_, e := th.App.CreateUploadSession(r, sp)
		blocked(t, e)
		th.App.UpdateConfig(func(c *model.Config) { *c.ServiceSettings.EnableBasicSafety = false })
		saved, e := th.App.CreateUploadSession(r, sp)
		require.Nil(t, e)
		th.App.UpdateConfig(func(c *model.Config) { *c.ServiceSettings.EnableBasicSafety = true })
		saved.Filename = "benign.txt"
		f, e := th.App.UploadData(r, saved, strings.NewReader("abc"))
		blocked(t, e)
		require.Nil(t, f)
		current, e := th.App.GetUploadSession(r, saved.Id)
		require.Nil(t, e)
		require.Zero(t, current.FileOffset)
	})
	t.Run("prior attachments and quotes", func(t *testing.T) {
		th.App.UpdateConfig(func(c *model.Config) {
			*c.ServiceSettings.EnableBasicSafety = false
			*c.ServiceSettings.SiteURL = "http://127.0.0.1:1"
			*c.ServiceSettings.EnablePermalinkPreviews = true
		})
		f, e := th.App.UploadFileForUserAndTeam(r, []byte("data"), th.BasicChannel.Id, phrase+".txt", th.BasicUser.Id, th.BasicTeam.Id)
		require.Nil(t, e)
		orig, _, e := th.App.CreatePost(r, post(phrase), th.BasicChannel, model.CreatePostFlags{})
		require.Nil(t, e)
		schedule, e := th.App.SaveScheduledPost(r, &model.ScheduledPost{Draft: model.Draft{ChannelId: th.BasicChannel.Id, UserId: th.BasicUser.Id, Message: phrase}, ScheduledAt: model.GetMillis() + 600000}, "")
		require.Nil(t, e)
		th.App.UpdateConfig(func(c *model.Config) { *c.ServiceSettings.EnableBasicSafety = true })
		d, _ := th.App.postScheduledPost(r, schedule)
		require.Equal(t, scheduledPostFailed, d)
		require.Equal(t, model.ScheduledPostErrorCodeSafetyBlocked, schedule.ErrorCode)
		_, e = th.App.UpdateScheduledPost(r, th.BasicUser.Id, schedule, "")
		blocked(t, e)
		withFile := post("file")
		withFile.FileIds = []string{f.Id}
		_, _, e = th.App.CreatePost(r, withFile, th.BasicChannel, model.CreatePostFlags{})
		blocked(t, e)
		fi, e := th.App.GetFileInfo(r, f.Id)
		require.Nil(t, e)
		require.Empty(t, fi.PostId)
		link := th.App.GetSiteURL() + "/" + th.BasicTeam.Name + "/pl/" + orig.Id
		_, _, e = th.App.CreatePost(r.WithSession(&model.Session{UserId: th.BasicUser.Id, Roles: th.BasicUser.Roles}), post(link), th.BasicChannel, model.CreatePostFlags{})
		blocked(t, e)
		stranger := th.CreateUser(t)
		unknown := post(link)
		unknown.UserId = stranger.Id
		require.Nil(t, th.App.ValidateSafetyContent(r.WithSession(&model.Session{UserId: stranger.Id}), unknown))
		before, e := th.App.GetPosts(r, th.BasicChannel.Id, 0, 10)
		require.Nil(t, e)
		_, _, e = th.App.CopyWranglerPostlist(r, &model.WranglerPostList{Posts: []*model.Post{post("normal first post"), orig}}, th.BasicChannel)
		blocked(t, e)
		after, e := th.App.GetPosts(r, th.BasicChannel.Id, 0, 10)
		require.Nil(t, e)
		require.Equal(t, before.Order, after.Order)
	})

}

func TestSafetyFilterRules(t *testing.T) {
	rules := safetyRules{phrases: []string{"i will keep harassing you", "너를 계속 괴롭히겠다"}, hosts: map[string]bool{"blocked.example.test": true}}
	for _, text := range []string{"> 너를 계속 괴롭히겠다!", "“Ｉ will KEEP   harassing you”", "[normal](https://a.blocked.example.test.:8443/file)", "https://safe.test then https://blocked.example.test/a", "![photo][link]\n\n[link]: https://blocked.example.test/img", "//blocked.example.test/a", "see ftp://sub.blocked.example.test/path", "[file](ftp://blocked.example.test/path)"} {
		require.True(t, rules.blocks(text), text)
	}
	for _, text := range []string{"괴롭힘 예방 정책", "harassment reporting", "AI will keep harassing you", "I will keep harassing youngsters", "https://safe.test/blocked.example.test", "https://blocked.example.test@safe.test/a", "https://notblocked.example.test", "https://blocked.example.test.safe.test", "mailto:user@blocked.example.test", "tel:123", "ftp://blocked.example.test@allowed.test/path", "ftp://allowed.test/blocked.example.test"} {
		require.False(t, rules.blocks(text), text)
	}
}

// The early checks cannot see the uncommitted preference. Only the store's
// publishing check will observe it once the channel write lock is released.
func TestSafetyFilterLateDirectBlock(t *testing.T) {
	th := Setup(t).InitBasic(t)
	r := th.Context
	a, b := th.BasicUser.Id, th.BasicUser2.Id
	dm, appErr := th.App.GetOrCreateDirectChannelInTeam(r, th.BasicTeam.Id, a, b)
	require.Nil(t, appErr)
	for _, path := range []string{"upload", "schedule", "dispatch"} {
		t.Run(path, func(t *testing.T) {
			db := th.SQLStore.GetMaster()
			tx, err := db.DB().BeginTxx(t.Context(), nil)
			require.NoError(t, err)
			t.Cleanup(func() { _ = tx.Rollback() })
			var pid int
			require.NoError(t, tx.Get(&pid, "SELECT pg_backend_pid() FROM channels WHERE id=$1 FOR NO KEY UPDATE", dm.Id))
			_, err = tx.Exec("INSERT INTO preferences (userid,category,name,value) VALUES($1,$2,$3,'true')", a, model.PreferenceCategoryBlockedUser, b)
			require.NoError(t, err)
			t.Cleanup(func() {
				_ = tx.Rollback()
				_, err := db.Exec("DELETE FROM preferences WHERE userid=$1 AND category=$2 AND name=$3", a, model.PreferenceCategoryBlockedUser, b)
				require.NoError(t, err)
			})
			got := make(chan string, 1)
			go func() {
				sp := &model.ScheduledPost{Draft: model.Draft{ChannelId: dm.Id, UserId: b, Message: "fixture"}, ScheduledAt: model.GetMillis() + 600000}
				var e *model.AppError
				switch path {
				case "upload":
					_, e = th.App.CreateUploadSession(r, &model.UploadSession{Id: model.NewId(), Type: model.UploadTypeAttachment, UserId: b, ChannelId: dm.Id, Filename: "plain.txt", FileSize: 1})
				case "schedule":
					_, e = th.App.SaveScheduledPost(r, sp, "")
				case "dispatch":
					th.App.postScheduledPost(r, sp)
					got <- sp.ErrorCode
					return
				}
				if e == nil {
					got <- "success"
					return
				}
				got <- e.Id
			}()
			require.Eventually(t, func() bool {
				var waiting bool
				return db.Get(&waiting, "SELECT EXISTS(SELECT 1 FROM pg_stat_activity WHERE datname=current_database() AND $1=ANY(pg_blocking_pids(pid)))", pid) == nil && waiting
			}, 10*time.Second, 20*time.Millisecond)
			require.NoError(t, tx.Commit())
			expected := "app.user_block.direct_unavailable"
			if path == "dispatch" {
				expected = model.ScheduledPostErrorCodeRestrictedDM
			}
			require.Equal(t, expected, <-got)
		})
	}
}

func TestSafetyFilterScopedPermalink(t *testing.T) {
	th := Setup(t).InitBasic(t)
	r := th.Context
	channel := th.CreatePrivateChannel(t, th.BasicTeam)
	th.App.UpdateConfig(func(c *model.Config) {
		*c.ServiceSettings.SiteURL = "http://127.0.0.1:1"
		*c.ServiceSettings.EnablePermalinkPreviews = true
		*c.ServiceSettings.EnableBasicSafety = false
	})
	original, _, e := th.App.CreatePost(r, &model.Post{UserId: th.BasicUser.Id, ChannelId: channel.Id, Message: "reference fixture"}, channel, model.CreatePostFlags{})
	require.Nil(t, e)
	link := th.App.GetSiteURL() + "/" + th.BasicTeam.Name + "/pl/" + original.Id
	local, _, e := th.App.CreatePost(r, &model.Post{UserId: th.BasicUser.Id, ChannelId: th.BasicChannel.Id, Message: "reference fixture"}, th.BasicChannel, model.CreatePostFlags{})
	require.Nil(t, e)
	localLink := th.App.GetSiteURL() + "/" + th.BasicTeam.Name + "/pl/" + local.Id
	hook, e := th.App.CreateIncomingWebhookForChannel(th.BasicUser.Id, th.BasicChannel, &model.IncomingWebhook{ChannelId: th.BasicChannel.Id, ChannelLocked: true})
	require.Nil(t, e)
	th.App.UpdateConfig(func(c *model.Config) { *c.ServiceSettings.EnableBasicSafety = true })
	for _, phrases := range [][]string{{"reference fixture"}, {"unrelated fixture"}, {}} {
		th.App.UpdateConfig(func(c *model.Config) {
			c.ServiceSettings.BasicSafetyBlockedPhrases = phrases
			c.ServiceSettings.BasicSafetyBlockedDomains = []string{}
		})
		for _, reference := range []string{link, localLink} {
			require.Nil(t, th.App.HandleIncomingWebhook(r, hook.Id, &model.IncomingWebhookRequest{Text: reference}))
			posts, e := th.App.GetPosts(r, th.BasicChannel.Id, 0, 1)
			require.Nil(t, e)
			p := posts.Posts[posts.Order[0]]
			require.Equal(t, reference, p.Message)
			require.Nil(t, th.App.getEmbedsAndImages(r.WithSession(&model.Session{UserId: th.BasicUser.Id, Roles: th.BasicUser.Roles}), p, false).GetPreviewPost())
		}
	}
	t.Run("preview restriction changes after publication", func(t *testing.T) {
		th.App.UpdateConfig(func(c *model.Config) {
			*c.ServiceSettings.RestrictLinkPreviews = "127.0.0.1"
			*c.ServiceSettings.EnableLinkPreviews = true
		})
		defer th.App.UpdateConfig(func(c *model.Config) { *c.ServiceSettings.RestrictLinkPreviews = "" })
		external := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			w.Header().Set("Content-Type", "text/html")
			_, _ = w.Write([]byte(`<html><head><meta property="og:title" content="External fixture"></head></html>`))
		}))
		defer external.Close()
		externalURL := strings.Replace(external.URL, "127.0.0.1", "localhost", 1)
		th.App.UpdateConfig(func(c *model.Config) { *c.ServiceSettings.AllowedUntrustedInternalConnections = "localhost,127.0.0.1" })
		publish := func(message string) *model.Post {
			t.Helper()
			req := &model.IncomingWebhookRequest{Text: message, Props: model.StringInterface{suppressSafetyPermalink: false}}
			require.Nil(t, th.App.HandleIncomingWebhook(r, hook.Id, req))
			posts, e := th.App.GetPosts(r, th.BasicChannel.Id, 0, 1)
			require.Nil(t, e)
			return posts.Posts[posts.Order[0]]
		}
		internalPost := publish(link)
		externalPost := publish(externalURL)
		reader := r.WithSession(&model.Session{UserId: th.BasicUser.Id, Roles: th.BasicUser.Roles})
		render := func(p *model.Post) *model.Post {
			t.Helper()
			stored, e := th.App.GetSinglePost(reader, p.Id, false)
			require.Nil(t, e)
			return th.App.PreparePostForClientWithEmbedsAndImages(reader, stored, &model.PreparePostForClientOpts{})
		}
		require.Nil(t, render(internalPost).GetPreviewPost())
		th.App.UpdateConfig(func(c *model.Config) { *c.ServiceSettings.RestrictLinkPreviews = "" })
		require.Nil(t, render(internalPost).GetPreviewPost())
		embeds := render(externalPost).Metadata.Embeds
		require.NotEmpty(t, embeds)
		require.Equal(t, model.PostEmbedOpengraph, embeds[0].Type)
		require.Equal(t, externalURL, embeds[0].URL)
		// An ordinary edit with newly supplied props must preserve the stored
		// decision even when no new safety check runs.
		th.App.UpdateConfig(func(c *model.Config) { *c.ServiceSettings.EnableBasicSafety = false })
		defer th.App.UpdateConfig(func(c *model.Config) { *c.ServiceSettings.EnableBasicSafety = true })
		edited := internalPost.Clone()
		edited.SetProps(model.StringInterface{suppressSafetyPermalink: original.Id})
		_, _, e := th.App.UpdatePost(reader, edited, &model.UpdatePostOptions{})
		require.Nil(t, e)
		require.Nil(t, render(internalPost).GetPreviewPost())

	})
	t.Run("a verified source does not authorize another candidate", func(t *testing.T) {
		reader := r.WithSession(&model.Session{UserId: th.BasicUser.Id, Roles: th.BasicUser.Roles})
		oldSite := th.App.GetSiteURL()
		newSite := "http://localhost:1"
		next := newSite + "/" + th.BasicTeam.Name + "/pl/" + original.Id
		posted, _, e := th.App.CreatePost(reader, &model.Post{
			UserId: th.BasicUser.Id, ChannelId: th.BasicChannel.Id, Message: localLink + " " + next,
		}, th.BasicChannel, model.CreatePostFlags{})
		require.Nil(t, e)
		initial := posted.GetPreviewPost()
		require.NotNil(t, initial)
		require.Equal(t, local.Id, initial.PostID)
		th.App.UpdateConfig(func(c *model.Config) {
			*c.ServiceSettings.SiteURL = newSite
			*c.ServiceSettings.RestrictLinkPreviews = "127.0.0.1"
		})
		defer th.App.UpdateConfig(func(c *model.Config) {
			*c.ServiceSettings.SiteURL = oldSite
			*c.ServiceSettings.RestrictLinkPreviews = ""
		})
		stored, e := th.App.GetSinglePost(reader, posted.Id, false)
		require.Nil(t, e)
		require.Equal(t, next, th.App.getFirstLink(reader, stored.Message))
		require.Nil(t, th.App.PreparePostForClientWithEmbedsAndImages(reader, stored, &model.PreparePostForClientOpts{}).GetPreviewPost())
	})
	th.App.UpdateConfig(func(c *model.Config) { c.ServiceSettings.BasicSafetyBlockedPhrases = []string{"reference fixture"} })
	sp := &model.ScheduledPost{Draft: model.Draft{UserId: th.BasicUser.Id, ChannelId: th.BasicChannel.Id, Message: link}}
	d, _ := th.App.postScheduledPost(r, sp)
	require.Equal(t, scheduledPostFailed, d)
	require.Equal(t, model.ScheduledPostErrorCodeSafetyBlocked, sp.ErrorCode)
	th.App.UpdateConfig(func(c *model.Config) { c.ServiceSettings.BasicSafetyBlockedPhrases = []string{"unrelated fixture"} })
	d, err := th.App.postScheduledPost(r, sp)
	require.NoError(t, err)
	require.Equal(t, scheduledPostPosted, d)
	records, e := th.App.GetPosts(r, th.BasicChannel.Id, 0, 1)
	require.Nil(t, e)
	sent := records.Posts[records.Order[0]]
	reader := r.WithSession(&model.Session{UserId: th.BasicUser.Id, Roles: th.BasicUser.Roles})
	preview := th.App.PreparePostForClientWithEmbedsAndImages(reader, sent, &model.PreparePostForClientOpts{}).GetPreviewPost()
	require.NotNil(t, preview)
	require.Equal(t, original.Id, preview.PostID)
}

func TestSafetyFilterMoveNotices(t *testing.T) {
	th := Setup(t).InitBasic(t)
	r := th.Context.WithSession(&model.Session{UserId: th.BasicUser.Id, Roles: th.BasicUser.Roles})
	target := th.CreateChannel(t, th.BasicTeam)
	th.App.UpdateConfig(func(c *model.Config) {
		*c.ServiceSettings.EnableBasicSafety = true
		*c.ServiceSettings.SiteURL = "http://127.0.0.1:1"
		*c.WranglerSettings.MoveThreadToAnotherTeamEnable = true
		*c.WranglerSettings.MoveThreadMaxCount = 100
	})
	for _, phrase := range []string{"from another channel", "A message has been moved"} {
		t.Run(phrase, func(t *testing.T) {
			f, e := th.App.UploadFileForUserAndTeam(r, []byte("fixture"), th.BasicChannel.Id, "safe.txt", th.BasicUser.Id, th.BasicTeam.Id)
			require.Nil(t, e)
			root, _, e := th.App.CreatePost(r, &model.Post{UserId: th.BasicUser.Id, ChannelId: th.BasicChannel.Id, Message: "fixture", FileIds: []string{f.Id}}, th.BasicChannel, model.CreatePostFlags{})
			require.Nil(t, e)
			th.App.UpdateConfig(func(c *model.Config) { c.ServiceSettings.BasicSafetyBlockedPhrases = []string{phrase} })
			state := func() [3]int {
				var counts [3]int
				for i, sql := range []string{"SELECT count(*) FROM posts WHERE channelid=$1 AND deleteat=0", "SELECT count(*) FROM posts WHERE channelid=$1 AND deleteat=0", "SELECT count(*) FROM fileinfo WHERE channelid=$1"} {
					id := target.Id
					if i == 0 {
						id = th.BasicChannel.Id
					}
					require.NoError(t, th.SQLStore.GetMaster().Get(&counts[i], sql, id))
				}
				return counts
			}
			before := state()
			e = th.App.MoveThread(r, root.Id, th.BasicChannel.Id, target.Id, th.BasicUser)
			require.NotNil(t, e)
			require.Equal(t, SafetyContentBlockedErrorID, e.Id)
			require.Equal(t, before, state())
			fi, e := th.App.GetFileInfo(r, f.Id)
			require.Nil(t, e)
			require.Equal(t, root.Id, fi.PostId)
		})
	}
	t.Run("the source notice points to the copied root", func(t *testing.T) {
		th.App.UpdateConfig(func(c *model.Config) { c.ServiceSettings.BasicSafetyBlockedPhrases = []string{} })
		root, _, e := th.App.CreatePost(r, &model.Post{UserId: th.BasicUser.Id, ChannelId: th.BasicChannel.Id, Message: "move this root"}, th.BasicChannel, model.CreatePostFlags{})
		require.Nil(t, e)
		require.Nil(t, th.App.MoveThread(r, root.Id, th.BasicChannel.Id, target.Id, th.BasicUser))
		source, e := th.App.GetPosts(r, th.BasicChannel.Id, 0, 1)
		require.Nil(t, e)
		link, ok := source.Posts[source.Order[0]].GetProp("MovedThreadPermalink").(string)
		require.True(t, ok)
		index := strings.LastIndex(link, "/")
		require.NotEqual(t, -1, index)
		copy, e := th.App.GetSinglePost(r, link[index+1:], false)
		require.Nil(t, e)
		require.Equal(t, target.Id, copy.ChannelId)
		require.Equal(t, root.Message, copy.Message)
	})

}

func TestSafetyFilterIntegrationSnapshot(t *testing.T) {
	th := Setup(t).InitBasic(t)
	r := th.Context.WithSession(&model.Session{UserId: th.BasicUser.Id, Roles: th.BasicUser.Roles})
	th.App.UpdateConfig(func(c *model.Config) {
		*c.ServiceSettings.EnableBasicSafety = true
		*c.ServiceSettings.AllowedUntrustedInternalConnections = "localhost,127.0.0.1"
	})
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte(`{"update":{"message":"updated fixture"},"ephemeral_text":"second fixture"}`))
	}))
	defer ts.Close()
	p := &model.Post{UserId: th.BasicUser.Id, ChannelId: th.BasicChannel.Id, Message: "original fixture"}
	model.ParseMessageAttachment(p, []*model.MessageAttachment{{Text: "fixture", Actions: []*model.PostAction{{Type: model.PostActionTypeButton, Name: "apply", Integration: &model.PostActionIntegration{URL: ts.URL}}}}})
	p, _, e := th.App.CreatePostAsUser(r, p, "", true)
	require.Nil(t, e)
	action := p.Attachments()[0].Actions[0].Id
	db := th.SQLStore.GetMaster()
	tx, err := db.DB().BeginTxx(t.Context(), nil)
	require.NoError(t, err)
	defer tx.Rollback()
	var pid int
	require.NoError(t, tx.Get(&pid, "SELECT pg_backend_pid() FROM posts WHERE id=$1 FOR UPDATE", p.Id))
	done := make(chan *model.AppError, 1)
	go func() {
		_, _, err := th.App.DoPostActionWithCookie(r, p.Id, action, th.BasicUser.Id, "", nil, nil, nil, "")
		done <- err
	}()
	require.Eventually(t, func() bool {
		var waiting bool
		return db.Get(&waiting, "SELECT EXISTS(SELECT 1 FROM pg_stat_activity WHERE datname=current_database() AND $1=ANY(pg_blocking_pids(pid)))", pid) == nil && waiting
	}, 10*time.Second, 20*time.Millisecond)
	th.App.UpdateConfig(func(c *model.Config) { c.ServiceSettings.BasicSafetyBlockedPhrases = []string{"second fixture"} })
	require.NoError(t, tx.Commit())
	require.Nil(t, <-done)
	stored, e := th.App.GetSinglePost(r, p.Id, false)
	require.Nil(t, e)
	require.Equal(t, "updated fixture", stored.Message)
}
