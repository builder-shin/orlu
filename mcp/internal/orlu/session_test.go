package orlu

import (
	"context"
	"testing"
	"time"

	"github.com/builder-shin/orlu/platform/server/public/model"

	"github.com/orlu/orlu-mcp/internal/fakeorlu"
)

var me = &model.User{Id: "u1", Username: "hong"}

func setup(t *testing.T) (*fakeorlu.Server, *Session) {
	f := fakeorlu.New(t)
	f.AddUser(me, "tok1")
	f.AddUser(&model.User{Id: "u2", Username: "kim"}, "tok2")
	f.AddChannel(&model.Channel{Id: "c1", Type: model.ChannelTypeOpen, Name: "general", DisplayName: "General"})
	return f, NewSession(f.URL, "https://orlu.test", "tok1", me)
}

func TestResolveChannelByChannelID(t *testing.T) {
	_, s := setup(t)
	ch, err := s.ResolveChannel(context.Background(), "c1", "")
	if err != nil || ch.Id != "c1" {
		t.Fatalf("ch=%v err=%v", ch, err)
	}
}

func TestResolveChannelByUserIDOpensDM(t *testing.T) {
	f, s := setup(t)
	ch, err := s.ResolveChannel(context.Background(), "u2", "")
	if err != nil {
		t.Fatal(err)
	}
	if ch.Type != model.ChannelTypeDirect {
		t.Fatalf("type = %q", ch.Type)
	}
	if f.Count("POST /api/v4/channels/direct") != 1 {
		t.Fatal("expected POST /channels/direct")
	}
}

func TestResolveChannelUnknownID(t *testing.T) {
	_, s := setup(t)
	if _, err := s.ResolveChannel(context.Background(), "zzz", ""); err == nil {
		t.Fatal("expected error for unknown id")
	}
}

func TestSessionCachesChannelAndUser(t *testing.T) {
	f, s := setup(t)
	ctx := context.Background()
	for range 2 {
		if _, err := s.Channel(ctx, "c1"); err != nil {
			t.Fatal(err)
		}
		if _, err := s.User(ctx, "u2"); err != nil {
			t.Fatal(err)
		}
	}
	if f.Count("GET /api/v4/channels/c1") != 1 || f.Count("GET /api/v4/users/u2") != 1 {
		t.Fatalf("not cached: %+v", f.Requests())
	}
	f.AddUser(&model.User{Id: "u3", Username: "lee"}, "")
	users, err := s.Users(ctx, []string{"u1", "u2", "u3"})
	if err != nil || len(users) != 3 {
		t.Fatalf("users=%v err=%v", users, err)
	}
	if f.Count("POST /api/v4/users/ids") != 1 {
		t.Fatal("expected one /users/ids for the uncached user")
	}
}

func TestSessionUsesCallerToken(t *testing.T) {
	f, s := setup(t)
	ctx := context.Background()
	_, _ = s.ResolveChannel(ctx, "u2", "")
	_, _ = s.Teams(ctx)
	reqs := f.Requests()
	if len(reqs) == 0 {
		t.Fatal("no requests")
	}
	for _, r := range reqs {
		if r.Token != "tok1" {
			t.Fatalf("%s %s used token %q", r.Method, r.Path, r.Token)
		}
	}
}

// 시간대는 세션을 만들 때 한 번만 읽는다(글마다 time.LoadLocation을 부르지 않는다).
func TestSessionLocation(t *testing.T) {
	seoul := &model.User{Id: "u1", Timezone: model.StringMap{"useAutomaticTimezone": "true", "automaticTimezone": "Asia/Seoul"}}
	if got := NewSession("http://x", "http://x", "t", seoul).Loc.String(); got != "Asia/Seoul" {
		t.Fatalf("Loc = %q", got)
	}
	for _, tz := range []string{"", "Not/AZone"} {
		u := &model.User{Id: "u1", Timezone: model.StringMap{"useAutomaticTimezone": "true", "automaticTimezone": tz}}
		if got := NewSession("http://x", "http://x", "t", u).Loc; got != time.UTC {
			t.Fatalf("tz %q: Loc = %v", tz, got)
		}
	}
}

func TestResolveChannelByUserIDInTeam(t *testing.T) {
	f, s := setup(t)
	if _, err := s.ResolveChannel(context.Background(), "u2", "t1"); err != nil {
		t.Fatal(err)
	}
	for _, r := range f.Requests() {
		if r.Path == "/api/v4/channels/direct" && r.Query != "team_id=t1" {
			t.Fatalf("query = %q", r.Query)
		}
	}
}
