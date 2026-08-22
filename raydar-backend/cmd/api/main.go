package main

import (
	"context"
	"fmt"
	"log/slog"
	"os"
	"os/signal"
	"syscall"

	"github.com/shobi/raydar-backend/internal/core/config"
	"github.com/shobi/raydar-backend/internal/core/crypto"
	"github.com/shobi/raydar-backend/internal/core/database"
	"github.com/shobi/raydar-backend/internal/core/featureflags"
	"github.com/shobi/raydar-backend/internal/core/logging"
	"github.com/shobi/raydar-backend/internal/core/redis"
	"github.com/shobi/raydar-backend/internal/middleware/rls"
	"github.com/shobi/raydar-backend/internal/provider"
	"github.com/shobi/raydar-backend/internal/provider/auth/custom"
	"github.com/shobi/raydar-backend/internal/provider/email"
	"github.com/shobi/raydar-backend/internal/provider/email/gmail"
	"github.com/shobi/raydar-backend/internal/provider/exchangerate"
	oxr "github.com/shobi/raydar-backend/internal/provider/exchangerate/openexchangerates"
	"github.com/shobi/raydar-backend/internal/provider/extractor"
	"github.com/shobi/raydar-backend/internal/provider/extractor/mlworker"
	"github.com/shobi/raydar-backend/internal/provider/mailer"
	"github.com/shobi/raydar-backend/internal/provider/mailer/resend"
	"github.com/shobi/raydar-backend/internal/provider/notification"
	"github.com/shobi/raydar-backend/internal/provider/notification/fcm"
	"github.com/shobi/raydar-backend/internal/provider/oauth"
	googleOAuth "github.com/shobi/raydar-backend/internal/provider/oauth/google"
	"github.com/shobi/raydar-backend/internal/server"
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

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// Connect DB
	pool, err := database.Connect(ctx, cfg.Database.URL, database.PoolSettings{
		MaxConns:        cfg.Database.MaxConns,
		MinConns:        cfg.Database.MinConns,
		MaxConnLifetime: cfg.Database.MaxConnLifetime,
		MaxConnIdleTime: cfg.Database.MaxConnIdleTime,
	})
	if err != nil {
		return fmt.Errorf("connecting to database: %w", err)
	}
	defer pool.Close()
	logger.Info("connected to database")
	rls.Init(pool, cfg.Database.AcquireTimeout)

	// Connect Redis
	rdb, err := redis.Connect(ctx, cfg.Redis.URL)
	if err != nil {
		return fmt.Errorf("connecting to redis: %w", err)
	}
	defer func() { _ = rdb.Close() }()
	logger.Info("connected to redis")

	// Feature flags
	ff, err := featureflags.New(ctx, cfg.FeatureFlags, logger)
	if err != nil {
		return fmt.Errorf("initializing feature flags: %w", err)
	}
	defer func() { _ = ff.Close() }()

	// --- Providers (composition root) ---
	authProvider, err := custom.New(ctx, cfg.Auth, pool, rdb)
	if err != nil {
		return fmt.Errorf("creating auth provider: %w", err)
	}

	// Wire Apple refresh-token encryption. Required for storing tokens on social
	// login and revoking them at account deletion (App Store Guideline 5.1.1(v)).
	// Without it both operations silently no-op, so fail loudly when Apple is on.
	if authProvider.AppleEnabled() {
		if cfg.OAuth.EncryptionKey == "" {
			return fmt.Errorf("apple sign in is configured but OAUTH_ENCRYPTION_KEY is not set; required to store and revoke apple refresh tokens")
		}
		enc, err := crypto.NewAESEncryptor(cfg.OAuth.EncryptionKey)
		if err != nil {
			return fmt.Errorf("creating apple refresh-token encryptor: %w", err)
		}
		authProvider.WithAppleEncryptor(enc)
	}

	// Google OAuth provider (uses shared AUTH_GOOGLE_* credentials)
	googleProvider := googleOAuth.New(googleOAuth.Config{
		ClientID:     cfg.Auth.GoogleClientID,
		ClientSecret: cfg.Auth.GoogleClientSecret,
		RedirectURL:  cfg.Server.BaseURL + "/api/v1/oauth/callback/" + googleOAuth.ProviderName,
	})

	// Gmail email provider (email operations only)
	gmailProvider := gmail.New(cfg.Gmail)

	oauthProviders := provider.NewRegistry[oauth.OAuthProvider]()
	if err := oauthProviders.Register(googleOAuth.ProviderName, googleProvider); err != nil {
		return fmt.Errorf("registering oauth provider: %w", err)
	}

	emailProviders := provider.NewRegistry[email.EmailProvider]()
	if err := emailProviders.Register(gmail.ProviderName, gmailProvider); err != nil {
		return fmt.Errorf("registering email provider: %w", err)
	}

	// OpenExchangeRates exchange rate provider
	oxrProvider := oxr.New(cfg.OpenExchangeRates)
	exchangeRateProviders := provider.NewRegistry[exchangerate.ExchangeRateProvider]()
	if err := exchangeRateProviders.Register(oxr.ProviderName, oxrProvider); err != nil {
		return fmt.Errorf("registering exchange rate provider: %w", err)
	}

	// Mailer providers
	mailerProviders := provider.NewRegistry[mailer.MailerProvider]()
	if cfg.Resend.APIKey != "" {
		resendProvider := resend.New(cfg.Resend)
		if err := mailerProviders.Register(resend.ProviderName, resendProvider); err != nil {
			return fmt.Errorf("registering mailer provider: %w", err)
		}
	}

	// Notification providers
	notificationProviders := provider.NewRegistry[notification.NotificationProvider]()
	if cfg.FCM.JSONCreds != "" {
		fcmProvider, err := fcm.New(ctx, cfg.FCM)
		if err != nil {
			return fmt.Errorf("creating fcm provider: %w", err)
		}
		if err := notificationProviders.Register(fcm.ProviderName, fcmProvider); err != nil {
			return fmt.Errorf("registering notification provider: %w", err)
		}
	}

	// Extractor provider (e.g. mlworker). Both URL and token must be set; if
	// either is missing the sidecar is considered unconfigured and AI features
	// are disabled for this instance (regex-only PII redaction still applies).
	extractorProviders := provider.NewRegistry[extractor.Provider]()
	mlworkerProv, mlErr := mlworker.New(mlworker.Config{
		BaseURL:     cfg.MLWorker.URL,
		Token:       cfg.MLWorker.SecretToken,
		Timeout:     cfg.MLWorker.Timeout,
		Concurrency: cfg.MLWorker.JobConcurrency,
	}, logger)
	if mlErr != nil {
		logger.Warn("ml-worker not configured; AI parsing and ML redaction disabled", "reason", mlErr)
	} else {
		if err := extractorProviders.Register(mlworker.ProviderName, mlworkerProv); err != nil {
			return fmt.Errorf("registering extractor provider: %w", err)
		}
	}

	srv, err := server.New(server.Deps{
		Config:                cfg,
		Logger:                logger,
		Pool:                  pool,
		RDB:                   rdb,
		AuthProvider:          authProvider,
		GoogleIDTokenVerifier: authProvider.GoogleIDTokenVerifier(),
		FeatureFlags:          ff,
		OAuthProviders:        oauthProviders,
		EmailProviders:        emailProviders,
		ExchangeRateProviders: exchangeRateProviders,
		NotificationProviders: notificationProviders,
		MailerProviders:       mailerProviders,
		ExtractorProviders:    extractorProviders,
	})
	if err != nil {
		return fmt.Errorf("creating server: %w", err)
	}

	srv.StartBackgroundJobs(ctx)

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	go func() {
		<-quit
		cancel()
		_ = srv.Shutdown()
	}()

	addr := fmt.Sprintf(":%d", cfg.Server.Port)
	return srv.Run(addr)
}
