// Package tools는 슬랙 MCP와 같은 구성의 orlu 도구 15개를 등록한다.
package tools

import (
	"context"
	"log/slog"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/orlu/orlu-mcp/internal/orlu"
)

// Register는 요청한 사용자의 세션으로 모든 도구를 등록한다.
func Register(s *mcp.Server, sess *orlu.Session, logger *slog.Logger) {
	registerSearch(s, sess, logger)
	registerDirectory(s, sess, logger)
	registerRead(s, sess, logger)
	registerWrite(s, sess, logger)
}

var (
	readOnly       = &mcp.ToolAnnotations{ReadOnlyHint: true}
	notDestructive = false
)

func writeAnnotations(idempotent bool) *mcp.ToolAnnotations {
	return &mcp.ToolAnnotations{ReadOnlyHint: false, DestructiveHint: &notDestructive, IdempotentHint: idempotent}
}

// addTool은 텍스트 결과를 돌려주는 도구를 등록한다.
func addTool[In any](s *mcp.Server, logger *slog.Logger, sess *orlu.Session, t *mcp.Tool, h func(ctx context.Context, in In) (string, error)) {
	addRawTool(s, logger, sess, t, func(ctx context.Context, in In) (*mcp.CallToolResult, error) {
		out, err := h(ctx, in)
		if err != nil {
			return nil, err
		}
		return &mcp.CallToolResult{Content: []mcp.Content{&mcp.TextContent{Text: out}}}, nil
	})
}

// addRawTool은 결과를 직접 만드는 도구를 등록한다. 설명에 현재 사용자를 붙이고, 오류를 안전한 문구로 바꾸고, 로그를 남긴다.
func addRawTool[In any](s *mcp.Server, logger *slog.Logger, sess *orlu.Session, t *mcp.Tool, h func(ctx context.Context, in In) (*mcp.CallToolResult, error)) {
	t.Description += " Current user's user_id is " + sess.Me.Id + "."
	mcp.AddTool(s, t, func(ctx context.Context, _ *mcp.CallToolRequest, in In) (*mcp.CallToolResult, any, error) {
		start := time.Now()
		res, err := h(ctx, in)
		// 본문, 검색어, 파일 내용, 토큰은 남기지 않는다
		attrs := []any{"tool", t.Name, "user_id", sess.Me.Id, "ms", time.Since(start).Milliseconds(), "ok", err == nil}
		if err != nil {
			msg, status, id := errorInfo(err)
			logger.Info("tool", append(attrs, "status", status, "err_id", id)...)
			return &mcp.CallToolResult{IsError: true, Content: []mcp.Content{&mcp.TextContent{Text: msg}}}, nil, nil
		}
		logger.Info("tool", attrs...)
		return res, nil, nil
	})
}
