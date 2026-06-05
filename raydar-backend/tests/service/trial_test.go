package service_test

import (
	"context"
	"errors"
	"log/slog"
	"testing"
	"time"

	"github.com/shobi/raydar-backend/internal/core/config"
	"github.com/shobi/raydar-backend/internal/domain"
	"github.com/shobi/raydar-backend/internal/service"
)

// ============================================================
// StartTrial (#201)
// ============================================================

func TestStartTrial_CreatesActiveTrial(t *testing.T) {
	ent := newFakeEntRepo()
	svc := newBillingSvc(ent, newFakeEventRepo(), nil, nil, nil)

	before := time.Now().UTC()
	st, err := svc.StartTrial(context.Background(), knownUUID)
	if err != nil {
		t.Fatal(err)
	}
	if !st.HasPlus || st.Source != domain.EntitlementSourceTrial || !st.InTrial {
		t.Fatalf("expected active trial state; got %+v", st)
	}
	if st.ExpiresAt == nil {
		t.Fatal("expected ExpiresAt to be set")
	}
	wantMin := before.Add(testTrialDuration)
	if st.ExpiresAt.Before(wantMin) || st.ExpiresAt.After(time.Now().UTC().Add(testTrialDuration)) {
		t.Fatalf("ExpiresAt %v not within ~now+%v", st.ExpiresAt, testTrialDuration)
	}
	if st.TrialEndsAt == nil || !st.TrialEndsAt.Equal(*st.ExpiresAt) {
		t.Fatalf("TrialEndsAt should equal the active trial's end; got %v", st.TrialEndsAt)
	}
}

func TestStartTrial_Idempotent(t *testing.T) {
	ent := newFakeEntRepo()
	svc := newBillingSvc(ent, newFakeEventRepo(), nil, nil, nil)

	first, err := svc.StartTrial(context.Background(), knownUUID)
	if err != nil {
		t.Fatal(err)
	}
	second, err := svc.StartTrial(context.Background(), knownUUID)
	if err != nil {
		t.Fatal(err)
	}
	if len(ent.rows[knownUUID]) != 1 {
		t.Fatalf("expected exactly one entitlement row, got %d", len(ent.rows[knownUUID]))
	}
	if !first.ExpiresAt.Equal(*second.ExpiresAt) {
		t.Fatalf("repeat StartTrial must not change period_end: %v vs %v", first.ExpiresAt, second.ExpiresAt)
	}
}

func TestStartTrial_SkipsWhenActivePaid(t *testing.T) {
	// A2 guard: a paying user must not burn their lifetime trial.
	ent := newFakeEntRepo()
	future := time.Now().UTC().Add(720 * time.Hour)
	ent.rows[knownUUID] = map[string]domain.PlusEntitlement{
		domain.EntitlementSourcePaid: {
			UserID: knownUUID, Source: domain.EntitlementSourcePaid, Status: domain.EntitlementStatusActive,
			PeriodEnd: &future, Environment: domain.EnvironmentProduction,
		},
	}
	svc := newBillingSvc(ent, newFakeEventRepo(), nil, nil, nil)

	st, err := svc.StartTrial(context.Background(), knownUUID)
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := ent.get(knownUUID, domain.EntitlementSourceTrial); ok {
		t.Fatal("active paid user must not get a trial row created")
	}
	if st.Source != domain.EntitlementSourcePaid {
		t.Fatalf("expected resolved state to be paid; got %q", st.Source)
	}
}

func TestStartTrial_ExpiredTrialNotRecreated(t *testing.T) {
	ent := newFakeEntRepo()
	past := time.Now().UTC().Add(-time.Hour)
	ent.rows[knownUUID] = map[string]domain.PlusEntitlement{
		domain.EntitlementSourceTrial: {
			UserID: knownUUID, Source: domain.EntitlementSourceTrial, Status: domain.EntitlementStatusExpiredTrial,
			PeriodEnd: &past, Environment: domain.EnvironmentProduction,
		},
	}
	svc := newBillingSvc(ent, newFakeEventRepo(), nil, nil, nil)

	st, err := svc.StartTrial(context.Background(), knownUUID)
	if err != nil {
		t.Fatal(err)
	}
	got, _ := ent.get(knownUUID, domain.EntitlementSourceTrial)
	if got.Status != domain.EntitlementStatusExpiredTrial {
		t.Fatalf("a consumed trial must not be revived; got %q", got.Status)
	}
	if st.HasPlus {
		t.Fatal("expired trial resolves to free")
	}
	if st.TrialEndsAt == nil {
		t.Fatal("TrialEndsAt should still report the prior trial so the client knows it was used")
	}
}

func TestStartTrial_DefaultDurationClamp(t *testing.T) {
	ent := newFakeEntRepo()
	// PlusConfig zero value -> TrialDuration 0 -> service clamps to 7 days.
	svc := service.NewBillingService(ent, newFakeEventRepo(), fakeUserFinder{}, fakeRCClient{}, billingCfg(), zeroPlusCfg(), nil, slog.New(slog.DiscardHandler))

	before := time.Now().UTC()
	st, err := svc.StartTrial(context.Background(), knownUUID)
	if err != nil {
		t.Fatal(err)
	}
	if st.ExpiresAt == nil || st.ExpiresAt.Before(before.Add(7*24*time.Hour-time.Minute)) {
		t.Fatalf("zero TrialDuration must clamp to ~7d; got %v", st.ExpiresAt)
	}
}

func TestStartTrial_RepoErrorPropagates(t *testing.T) {
	ent := newFakeEntRepo()
	ent.createTrialErr = errors.New("db down")
	svc := newBillingSvc(ent, newFakeEventRepo(), nil, nil, nil)
	if _, err := svc.StartTrial(context.Background(), knownUUID); err == nil {
		t.Fatal("expected CreateTrial error to propagate")
	}
}

// ============================================================
// ExpireTrials sweep
// ============================================================

func TestExpireTrials_FlipsOnlyExpiredActive(t *testing.T) {
	ent := newFakeEntRepo()
	now := time.Now().UTC()
	past := now.Add(-time.Hour)
	future := now.Add(time.Hour)
	// user1: lapsed active trial -> should flip
	ent.rows[knownUUID] = map[string]domain.PlusEntitlement{
		domain.EntitlementSourceTrial: {UserID: knownUUID, Source: "trial", Status: "active", PeriodEnd: &past, Environment: "PRODUCTION"},
	}
	// user2: future active trial -> untouched
	ent.rows[knownUUID2] = map[string]domain.PlusEntitlement{
		domain.EntitlementSourceTrial: {UserID: knownUUID2, Source: "trial", Status: "active", PeriodEnd: &future, Environment: "PRODUCTION"},
	}
	svc := newBillingSvc(ent, newFakeEventRepo(), nil, nil, nil)

	n, err := svc.ExpireTrials(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if n != 1 {
		t.Fatalf("expected exactly 1 trial swept, got %d", n)
	}
	if got, _ := ent.get(knownUUID, domain.EntitlementSourceTrial); got.Status != domain.EntitlementStatusExpiredTrial {
		t.Fatalf("lapsed trial should be expired_trial; got %q", got.Status)
	}
	if got, _ := ent.get(knownUUID2, domain.EntitlementSourceTrial); got.Status != domain.EntitlementStatusActive {
		t.Fatalf("future trial must stay active; got %q", got.Status)
	}
}

func TestExpireTrials_RepoErrorPropagates(t *testing.T) {
	ent := newFakeEntRepo()
	ent.expireErr = errors.New("db down")
	svc := newBillingSvc(ent, newFakeEventRepo(), nil, nil, nil)
	if _, err := svc.ExpireTrials(context.Background()); err == nil {
		t.Fatal("expected ExpireTrials error to propagate")
	}
}

// ============================================================
// A1 — paid conversion consumes the trial
// ============================================================

func TestProcessEvent_PaidConversionConsumesTrial(t *testing.T) {
	ent, ev := newFakeEntRepo(), newFakeEventRepo()
	future := time.Now().UTC().Add(720 * time.Hour)
	// Active trial in flight.
	ent.rows[knownUUID] = map[string]domain.PlusEntitlement{
		domain.EntitlementSourceTrial: {
			UserID: knownUUID, Source: "trial", Status: "active", PeriodEnd: &future, Environment: "PRODUCTION",
		},
	}
	svc := newBillingSvc(ent, ev, map[string]bool{knownUUID: true}, activeSubscriber(future, nil), nil)

	if err := processOne(svc, "evt-conv", "INITIAL_PURCHASE", knownUUID, "PRODUCTION", 100, "US"); err != nil {
		t.Fatalf("unexpected err: %v", err)
	}
	paid, ok := ent.get(knownUUID, domain.EntitlementSourcePaid)
	if !ok || paid.Status != domain.EntitlementStatusActive {
		t.Fatalf("expected active paid entitlement; got %+v", paid)
	}
	trial, _ := ent.get(knownUUID, domain.EntitlementSourceTrial)
	if trial.Status != domain.EntitlementStatusExpiredTrial {
		t.Fatalf("conversion must consume the trial; got %q", trial.Status)
	}
	st, _ := svc.ResolveEntitlement(context.Background(), knownUUID)
	if st.Source != domain.EntitlementSourcePaid {
		t.Fatalf("resolved state should be paid; got %q", st.Source)
	}
}

func TestProcessEvent_RefundAfterConversion_NoLingeringTrial(t *testing.T) {
	// trial -> convert to paid (trial consumed) -> refund. Must resolve to free,
	// NOT fall back to the (now consumed) trial.
	ent, ev := newFakeEntRepo(), newFakeEventRepo()
	future := time.Now().UTC().Add(720 * time.Hour)
	ent.rows[knownUUID] = map[string]domain.PlusEntitlement{
		domain.EntitlementSourceTrial: {
			UserID: knownUUID, Source: "trial", Status: "active", PeriodEnd: &future, Environment: "PRODUCTION",
		},
	}
	svc := newBillingSvc(ent, ev, map[string]bool{knownUUID: true}, activeSubscriber(future, nil), nil)
	if err := processOne(svc, "evt-conv", "INITIAL_PURCHASE", knownUUID, "PRODUCTION", 100, "US"); err != nil {
		t.Fatal(err)
	}

	refundedSub := &domain.RCSubscriber{
		Entitlements: map[string]domain.RCEntitlement{},
		Subscriptions: map[string]domain.RCSubscription{
			"rc_monthly": {RefundedAt: ptrTime(time.Now().UTC()), Store: "APP_STORE"},
		},
	}
	svc2 := newBillingSvc(ent, ev, map[string]bool{knownUUID: true}, refundedSub, nil)
	if err := processOne(svc2, "evt-refund", "CANCELLATION", knownUUID, "PRODUCTION", 200, "US"); err != nil {
		t.Fatal(err)
	}
	st, _ := svc2.ResolveEntitlement(context.Background(), knownUUID)
	if st.HasPlus {
		t.Fatalf("refund after conversion must resolve to free (trial consumed); got %+v", st)
	}
}

func TestProcessEvent_StaleConversionDoesNotConsumeTrial(t *testing.T) {
	// A newer paid event already advanced the row; a stale older paid event is a
	// monotonic no-op (Upsert returns nil) and must NOT consume the trial.
	ent, ev := newFakeEntRepo(), newFakeEventRepo()
	future := time.Now().UTC().Add(720 * time.Hour)
	ent.rows[knownUUID] = map[string]domain.PlusEntitlement{
		domain.EntitlementSourceTrial: {
			UserID: knownUUID, Source: "trial", Status: "active", PeriodEnd: &future, Environment: "PRODUCTION",
		},
		domain.EntitlementSourcePaid: {
			UserID: knownUUID, Source: "paid", Status: "active", PeriodEnd: &future,
			Environment: "PRODUCTION", LastEventTimestampMs: 300,
		},
	}
	// Seed: an active trial plus a fresher paid row at ts=300. The incoming
	// RENEWAL at ts=100 is a monotonic no-op, so the trial must survive.
	svc := newBillingSvc(ent, ev, map[string]bool{knownUUID: true}, activeSubscriber(future, nil), nil)
	if err := processOne(svc, "evt-stale", "RENEWAL", knownUUID, "PRODUCTION", 100, "US"); err != nil {
		t.Fatal(err)
	}
	trial, _ := ent.get(knownUUID, domain.EntitlementSourceTrial)
	if trial.Status != domain.EntitlementStatusActive {
		t.Fatalf("stale paid no-op must not consume the trial; got %q", trial.Status)
	}
}

// ============================================================
// ResolveEntitlement — TrialEndsAt fold-in (#202)
// ============================================================

func TestResolveEntitlement_TrialEndsAt_NeverTrialed(t *testing.T) {
	svc := newBillingSvc(newFakeEntRepo(), newFakeEventRepo(), nil, nil, nil)
	st, _ := svc.ResolveEntitlement(context.Background(), knownUUID)
	if st.TrialEndsAt != nil {
		t.Fatalf("never-trialed user must have nil TrialEndsAt; got %v", st.TrialEndsAt)
	}
}

func TestResolveEntitlement_TrialEndsAt_PaidWhoTrialed(t *testing.T) {
	ent := newFakeEntRepo()
	now := time.Now().UTC()
	trialEnd := now.Add(-time.Hour)
	paidEnd := now.Add(720 * time.Hour)
	ent.rows[knownUUID] = map[string]domain.PlusEntitlement{
		domain.EntitlementSourceTrial: {UserID: knownUUID, Source: "trial", Status: "expired_trial", PeriodEnd: &trialEnd, Environment: "PRODUCTION"},
		domain.EntitlementSourcePaid:  {UserID: knownUUID, Source: "paid", Status: "active", PeriodEnd: &paidEnd, Environment: "PRODUCTION"},
	}
	svc := newBillingSvc(ent, newFakeEventRepo(), nil, nil, nil)
	st, _ := svc.ResolveEntitlement(context.Background(), knownUUID)
	if st.Source != domain.EntitlementSourcePaid {
		t.Fatalf("expected paid; got %q", st.Source)
	}
	if st.TrialEndsAt == nil || !st.TrialEndsAt.Equal(trialEnd) {
		t.Fatalf("paid-who-trialed should report the prior trial end; got %v", st.TrialEndsAt)
	}
}

func zeroPlusCfg() config.PlusConfig { return config.PlusConfig{} }
