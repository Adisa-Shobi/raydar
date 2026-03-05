package server

import (
	"log/slog"

	"github.com/gofiber/fiber/v2"

	"github.com/shobi/stash-backend/internal/core/crypto"
	"github.com/shobi/stash-backend/internal/core/logging"
	authHandler "github.com/shobi/stash-backend/internal/handler/auth"
	oauthHandler "github.com/shobi/stash-backend/internal/handler/oauth"
	"github.com/shobi/stash-backend/internal/middleware/ratelimit"
	oauthrepo "github.com/shobi/stash-backend/internal/repository/oauth"
	"github.com/shobi/stash-backend/internal/service"
)

// Server owns the Fiber app lifecycle and all domain wiring.
type Server struct {
	app    *fiber.App
	logger *slog.Logger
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

	// --- OAuth domain ---
	if len(deps.EmailProviders) > 0 && deps.Config.OAuth.EncryptionKey != "" && authH != nil {
		enc, err := crypto.NewAESEncryptor(deps.Config.OAuth.EncryptionKey)
		if err != nil {
			return nil, err
		}

		oauthSvc := service.NewOAuthService(deps.EmailProviders, oauthrepo.NewPgRepository(deps.Pool), enc, deps.Logger)
		oauthHandler.NewHandler(oauthSvc, deps.Logger).RegisterRoutes(api, authH.RequireAuth())
	}

	return &Server{app: app, logger: deps.Logger}, nil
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
