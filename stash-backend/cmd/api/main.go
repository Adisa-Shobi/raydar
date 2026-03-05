package main

import (
	"context"
	"fmt"
	"log/slog"
	"os"
	"os/signal"
	"syscall"

	"github.com/shobi/stash-backend/internal/core/config"
	"github.com/shobi/stash-backend/internal/core/database"
	"github.com/shobi/stash-backend/internal/core/logging"
	"github.com/shobi/stash-backend/internal/core/redis"
	"github.com/shobi/stash-backend/internal/provider/auth/custom"
	"github.com/shobi/stash-backend/internal/provider/email/gmail"
	"github.com/shobi/stash-backend/internal/server"
	"github.com/shobi/stash-backend/internal/provider/email"
)

func main() {
	if err := run(); err != nil {
		slog.Error("fatal error", "error", err)
		os.Exit(1)
	}
}

func run() error {
	cfg, err := config.Load()
	if err != nil {
		return fmt.Errorf("loading config: %w", err)
	}

	// Init Logger
	logger := logging.New(cfg.Server.Environment, cfg.Server.LogLevel)
	slog.SetDefault(logger)

	// Run DB Migrations
	if cfg.Database.AutoMigrate {
		logger.Info("running database migrations")
		if err := database.RunMigrations(cfg.Database.URL); err != nil {
			return fmt.Errorf("running migrations: %w", err)
		}
		logger.Info("database migrations applied")
	}

	ctx := context.Background()

	// Connect DB
	pool, err := database.Connect(ctx, cfg.Database.URL)
	if err != nil {
		return fmt.Errorf("connecting to database: %w", err)
	}
	defer pool.Close()
	logger.Info("connected to database")

	// Connect Redis
	rdb, err := redis.Connect(ctx, cfg.Redis.URL)
	if err != nil {
		return fmt.Errorf("connecting to redis: %w", err)
	}
	defer func() { _ = rdb.Close() }()
	logger.Info("connected to redis")

	// --- Providers (composition root) ---
	authProvider, err := custom.New(ctx, cfg.Auth, pool, rdb)
	if err != nil {
		return fmt.Errorf("creating auth provider: %w", err)
	}

	// Gmail provider
	gmailProvider := gmail.New(cfg.Gmail)

	srv, err := server.New(server.Deps{
		Config:       cfg,
		Logger:       logger,
		Pool:         pool,
		RDB:          rdb,
		AuthProvider: authProvider,
		EmailProviders: map[string]email.EmailProvider{gmail.ProviderName: gmailProvider},
	})
	if err != nil {
		return fmt.Errorf("creating server: %w", err)
	}

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	go func() {
		<-quit
		_ = srv.Shutdown()
	}()

	addr := fmt.Sprintf(":%d", cfg.Server.Port)
	return srv.Run(addr)
}
