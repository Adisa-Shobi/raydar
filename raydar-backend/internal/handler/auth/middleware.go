package auth

import (
	"net/http"
	"strings"

	"github.com/gofiber/fiber/v2"

	"github.com/shobi/raydar-backend/internal/httputil"
)

// RequireAuth returns middleware that validates a Bearer token from the
// Authorization header. On success it stores the authenticated *domain.AuthUser
// in c.Locals("user") and the raw token string in c.Locals("token").
func (h *Handler) RequireAuth() fiber.Handler {
	return func(c *fiber.Ctx) error {
		header := c.Get("Authorization")
		if header == "" {
			return httputil.NoCacheJSON(c, http.StatusUnauthorized, httputil.ErrorResponse{
				Error: httputil.ErrorBody{
					Code:    "AUTHENTICATION_ERROR",
					Message: "missing authorization header",
				},
			})
		}

		parts := strings.SplitN(header, " ", 2)
		if len(parts) != 2 || !strings.EqualFold(parts[0], "Bearer") || parts[1] == "" {
			return httputil.NoCacheJSON(c, http.StatusUnauthorized, httputil.ErrorResponse{
				Error: httputil.ErrorBody{
					Code:    "AUTHENTICATION_ERROR",
					Message: "invalid authorization header format",
				},
			})
		}

		token := parts[1]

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
