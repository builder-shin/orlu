package tools

import (
	"context"
	"errors"
	"net/http"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/builder-shin/orlu/platform/server/public/model"
)

var tagRe = regexp.MustCompile(`^<orlu_content_([0-9a-f]{8})>\nhello\n</orlu_content_([0-9a-f]{8})>$`)

func TestUntrustedWrapsWithRandomSuffix(t *testing.T) {
	a, b := untrusted("hello"), untrusted("hello")
	ma, mb := tagRe.FindStringSubmatch(a), tagRe.FindStringSubmatch(b)
	if ma == nil || mb == nil {
		t.Fatalf("unexpected format: %q / %q", a, b)
	}
	if ma[1] != ma[2] {
		t.Fatalf("open/close suffix differ: %q", a)
	}
	if ma[1] == mb[1] {
		t.Fatalf("suffix not random: %q", ma[1])
	}
}

func TestChannelLabelDM(t *testing.T) {
	sess := newSession(t, fixture(t), "tok1")
	if got := channelLabel(context.Background(), sess, chDM); got != "DM with 철수 김" {
		t.Fatalf("got %q", got)
	}
}

func TestChannelLabelGroupDM(t *testing.T) {
	sess := newSession(t, fixture(t), "tok1")
	got := channelLabel(context.Background(), sess, chGM)
	if got != "Group DM: hong, kim, lee" {
		t.Fatalf("got %q", got)
	}
}

func TestChannelLabelPublic(t *testing.T) {
	sess := newSession(t, fixture(t), "tok1")
	if got := channelLabel(context.Background(), sess, chOpen); got != "#General" {
		t.Fatalf("got %q", got)
	}
}

func TestPermalinkUsesChannelTeam(t *testing.T) {
	sess := newSession(t, fixture(t), "tok1")
	got := permalink(context.Background(), sess, &model.Post{Id: "p1"}, chOpen)
	if got != "https://orlu.test/main/pl/p1" {
		t.Fatalf("got %q", got)
	}
}

func TestPermalinkDMUsesFirstTeam(t *testing.T) {
	sess := newSession(t, fixture(t), "tok1")
	got := permalink(context.Background(), sess, &model.Post{Id: "p9"}, chDM)
	if got != "https://orlu.test/main/pl/p9" {
		t.Fatalf("got %q", got)
	}
}

func TestFormatPostUsesUserTimezone(t *testing.T) {
	f := fixture(t)
	sess := newSession(t, f, "tok1")
	at := time.Date(2026, 11, 26, 5, 3, 0, 0, time.UTC) // 서울 14:03
	p := &model.Post{Id: "p1", ChannelId: "c1", UserId: "u2", Message: "안녕하세요", CreateAt: at.UnixMilli()}
	out := formatPost(context.Background(), sess, p, false)
	for _, want := range []string{"2026-11-26 14:03 KST", "철수 김 (@kim, user_id=u2)", "#General (channel_id=c1)", "post_id=p1", "https://orlu.test/main/pl/p1", "안녕하세요"} {
		if !strings.Contains(out, want) {
			t.Fatalf("missing %q in:\n%s", want, out)
		}
	}
}

func TestFormatPostDetailed(t *testing.T) {
	sess := newSession(t, fixture(t), "tok1")
	p := &model.Post{Id: "p1", ChannelId: "c1", UserId: "u2", Message: "x", ReplyCount: 3, FileIds: model.StringArray{"f1"},
		Metadata: &model.PostMetadata{Reactions: []*model.Reaction{{EmojiName: "thumbsup"}, {EmojiName: "thumbsup"}, {EmojiName: "eyes"}}}}
	out := formatPost(context.Background(), sess, p, true)
	for _, want := range []string{"replies=3", "thumbsup×2", "eyes×1", "file_ids=f1"} {
		if !strings.Contains(out, want) {
			t.Fatalf("missing %q in:\n%s", want, out)
		}
	}
	if concise := formatPost(context.Background(), sess, p, false); strings.Contains(concise, "replies=") {
		t.Fatalf("concise output has details:\n%s", concise)
	}
}

func TestCursorRoundTrip(t *testing.T) {
	if n, err := decodeCursor(encodeCursor(3)); err != nil || n != 3 {
		t.Fatalf("n=%d err=%v", n, err)
	}
	if n, err := decodeCursor(""); err != nil || n != 0 {
		t.Fatalf("empty: n=%d err=%v", n, err)
	}
	if _, err := decodeCursor("garbage"); err == nil {
		t.Fatal("expected error for garbage cursor")
	}
}

func TestToolErrorHidesBody(t *testing.T) {
	err := model.NewAppError("x", "api.context.permissions.app_error", nil, "secret internal detail", http.StatusForbidden)
	if got := toolError(err); got != "permission denied" {
		t.Fatalf("got %q", got)
	}
	if got := toolError(model.NewAppError("x", "id", nil, "", http.StatusUnauthorized)); got != "orlu session expired; reconnect the orlu connector" {
		t.Fatalf("401: got %q", got)
	}
	if got := toolError(model.NewAppError("x", "id", nil, "", http.StatusNotFound)); got != "not found" {
		t.Fatalf("404: got %q", got)
	}
	if got := toolError(model.NewAppError("x", "app.post.save.app_error", nil, "detail", http.StatusInternalServerError)); got != "orlu error: app.post.save.app_error" {
		t.Fatalf("500: got %q", got)
	}
	if got := toolError(errors.New("keywords or filters is required")); got != "keywords or filters is required" {
		t.Fatalf("plain: got %q", got)
	}
}

func TestToolDescriptionsNameCurrentUser(t *testing.T) {
	cs := connect(t, fixture(t), "tok1")
	res, err := cs.ListTools(context.Background(), nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, tool := range res.Tools {
		if !strings.HasSuffix(tool.Description, "Current user's user_id is u1.") {
			t.Fatalf("%s: description %q", tool.Name, tool.Description)
		}
	}
}
