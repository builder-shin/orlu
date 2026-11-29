// Package server는 HTTP 라우팅, OAuth 리소스 메타데이터, 인증, 요청별 MCP 서버를 묶는다.
package server

import (
	"log/slog"
	"net/http"
	"strings"

	"github.com/builder-shin/orlu/platform/server/public/model"

	"github.com/modelcontextprotocol/go-sdk/auth"
	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/modelcontextprotocol/go-sdk/oauthex"

	"github.com/orlu/orlu-mcp/internal/config"
	"github.com/orlu/orlu-mcp/internal/orlu"
	"github.com/orlu/orlu-mcp/internal/tools"
)

const metadataPath = "/.well-known/oauth-protected-resource"

func NewHandler(cfg config.Config, verifier auth.TokenVerifier, logger *slog.Logger) http.Handler {
	mux := http.NewServeMux()

	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte("ok"))
	})

	meta := auth.ProtectedResourceMetadataHandler(&oauthex.ProtectedResourceMetadata{
		Resource:               cfg.PublicURL + "/mcp",
		AuthorizationServers:   []string{cfg.SiteURL},
		BearerMethodsSupported: []string{"header"},
		ResourceName:           "orlu",
	})
	// RFC 9728: 경로가 있는 리소스는 경로를 붙인 주소로 찾는 클라이언트도 있다
	mux.Handle(metadataPath, meta)
	mux.Handle(metadataPath+"/mcp", meta)

	newMCPServer := func(r *http.Request) *mcp.Server {
		info := auth.TokenInfoFromContext(r.Context())
		if info == nil {
			return nil
		}
		me, ok := info.Extra["user"].(*model.User)
		if !ok || me == nil {
			return nil
		}
		// RequireBearerToken과 같은 방식으로 읽는다: 스킴 대소문자와 공백 개수를 가리지 않는다
		fields := strings.Fields(r.Header.Get("Authorization"))
		if len(fields) != 2 {
			return nil
		}
		token := fields[1]
		s := mcp.NewServer(&mcp.Implementation{Name: "orlu", Version: "1.0.0"}, nil)
		tools.Register(s, orlu.NewSession(cfg.APIURL, cfg.SiteURL, token, me), logger)
		return s
	}
	mcpHandler := mcp.NewStreamableHTTPHandler(newMCPServer, &mcp.StreamableHTTPOptions{Stateless: true})
	mux.Handle("/mcp", auth.RequireBearerToken(verifier, &auth.RequireBearerTokenOptions{
		ResourceMetadataURL:    cfg.PublicURL + metadataPath,
		AllowMissingExpiration: true,
	})(mcpHandler))

	return mux
}
