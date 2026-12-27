package main

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/digimo82/clonet/backend/api/internal/config"
	"github.com/digimo82/clonet/backend/api/internal/device"
	"github.com/digimo82/clonet/backend/api/internal/httpapi"
	"github.com/digimo82/clonet/backend/api/internal/identity"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		slog.Error("load configuration", "error", err)
		os.Exit(1)
	}
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	var handler http.Handler
	var pool *pgxpool.Pool
	if cfg.DatabaseURL != "" {
		startupCtx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
		defer cancel()
		pool, err = pgxpool.New(startupCtx, cfg.DatabaseURL)
		if err != nil {
			logger.Error("configure PostgreSQL", "error", err)
			os.Exit(1)
		}
		if err := pool.Ping(startupCtx); err != nil {
			pool.Close()
			logger.Error("connect to PostgreSQL", "error", err)
			os.Exit(1)
		}
		verifier, err := identity.NewOIDCVerifier(startupCtx, cfg.OIDCIssuer, cfg.OIDCAudience)
		if err != nil {
			pool.Close()
			logger.Error("configure OIDC verifier", "error", err)
			os.Exit(1)
		}
		handler = httpapi.NewHandlerWithServices(logger, verifier, identity.NewPostgresAccounts(pool), device.NewPostgresRepository(pool))
		logger.Info("user and gateway authentication enabled", "issuer", cfg.OIDCIssuer)
	} else {
		handler = httpapi.NewHandler(logger)
		logger.Warn("user authentication disabled; configure PostgreSQL and OIDC before enabling account routes")
	}
	handler = httpapi.WithCORS(handler, cfg.AllowedOrigins)
	if pool != nil {
		defer pool.Close()
	}
	server := &http.Server{
		Addr:              cfg.ListenAddr,
		Handler:           handler,
		ReadHeaderTimeout: 5 * time.Second,
		IdleTimeout:       60 * time.Second,
	}
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()
	go func() {
		logger.Info("CLONET API starting", "address", cfg.ListenAddr, "environment", cfg.Environment)
		if err := server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			logger.Error("HTTP server failed", "error", err)
			stop()
		}
	}()
	<-ctx.Done()
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := server.Shutdown(shutdownCtx); err != nil {
		logger.Error("graceful shutdown failed", "error", err)
	}
}
