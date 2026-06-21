// Package entitlement provides Fiber middleware for gating Plus (premium) features.
//
// Two axes compose to form the full gate:
//
//	featureGate(flag)   → 404 until the feature is launched   (availability, in server/)
//	RequirePlus(f)      → 402 PLUS_REQUIRED unless entitled   (entitlement, this package)
//
// Usage for a fully-gated endpoint (auth + availability + entitlement):
//
//	plusFeatureGates(deps, billingSvc, entitlement.PlusInsights)
//
// Usage for a metered endpoint (serves both free and Plus):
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

// Resolver is the server-truth Plus entitlement check.
// *service.BillingService satisfies this interface.
// Declared on the consumer side so this package has no dependency on service.
type Resolver interface {
	ResolveEntitlement(ctx context.Context, userID string) (domain.EntitlementState, error)
}

// PlusFeature pairs a feature-flag with the wire name that rides in the 402 body's
// details.feature field. Having a single value per feature prevents the flag and the
// client-facing string from drifting apart.
type PlusFeature struct {
	Flag featureflags.Flag
	Name string // details.feature in the 402 response; used by mobile to pick paywall context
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
// Resolved distinguishes a confirmed read from a defaulted-on-error result so
// handlers can distinguish "confirmed free" from "resolver failed → assumed free".
type stashed struct {
	State    domain.EntitlementState
	Resolved bool
}

// RequirePlus returns a Fiber middleware that blocks free users with 402 PLUS_REQUIRED.
// Must be mounted after RequireAuth (reads c.Locals("user")).
//
//   - Free user: 402 with body {"error":{"code":"PLUS_REQUIRED","message":"...","details":{"feature":"<name>"}}}
//   - Plus user: calls c.Next() and stashes {State, Resolved:true} for downstream handlers.
//   - Resolver error: 500; the request neither grants nor reveals Plus access.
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

// Load resolves and stashes the entitlement WITHOUT blocking. Intended for endpoints
// that serve both free and Plus users; handlers branch with HasPlus(c) or State(c).
//
// On resolver error: stashes {FreeEntitlement, Resolved:false} and continues so a
// transient billing read does not break free-tier-capable endpoints. The Resolved:false
// lets a handler log or meter the silent downgrade.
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

// read retrieves the stashed entitlement from c.Locals. Single source for all public helpers.
func read(c *fiber.Ctx) (stashed, bool) {
	s, ok := c.Locals(stateLocal).(stashed)
	return s, ok
}

// State returns the stashed EntitlementState and whether it was set.
// Returns false if no gate ran (RequirePlus or Load not in the chain).
func State(c *fiber.Ctx) (domain.EntitlementState, bool) {
	s, ok := read(c)
	if !ok {
		return domain.FreeEntitlement(), false
	}
	return s.State, true
}

// Resolved reports whether the stashed state came from a successful resolver read.
// Returns false when no gate ran OR the resolver failed under Load.
func Resolved(c *fiber.Ctx) bool {
	s, ok := read(c)
	return ok && s.Resolved
}

// HasPlus is the convenience helper for in-handler branching.
// Returns false when no gate ran (fail-safe: denies, never accidentally grants).
func HasPlus(c *fiber.Ctx) bool {
	s, ok := read(c)
	return ok && s.State.HasPlus
}
