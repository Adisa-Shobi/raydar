package server

import (
	"log/slog"

	"github.com/jackc/pgx/v5/pgxpool"
	goredis "github.com/redis/go-redis/v9"

	"github.com/shobi/stash-backend/internal/core/config"
	auth "github.com/shobi/stash-backend/internal/provider/auth"
	"github.com/shobi/stash-backend/internal/provider/email"
)

// Deps groups the external dependencies required by the server.
// Pool and RDB are concrete because the health endpoint pings them directly.
// AuthProvider is the interface from provider/auth — main.go decides the
// concrete implementation.
type Deps struct {
	Config *config.Config
	Logger *slog.Logger
	Pool   *pgxpool.Pool
	RDB    *goredis.Client

	AuthProvider   auth.AuthProvider
	EmailProviders map[string]email.EmailProvider
}
