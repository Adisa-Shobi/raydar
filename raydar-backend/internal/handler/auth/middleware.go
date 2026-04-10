package auth

import (
	"errors"
	"net/http"
	"strings"

	"github.com/gofiber/fiber/v2"

	"github.com/shobi/raydar-backend/internal/domain"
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

// RequireAuthOrScope returns middleware that accepts either a regular (unscoped)
// token or a scoped token matching the given scope. Useful for endpoints that
// are shared between regular users and admin callers.
func (h *Handler) RequireAuthOrScope(scope string) fiber.Handler {
	return func(c *fiber.Ctx) error {
		rawToken, err := extractBearerToken(c)
		if err != nil {
			return httputil.NoCacheJSON(c, http.StatusUnauthorized, httputil.ErrorResponse{
				Error: httputil.ErrorBody{
					Code:    "AUTHENTICATION_ERROR",
					Message: err.Error(),
				},
			})
		}

		user, provErr := h.service.ValidateToken(c.Context(), rawToken)
		if provErr == nil {
			c.Locals("user", user)
			c.Locals("token", rawToken)
			return c.Next()
		}
		// Only fall through to scoped validation when the token was rejected
		// specifically because it carries a scope (ErrAuthorization). Any other
		// failure (expired, revoked, bad signature) is returned immediately.
		if provErr.Kind != domain.ErrAuthorization {
			status, body := httputil.MapProviderError(provErr)
			return httputil.NoCacheJSON(c, status, body)
		}

		user, provErr = h.service.ValidateScopedToken(c.Context(), rawToken, scope)
		if provErr != nil {
			status, body := httputil.MapProviderError(provErr)
			return httputil.NoCacheJSON(c, status, body)
		}

		c.Locals("user", user)
		c.Locals("token", rawToken)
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
