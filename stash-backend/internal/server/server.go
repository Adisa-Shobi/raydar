package server

import (
	"context"
	"log/slog"
	"time"

	"github.com/gofiber/fiber/v2"

	"github.com/shobi/stash-backend/internal/core/crypto"
	"github.com/shobi/stash-backend/internal/core/logging"
	authHandler "github.com/shobi/stash-backend/internal/handler/auth"
	oauthHandler "github.com/shobi/stash-backend/internal/handler/oauth"
	webhookHandler "github.com/shobi/stash-backend/internal/handler/webhook"
	"github.com/shobi/stash-backend/internal/middleware/ratelimit"
	oauthRepo "github.com/shobi/stash-backend/internal/repository/oauth"
	senderConfigRepo "github.com/shobi/stash-backend/internal/repository/senderconfig"
	transactionRepo "github.com/shobi/stash-backend/internal/repository/transaction"
	userRepo "github.com/shobi/stash-backend/internal/repository/user"
	"github.com/shobi/stash-backend/internal/service"
	emailIngestion "github.com/shobi/stash-backend/internal/worker/ingestion"
)

// Server owns the Fiber app lifecycle and all domain wiring.
type Server struct {
	app             *fiber.App
	emailSvc        *service.EmailService
	ingestionWorker *emailIngestion.Worker
	config          *Deps
	logger          *slog.Logger
}

func New(deps Deps) (*Server, error) {
	app := newFiberApp(deps.Config.Server.Environment)
	app.Use(logging.Middleware(deps.Logger))
	app.Get("/health", healthHandler(deps.Pool, deps.RDB))

	api := app.Group("/api/v1")

	// --- Auth domain ---
	var authH *authHandler.Handler
	if deps.AuthProvider != nil {
		authSvc := service.NewAuthService(deps.AuthProvider, deps.Logger)

		authRL := ratelimit.Middleware(ratelimit.Config{
			Group:  "auth",
			Limit:  deps.Config.RateLimit.AuthLimit,
			Window: deps.Config.RateLimit.AuthWindow,
			Store:  ratelimit.NewRedisStore(deps.RDB),
			Logger: deps.Logger,
		})

		authH = authHandler.NewHandler(authSvc, deps.Logger)
		authH.RegisterRoutes(api, authRL)
	}

	// --- OAuth + Email domain ---
	var emailSvc *service.EmailService
	var ingestionWorker *emailIngestion.Worker
	if len(deps.OAuthProviders.List()) > 0 && deps.Config.OAuth.EncryptionKey != "" && authH != nil {
		enc, err := crypto.NewAESEncryptor(deps.Config.OAuth.EncryptionKey)
		if err != nil {
			return nil, err
		}

		repo := oauthRepo.NewPgRepository(deps.Pool)
		oauthSvc := service.NewOAuthService(deps.OAuthProviders, repo, enc, deps.Logger)

		if len(deps.EmailProviders.List()) > 0 {
			emailSvc = service.NewEmailService(deps.EmailProviders, oauthSvc, repo, deps.Logger)
		}

		oauthHandler.NewHandler(oauthSvc, emailSvc, deps.Logger).RegisterRoutes(api, authH.RequireAuth())

		if emailSvc != nil {
			// --- Email ingestion pipeline ---
			queue := emailIngestion.NewRedisQueue(deps.RDB)
			ingestionSvc := emailIngestion.NewService(
				deps.EmailProviders, oauthSvc,
				userRepo.NewPgRepository(deps.Pool),
				repo,
				senderConfigRepo.NewPgRepository(deps.Pool),
				transactionRepo.NewPgRepository(deps.Pool),
				queue, deps.Logger,
			)
			ingestionWorker = emailIngestion.NewWorker(queue, ingestionSvc, deps.Logger)

			webhookHandler.NewHandler(ingestionSvc, deps.Logger).RegisterRoutes(api)
		}
	}

	return &Server{
		app:             app,
		emailSvc:        emailSvc,
		ingestionWorker: ingestionWorker,
		config:          &deps,
		logger:          deps.Logger,
	}, nil
}

// StartBackgroundJobs launches recurring background tasks.
func (s *Server) StartBackgroundJobs(ctx context.Context) {
	if s.emailSvc == nil {
		return
	}

	intervalHours := s.config.Config.Gmail.WatchRenewalIntervalHours
	if intervalHours <= 0 {
		intervalHours = 24
	}
	interval := time.Duration(intervalHours) * time.Hour

	go func() {
		ticker := time.NewTicker(interval)
		defer ticker.Stop()

		for {
			select {
			case <-ctx.Done():
				s.logger.Info("stopping watch renewal background job")
				return
			case <-ticker.C:
				s.logger.Info("renewing email watch subscriptions")
				s.emailSvc.RenewWatches(ctx)
			}
		}
	}()

	if s.ingestionWorker != nil {
		go s.ingestionWorker.Run(ctx)
	}
}

// Run starts the HTTP server on the given address (e.g. ":8080").
func (s *Server) Run(addr string) error {
	s.logger.Info("starting server", "address", addr)
	return s.app.Listen(addr)
}

// Shutdown gracefully stops the HTTP server.
func (s *Server) Shutdown() error {
	s.logger.Info("shutting down server")
	return s.app.Shutdown()
}
