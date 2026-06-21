package server

import (
	"log/slog"

	"github.com/gofiber/fiber/v2"

	"github.com/shobi/raydar-backend/internal/core/featureflags"
	"github.com/shobi/raydar-backend/internal/domain"
	"github.com/shobi/raydar-backend/internal/middleware/entitlement"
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

// plusFeatureGates returns the two-axis Plus gate chain for a feature endpoint.
// Mount after RequireAuth:
//
//	gates := plusFeatureGates(deps.FeatureFlags, deps.Config.FeatureFlags.UserIDSecret, billingSvc, deps.Logger, entitlement.PlusInsights)
//	api.Get("/insights", append([]fiber.Handler{authH.RequireAuth()}, gates...)...)
//
// Axis 1 — featureGate: 404 while the feature flag is off (availability).
// Axis 2 — RequirePlus: 402 PLUS_REQUIRED unless the user has Plus (entitlement).
// The ordering is intentional: a free user never sees a 402 for an unlaunched feature.
func plusFeatureGates(ff featureflags.FeatureFlags, userIDSecret string, resolver entitlement.Resolver, logger *slog.Logger, feature entitlement.PlusFeature) []fiber.Handler {
	return []fiber.Handler{
		featureGate(ff, feature.Flag, userIDSecret),
		entitlement.RequirePlus(resolver, feature, logger),
	}
}
