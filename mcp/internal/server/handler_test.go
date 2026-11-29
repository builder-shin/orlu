package server

import (
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/builder-shin/orlu/platform/server/public/model"
	"github.com/modelcontextprotocol/go-sdk/auth"

	"github.com/orlu/orlu-mcp/internal/authn"
	"github.com/orlu/orlu-mcp/internal/config"
	"github.com/orlu/orlu-mcp/internal/fakeorlu"
)

var testCfg = config.Config{
	SiteURL:   "https://orlu.test",
	APIURL:    "https://orlu.test",
	PublicURL: "https://mcp.test",
	Port:      "8080",
}

func fakeVerifier(_ context.Context, token string, _ *http.Request) (*auth.TokenInfo, error) {
	if token == "good" {
		return &auth.TokenInfo{UserID: "u1", Extra: map[string]any{"user": &model.User{Id: "u1"}}}, nil
	}
	return nil, auth.ErrInvalidToken
}

func newTestServer(t *testing.T) *httptest.Server {
	t.Helper()
	srv := httptest.NewServer(NewHandler(testCfg, fakeVerifier, slog.New(slog.NewTextHandler(io.Discard, nil))))
	t.Cleanup(srv.Close)
	return srv
}

func TestHealthz(t *testing.T) {
	srv := newTestServer(t)
	resp, err := http.Get(srv.URL + "/healthz")
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status = %d", resp.StatusCode)
	}
}

func TestProtectedResourceMetadata(t *testing.T) {
	srv := newTestServer(t)
	for _, path := range []string{"/.well-known/oauth-protected-resource", "/.well-known/oauth-protected-resource/mcp"} {
		resp, err := http.Get(srv.URL + path)
		if err != nil {
			t.Fatal(err)
		}
		var meta struct {
			Resource               string   `json:"resource"`
			AuthorizationServers   []string `json:"authorization_servers"`
			BearerMethodsSupported []string `json:"bearer_methods_supported"`
		}
		err = json.NewDecoder(resp.Body).Decode(&meta)
		resp.Body.Close()
		if resp.StatusCode != http.StatusOK || err != nil {
			t.Fatalf("%s: status=%d err=%v", path, resp.StatusCode, err)
		}
		if meta.Resource != "https://mcp.test/mcp" {
			t.Fatalf("%s: resource = %q", path, meta.Resource)
		}
		if len(meta.AuthorizationServers) != 1 || meta.AuthorizationServers[0] != "https://orlu.test" {
			t.Fatalf("%s: authorization_servers = %v", path, meta.AuthorizationServers)
		}
		if len(meta.BearerMethodsSupported) != 1 || meta.BearerMethodsSupported[0] != "header" {
			t.Fatalf("%s: bearer_methods_supported = %v", path, meta.BearerMethodsSupported)
		}
	}
}

func postMCP(t *testing.T, url, token string) *http.Response {
	t.Helper()
	req, _ := http.NewRequest(http.MethodPost, url+"/mcp", strings.NewReader(`{"jsonrpc":"2.0","id":1,"method":"ping"}`))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json, text/event-stream")
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { resp.Body.Close() })
	return resp
}

func TestMCPWithoutTokenIs401(t *testing.T) {
	srv := newTestServer(t)
	resp := postMCP(t, srv.URL, "")
	if resp.StatusCode != http.StatusUnauthorized {
		t.Fatalf("status = %d", resp.StatusCode)
	}
	want := `resource_metadata="https://mcp.test/.well-known/oauth-protected-resource"`
	if got := resp.Header.Get("WWW-Authenticate"); !strings.Contains(got, want) {
		t.Fatalf("WWW-Authenticate = %q, want to contain %q", got, want)
	}
}

func TestMCPBadTokenIs401(t *testing.T) {
	srv := newTestServer(t)
	if resp := postMCP(t, srv.URL, "bad"); resp.StatusCode != http.StatusUnauthorized {
		t.Fatalf("status = %d", resp.StatusCode)
	}
}

func TestMCPInitializeWithValidToken(t *testing.T) {
	f := fakeorlu.New(t)
	f.AddUser(&model.User{Id: "u1", Username: "hong"}, "tok1")
	srv := httptest.NewServer(NewHandler(testCfg, authn.NewVerifier(f.URL, time.Minute).Verify, slog.New(slog.NewTextHandler(io.Discard, nil))))
	t.Cleanup(srv.Close)

	body := `{"jsonrpc":"2.0","id":1,"method":"initialize","params":{"protocolVersion":"2025-06-18","capabilities":{},"clientInfo":{"name":"test","version":"1"}}}`
	req, _ := http.NewRequest(http.MethodPost, srv.URL+"/mcp", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json, text/event-stream")
	req.Header.Set("Authorization", "Bearer tok1")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	out, _ := io.ReadAll(resp.Body)
	if resp.StatusCode != http.StatusOK || !strings.Contains(string(out), `"serverInfo"`) {
		t.Fatalf("status=%d body=%s", resp.StatusCode, out)
	}
}

// 스킴은 대소문자를 가리지 않는다(RFC 6750). 검증을 통과한 토큰이 그대로 orlu에 가야 한다.
func TestMCPLowercaseBearerSchemeReachesOrlu(t *testing.T) {
	f := fakeorlu.New(t)
	f.AddUser(&model.User{Id: "u1", Username: "hong"}, "tok1")
	cfg := testCfg
	cfg.APIURL = f.URL
	srv := httptest.NewServer(NewHandler(cfg, authn.NewVerifier(f.URL, time.Minute).Verify, slog.New(slog.NewTextHandler(io.Discard, nil))))
	t.Cleanup(srv.Close)

	body := `{"jsonrpc":"2.0","id":1,"method":"tools/call","params":{"name":"orlu_search_users","arguments":{"keywords":["hong"]}}}`
	req, _ := http.NewRequest(http.MethodPost, srv.URL+"/mcp", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json, text/event-stream")
	req.Header.Set("Authorization", "bearer  tok1")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	out, _ := io.ReadAll(resp.Body)
	if resp.StatusCode != http.StatusOK || !strings.Contains(string(out), "@hong") {
		t.Fatalf("status=%d body=%s", resp.StatusCode, out)
	}
}
