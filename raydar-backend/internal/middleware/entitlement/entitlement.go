// Package entitlement provides Fiber middleware for gating Plus (premium) features.
//
// Fully-gated endpoint (auth + availability + entitlement):
//
//	plusFeatureGates(deps.FeatureFlags, deps.Config.FeatureFlags.UserIDSecret, billingSvc, deps.Logger, entitlement.PlusInsights)
//
// Metered endpoint (serves both tiers):
//
//	entitlement.Load(billingSvc, logger)  // non-blocking; handler reads HasPlus(c)
package entitlement

import (
	"context"
	"log/slog"

	"github.com/gofiber/fiber/v2"

	"github.com/shobi/raydar-backend/internal/core/featureflags"
	"github.com/shobi/raydar-backend/internal/domain"
	"github.com/shobi/raydar-backend/internal/httputil"
)

// Resolver is the server-truth Plus entitlement check. *service.BillingService satisfies it.
type Resolver interface {
	ResolveEntitlement(ctx context.Context, userID string) (domain.EntitlementState, error)
}

// PlusFeature pairs a feature flag with its 402 wire name so they can't drift apart.
type PlusFeature struct {
	Flag featureflags.Flag
	Name string // details.feature in 402 body; mobile uses this to pick paywall context
}

// Plus feature registry. One entry per gateable Plus feature; add here as features land.
var (
	PlusAi               = PlusFeature{Flag: featureflags.FlagPlusFeatureAi, Name: "ai"}
	PlusRecurring        = PlusFeature{Flag: featureflags.FlagPlusFeatureRecurring, Name: "recurring"}
	PlusInsights         = PlusFeature{Flag: featureflags.FlagPlusFeatureInsights, Name: "insights"}
	PlusCustomCategories = PlusFeature{Flag: featureflags.FlagPlusFeatureCustomCategories, Name: "custom_categories"}
	PlusBudgetAlerts     = PlusFeature{Flag: featureflags.FlagPlusFeatureBudgetAlerts, Name: "budget_alerts"}
	PlusHousehold        = PlusFeature{Flag: featureflags.FlagPlusFeatureHousehold, Name: "household"}
	PlusNetWorth         = PlusFeature{Flag: featureflags.FlagPlusFeatureNetWorth, Name: "net_worth"}
	PlusTaxExport        = PlusFeature{Flag: featureflags.FlagPlusFeatureTaxExport, Name: "tax_export"}
)

const stateLocal = "plus.entitlement"

// stashed is written to c.Locals by RequirePlus and Load.
// Resolved:false means the resolver failed and state defaulted to free.
type stashed struct {
	State    domain.EntitlementState
	Resolved bool
}

// RequirePlus blocks free users with 402 PLUS_REQUIRED. Mount after RequireAuth.
// Resolver error returns 500 — never grants unverified Plus access.
func RequirePlus(r Resolver, feature PlusFeature, logger *slog.Logger) fiber.Handler {
	if logger == nil {
		logger = slog.New(slog.DiscardHandler)
	}
	return func(c *fiber.Ctx) error {
		user := c.Locals("user").(*domain.AuthUser)

		state, err := r.ResolveEntitlement(c.Context(), user.ID)
		if err != nil {
			logger.ErrorContext(c.Context(), "entitlement: resolver error in RequirePlus",
				"user_id", user.ID, "feature", feature.Name, "err", err)
			return httputil.WriteProviderError(c, domain.NewInternalError("entitlement", "require_plus", err))
		}

		if !state.HasPlus {
			logger.DebugContext(c.Context(), "entitlement: plus required, denying",
				"user_id", user.ID, "feature", feature.Name)
			return httputil.WriteProviderError(c, domain.NewPaymentRequiredError(
				"entitlement", "require_plus",
				"Raydar Plus required.",
				map[string]any{"feature": feature.Name},
			))
		}

		c.Locals(stateLocal, stashed{State: state, Resolved: true})
		return c.Next()
	}
}

// Load resolves and stashes entitlement without blocking. Mount after RequireAuth.
// Resolver errors default to free with Resolved:false so a billing blip never breaks
// free-tier endpoints.
func Load(r Resolver, logger *slog.Logger) fiber.Handler {
	if logger == nil {
		logger = slog.New(slog.DiscardHandler)
	}
	return func(c *fiber.Ctx) error {
		user := c.Locals("user").(*domain.AuthUser)

		state, err := r.ResolveEntitlement(c.Context(), user.ID)
		if err != nil {
			logger.ErrorContext(c.Context(), "entitlement: resolver error in Load, defaulting to free",
				"user_id", user.ID, "err", err)
			c.Locals(stateLocal, stashed{State: domain.FreeEntitlement(), Resolved: false})
			return c.Next()
		}

		c.Locals(stateLocal, stashed{State: state, Resolved: true})
		return c.Next()
	}
}

func read(c *fiber.Ctx) (stashed, bool) {
	s, ok := c.Locals(stateLocal).(stashed)
	return s, ok
}

// State returns the stashed EntitlementState. Second return is false if no gate ran.
func State(c *fiber.Ctx) (domain.EntitlementState, bool) {
	s, ok := read(c)
	if !ok {
		return domain.FreeEntitlement(), false
	}
	return s.State, true
}

// Resolved reports whether the resolver succeeded (false when no gate ran or Load failed).
func Resolved(c *fiber.Ctx) bool {
	s, ok := read(c)
	return ok && s.Resolved
}

// HasPlus returns false when no gate ran — fail-safe, never accidentally grants.
func HasPlus(c *fiber.Ctx) bool {
	s, ok := read(c)
	return ok && s.State.HasPlus
}
