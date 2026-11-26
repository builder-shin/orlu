package tools

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"net/url"
	"strings"
	"testing"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

type timeoutErr struct{}

func (timeoutErr) Error() string { return "i/o timeout" }
func (timeoutErr) Timeout() bool { return true }

// 연결 실패·이상한 응답 오류에는 orlu 내부 주소나 응답 본문이 그대로 들어 있다. AI에게는 넘기지 않는다.
func TestToolErrorHidesTransportDetails(t *testing.T) {
	cases := map[string]error{
		"could not reach orlu; try again later":   &url.Error{Op: "Get", URL: "http://orlu.internal:8065/api/v4/users/me", Err: errors.New("dial tcp: connection refused")},
		"orlu did not respond in time; try again": &url.Error{Op: "Get", URL: "http://orlu.internal:8065/api/v4/posts", Err: timeoutErr{}},
		"orlu returned an unexpected response":    errors.New("failed to decode JSON payload into AppError. Body: <html>proxy orlu.internal</html>"),
	}
	for want, err := range cases {
		if got := toolError(err); got != want {
			t.Errorf("toolError(%v) = %q, want %q", err, got, want)
		}
	}
}

func TestToolLogRecordsStatusAndErrorID(t *testing.T) {
	f := fixture(t)
	f.Fail["GET /api/v4/channels/c1"] = http.StatusForbidden
	var buf bytes.Buffer
	s := mcp.NewServer(&mcp.Implementation{Name: "orlu", Version: "test"}, nil)
	Register(s, newSession(t, f, "tok1"), slog.New(slog.NewJSONHandler(&buf, nil)))
	ct, st := mcp.NewInMemoryTransports()
	ctx := context.Background()
	if _, err := s.Connect(ctx, st, nil); err != nil {
		t.Fatal(err)
	}
	cs, err := mcp.NewClient(&mcp.Implementation{Name: "test", Version: "1"}, nil).Connect(ctx, ct, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer cs.Close()
	if _, err := cs.CallTool(ctx, &mcp.CallToolParams{Name: "orlu_list_channel_members", Arguments: map[string]any{"channel_id": "c1"}}); err != nil {
		t.Fatal(err)
	}
	var rec struct {
		OK     bool   `json:"ok"`
		Status int    `json:"status"`
		ErrID  string `json:"err_id"`
	}
	line := strings.TrimSpace(buf.String())
	if err := json.Unmarshal([]byte(line[strings.LastIndex(line, "\n")+1:]), &rec); err != nil {
		t.Fatalf("log %q: %v", line, err)
	}
	if rec.OK || rec.Status != http.StatusForbidden || rec.ErrID != "fake.forced_failure" {
		t.Fatalf("log = %+v", rec)
	}
}
