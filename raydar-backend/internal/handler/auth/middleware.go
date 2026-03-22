package auth

import (
	"errors"
	"net/http"
	"strings"

	"github.com/gofiber/fiber/v2"

	"github.com/shobi/raydar-backend/internal/httputil"
)

var errMissingAuth = errors.New("missing authorization header")
var errInvalidAuth = errors.New("invalid authorization header format")

// RequireAuth returns middleware that validates a Bearer token from the
// Authorization header. On success it stores the authenticated *domain.AuthUser
// in c.Locals("user") and the raw token string in c.Locals("token").
func (h *Handler) RequireAuth() fiber.Handler {
	return func(c *fiber.Ctx) error {
		token, err := extractBearerToken(c)
		if err != nil {
			return httputil.NoCacheJSON(c, http.StatusUnauthorized, httputil.ErrorResponse{
				Error: httputil.ErrorBody{
					Code:    "AUTHENTICATION_ERROR",
					Message: err.Error(),
				},
			})
		}

		user, provErr := h.service.ValidateToken(c.Context(), token)
		if provErr != nil {
			status, body := httputil.MapProviderError(provErr)
			return httputil.NoCacheJSON(c, status, body)
		}

		c.Locals("user", user)
		c.Locals("token", token)
		return c.Next()
	}
}

// RequireScope returns middleware that validates a scoped Bearer token.
// On success it stores the authenticated *domain.AuthUser in c.Locals("user")
// and the raw token string in c.Locals("token").
func (h *Handler) RequireScope(scope string) fiber.Handler {
	return func(c *fiber.Ctx) error {
		token, err := extractBearerToken(c)
		if err != nil {
			return httputil.NoCacheJSON(c, http.StatusUnauthorized, httputil.ErrorResponse{
				Error: httputil.ErrorBody{
					Code:    "AUTHENTICATION_ERROR",
					Message: err.Error(),
				},
			})
		}

		user, provErr := h.service.ValidateScopedToken(c.Context(), token, scope)
		if provErr != nil {
			status, body := httputil.MapProviderError(provErr)
			return httputil.NoCacheJSON(c, status, body)
		}

		c.Locals("user", user)
		c.Locals("token", token)
		return c.Next()
	}
}

func extractBearerToken(c *fiber.Ctx) (string, error) {
	header := c.Get("Authorization")
	if header == "" {
		return "", errMissingAuth
	}

	parts := strings.SplitN(header, " ", 2)
	if len(parts) != 2 || !strings.EqualFold(parts[0], "Bearer") || parts[1] == "" {
		return "", errInvalidAuth
	}

	return parts[1], nil
}
