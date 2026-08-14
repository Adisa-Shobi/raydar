package access

import (
	"context"
	"log/slog"

	"golang.org/x/sync/singleflight"

	"github.com/shobi/raydar-backend/internal/core/featureflags"
	"github.com/shobi/raydar-backend/internal/domain"
)

// Resolver provides the EntitlementState for a given user.
type Resolver interface {
	ResolveEntitlement(ctx context.Context, userID string) (domain.EntitlementState, error)
}

// AccessGate provides a centralized authority for backend services and background
// workers to check feature availability and billing entitlements simultaneously.
type AccessGate struct {
	ff           featureflags.FeatureFlags
	userIDSecret string
	resolver     Resolver
	logger       *slog.Logger
	sf           singleflight.Group
}

func NewAccessGate(ff featureflags.FeatureFlags, secret string, resolver Resolver, logger *slog.Logger) *AccessGate {
	if logger == nil {
		logger = slog.New(slog.DiscardHandler)
	}
	return &AccessGate{
		ff:           ff,
		userIDSecret: secret,
		resolver:     resolver,
		logger:       logger,
	}
}

// Evaluator evaluates feature access for a specific user, caching the
// entitlement resolution to prevent N+1 database queries.
type Evaluator struct {
	gate   *AccessGate
	ctx    context.Context
	userID string

	// Cached entitlement state
	state *domain.EntitlementState
}

// UserID returns the user ID this evaluator is scoped to.
func (e *Evaluator) UserID() string {
	return e.userID
}

// EvaluateForUser creates a new Evaluator scoped to a specific user and context.
func (g *AccessGate) EvaluateForUser(ctx context.Context, userID string) *Evaluator {
	return &Evaluator{
		gate:   g,
		ctx:    ctx,
		userID: userID,
	}
}

// CanAccess checks if the user is permitted to use a specific feature.
func (e *Evaluator) CanAccess(feature Feature) bool {
	// 1. Availability check (Dark Launch)
	if e.gate.ff != nil {
		ec := featureflags.EvalContext{
			UserHash: featureflags.HashUserID(e.userID, e.gate.userIDSecret),
		}
		if !e.gate.ff.IsEnabled(e.ctx, feature.Flag, ec) {
			// Feature is turned off globally (dark). No one gets access.
			return false
		}
	}

	// 2. Entitlement check (Paywall). Fail-closed on a resolver error: deny is
	// the safe default for a paywalled feature.
	hasPlus, err := e.HasPlusOrErr()
	if err != nil {
		e.gate.logger.WarnContext(e.ctx, "AccessGate: failed to resolve entitlement", "error", err, "user_id", e.userID, "feature", feature.Name)
		return false
	}
	return hasPlus
}

// CanAccess is a convenience method for single checks. For loops, prefer EvaluateForUser.
func (g *AccessGate) CanAccess(ctx context.Context, userID string, feature Feature) bool {
	return g.EvaluateForUser(ctx, userID).CanAccess(feature)
}

// Raw flag read, no entitlement lookup. For enforcement toggles (off = allow all).
func (e *Evaluator) FlagEnabled(flag featureflags.Flag) bool {
	if e.gate.ff == nil {
		return flag.Default
	}
	ec := featureflags.EvalContext{UserHash: featureflags.HashUserID(e.userID, e.gate.userIDSecret)}
	return e.gate.ff.IsEnabled(e.ctx, flag, ec)
}

// Like CanAccess but surfaces resolver errors instead of collapsing to false.
func (e *Evaluator) HasPlusOrErr() (bool, error) {
	if e.gate.resolver == nil {
		return true, nil // billing not configured in this environment
	}
	if e.state == nil {
		res, err, _ := e.gate.sf.Do(e.userID, func() (interface{}, error) {
			return e.gate.resolver.ResolveEntitlement(context.WithoutCancel(e.ctx), e.userID)
		})
		if err != nil {
			return false, err
		}
		ent := res.(domain.EntitlementState)
		e.state = &ent
	}
	return e.state.HasPlus, nil
}
