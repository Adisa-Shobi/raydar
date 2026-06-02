package server

import (
	"github.com/gofiber/fiber/v2"

	"github.com/shobi/raydar-backend/internal/core/featureflags"
	"github.com/shobi/raydar-backend/internal/domain"
)

// featureGate returns 404 (not 403) when the flag is off, so a disabled feature
// is indistinguishable from one that doesn't exist. Must sit behind auth so the
// user is in c.Locals("user").
func featureGate(ff featureflags.FeatureFlags, flag featureflags.Flag, userIDSecret string) fiber.Handler {
	return func(c *fiber.Ctx) error {
		var ec featureflags.EvalContext
		if u, ok := c.Locals("user").(*domain.AuthUser); ok {
			ec.UserHash = featureflags.HashUserID(u.ID, userIDSecret)
		}
		if !ff.IsEnabled(c.Context(), flag, ec) {
			return fiber.NewError(fiber.StatusNotFound)
		}
		return c.Next()
	}
}
