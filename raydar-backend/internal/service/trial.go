package service

import (
	"context"
	"time"

	"github.com/shobi/raydar-backend/internal/domain"
	"github.com/shobi/raydar-backend/internal/repository/plusentitlement"
)

// StartTrial grants the user a lifetime-once app-managed Plus trial (#201) and
// returns their resolved state, so the response shape matches GET /entitlements.
// Idempotent: a repeat call returns the existing state unchanged. Expiry is
// computed on the server UTC clock — never client-supplied — per the #201 risk note.
func (s *BillingService) StartTrial(ctx context.Context, userID string) (domain.EntitlementState, error) {
	now := time.Now().UTC()
	dur := s.plusCfg.TrialDuration
	if dur <= 0 {
		dur = 7 * 24 * time.Hour // defensive clamp; matches the 7d default
	}

	err := s.writeAsUser(ctx, userID, func(ctx context.Context) error {
		// A user who already has active paid Plus has nothing to trial — don't
		// burn their lifetime trial. CreateTrial's ON CONFLICT covers the trial
		// row; this guards the orthogonal paid case.
		rows, err := s.entRepo.GetByUser(ctx, userID)
		if err != nil {
			return err
		}
		for _, r := range rows {
			if r.Source == domain.EntitlementSourcePaid && r.IsActive(now) {
				return nil // active paid: skip trial creation
			}
		}
		_, err = s.entRepo.CreateTrial(ctx, plusentitlement.TrialParams{
			UserID:      userID,
			PeriodStart: now,
			PeriodEnd:   now.Add(dur),
			Environment: s.cfg.ExpectedEnvironment,
		})
		return err
	})
	if err != nil {
		return domain.EntitlementState{}, err
	}
	// Re-resolve so the response reflects precedence: an existing paid row wins
	// even though we just touched the trial; otherwise this returns the new trial.
	return s.ResolveEntitlement(ctx, userID)
}

// ExpireTrials downgrades every active trial whose period_end has passed to
// 'expired_trial' and returns the count swept. Cross-user → admin RLS context.
func (s *BillingService) ExpireTrials(ctx context.Context) (int64, error) {
	now := time.Now().UTC()
	var n int64
	err := s.runAsAdminIfPool(ctx, func(ctx context.Context) error {
		var e error
		n, e = s.entRepo.ExpireTrials(ctx, now)
		return e
	})
	return n, err
}
