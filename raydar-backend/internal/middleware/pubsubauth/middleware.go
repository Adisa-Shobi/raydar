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
func New(audience string, logger *slog.Logger) (fiber.Handler, error) {
	if audience == "" {
		return nil, errors.New("pubsubauth: audience cannot be empty")
	}
	v, err := idtoken.NewValidator(context.Background())
	if err != nil {
		return nil, err
	}
	return NewWithValidator(audience, v, logger), nil
}

// NewWithValidator creates the middleware with an injected TokenValidator.
func NewWithValidator(audience string, validator TokenValidator, logger *slog.Logger) fiber.Handler {
	return func(c *fiber.Ctx) error {
		authHeader := c.Get("Authorization")
		if authHeader == "" || !strings.HasPrefix(strings.ToLower(authHeader), "bearer ") {
			logger.WarnContext(c.Context(), "pubsubauth: missing or invalid authorization header")
			return httputil.WriteProviderError(c, domain.NewAuthenticationError("webhook", "auth", errors.New("missing or invalid token")))
		}

		tokenStr := strings.TrimSpace(authHeader[7:])
		if _, err := validator.Validate(c.Context(), tokenStr, audience); err != nil {
			logger.WarnContext(c.Context(), "pubsubauth: invalid oidc token", "error", err)
			return httputil.WriteProviderError(c, domain.NewAuthenticationError("webhook", "auth", errors.New("invalid token")))
		}

		return c.Next()
	}
}
