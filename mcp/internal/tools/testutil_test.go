package tools

import (
	"context"
	"io"
	"log/slog"
	"strings"
	"testing"

	"github.com/builder-shin/orlu/platform/server/public/model"
	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/orlu/orlu-mcp/internal/fakeorlu"
	"github.com/orlu/orlu-mcp/internal/orlu"
)

const site = "https://orlu.test"

var (
	userMe  = &model.User{Id: "u1", Username: "hong", FirstName: "길동", LastName: "홍", Timezone: model.StringMap{"useAutomaticTimezone": "true", "automaticTimezone": "Asia/Seoul"}}
	userKim = &model.User{Id: "u2", Username: "kim", FirstName: "철수", LastName: "김"}
	userLee = &model.User{Id: "u3", Username: "lee"}
	team1   = &model.Team{Id: "t1", Name: "main", DisplayName: "Main"}
	chOpen  = &model.Channel{Id: "c1", TeamId: "t1", Type: model.ChannelTypeOpen, Name: "general", DisplayName: "General"}
	chPriv  = &model.Channel{Id: "c2", TeamId: "t1", Type: model.ChannelTypePrivate, Name: "secret", DisplayName: "Secret"}
	chDM    = &model.Channel{Id: "c3", Type: model.ChannelTypeDirect, Name: model.GetDMNameFromIds("u1", "u2")}
	chGM    = &model.Channel{Id: "c4", Type: model.ChannelTypeGroup, Name: "gmhash", DisplayName: "hong, kim, lee"}
)

// fixture는 모든 도구 테스트가 쓰는 기본 데이터를 넣은 가짜 orlu다. 내 토큰은 "tok1".
func fixture(t *testing.T) *fakeorlu.Server {
	t.Helper()
	f := fakeorlu.New(t)
	f.AddUser(userMe, "tok1")
	f.AddUser(userKim, "tok2")
	f.AddUser(userLee, "")
	f.AddTeam(team1)
	for _, c := range []*model.Channel{chOpen, chPriv, chDM, chGM} {
		f.AddChannel(c)
	}
	return f
}

func newSession(t *testing.T, f *fakeorlu.Server, token string) *orlu.Session {
	t.Helper()
	c := model.NewAPIv4Client(f.URL)
	c.SetToken(token)
	me, _, err := c.GetMe(context.Background(), "")
	if err != nil {
		t.Fatalf("GetMe: %v", err)
	}
	return orlu.NewSession(f.URL, site, token, me)
}

func connect(t *testing.T, f *fakeorlu.Server, token string) *mcp.ClientSession {
	t.Helper()
	ctx := context.Background()
	s := mcp.NewServer(&mcp.Implementation{Name: "orlu", Version: "test"}, nil)
	Register(s, newSession(t, f, token), slog.New(slog.NewTextHandler(io.Discard, nil)))
	ct, st := mcp.NewInMemoryTransports()
	if _, err := s.Connect(ctx, st, nil); err != nil {
		t.Fatal(err)
	}
	cs, err := mcp.NewClient(&mcp.Implementation{Name: "test", Version: "1"}, nil).Connect(ctx, ct, nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = cs.Close() })
	return cs
}

func callTool(t *testing.T, f *fakeorlu.Server, token, name string, args map[string]any) *mcp.CallToolResult {
	t.Helper()
	res, err := connect(t, f, token).CallTool(context.Background(), &mcp.CallToolParams{Name: name, Arguments: args})
	if err != nil {
		t.Fatalf("CallTool %s: %v", name, err)
	}
	return res
}

// text는 결과의 TextContent를 모두 이어 붙인다.
func text(res *mcp.CallToolResult) string {
	var b strings.Builder
	for _, c := range res.Content {
		if tc, ok := c.(*mcp.TextContent); ok {
			b.WriteString(tc.Text)
			b.WriteString("\n")
		}
	}
	return b.String()
}
