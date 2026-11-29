package tools

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/builder-shin/orlu/platform/server/public/model"

	"github.com/orlu/orlu-mcp/internal/fakeorlu"
)

func searchFixture(t *testing.T) *fakeorlu.Server {
	f := fixture(t)
	f.AddPost(&model.Post{Id: "p-open", ChannelId: "c1", UserId: "u2", Message: "공개 예산", CreateAt: 3000})
	f.AddPost(&model.Post{Id: "p-priv", ChannelId: "c2", UserId: "u2", Message: "비공개 예산", CreateAt: 2000})
	f.AddPost(&model.Post{Id: "p-dm", ChannelId: "c3", UserId: "u2", Message: "DM 예산", CreateAt: 1000})
	return f
}

func searchBody(t *testing.T, f *fakeorlu.Server) model.SearchParameter {
	t.Helper()
	var p model.SearchParameter
	if err := json.Unmarshal(f.LastBody("POST /api/v4/posts/search"), &p); err != nil {
		t.Fatalf("search body: %v", err)
	}
	return p
}

func TestSearchPublicExcludesPrivateAndDM(t *testing.T) {
	f := searchFixture(t)
	res := callTool(t, f, "tok1", "orlu_search_public", map[string]any{"keywords": []string{"예산"}})
	out := text(res)
	if res.IsError || !strings.Contains(out, "post_id=p-open") {
		t.Fatalf("missing public post:\n%s", out)
	}
	if strings.Contains(out, "p-priv") || strings.Contains(out, "p-dm") {
		t.Fatalf("private/DM post leaked:\n%s", out)
	}
}

func TestSearchPublicAndPrivateChannelTypes(t *testing.T) {
	f := searchFixture(t)
	out := text(callTool(t, f, "tok1", "orlu_search_public_and_private", map[string]any{"keywords": []string{"예산"}, "channel_types": "im"}))
	if !strings.Contains(out, "post_id=p-dm") || strings.Contains(out, "p-open") || strings.Contains(out, "p-priv") {
		t.Fatalf("want only DM post:\n%s", out)
	}
	all := text(callTool(t, f, "tok1", "orlu_search_public_and_private", map[string]any{"keywords": []string{"예산"}}))
	for _, id := range []string{"p-open", "p-priv", "p-dm"} {
		if !strings.Contains(all, "post_id="+id) {
			t.Fatalf("default should include %s:\n%s", id, all)
		}
	}
}

func TestSearchBuildsTerms(t *testing.T) {
	f := searchFixture(t)
	callTool(t, f, "tok1", "orlu_search_public", map[string]any{
		"keywords": []string{"예산", `"분기 보고"`}, "filters": "from:hong", "after": "2026-11-01",
	})
	if got := *searchBody(t, f).Terms; got != `예산 "분기 보고" from:hong after:2026-11-01` {
		t.Fatalf("terms = %q", got)
	}
}

func TestSearchRequiresKeywordsOrFilters(t *testing.T) {
	res := callTool(t, searchFixture(t), "tok1", "orlu_search_public", map[string]any{})
	if !res.IsError || !strings.Contains(text(res), "keywords or filters is required") {
		t.Fatalf("want error, got %+v", text(res))
	}
}

func TestSearchLimitCapped(t *testing.T) {
	f := searchFixture(t)
	callTool(t, f, "tok1", "orlu_search_public", map[string]any{"keywords": []string{"x"}, "limit": 50})
	if got := *searchBody(t, f).PerPage; got != 20 {
		t.Fatalf("per_page = %d", got)
	}
}

func TestSearchRejectsBadChannelType(t *testing.T) {
	res := callTool(t, searchFixture(t), "tok1", "orlu_search_public_and_private", map[string]any{"keywords": []string{"x"}, "channel_types": "everything"})
	if !res.IsError {
		t.Fatal("want error for unknown channel type")
	}
}

func TestSearchFiles(t *testing.T) {
	f := searchFixture(t)
	f.AddFile(&model.FileInfo{Id: "f1", ChannelId: "c1", PostId: "p-open", CreatorId: "u2", Name: "예산안.xlsx", Size: 2048, MimeType: "application/vnd.ms-excel", CreateAt: 3000}, nil)
	out := text(callTool(t, f, "tok1", "orlu_search_public", map[string]any{"keywords": []string{"예산안"}, "content_types": "files"}))
	if f.Count("POST /api/v4/files/search") != 1 || f.Count("POST /api/v4/posts/search") != 0 {
		t.Fatalf("wrong endpoints: %+v", f.Requests())
	}
	if !strings.Contains(out, "예산안.xlsx") || !strings.Contains(out, "file_id=f1") {
		t.Fatalf("file not shown:\n%s", out)
	}
}

func TestSearchNextCursor(t *testing.T) {
	f := searchFixture(t)
	out := text(callTool(t, f, "tok1", "orlu_search_public_and_private", map[string]any{"keywords": []string{"예산"}, "limit": 2}))
	i := strings.Index(out, "next_cursor: ")
	if i < 0 {
		t.Fatalf("no next_cursor:\n%s", out)
	}
	cursor := strings.TrimSpace(out[i+len("next_cursor: "):])
	callTool(t, f, "tok1", "orlu_search_public_and_private", map[string]any{"keywords": []string{"예산"}, "limit": 2, "cursor": cursor})
	if got := *searchBody(t, f).Page; got != 1 {
		t.Fatalf("page = %d", got)
	}
}

// 검색 결과의 작성자는 한 번에 불러온다(글마다 GET /users/{id}를 부르지 않는다).
func TestSearchFetchesAuthorsInOneCall(t *testing.T) {
	f := fixture(t)
	f.AddPost(&model.Post{Id: "pa", ChannelId: "c1", UserId: "u2", Message: "예산 a", CreateAt: 2})
	f.AddPost(&model.Post{Id: "pb", ChannelId: "c1", UserId: "u3", Message: "예산 b", CreateAt: 1})
	res := callTool(t, f, "tok1", "orlu_search_public", map[string]any{"keywords": []string{"예산"}})
	if res.IsError || !strings.Contains(text(res), "post_id=pb") {
		t.Fatalf("search failed:\n%s", text(res))
	}
	if n := f.Count("GET /api/v4/users/u2") + f.Count("GET /api/v4/users/u3"); n != 0 {
		t.Fatalf("fetched authors one by one %d times", n)
	}
}
