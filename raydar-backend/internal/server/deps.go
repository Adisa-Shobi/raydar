package server

import (
	"log/slog"

	"github.com/jackc/pgx/v5/pgxpool"
	goredis "github.com/redis/go-redis/v9"

	"github.com/shobi/raydar-backend/internal/core/config"
	"github.com/shobi/raydar-backend/internal/core/featureflags"
	"github.com/shobi/raydar-backend/internal/provider"
	auth "github.com/shobi/raydar-backend/internal/provider/auth"
	"github.com/shobi/raydar-backend/internal/provider/auth/custom/social"
	"github.com/shobi/raydar-backend/internal/provider/email"
	"github.com/shobi/raydar-backend/internal/provider/exchangerate"
	"github.com/shobi/raydar-backend/internal/provider/extractor"
	"github.com/shobi/raydar-backend/internal/provider/mailer"
	"github.com/shobi/raydar-backend/internal/provider/notification"
	"github.com/shobi/raydar-backend/internal/provider/oauth"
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

	AuthProvider           auth.AuthProvider
	GoogleIDTokenVerifier  social.IDTokenVerifier
	FeatureFlags           featureflags.FeatureFlags

	OAuthProviders        *provider.Registry[oauth.OAuthProvider]
	EmailProviders        *provider.Registry[email.EmailProvider]
	ExchangeRateProviders *provider.Registry[exchangerate.ExchangeRateProvider]
	NotificationProviders *provider.Registry[notification.NotificationProvider]
	MailerProviders       *provider.Registry[mailer.MailerProvider]
	ExtractorProviders    *provider.Registry[extractor.Provider]
}
