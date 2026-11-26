package main

import (
	"context"
	"errors"
	"log/slog"
	"net"
	"net/http"
	"os"
	"os/signal"
	"syscall"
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
	ln, err := net.Listen("tcp", ":"+cfg.Port)
	if err != nil {
		logger.Error("listen", "err", err)
		os.Exit(1)
	}
	// Railway는 재배포할 때 SIGTERM을 보낸다
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGTERM, os.Interrupt)
	defer stop()
	logger.Info("listening", "port", cfg.Port)
	if err := serve(ctx, newServer(server.NewHandler(cfg, verifier.Verify, logger)), ln); err != nil {
		logger.Error("server", "err", err)
		os.Exit(1)
	}
	logger.Info("stopped")
}

func newServer(h http.Handler) *http.Server {
	return &http.Server{
		Handler:           h,
		ReadHeaderTimeout: 10 * time.Second,
		ReadTimeout:       30 * time.Second,
		IdleTimeout:       120 * time.Second,
	}
}

// serve는 ctx가 끝날 때까지 요청을 받고, 끝나면 처리 중인 요청을 최대 20초 기다린 뒤 멈춘다.
func serve(ctx context.Context, srv *http.Server, ln net.Listener) error {
	errc := make(chan error, 1)
	go func() { errc <- srv.Serve(ln) }()
	select {
	case err := <-errc:
		return err
	case <-ctx.Done():
	}
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	if err := srv.Shutdown(shutdownCtx); err != nil {
		return err
	}
	if err := <-errc; !errors.Is(err, http.ErrServerClosed) {
		return err
	}
	return nil
}
