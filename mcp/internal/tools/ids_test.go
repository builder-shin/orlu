package tools

import (
	"strings"
	"testing"
)

// ID 자리에 채널 이름이나 경로를 넣으면 orlu에 보내기 전에 막고 이유를 알려 준다.
func TestToolsRejectMalformedIDs(t *testing.T) {
	cases := []struct {
		tool string
		args map[string]any
	}{
		{"orlu_read_channel", map[string]any{"channel_id": "town-square"}},
		{"orlu_read_thread", map[string]any{"post_id": "../users/me"}},
		{"orlu_read_file", map[string]any{"file_id": "f1?download=1"}},
		{"orlu_get_reactions", map[string]any{"post_id": "P1"}},
		{"orlu_read_user_profile", map[string]any{"user_id": "@kim"}},
		{"orlu_list_channel_members", map[string]any{"channel_id": "town-square"}},
		{"orlu_send_message", map[string]any{"channel_id": "town-square", "message": "hi"}},
		{"orlu_send_message", map[string]any{"channel_id": "c1", "message": "hi", "thread_post_id": "p 1"}},
		{"orlu_send_message_draft", map[string]any{"channel_id": "#general", "message": "hi"}},
		{"orlu_add_reaction", map[string]any{"post_id": "p/1", "emoji": "eyes"}},
		{"orlu_create_conversation", map[string]any{"user_ids": []string{"@kim"}}},
		{"orlu_create_conversation", map[string]any{"channel_name": "x", "team_id": "Main"}},
	}
	for _, c := range cases {
		f := fixture(t)
		res := callTool(t, f, "tok1", c.tool, c.args)
		if !res.IsError || !strings.Contains(text(res), "is not an orlu ID") {
			t.Errorf("%s %v: got %q", c.tool, c.args, text(res))
		}
		for _, r := range f.Requests() {
			if r.Method != "GET" || (r.Path != "/api/v4/users/me" && !strings.HasPrefix(r.Path, "/api/v4/users/u1/teams")) {
				t.Errorf("%s: request reached orlu: %s %s", c.tool, r.Method, r.Path)
			}
		}
	}
}
