package main

import (
	"log/slog"
	"net/http"
	"os"
	"time"

	"github.com/orlu/orlu-mcp/internal/authn"
	"github.com/orlu/orlu-mcp/internal/config"
	"github.com/orlu/orlu-mcp/internal/server"
)

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	slog.SetDefault(logger)
	cfg, err := config.Load(os.Getenv)
	if err != nil {
		logger.Error("config", "err", err)
		os.Exit(1)
	}
	verifier := authn.NewVerifier(cfg.APIURL, 60*time.Second)
	logger.Info("listening", "port", cfg.Port)
	if err := http.ListenAndServe(":"+cfg.Port, server.NewHandler(cfg, verifier.Verify, logger)); err != nil {
		logger.Error("server", "err", err)
		os.Exit(1)
	}
}
