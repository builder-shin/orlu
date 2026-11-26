package main

import (
	"context"
	"log/slog"
	"net/http"
	"os"

	"github.com/modelcontextprotocol/go-sdk/auth"

	"github.com/orlu/orlu-mcp/internal/config"
	"github.com/orlu/orlu-mcp/internal/server"
)

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	cfg, err := config.Load(os.Getenv)
	if err != nil {
		logger.Error("config", "err", err)
		os.Exit(1)
	}
	// Task 2에서 실제 검증기로 바꾼다
	rejectAll := func(context.Context, string, *http.Request) (*auth.TokenInfo, error) {
		return nil, auth.ErrInvalidToken
	}
	logger.Info("listening", "port", cfg.Port)
	if err := http.ListenAndServe(":"+cfg.Port, server.NewHandler(cfg, rejectAll, logger)); err != nil {
		logger.Error("server", "err", err)
		os.Exit(1)
	}
}
