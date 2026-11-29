package authn

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/builder-shin/orlu/platform/server/public/model"
	"github.com/modelcontextprotocol/go-sdk/auth"

	"github.com/orlu/orlu-mcp/internal/fakeorlu"
)

func setup(t *testing.T) *fakeorlu.Server {
	f := fakeorlu.New(t)
	f.AddUser(&model.User{Id: "u1", Username: "hong"}, "tok1")
	return f
}

func TestVerifyValidToken(t *testing.T) {
	f := setup(t)
	info, err := NewVerifier(f.URL, time.Minute).Verify(context.Background(), "tok1", nil)
	if err != nil {
		t.Fatal(err)
	}
	if info.UserID != "u1" {
		t.Fatalf("UserID = %q", info.UserID)
	}
	if u, ok := info.Extra["user"].(*model.User); !ok || u.Username != "hong" {
		t.Fatalf("Extra[user] = %#v", info.Extra["user"])
	}
}

func TestVerifyInvalidToken(t *testing.T) {
	f := setup(t)
	_, err := NewVerifier(f.URL, time.Minute).Verify(context.Background(), "nope", nil)
	if !errors.Is(err, auth.ErrInvalidToken) {
		t.Fatalf("err = %v, want ErrInvalidToken", err)
	}
}

func TestVerifyCachesForTTL(t *testing.T) {
	f := setup(t)
	v := NewVerifier(f.URL, time.Minute)
	for range 2 {
		if _, err := v.Verify(context.Background(), "tok1", nil); err != nil {
			t.Fatal(err)
		}
	}
	if n := f.Count("GET /api/v4/users/me"); n != 1 {
		t.Fatalf("/users/me called %d times, want 1", n)
	}
}

func TestVerifyRefetchAfterTTL(t *testing.T) {
	f := setup(t)
	v := NewVerifier(f.URL, time.Millisecond)
	for range 2 {
		if _, err := v.Verify(context.Background(), "tok1", nil); err != nil {
			t.Fatal(err)
		}
		time.Sleep(5 * time.Millisecond)
	}
	if n := f.Count("GET /api/v4/users/me"); n != 2 {
		t.Fatalf("/users/me called %d times, want 2", n)
	}
}

func TestVerifyServerErrorIsNotInvalidToken(t *testing.T) {
	f := setup(t)
	f.Fail["GET /api/v4/users/me"] = 500
	_, err := NewVerifier(f.URL, time.Minute).Verify(context.Background(), "tok1", nil)
	if err == nil || errors.Is(err, auth.ErrInvalidToken) {
		t.Fatalf("err = %v, want a non-ErrInvalidToken error", err)
	}
}

// 검증 오류는 HTTP 응답 본문으로 나간다. orlu 내부 주소를 담지 않는다.
func TestVerifyUnreachableHidesURL(t *testing.T) {
	_, err := NewVerifier("http://127.0.0.1:1", time.Minute).Verify(context.Background(), "tok1", nil)
	if err == nil || strings.Contains(err.Error(), "127.0.0.1") {
		t.Fatalf("err = %v", err)
	}
}
