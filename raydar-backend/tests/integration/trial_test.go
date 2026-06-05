//go:build integration

// App-managed trial (#201) integration tests: CreateTrial idempotency, the
// ExpireTrials off-by-one boundary and selectivity, the cross-user admin sweep,
// ExpireTrialForUser, and RLS isolation. Skipped unless DATABASE_URL is set:
//
//	go test -tags integration ./tests/integration/...
package integration_test

import (
	"context"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/shobi/raydar-backend/internal/domain"
	"github.com/shobi/raydar-backend/internal/middleware/rls"
	"github.com/shobi/raydar-backend/internal/repository/plusentitlement"
)

func trialParams(userID string, end time.Time) plusentitlement.TrialParams {
	return plusentitlement.TrialParams{
		UserID: userID, PeriodStart: time.Now().UTC(), PeriodEnd: end,
		Environment: domain.EnvironmentProduction,
	}
}

func TestCreateTrial_Idempotency(t *testing.T) {
	pool := billingPool(t)
	repo := plusentitlement.NewPgRepository(pool)
	ctx := context.Background()
	uid := seedUser(t, pool, "trial-idem-"+time.Now().Format("150405.000000")+"@x.io").String()
	end := time.Now().UTC().Add(168 * time.Hour)

	var first, second bool
	if err := rls.RunInTx(ctx, pool, uid, func(ctx context.Context) error {
		ins, err := repo.CreateTrial(ctx, trialParams(uid, end))
		first = ins
		return err
	}); err != nil {
		t.Fatalf("first CreateTrial: %v", err)
	}
	if err := rls.RunInTx(ctx, pool, uid, func(ctx context.Context) error {
		ins, err := repo.CreateTrial(ctx, trialParams(uid, end.Add(48*time.Hour)))
		second = ins
		return err
	}); err != nil {
		t.Fatalf("second CreateTrial: %v", err)
	}
	if !first || second {
		t.Fatalf("expected first=inserted, second=noop; got first=%v second=%v", first, second)
	}

	if err := rls.RunInTx(ctx, pool, uid, func(ctx context.Context) error {
		rows, err := repo.GetByUser(ctx, uid)
		if err != nil {
			return err
		}
		var trials int
		for _, r := range rows {
			if r.Source == domain.EntitlementSourceTrial {
				trials++
				if r.PeriodEnd == nil || !r.PeriodEnd.Equal(end) {
					t.Errorf("period_end should be unchanged by the 2nd call; got %v want %v", r.PeriodEnd, end)
				}
			}
		}
		if trials != 1 {
			t.Errorf("expected exactly one trial row, got %d", trials)
		}
		return nil
	}); err != nil {
		t.Fatalf("verify: %v", err)
	}
}

func TestExpireTrials_OffByOneBoundary(t *testing.T) {
	pool := billingPool(t)
	repo := plusentitlement.NewPgRepository(pool)
	ctx := context.Background()
	now := time.Now().UTC()

	atBoundary := seedUser(t, pool, "trial-edge-a-"+time.Now().Format("150405.000000")+"@x.io").String()
	justAfter := seedUser(t, pool, "trial-edge-b-"+time.Now().Format("150405.000000")+"@x.io").String()

	mustCreateTrial(t, pool, atBoundary, now)               // period_end == now
	mustCreateTrial(t, pool, justAfter, now.Add(time.Minute)) // period_end > now

	var n int64
	if err := rls.RunAsAdmin(ctx, pool, func(ctx context.Context) error {
		var e error
		n, e = repo.ExpireTrials(ctx, now)
		return e
	}); err != nil {
		t.Fatalf("ExpireTrials: %v", err)
	}
	if n < 1 {
		t.Fatalf("expected at least the boundary trial swept, got %d", n)
	}
	if statusOf(t, pool, atBoundary) != domain.EntitlementStatusExpiredTrial {
		t.Fatal("period_end == now must be swept (<= boundary)")
	}
	if statusOf(t, pool, justAfter) != domain.EntitlementStatusActive {
		t.Fatal("period_end just after now must NOT be swept")
	}
}

func TestExpireTrials_Selectivity(t *testing.T) {
	pool := billingPool(t)
	repo := plusentitlement.NewPgRepository(pool)
	ctx := context.Background()
	now := time.Now().UTC()

	// A user with a future active trial + an already-paid row: nothing to sweep.
	keep := seedUser(t, pool, "trial-keep-"+time.Now().Format("150405.000000")+"@x.io").String()
	mustCreateTrial(t, pool, keep, now.Add(72*time.Hour))
	if err := rls.RunInTx(ctx, pool, keep, func(ctx context.Context) error {
		_, err := repo.Upsert(ctx, paidParams(keep, 1, "US", domain.EntitlementStatusActive))
		return err
	}); err != nil {
		t.Fatalf("seed paid: %v", err)
	}

	if err := rls.RunAsAdmin(ctx, pool, func(ctx context.Context) error {
		_, err := repo.ExpireTrials(ctx, now)
		return err
	}); err != nil {
		t.Fatalf("ExpireTrials: %v", err)
	}
	if statusOf(t, pool, keep) != domain.EntitlementStatusActive {
		t.Fatal("a future active trial must not be swept")
	}
}

func TestExpireTrials_AdminCrossUser(t *testing.T) {
	pool := billingPool(t)
	repo := plusentitlement.NewPgRepository(pool)
	ctx := context.Background()
	past := time.Now().UTC().Add(-time.Hour)

	u1 := seedUser(t, pool, "trial-x1-"+time.Now().Format("150405.000000")+"@x.io").String()
	u2 := seedUser(t, pool, "trial-x2-"+time.Now().Format("150405.000000")+"@x.io").String()
	mustCreateTrial(t, pool, u1, past)
	mustCreateTrial(t, pool, u2, past)

	if err := rls.RunAsAdmin(ctx, pool, func(ctx context.Context) error {
		n, err := repo.ExpireTrials(ctx, time.Now().UTC())
		if err != nil {
			return err
		}
		if n < 2 {
			t.Errorf("admin sweep should cover both users, got %d", n)
		}
		return nil
	}); err != nil {
		t.Fatalf("ExpireTrials: %v", err)
	}
	if statusOf(t, pool, u1) != domain.EntitlementStatusExpiredTrial || statusOf(t, pool, u2) != domain.EntitlementStatusExpiredTrial {
		t.Fatal("both users' lapsed trials must be expired by the admin sweep")
	}
}

func TestExpireTrialForUser(t *testing.T) {
	pool := billingPool(t)
	repo := plusentitlement.NewPgRepository(pool)
	ctx := context.Background()
	uid := seedUser(t, pool, "trial-conv-"+time.Now().Format("150405.000000")+"@x.io").String()
	mustCreateTrial(t, pool, uid, time.Now().UTC().Add(72*time.Hour))

	// In production this runs inside syncUser's writeAsUser(userID) tx, i.e. the
	// owning user's RLS context — mirror that here.
	for i := 0; i < 2; i++ { // idempotent
		if err := rls.RunInTx(ctx, pool, uid, func(ctx context.Context) error {
			return repo.ExpireTrialForUser(ctx, uid)
		}); err != nil {
			t.Fatalf("ExpireTrialForUser: %v", err)
		}
	}
	if statusOf(t, pool, uid) != domain.EntitlementStatusExpiredTrial {
		t.Fatal("ExpireTrialForUser must consume the active trial")
	}
}

func TestCreateTrial_RLSIsolation(t *testing.T) {
	pool := billingPool(t)
	repo := plusentitlement.NewPgRepository(pool)
	ctx := context.Background()
	a := seedUser(t, pool, "trial-rls-a-"+time.Now().Format("150405.000000")+"@x.io").String()
	b := seedUser(t, pool, "trial-rls-b-"+time.Now().Format("150405.000000")+"@x.io").String()
	mustCreateTrial(t, pool, a, time.Now().UTC().Add(72*time.Hour))

	// User B cannot see user A's trial.
	if err := rls.RunInTx(ctx, pool, b, func(ctx context.Context) error {
		rows, err := repo.GetByUser(ctx, a)
		if err != nil {
			return err
		}
		if len(rows) != 0 {
			t.Errorf("RLS must hide user A's trial from user B; saw %d rows", len(rows))
		}
		return nil
	}); err != nil {
		t.Fatalf("cross-user read: %v", err)
	}

	// User A cannot create a trial for user B (WITH CHECK pins user_id to current).
	err := rls.RunInTx(ctx, pool, a, func(ctx context.Context) error {
		_, e := repo.CreateTrial(ctx, trialParams(b, time.Now().UTC().Add(72*time.Hour)))
		return e
	})
	if err == nil {
		t.Fatal("creating a trial for another user must be rejected by RLS WITH CHECK")
	}
}

// --- helpers ---

func mustCreateTrial(t *testing.T, pool *pgxpool.Pool, userID string, end time.Time) {
	t.Helper()
	if err := rls.RunInTx(context.Background(), pool, userID, func(ctx context.Context) error {
		_, e := plusentitlement.NewPgRepository(pool).CreateTrial(ctx, trialParams(userID, end))
		return e
	}); err != nil {
		t.Fatalf("seed trial: %v", err)
	}
}

func statusOf(t *testing.T, pool *pgxpool.Pool, userID string) string {
	t.Helper()
	var status string
	if err := rls.RunAsAdmin(context.Background(), pool, func(ctx context.Context) error {
		rows, err := plusentitlement.NewPgRepository(pool).GetByUser(ctx, userID)
		if err != nil {
			return err
		}
		for _, r := range rows {
			if r.Source == domain.EntitlementSourceTrial {
				status = r.Status
			}
		}
		return nil
	}); err != nil {
		t.Fatalf("statusOf: %v", err)
	}
	return status
}
