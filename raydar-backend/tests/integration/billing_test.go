//go:build integration

// Billing tables (#198) integration tests: idempotency, the monotonic write
// guard, region-snapshot immutability, RLS isolation, and the table-as-queue
// claim. Skipped unless DATABASE_URL is set; run via:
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
	"github.com/shobi/raydar-backend/internal/repository/billingwebhookevent"
	"github.com/shobi/raydar-backend/internal/repository/plusentitlement"
)

func billingPool(t *testing.T) *pgxpool.Pool {
	t.Helper()
	pool, err := pgxpool.New(context.Background(), dbURL(t))
	if err != nil {
		t.Fatalf("pool: %v", err)
	}
	t.Cleanup(pool.Close)
	return pool
}

func paidParams(userID string, tsms int64, region, status string) plusentitlement.SyncParams {
	end := time.Now().Add(720 * time.Hour)
	return plusentitlement.SyncParams{
		UserID: userID, Source: domain.EntitlementSourcePaid, Status: status,
		PeriodEnd: &end, WillRenew: true, PurchaseRegion: region,
		Store: "APP_STORE", Environment: domain.EnvironmentProduction,
		RCProductID: "rc_monthly", RCEntitlementIdentifier: "plus",
		LastEventID: "evt", LastEventTimestampMs: tsms,
	}
}

// --- Webhook event idempotency (rc_event_id UNIQUE) ---

func TestBillingWebhookEvent_Idempotency(t *testing.T) {
	pool := billingPool(t)
	repo := billingwebhookevent.NewPgRepository(pool)
	ctx := context.Background()
	eventID := "evt-idem-" + time.Now().Format("150405.000000")

	p := billingwebhookevent.InsertParams{
		RCEventID: eventID, EventType: "RENEWAL", AppUserID: "u",
		Environment: "PRODUCTION", EventTimestampMs: 1, Payload: []byte(`{}`), AuthVerified: true,
	}

	var firstInserted, secondInserted bool
	if err := rls.RunAsAdmin(ctx, pool, func(ctx context.Context) error {
		ins, _, err := repo.InsertIfNew(ctx, p)
		firstInserted = ins
		return err
	}); err != nil {
		t.Fatalf("first insert: %v", err)
	}
	if err := rls.RunAsAdmin(ctx, pool, func(ctx context.Context) error {
		ins, status, err := repo.InsertIfNew(ctx, p)
		secondInserted = ins
		if status != billingwebhookevent.StatusReceived {
			t.Errorf("expected existing status 'received', got %q", status)
		}
		return err
	}); err != nil {
		t.Fatalf("second insert: %v", err)
	}
	if !firstInserted || secondInserted {
		t.Fatalf("expected first=inserted, second=duplicate; got first=%v second=%v", firstInserted, secondInserted)
	}
}

// --- Monotonic write guard + region immutability ---

func TestPlusEntitlement_MonotonicGuardAndRegionSnapshot(t *testing.T) {
	pool := billingPool(t)
	repo := plusentitlement.NewPgRepository(pool)
	ctx := context.Background()
	uid := seedUser(t, pool, "ent-monotonic-"+time.Now().Format("150405.000000")+"@x.io").String()

	// Newer event first: ts=200, region US, active.
	upsert(t, pool, repo, uid, paidParams(uid, 200, "US", domain.EntitlementStatusActive))

	// Stale older event: ts=100, region NG, cancelled — must be a no-op.
	var staleResult *domain.PlusEntitlement
	if err := rls.RunInTx(ctx, pool, uid, func(ctx context.Context) error {
		ent, err := repo.Upsert(ctx, paidParams(uid, 100, "NG", domain.EntitlementStatusCancelled))
		staleResult = ent
		return err
	}); err != nil {
		t.Fatalf("stale upsert: %v", err)
	}
	if staleResult != nil {
		t.Fatal("stale (older ts) upsert must be a no-op, returning nil")
	}

	// Now a genuinely newer event ts=300, region NG — region must stay US.
	upsert(t, pool, repo, uid, paidParams(uid, 300, "NG", domain.EntitlementStatusActive))

	rows := getByUser(t, pool, repo, uid)
	if len(rows) != 1 {
		t.Fatalf("expected 1 row, got %d", len(rows))
	}
	got := rows[0]
	if got.Status != domain.EntitlementStatusActive {
		t.Fatalf("stale cancel must not have applied; status=%q", got.Status)
	}
	if got.PurchaseRegion != "US" {
		t.Fatalf("purchase_region must be the immutable first snapshot 'US', got %q", got.PurchaseRegion)
	}
	if got.LastEventTimestampMs != 300 {
		t.Fatalf("expected last_event_timestamp_ms=300, got %d", got.LastEventTimestampMs)
	}
}

// --- RLS isolation ---

func TestPlusEntitlement_RLSIsolation(t *testing.T) {
	pool := billingPool(t)
	repo := plusentitlement.NewPgRepository(pool)
	ctx := context.Background()
	a := seedUser(t, pool, "ent-rls-a-"+time.Now().Format("150405.000000")+"@x.io").String()
	b := seedUser(t, pool, "ent-rls-b-"+time.Now().Format("150405.000000")+"@x.io").String()

	upsert(t, pool, repo, a, paidParams(a, 1, "US", domain.EntitlementStatusActive))
	upsert(t, pool, repo, b, paidParams(b, 1, "US", domain.EntitlementStatusActive))

	// Under A's context, A cannot see B's row.
	if err := rls.RunInTx(ctx, pool, a, func(ctx context.Context) error {
		rows, err := repo.GetByUser(ctx, b)
		if err != nil {
			return err
		}
		if len(rows) != 0 {
			t.Errorf("RLS breach: A read %d of B's entitlement rows", len(rows))
		}
		return nil
	}); err != nil {
		t.Fatalf("A reading B: %v", err)
	}

	// Under A's context, A cannot WRITE a row owned by B (WITH CHECK).
	err := rls.RunInTx(ctx, pool, a, func(ctx context.Context) error {
		_, e := repo.Upsert(ctx, paidParams(b, 99, "US", domain.EntitlementStatusActive))
		return e
	})
	if err == nil {
		t.Fatal("RLS WITH CHECK should reject writing a row for another user")
	}
}

// --- Audit table is admin-only ---

func TestBillingWebhookEvent_AdminOnly(t *testing.T) {
	pool := billingPool(t)
	repo := billingwebhookevent.NewPgRepository(pool)
	ctx := context.Background()
	uid := seedUser(t, pool, "bwe-rls-"+time.Now().Format("150405.000000")+"@x.io").String()

	// A user-scoped tx must NOT be able to write the audit table.
	err := rls.RunInTx(ctx, pool, uid, func(ctx context.Context) error {
		_, _, e := repo.InsertIfNew(ctx, billingwebhookevent.InsertParams{
			RCEventID: "evt-rls-" + time.Now().Format("150405.000000"), EventType: "TEST",
			Environment: "PRODUCTION", Payload: []byte(`{}`),
		})
		return e
	})
	if err == nil {
		t.Fatal("non-admin write to billing_webhook_events should be rejected by RLS")
	}
}

// --- Table-as-queue claim (FOR UPDATE SKIP LOCKED + lease) ---

func TestBillingWebhookEvent_ClaimLeases(t *testing.T) {
	pool := billingPool(t)
	repo := billingwebhookevent.NewPgRepository(pool)
	ctx := context.Background()
	stamp := time.Now().Format("150405.000000")

	for _, id := range []string{"claim-a-" + stamp, "claim-b-" + stamp} {
		insertEvent(t, pool, repo, id)
	}

	// First claim leases both.
	var first, second []billingwebhookevent.Event
	if err := rls.RunAsAdmin(ctx, pool, func(ctx context.Context) error {
		ev, err := repo.ClaimBatch(ctx, 10, 5*time.Minute)
		first = ev
		return err
	}); err != nil {
		t.Fatalf("first claim: %v", err)
	}
	if len(first) < 2 {
		t.Fatalf("expected to claim >= 2 events, got %d", len(first))
	}

	// Immediate second claim returns nothing — the rows are leased (processing
	// with a future next_retry_at).
	if err := rls.RunAsAdmin(ctx, pool, func(ctx context.Context) error {
		ev, err := repo.ClaimBatch(ctx, 10, 5*time.Minute)
		second = ev
		return err
	}); err != nil {
		t.Fatalf("second claim: %v", err)
	}
	for _, e := range second {
		if e.RCEventID == "claim-a-"+stamp || e.RCEventID == "claim-b-"+stamp {
			t.Fatalf("event %s was re-claimed while leased", e.RCEventID)
		}
	}
}

// --- helpers ---

func upsert(t *testing.T, pool *pgxpool.Pool, repo plusentitlement.Repository, uid string, p plusentitlement.SyncParams) {
	t.Helper()
	if err := rls.RunInTx(context.Background(), pool, uid, func(ctx context.Context) error {
		_, err := repo.Upsert(ctx, p)
		return err
	}); err != nil {
		t.Fatalf("upsert: %v", err)
	}
}

func getByUser(t *testing.T, pool *pgxpool.Pool, repo plusentitlement.Repository, uid string) []domain.PlusEntitlement {
	t.Helper()
	var rows []domain.PlusEntitlement
	if err := rls.RunInTx(context.Background(), pool, uid, func(ctx context.Context) error {
		r, err := repo.GetByUser(ctx, uid)
		rows = r
		return err
	}); err != nil {
		t.Fatalf("get by user: %v", err)
	}
	return rows
}

func insertEvent(t *testing.T, pool *pgxpool.Pool, repo billingwebhookevent.Repository, id string) {
	t.Helper()
	if err := rls.RunAsAdmin(context.Background(), pool, func(ctx context.Context) error {
		_, _, err := repo.InsertIfNew(ctx, billingwebhookevent.InsertParams{
			RCEventID: id, EventType: "RENEWAL", Environment: "PRODUCTION",
			EventTimestampMs: 1, Payload: []byte(`{}`), AuthVerified: true,
		})
		return err
	}); err != nil {
		t.Fatalf("insert event %s: %v", id, err)
	}
}
