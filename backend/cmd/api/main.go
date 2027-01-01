package main

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"
	_ "time/tzdata"

	"github.com/alexedwards/scs/pgxstore"
	"github.com/fforev/attendance/backend/internal/api"
	"github.com/fforev/attendance/backend/internal/attendance"
	"github.com/fforev/attendance/backend/internal/auth"
	"github.com/fforev/attendance/backend/internal/config"
	"github.com/fforev/attendance/backend/internal/database"
	"github.com/fforev/attendance/backend/internal/database/db"
	"github.com/fforev/attendance/backend/internal/server"
)

func main() {
	if err := run(); err != nil {
		slog.Error("application failed", "error", err)
		os.Exit(1)
	}
}

func run() error {
	cfg, err := config.Load()
	if err != nil {
		return fmt.Errorf("load config: %w", err)
	}

	logger := newLogger(cfg.LogLevel, cfg.LogFormat)
	slog.SetDefault(logger)

	ctx, cancel := context.WithTimeout(
		context.Background(),
		5*time.Second,
	)

	pool, err := database.Open(ctx, cfg.DatabaseURL)
	cancel()

	if err != nil {
		return fmt.Errorf("open database: %w", err)
	}
	defer pool.Close()

	logger.Info("connected to database")

	store := pgxstore.New(pool)
	defer store.StopCleanup()

	sessions := newSessionManager(store, cfg.CookieSecure)

	oidcCtx, oidcCancel := context.WithTimeout(
		context.Background(),
		10*time.Second,
	)

	oidcClient, err := auth.NewOIDC(oidcCtx, auth.OIDCConfig{
		Issuer:                cfg.OIDCIssuer,
		ClientID:              cfg.OIDCClientID,
		ClientSecret:          cfg.OIDCClientSecret,
		RedirectURL:           cfg.AppURL + "/auth/callback",
		PostLogoutRedirectURL: cfg.AppURL + "/",
	})
	oidcCancel()

	if err != nil {
		return fmt.Errorf("initialize OIDC client: %w", err)
	}

	queries := db.New(pool)

	authService := auth.NewService(queries)
	attendanceService := attendance.NewService(queries)

	authHandler := auth.NewHandler(oidcClient, sessions, authService)
	apiHandlers := api.NewHandlers(attendanceService)

	app := server.New(pool, logger, sessions, authHandler, authService, apiHandlers)

	srv := &http.Server{
		Addr:              cfg.HTTPAddr,
		Handler:           app.Routes(cfg.OpenAPISpecPath),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      15 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	if err := serve(srv, logger); err != nil {
		return fmt.Errorf("serve HTTP: %w", err)
	}

	return nil
}

func newLogger(level slog.Level, format string) *slog.Logger {
	opts := &slog.HandlerOptions{
		Level: level,
	}

	if format == "json" {
		return slog.New(slog.NewJSONHandler(os.Stdout, opts))
	}

	return slog.New(slog.NewTextHandler(os.Stdout, opts))
}

func serve(srv *http.Server, logger *slog.Logger) error {
	ctx, stop := signal.NotifyContext(
		context.Background(),
		os.Interrupt,
		syscall.SIGTERM,
	)
	defer stop()

	serverErr := make(chan error, 1)

	go func() {
		logger.Info("starting server", "addr", srv.Addr)
		serverErr <- srv.ListenAndServe()
	}()

	select {
	case err := <-serverErr:
		return err

	case <-ctx.Done():
		stop()
		logger.Info("shutting down server")
	}

	shutdownCtx, cancel := context.WithTimeout(
		context.Background(),
		10*time.Second,
	)
	defer cancel()

	if err := srv.Shutdown(shutdownCtx); err != nil {
		return err
	}

	logger.Info("server stopped")

	return nil
}
