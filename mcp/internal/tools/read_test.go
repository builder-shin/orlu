package tools

import (
	"strings"
	"testing"

	"github.com/mattermost/mattermost/server/public/model"
	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/orlu/orlu-mcp/internal/fakeorlu"
)

func readFixture(t *testing.T) *fakeorlu.Server {
	t.Helper()
	f := fixture(t)
	f.AddPost(&model.Post{Id: "p1", ChannelId: "c1", UserId: "u2", Message: "first", CreateAt: 1000, UpdateAt: 1000})
	f.AddPost(&model.Post{Id: "p2", ChannelId: "c1", UserId: "u1", Message: "second", CreateAt: 2000, UpdateAt: 2000})
	f.AddPost(&model.Post{Id: "d1", ChannelId: "c3", UserId: "u2", Message: "dm hello", CreateAt: 1500, UpdateAt: 1500})
	f.AddPost(&model.Post{Id: "root", ChannelId: "c1", UserId: "u1", Message: "thread root", CreateAt: 500, UpdateAt: 500})
	f.AddPost(&model.Post{Id: "r1", ChannelId: "c1", UserId: "u2", RootId: "root", Message: "reply one", CreateAt: 600, UpdateAt: 600})
	f.AddPost(&model.Post{Id: "r2", ChannelId: "c1", UserId: "u3", RootId: "root", Message: "reply two", CreateAt: 700, UpdateAt: 700})
	return f
}

func requestQuery(f *fakeorlu.Server, path string) string {
	q := ""
	for _, r := range f.Requests() {
		if r.Path == path {
			q = r.Query
		}
	}
	return q
}

func TestReadChannelNewestFirst(t *testing.T) {
	f := readFixture(t)
	out := text(callTool(t, f, "tok1", "orlu_read_channel", map[string]any{"channel_id": "c1"}))
	first, second := strings.Index(out, "first"), strings.Index(out, "second")
	if first < 0 || second < 0 || second > first {
		t.Fatalf("want newest first:\n%s", out)
	}
}

func TestReadChannelByUserIDReadsDM(t *testing.T) {
	f := readFixture(t)
	out := text(callTool(t, f, "tok1", "orlu_read_channel", map[string]any{"channel_id": "u2"}))
	if !strings.Contains(out, "dm hello") {
		t.Fatalf("want DM post:\n%s", out)
	}
}

func TestReadChannelLimitCapped(t *testing.T) {
	f := readFixture(t)
	callTool(t, f, "tok1", "orlu_read_channel", map[string]any{"channel_id": "c1", "limit": 500})
	if q := requestQuery(f, "/api/v4/channels/c1/posts"); !strings.Contains(q, "per_page=100") {
		t.Fatalf("query = %q", q)
	}
}

func TestReadChannelOldestUsesSince(t *testing.T) {
	f := readFixture(t)
	callTool(t, f, "tok1", "orlu_read_channel", map[string]any{"channel_id": "c1", "oldest": "1764115200"})
	if q := requestQuery(f, "/api/v4/channels/c1/posts"); !strings.Contains(q, "since=1764115200000") {
		t.Fatalf("query = %q", q)
	}
}

func TestReadChannelOldestSkipsOlderEditedPosts(t *testing.T) {
	f := readFixture(t)
	// since는 수정 시각 기준이라 오래전 글이 수정되면 섞여 온다
	f.AddPost(&model.Post{Id: "old", ChannelId: "c1", UserId: "u2", Message: "edited old", CreateAt: 100, UpdateAt: 5000})
	f.AddPost(&model.Post{Id: "new", ChannelId: "c1", UserId: "u2", Message: "brand new", CreateAt: 4000, UpdateAt: 4000})
	out := text(callTool(t, f, "tok1", "orlu_read_channel", map[string]any{"channel_id": "c1", "oldest": "3"}))
	if !strings.Contains(out, "brand new") || strings.Contains(out, "edited old") {
		t.Fatalf("got:\n%s", out)
	}
}

func TestReadChannelPermissionDenied(t *testing.T) {
	f := readFixture(t)
	f.Fail["GET /api/v4/channels/c1/posts"] = 403
	res := callTool(t, f, "tok1", "orlu_read_channel", map[string]any{"channel_id": "c1"})
	if !res.IsError || !strings.Contains(text(res), "permission denied") {
		t.Fatalf("got %v %q", res.IsError, text(res))
	}
}

func TestReadThreadFromReplyID(t *testing.T) {
	f := readFixture(t)
	out := text(callTool(t, f, "tok1", "orlu_read_thread", map[string]any{"post_id": "r2"}))
	root, one, two := strings.Index(out, "thread root"), strings.Index(out, "reply one"), strings.Index(out, "reply two")
	if root < 0 || one < 0 || two < 0 || !(root < one && one < two) {
		t.Fatalf("want root, then replies oldest first:\n%s", out)
	}
}

func fileFixture(t *testing.T) *fakeorlu.Server {
	t.Helper()
	f := fixture(t)
	f.AddFile(&model.FileInfo{Id: "ft", Name: "a.txt", MimeType: "text/plain", Size: 10, ChannelId: "c1"}, []byte("hello file"))
	f.AddFile(&model.FileInfo{Id: "fi", Name: "a.png", MimeType: "image/png", Size: 4, ChannelId: "c1"}, []byte{0x89, 'P', 'N', 'G'})
	f.AddFile(&model.FileInfo{Id: "fb", Name: "a.bin", MimeType: "application/octet-stream", Size: 3, ChannelId: "c1"}, []byte{1, 2, 3})
	f.AddFile(&model.FileInfo{Id: "big", Name: "big.zip", MimeType: "application/zip", Size: 10485761, ChannelId: "c1"}, []byte{0})
	return f
}

func TestReadFileTextIsWrapped(t *testing.T) {
	out := text(callTool(t, fileFixture(t), "tok1", "orlu_read_file", map[string]any{"file_id": "ft"}))
	start := strings.Index(out, "<orlu_content_")
	if start < 0 || !strings.Contains(out[start:], "hello file") || !strings.Contains(out, "a.txt") {
		t.Fatalf("got:\n%s", out)
	}
}

func TestReadFileImage(t *testing.T) {
	res := callTool(t, fileFixture(t), "tok1", "orlu_read_file", map[string]any{"file_id": "fi"})
	if len(res.Content) != 2 {
		t.Fatalf("content = %d", len(res.Content))
	}
	img, ok := res.Content[1].(*mcp.ImageContent)
	if !ok || img.MIMEType != "image/png" || string(img.Data) != "\x89PNG" {
		t.Fatalf("got %#v", res.Content[1])
	}
}

func TestReadFileBinaryIsEmbeddedResource(t *testing.T) {
	res := callTool(t, fileFixture(t), "tok1", "orlu_read_file", map[string]any{"file_id": "fb"})
	er, ok := res.Content[len(res.Content)-1].(*mcp.EmbeddedResource)
	if !ok || er.Resource.MIMEType != "application/octet-stream" || len(er.Resource.Blob) != 3 {
		t.Fatalf("got %#v", res.Content)
	}
}

func TestReadFileTooLarge(t *testing.T) {
	f := fileFixture(t)
	res := callTool(t, f, "tok1", "orlu_read_file", map[string]any{"file_id": "big"})
	if !res.IsError {
		t.Fatalf("want error, got %q", text(res))
	}
	if f.Count("GET /api/v4/files/big") != 0 {
		t.Fatal("file content must not be downloaded")
	}
}

func TestGetReactionsGrouped(t *testing.T) {
	f := readFixture(t)
	f.AddReaction(&model.Reaction{PostId: "p1", UserId: "u1", EmojiName: "thumbsup"})
	f.AddReaction(&model.Reaction{PostId: "p1", UserId: "u2", EmojiName: "thumbsup"})
	f.AddReaction(&model.Reaction{PostId: "p1", UserId: "u3", EmojiName: "eyes"})
	out := text(callTool(t, f, "tok1", "orlu_get_reactions", map[string]any{"post_id": "p1"}))
	if !strings.Contains(out, "thumbsup: 2") || !strings.Contains(out, "eyes: 1") || !strings.Contains(out, "user_id=u2") {
		t.Fatalf("got:\n%s", out)
	}
}

func TestGetReactionsNone(t *testing.T) {
	out := text(callTool(t, readFixture(t), "tok1", "orlu_get_reactions", map[string]any{"post_id": "p2"}))
	if !strings.Contains(out, "no reactions") {
		t.Fatalf("got:\n%s", out)
	}
}
