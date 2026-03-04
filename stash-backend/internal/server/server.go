package server

import (
	"log/slog"

	"github.com/gofiber/fiber/v2"

	"github.com/shobi/stash-backend/internal/core/logging"
	authHandler "github.com/shobi/stash-backend/internal/handler/auth"
	"github.com/shobi/stash-backend/internal/middleware/ratelimit"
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

	// --- Auth domain ---
	if deps.AuthProvider != nil {
		authSvc := service.NewAuthService(deps.AuthProvider, deps.Logger)

		authRL := ratelimit.Middleware(ratelimit.Config{
			Group:  "auth",
			Limit:  deps.Config.RateLimit.AuthLimit,
			Window: deps.Config.RateLimit.AuthWindow,
			Store:  ratelimit.NewRedisStore(deps.RDB),
			Logger: deps.Logger,
		})

		authHandler.NewHandler(authSvc, deps.Logger).RegisterRoutes(app, authRL)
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
