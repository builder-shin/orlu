package tools

import (
	"strings"
	"testing"

	"github.com/builder-shin/orlu/platform/server/public/model"

	"github.com/orlu/orlu-mcp/internal/fakeorlu"
)

func TestSearchChannelsPublicDefault(t *testing.T) {
	f := fixture(t)
	out := text(callTool(t, f, "tok1", "orlu_search_channels", map[string]any{"keywords": []string{"e"}}))
	if !strings.Contains(out, "channel_id=c1") || strings.Contains(out, "channel_id=c2") {
		t.Fatalf("want public only:\n%s", out)
	}
}

func TestSearchChannelsPrivateIncluded(t *testing.T) {
	f := fixture(t)
	out := text(callTool(t, f, "tok1", "orlu_search_channels", map[string]any{"keywords": []string{"e"}, "channel_types": "public_channel,private_channel"}))
	if !strings.Contains(out, "channel_id=c1") || !strings.Contains(out, "channel_id=c2") {
		t.Fatalf("want public and private:\n%s", out)
	}
}

func TestSearchChannelsDedupAcrossTeams(t *testing.T) {
	f := fixture(t)
	f.AddTeam(&model.Team{Id: "t2", Name: "other"})
	f.AddChannel(&model.Channel{Id: "c9", TeamId: "t2", Type: model.ChannelTypeOpen, Name: "general-2", DisplayName: "General 2"})
	out := text(callTool(t, f, "tok1", "orlu_search_channels", map[string]any{"keywords": []string{"general"}, "channel_types": "public_channel,private_channel"}))
	if strings.Count(out, "channel_id=c1") != 1 || strings.Count(out, "channel_id=c9") != 1 {
		t.Fatalf("want each channel once:\n%s", out)
	}
}

// orlu의 비공개 채널 자동완성은 보관된 채널도 돌려준다(app.AutocompleteChannelsForSearch가 includeDeleted=true).
// 그래서 include_archived는 우리 쪽 거르기만으로 동작한다.
func TestSearchChannelsArchivedPrivate(t *testing.T) {
	f := fixture(t)
	f.AddChannel(&model.Channel{Id: "c6", TeamId: "t1", Type: model.ChannelTypePrivate, Name: "old-secret", DisplayName: "Old Secret", DeleteAt: 1})
	args := map[string]any{"keywords": []string{"secret"}, "channel_types": "private_channel"}
	if out := text(callTool(t, f, "tok1", "orlu_search_channels", args)); strings.Contains(out, "channel_id=c6") || !strings.Contains(out, "channel_id=c2") {
		t.Fatalf("default should hide archived private channel:\n%s", out)
	}
	args["include_archived"] = true
	if out := text(callTool(t, f, "tok1", "orlu_search_channels", args)); !strings.Contains(out, "(channel_id=c6) name=old-secret type=private team=Main archived") {
		t.Fatalf("include_archived did not include it:\n%s", out)
	}
}

func TestSearchChannelsHidesArchivedByDefault(t *testing.T) {
	f := fixture(t)
	f.AddChannel(&model.Channel{Id: "c8", TeamId: "t1", Type: model.ChannelTypeOpen, Name: "old-general", DisplayName: "Old General", DeleteAt: 1})
	out := text(callTool(t, f, "tok1", "orlu_search_channels", map[string]any{"keywords": []string{"general"}}))
	if strings.Contains(out, "channel_id=c8") {
		t.Fatalf("archived channel shown:\n%s", out)
	}
	out = text(callTool(t, f, "tok1", "orlu_search_channels", map[string]any{"keywords": []string{"general"}, "include_archived": true}))
	if !strings.Contains(out, "channel_id=c8") {
		t.Fatalf("include_archived did not include it:\n%s", out)
	}
}

func TestSearchUsers(t *testing.T) {
	out := text(callTool(t, fixture(t), "tok1", "orlu_search_users", map[string]any{"keywords": []string{"kim"}}))
	if !strings.Contains(out, "user_id=u2") || strings.Contains(out, "user_id=u3") {
		t.Fatalf("got:\n%s", out)
	}
}

func TestSearchEmojisMultipleTerms(t *testing.T) {
	f := fixture(t)
	f.AddEmoji(&model.Emoji{Id: "e1", Name: "partyblob"})
	f.AddEmoji(&model.Emoji{Id: "e2", Name: "shipit"})
	out := text(callTool(t, f, "tok1", "orlu_search_emojis", map[string]any{"query": "party, ship"}))
	if f.Count("POST /api/v4/emoji/search") != 2 {
		t.Fatalf("want 2 searches, got %d", f.Count("POST /api/v4/emoji/search"))
	}
	if !strings.Contains(out, ":partyblob:") || !strings.Contains(out, ":shipit:") {
		t.Fatalf("got:\n%s", out)
	}
}

func TestReadUserProfileDefaultsToMe(t *testing.T) {
	out := text(callTool(t, fixture(t), "tok1", "orlu_read_user_profile", map[string]any{}))
	for _, want := range []string{"user_id=u1", "@hong", "Asia/Seoul", "online"} {
		if !strings.Contains(out, want) {
			t.Fatalf("missing %q:\n%s", want, out)
		}
	}
}

func TestReadUserProfileOther(t *testing.T) {
	out := text(callTool(t, fixture(t), "tok1", "orlu_read_user_profile", map[string]any{"user_id": "u2"}))
	if !strings.Contains(out, "user_id=u2") {
		t.Fatalf("got:\n%s", out)
	}
}

func membersFixture(t *testing.T) (*fakeorlu.Server, string) {
	f := fixture(t)
	f.AddUser(&model.User{Id: "ub", Username: "bot", IsBot: true}, "")
	f.AddUser(&model.User{Id: "ux", Username: "gone", DeleteAt: 5}, "")
	for _, id := range []string{"u2", "ub", "ux"} {
		f.AddMember("c1", id)
	}
	return f, "c1"
}

func TestListMembersFiltersBotsAndDeleted(t *testing.T) {
	f, ch := membersFixture(t)
	out := text(callTool(t, f, "tok1", "orlu_list_channel_members", map[string]any{"channel_id": ch}))
	if !strings.Contains(out, "user_id=u2") || strings.Contains(out, "ub") || strings.Contains(out, "ux") {
		t.Fatalf("default filter wrong:\n%s", out)
	}
	ids := text(callTool(t, f, "tok1", "orlu_list_channel_members", map[string]any{"channel_id": ch, "response_format": "ids_only"}))
	for _, id := range []string{"u2", "ub", "ux"} {
		if !strings.Contains(ids, id) {
			t.Fatalf("ids_only missing %s:\n%s", id, ids)
		}
	}
	withBots := text(callTool(t, f, "tok1", "orlu_list_channel_members", map[string]any{"channel_id": ch, "include_bots": true, "include_deleted": true}))
	if !strings.Contains(withBots, "user_id=ub") || !strings.Contains(withBots, "user_id=ux") {
		t.Fatalf("include flags ignored:\n%s", withBots)
	}
}

func TestListMembersRejectsDM(t *testing.T) {
	res := callTool(t, fixture(t), "tok1", "orlu_list_channel_members", map[string]any{"channel_id": "c3"})
	if !res.IsError || !strings.Contains(text(res), "DMs are not supported") {
		t.Fatalf("got %q", text(res))
	}
}

func TestListMembersCursor(t *testing.T) {
	f := fixture(t)
	for i := range 31 {
		id := "m" + string(rune('a'+i/26)) + string(rune('a'+i%26))
		f.AddUser(&model.User{Id: id, Username: id}, "")
		f.AddMember("c1", id)
	}
	out := text(callTool(t, f, "tok1", "orlu_list_channel_members", map[string]any{"channel_id": "c1", "limit": 100}))
	if !strings.Contains(out, "next_cursor: ") {
		t.Fatalf("want next_cursor after 30:\n%s", out)
	}
	if got := strings.Count(out, "user_id="); got != 30 {
		t.Fatalf("want 30 members on first page, got %d", got)
	}
}
