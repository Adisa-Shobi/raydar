package pubsubauth

import (
	"context"
	"errors"
	"log/slog"
	"strings"

	"github.com/gofiber/fiber/v2"
	"google.golang.org/api/idtoken"

	"github.com/shobi/raydar-backend/internal/domain"
	"github.com/shobi/raydar-backend/internal/httputil"
)

// TokenValidator defines the ID token validation behavior.
type TokenValidator interface {
	Validate(ctx context.Context, idToken, audience string) (*idtoken.Payload, error)
}

// New creates the middleware with a Google OIDC validator.
// If expectedEmail is non-empty, tokens must also carry a verified email claim matching it.
func New(audience, expectedEmail string, logger *slog.Logger) (fiber.Handler, error) {
	if audience == "" {
		return nil, errors.New("pubsubauth: audience cannot be empty")
	}
	v, err := idtoken.NewValidator(context.Background())
	if err != nil {
		return nil, err
	}
	return NewWithValidator(audience, expectedEmail, v, logger), nil
}

// NewWithValidator creates the middleware with an injected TokenValidator.
func NewWithValidator(audience, expectedEmail string, validator TokenValidator, logger *slog.Logger) fiber.Handler {
	normalizedExpected := strings.ToLower(strings.TrimSpace(expectedEmail))
	if normalizedExpected == "" && logger != nil {
		logger.Warn("pubsubauth: WEBHOOK_SERVICE_ACCOUNT is not set; OIDC email claim verification is disabled")
	}

	return func(c *fiber.Ctx) error {
		authHeader := c.Get("Authorization")
		if authHeader == "" || !strings.HasPrefix(strings.ToLower(authHeader), "bearer ") {
			logger.WarnContext(c.Context(), "pubsubauth: missing or invalid authorization header")
			return httputil.WriteProviderError(c, domain.NewAuthenticationError("webhook", "auth", errors.New("missing or invalid token")))
		}

		tokenStr := strings.TrimSpace(authHeader[7:])
		payload, err := validator.Validate(c.Context(), tokenStr, audience)
		if err != nil {
			logger.WarnContext(c.Context(), "pubsubauth: invalid oidc token", "error", err)
			return httputil.WriteProviderError(c, domain.NewAuthenticationError("webhook", "auth", errors.New("invalid token")))
		}

		if normalizedExpected != "" {
			if payload == nil {
				logger.WarnContext(c.Context(), "pubsubauth: empty oidc token payload")
				return httputil.WriteProviderError(c, domain.NewAuthenticationError("webhook", "auth", errors.New("invalid token")))
			}
			emailVerified, _ := payload.Claims["email_verified"].(bool)
			email, _ := payload.Claims["email"].(string)
			if !emailVerified || !strings.EqualFold(strings.TrimSpace(email), normalizedExpected) {
				logger.WarnContext(c.Context(), "pubsubauth: oidc token email mismatch or unverified")
				return httputil.WriteProviderError(c, domain.NewAuthenticationError("webhook", "auth", errors.New("invalid token")))
			}
		}

		return c.Next()
	}
}
