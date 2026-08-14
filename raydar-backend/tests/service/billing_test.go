package service_test

import (
	"context"
	"errors"
	"log/slog"
	"strconv"
	"sync"
	"testing"
	"time"

	"github.com/shobi/raydar-backend/internal/core/config"
	"github.com/shobi/raydar-backend/internal/domain"
	"github.com/shobi/raydar-backend/internal/repository/billingwebhookevent"
	"github.com/shobi/raydar-backend/internal/repository/plusentitlement"
	"github.com/shobi/raydar-backend/internal/repository/user"
	"github.com/shobi/raydar-backend/internal/service"
)

// ============================================================
// Fakes (pool=nil so the RLS tx wrappers run fn directly).
// ============================================================

type fakeEntRepo struct {
	rows      map[string]map[string]domain.PlusEntitlement // userID -> source -> ent
	upsertErr error
}

func newFakeEntRepo() *fakeEntRepo {
	return &fakeEntRepo{rows: map[string]map[string]domain.PlusEntitlement{}}
}

func (f *fakeEntRepo) Upsert(_ context.Context, p plusentitlement.SyncParams) (*domain.PlusEntitlement, error) {
	if f.upsertErr != nil {
		return nil, f.upsertErr
	}
	if f.rows[p.UserID] == nil {
		f.rows[p.UserID] = map[string]domain.PlusEntitlement{}
	}
	existing, ok := f.rows[p.UserID][p.Source]
	if ok && (existing.LastEventTimestampMs > p.LastEventTimestampMs ||
		(existing.LastEventTimestampMs == p.LastEventTimestampMs && existing.LastEventID == p.LastEventID)) {
		return nil, nil // monotonic guard: stale or same-event no-op
	}
	region := p.PurchaseRegion
	if ok && existing.PurchaseRegion != "" {
		region = existing.PurchaseRegion // COALESCE — immutable snapshot
	}
	ent := domain.PlusEntitlement{
		UserID: p.UserID, Source: p.Source, Status: p.Status,
		PeriodStart: p.PeriodStart, PeriodEnd: p.PeriodEnd, WillRenew: p.WillRenew,
		PurchaseRegion: region, Store: p.Store, Environment: p.Environment,
		RCProductID: p.RCProductID, RCPeriodType: p.PeriodType, IsFamilyShare: p.IsFamilyShare,
		RefundedAt: p.RefundedAt, LastEventID: p.LastEventID,
		LastEventTimestampMs: p.LastEventTimestampMs,
	}
	f.rows[p.UserID][p.Source] = ent
	return &ent, nil
}

func (f *fakeEntRepo) GetByUser(_ context.Context, userID string) ([]domain.PlusEntitlement, error) {
	var out []domain.PlusEntitlement
	for _, e := range f.rows[userID] {
		out = append(out, e)
	}
	return out, nil
}

func (f *fakeEntRepo) Terminate(_ context.Context, userID string, eventTSms int64, status, lastEventID string, refundedAt *time.Time) error {
	for src, e := range f.rows[userID] {
		if e.Status == domain.EntitlementStatusExpired || e.Status == domain.EntitlementStatusRefunded {
			continue
		}
		if e.LastEventTimestampMs > eventTSms ||
			(e.LastEventTimestampMs == eventTSms && e.LastEventID == lastEventID) {
			continue
		}
		e.Status = status
		e.WillRenew = false
		e.LastEventID = lastEventID
		e.LastEventTimestampMs = eventTSms
		if refundedAt != nil {
			e.RefundedAt = refundedAt
		}
		f.rows[userID][src] = e
	}
	return nil
}

func (f *fakeEntRepo) GrantTrial(_ context.Context, userID, environment string, start, end time.Time) (bool, error) {
	if f.rows[userID] == nil {
		f.rows[userID] = map[string]domain.PlusEntitlement{}
	}
	if _, exists := f.rows[userID][domain.EntitlementSourceTrial]; exists {
		return false, nil // insert-once
	}
	f.rows[userID][domain.EntitlementSourceTrial] = domain.PlusEntitlement{
		UserID: userID, Source: domain.EntitlementSourceTrial, Status: domain.EntitlementStatusActive,
		PeriodStart: &start, PeriodEnd: &end, WillRenew: false, Environment: environment,
	}
	return true, nil
}

func (f *fakeEntRepo) get(userID, source string) (domain.PlusEntitlement, bool) {
	e, ok := f.rows[userID][source]
	return e, ok
}

type fakeEventRepo struct {
	status      map[string]string // rc_event_id -> processing_status
	insertCalls int
	failNext    *time.Time // nextRetryAt captured from the last MarkFailed
	failRetries int        // retryCount captured from the last MarkFailed
}

func newFakeEventRepo() *fakeEventRepo { return &fakeEventRepo{status: map[string]string{}} }

func (f *fakeEventRepo) InsertIfNew(_ context.Context, p billingwebhookevent.InsertParams) (bool, string, error) {
	f.insertCalls++
	if s, ok := f.status[p.RCEventID]; ok {
		return false, s, nil
	}
	f.status[p.RCEventID] = billingwebhookevent.StatusReceived
	return true, billingwebhookevent.StatusReceived, nil
}

func (f *fakeEventRepo) ClaimBatch(_ context.Context, _ int, _ time.Duration) ([]billingwebhookevent.Event, error) {
	return nil, nil
}

func (f *fakeEventRepo) MarkProcessed(_ context.Context, id string) error {
	f.status[id] = billingwebhookevent.StatusProcessed
	return nil
}

func (f *fakeEventRepo) MarkFailed(_ context.Context, id string, retry int, next *time.Time, _ string) error {
	f.status[id] = billingwebhookevent.StatusFailed
	f.failNext = next
	f.failRetries = retry
	return nil
}

func (f *fakeEventRepo) MarkStatus(_ context.Context, id, status string, _ *string) error {
	f.status[id] = status
	return nil
}

type fakeUserFinder struct{ known map[string]bool }

func (f fakeUserFinder) FindByID(_ context.Context, id string) (*user.User, error) {
	if f.known[id] {
		return &user.User{ID: id}, nil
	}
	return nil, nil
}

type fakeRCClient struct {
	sub *domain.RCSubscriber
	err *domain.ProviderError
}

func (f fakeRCClient) GetSubscriber(_ context.Context, _ string) (*domain.RCSubscriber, *domain.ProviderError) {
	return f.sub, f.err
}

// ============================================================
// Helpers
// ============================================================

const (
	plusEntID  = "plus"
	knownUUID  = "11111111-1111-1111-1111-111111111111"
	knownUUID2 = "22222222-2222-2222-2222-222222222222"
)

func billingCfg() config.RevenueCatConfig {
	return config.RevenueCatConfig{
		WebhookAuthHeader:   "secret-header",
		PlusEntitlementID:   plusEntID,
		ExpectedEnvironment: domain.EnvironmentProduction,
		WorkerMaxRetries:    8,
		PlusAnnualPrice:     "$49",
		PlusMonthlyPrice:    "$4.99/mo",
	}
}

func newBillingSvc(ent *fakeEntRepo, ev *fakeEventRepo, users map[string]bool, sub *domain.RCSubscriber, rcErr *domain.ProviderError) *service.BillingService {
	return service.NewBillingService(
		ent, ev, fakeUserFinder{known: users},
		fakeRCClient{sub: sub, err: rcErr},
		billingCfg(), nil, nil, slog.New(slog.DiscardHandler),
	)
}

func ptrTime(t time.Time) *time.Time { return &t }

// activeSubscriber builds an RC subscriber with an active "plus" entitlement.
func activeSubscriber(expires time.Time, mutate func(*domain.RCSubscription)) *domain.RCSubscriber {
	sub := domain.RCSubscription{
		ExpiresDate: ptrTime(expires),
		Store:       "APP_STORE",
		PeriodType:  "normal",
	}
	if mutate != nil {
		mutate(&sub)
	}
	return &domain.RCSubscriber{
		Entitlements: map[string]domain.RCEntitlement{
			plusEntID: {ExpiresDate: ptrTime(expires), ProductIdentifier: "rc_monthly"},
		},
		Subscriptions: map[string]domain.RCSubscription{"rc_monthly": sub},
	}
}

func webhookBody(id, typ, appUser, env string, tsms int64, country string) []byte {
	return []byte(`{"api_version":"1.0","event":{` +
		`"id":"` + id + `","type":"` + typ + `","app_user_id":"` + appUser + `",` +
		`"environment":"` + env + `","event_timestamp_ms":` + strconv.FormatInt(tsms, 10) +
		`,"country_code":"` + country + `"}}`)
}

// ============================================================
// VerifyWebhookAuth
// ============================================================

func TestVerifyWebhookAuth(t *testing.T) {
	svc := newBillingSvc(newFakeEntRepo(), newFakeEventRepo(), nil, nil, nil)
	if !svc.VerifyWebhookAuth("secret-header") {
		t.Fatal("expected valid header to pass")
	}
	if svc.VerifyWebhookAuth("wrong") {
		t.Fatal("expected wrong header to fail")
	}
	if svc.VerifyWebhookAuth("") {
		t.Fatal("expected empty header to fail")
	}
}

func TestVerifyWebhookAuth_FailsClosedWhenUnconfigured(t *testing.T) {
	svc := service.NewBillingService(newFakeEntRepo(), newFakeEventRepo(), fakeUserFinder{}, fakeRCClient{}, config.RevenueCatConfig{}, nil, nil, slog.New(slog.DiscardHandler))
	if svc.VerifyWebhookAuth("") {
		t.Fatal("empty configured secret must reject all (fail closed)")
	}
}

// ============================================================
// EnqueueWebhook — idempotency + malformed
// ============================================================

func TestEnqueueWebhook_Idempotent(t *testing.T) {
	ev := newFakeEventRepo()
	svc := newBillingSvc(newFakeEntRepo(), ev, nil, nil, nil)
	body := webhookBody("evt-1", "RENEWAL", knownUUID, "PRODUCTION", 100, "US")

	for i := 0; i < 3; i++ {
		if err := svc.EnqueueWebhook(context.Background(), body); err != nil {
			t.Fatalf("enqueue %d: %v", i, err)
		}
	}
	if ev.insertCalls != 3 {
		t.Fatalf("expected 3 insert attempts, got %d", ev.insertCalls)
	}
	if _, ok := ev.status["evt-1"]; !ok {
		t.Fatal("event not stored")
	}
}

func TestEnqueueWebhook_MalformedDropped(t *testing.T) {
	ev := newFakeEventRepo()
	svc := newBillingSvc(newFakeEntRepo(), ev, nil, nil, nil)
	if err := svc.EnqueueWebhook(context.Background(), []byte("{not json")); err != nil {
		t.Fatalf("malformed body should be dropped (200), got err: %v", err)
	}
	if ev.insertCalls != 0 {
		t.Fatal("malformed body should not be enqueued")
	}
}

// ============================================================
// ProcessEvent — environment gate, unmatched, grant mapping
// ============================================================

func processOne(svc *service.BillingService, id, typ, appUser, env string, tsms int64, country string) error {
	return svc.ProcessEvent(context.Background(), billingwebhookevent.Event{
		RCEventID:        id,
		EventType:        typ,
		Payload:          webhookBody(id, typ, appUser, env, tsms, country),
		EventTimestampMs: tsms,
	})
}

func TestProcessEvent_SandboxIgnored(t *testing.T) {
	ent, ev := newFakeEntRepo(), newFakeEventRepo()
	svc := newBillingSvc(ent, ev, map[string]bool{knownUUID: true}, activeSubscriber(time.Now().Add(time.Hour), nil), nil)

	if err := processOne(svc, "evt-sb", "INITIAL_PURCHASE", knownUUID, "SANDBOX", 100, "US"); err != nil {
		t.Fatalf("unexpected err: %v", err)
	}
	if ev.status["evt-sb"] != billingwebhookevent.StatusSandboxIgnored {
		t.Fatalf("expected sandbox_ignored, got %q", ev.status["evt-sb"])
	}
	if _, ok := ent.get(knownUUID, domain.EntitlementSourcePaid); ok {
		t.Fatal("sandbox event must not grant a production entitlement")
	}
}

func TestProcessEvent_Unmatched(t *testing.T) {
	ent, ev := newFakeEntRepo(), newFakeEventRepo()
	// user not in known set
	svc := newBillingSvc(ent, ev, map[string]bool{}, activeSubscriber(time.Now().Add(time.Hour), nil), nil)

	if err := processOne(svc, "evt-um", "RENEWAL", knownUUID, "PRODUCTION", 100, "US"); err != nil {
		t.Fatalf("unexpected err: %v", err)
	}
	if ev.status["evt-um"] != billingwebhookevent.StatusUnmatched {
		t.Fatalf("expected unmatched, got %q", ev.status["evt-um"])
	}
}

func TestProcessEvent_NonUUIDAppUser_Unmatched(t *testing.T) {
	ent, ev := newFakeEntRepo(), newFakeEventRepo()
	svc := newBillingSvc(ent, ev, map[string]bool{}, activeSubscriber(time.Now().Add(time.Hour), nil), nil)
	if err := processOne(svc, "evt-anon", "RENEWAL", "$RCAnonymousID:abc123", "PRODUCTION", 100, "US"); err != nil {
		t.Fatalf("unexpected err: %v", err)
	}
	if ev.status["evt-anon"] != billingwebhookevent.StatusUnmatched {
		t.Fatalf("anonymous app_user_id should be unmatched, got %q", ev.status["evt-anon"])
	}
}

func TestProcessEvent_GrantsPaid(t *testing.T) {
	ent, ev := newFakeEntRepo(), newFakeEventRepo()
	expires := time.Now().Add(720 * time.Hour)
	svc := newBillingSvc(ent, ev, map[string]bool{knownUUID: true}, activeSubscriber(expires, nil), nil)

	if err := processOne(svc, "evt-buy", "INITIAL_PURCHASE", knownUUID, "PRODUCTION", 100, "NG"); err != nil {
		t.Fatalf("unexpected err: %v", err)
	}
	if ev.status["evt-buy"] != billingwebhookevent.StatusProcessed {
		t.Fatalf("expected processed, got %q", ev.status["evt-buy"])
	}
	got, ok := ent.get(knownUUID, domain.EntitlementSourcePaid)
	if !ok {
		t.Fatal("expected a paid entitlement")
	}
	if got.Status != domain.EntitlementStatusActive {
		t.Fatalf("expected active, got %q", got.Status)
	}
	if got.PurchaseRegion != "NG" {
		t.Fatalf("expected region NG from event body, got %q", got.PurchaseRegion)
	}
}

func TestProcessEvent_GrantsTrialPeriod(t *testing.T) {
	// A store free-trial purchase (period_type=trial) records a paid row flagged
	// as in-trial, with the trial window taken from the RC dates.
	ent, ev := newFakeEntRepo(), newFakeEventRepo()
	expires := time.Now().Add(14 * 24 * time.Hour)
	purchased := time.Now()
	sub := activeSubscriber(expires, func(s *domain.RCSubscription) {
		s.PeriodType = domain.RCPeriodTypeTrial
		s.PurchaseDate = ptrTime(purchased)
	})
	sub.Entitlements[plusEntID] = domain.RCEntitlement{
		ExpiresDate: ptrTime(expires), ProductIdentifier: "rc_monthly", PurchaseDate: ptrTime(purchased),
	}
	svc := newBillingSvc(ent, ev, map[string]bool{knownUUID: true}, sub, nil)

	if err := processOne(svc, "evt-trial", "INITIAL_PURCHASE", knownUUID, "PRODUCTION", 100, "US"); err != nil {
		t.Fatalf("unexpected err: %v", err)
	}
	got, ok := ent.get(knownUUID, domain.EntitlementSourcePaid)
	if !ok || got.RCPeriodType != domain.RCPeriodTypeTrial {
		t.Fatalf("expected a paid row with rc_period_type=trial; got %+v", got)
	}
	st, _ := svc.ResolveEntitlement(context.Background(), knownUUID)
	if !st.HasPlus || !st.InTrial || st.TrialEndsAt == nil {
		t.Fatalf("store trial should resolve has_plus + in_trial + trial_ends_at; got %+v", st)
	}
}

func TestProcessEvent_StateFromREST_NotBody(t *testing.T) {
	// RC REST shows no active entitlement (expired sub), so the body can't grant.
	ent, ev := newFakeEntRepo(), newFakeEventRepo()
	noPlusSub := &domain.RCSubscriber{
		Entitlements: map[string]domain.RCEntitlement{},
		Subscriptions: map[string]domain.RCSubscription{
			"rc_monthly": {ExpiresDate: ptrTime(time.Now().Add(-time.Hour)), Store: "APP_STORE"},
		},
	}
	svc := newBillingSvc(ent, ev, map[string]bool{knownUUID: true}, noPlusSub, nil)

	if err := processOne(svc, "evt-spoof", "INITIAL_PURCHASE", knownUUID, "PRODUCTION", 100, "US"); err != nil {
		t.Fatalf("unexpected err: %v", err)
	}
	if _, ok := ent.get(knownUUID, domain.EntitlementSourcePaid); ok {
		t.Fatal("must not grant Plus when RC REST shows none, regardless of event body")
	}
}

func TestProcessEvent_Cancelled_StillActive(t *testing.T) {
	ent, ev := newFakeEntRepo(), newFakeEventRepo()
	expires := time.Now().Add(240 * time.Hour)
	sub := activeSubscriber(expires, func(s *domain.RCSubscription) {
		s.UnsubscribeDetectedAt = ptrTime(time.Now())
	})
	svc := newBillingSvc(ent, ev, map[string]bool{knownUUID: true}, sub, nil)

	_ = processOne(svc, "evt-cancel", "CANCELLATION", knownUUID, "PRODUCTION", 100, "US")
	got, _ := ent.get(knownUUID, domain.EntitlementSourcePaid)
	if got.Status != domain.EntitlementStatusCancelled {
		t.Fatalf("expected cancelled, got %q", got.Status)
	}
	if got.WillRenew {
		t.Fatal("cancelled should set will_renew=false")
	}
	if !got.IsActive(time.Now()) {
		t.Fatal("cancelled entitlement must stay active until period_end")
	}
}

func TestProcessEvent_BillingIssue_StillActive(t *testing.T) {
	ent, ev := newFakeEntRepo(), newFakeEventRepo()
	sub := activeSubscriber(time.Now().Add(240*time.Hour), func(s *domain.RCSubscription) {
		s.BillingIssuesDetectedAt = ptrTime(time.Now())
	})
	svc := newBillingSvc(ent, ev, map[string]bool{knownUUID: true}, sub, nil)
	_ = processOne(svc, "evt-bi", "BILLING_ISSUE", knownUUID, "PRODUCTION", 100, "US")
	got, _ := ent.get(knownUUID, domain.EntitlementSourcePaid)
	if got.Status != domain.EntitlementStatusBillingIssue {
		t.Fatalf("expected billing_issue, got %q", got.Status)
	}
	if !got.IsActive(time.Now()) {
		t.Fatal("billing_issue within period must stay active (grace)")
	}
}

func TestProcessEvent_NullExpiryDoesNotGrant(t *testing.T) {
	// A null expires_date (no expiry) must never grant Plus.
	ent, ev := newFakeEntRepo(), newFakeEventRepo()
	sub := &domain.RCSubscriber{
		Entitlements: map[string]domain.RCEntitlement{
			plusEntID: {ExpiresDate: nil, ProductIdentifier: "rc_nonexpiring"},
		},
		Subscriptions: map[string]domain.RCSubscription{},
	}
	svc := newBillingSvc(ent, ev, map[string]bool{knownUUID: true}, sub, nil)
	if err := processOne(svc, "evt-life", "NON_RENEWING_PURCHASE", knownUUID, "PRODUCTION", 100, "US"); err != nil {
		t.Fatalf("unexpected err: %v", err)
	}
	if _, ok := ent.get(knownUUID, domain.EntitlementSourcePaid); ok {
		t.Fatal("null-expiry entitlement must not grant Plus")
	}
	if ev.status["evt-life"] != billingwebhookevent.StatusProcessed {
		t.Fatalf("expected processed, got %q", ev.status["evt-life"])
	}
}

func TestProcessEvent_RefundReverses(t *testing.T) {
	ent, ev := newFakeEntRepo(), newFakeEventRepo()
	// First, an active purchase.
	svc := newBillingSvc(ent, ev, map[string]bool{knownUUID: true}, activeSubscriber(time.Now().Add(240*time.Hour), nil), nil)
	_ = processOne(svc, "evt-buy", "INITIAL_PURCHASE", knownUUID, "PRODUCTION", 100, "US")

	// Then a refund: RC REST shows the entitlement gone + a refunded subscription.
	refundedAt := time.Now()
	refundedSub := &domain.RCSubscriber{
		Entitlements: map[string]domain.RCEntitlement{},
		Subscriptions: map[string]domain.RCSubscription{
			"rc_monthly": {RefundedAt: ptrTime(refundedAt), Store: "APP_STORE"},
		},
	}
	svc2 := newBillingSvc(ent, ev, map[string]bool{knownUUID: true}, refundedSub, nil)
	if err := processOne(svc2, "evt-refund", "CANCELLATION", knownUUID, "PRODUCTION", 200, "US"); err != nil {
		t.Fatalf("unexpected err: %v", err)
	}
	got, _ := ent.get(knownUUID, domain.EntitlementSourcePaid)
	if got.Status != domain.EntitlementStatusRefunded {
		t.Fatalf("expected refunded, got %q", got.Status)
	}
	if got.RefundedAt == nil {
		t.Fatal("refunded_at signal (for #207) must be set")
	}
	if got.IsActive(time.Now()) {
		t.Fatal("refunded entitlement must not be active")
	}
}

func TestProcessEvent_RESTUnavailable_Retryable(t *testing.T) {
	ent, ev := newFakeEntRepo(), newFakeEventRepo()
	rcErr := domain.NewUnavailableError("revenuecat", "GetSubscriber", errors.New("boom"))
	svc := newBillingSvc(ent, ev, map[string]bool{knownUUID: true}, nil, rcErr)
	err := processOne(svc, "evt-5xx", "RENEWAL", knownUUID, "PRODUCTION", 100, "US")
	if err == nil {
		t.Fatal("expected a retryable error so the worker marks the row failed")
	}
}

func TestProcessEvent_ProductChange_NoMutation(t *testing.T) {
	ent, ev := newFakeEntRepo(), newFakeEventRepo()
	svc := newBillingSvc(ent, ev, map[string]bool{knownUUID: true}, activeSubscriber(time.Now().Add(time.Hour), nil), nil)
	_ = processOne(svc, "evt-pc", "PRODUCT_CHANGE", knownUUID, "PRODUCTION", 100, "US")
	if ev.status["evt-pc"] != billingwebhookevent.StatusProcessed {
		t.Fatalf("PRODUCT_CHANGE should be processed (audit only), got %q", ev.status["evt-pc"])
	}
	if len(ent.rows[knownUUID]) != 0 {
		t.Fatal("PRODUCT_CHANGE must not mutate entitlements")
	}
}

func TestProcessEvent_MonotonicGuard(t *testing.T) {
	ent, ev := newFakeEntRepo(), newFakeEventRepo()
	// Newer event first (ts=200) grants active until far future.
	svc := newBillingSvc(ent, ev, map[string]bool{knownUUID: true}, activeSubscriber(time.Now().Add(720*time.Hour), nil), nil)
	_ = processOne(svc, "evt-new", "RENEWAL", knownUUID, "PRODUCTION", 200, "US")

	// Older event (ts=100) arrives late with an expired subscriber view.
	expiredSub := &domain.RCSubscriber{
		Entitlements: map[string]domain.RCEntitlement{},
		Subscriptions: map[string]domain.RCSubscription{
			"rc_monthly": {ExpiresDate: ptrTime(time.Now().Add(-time.Hour)), Store: "APP_STORE"},
		},
	}
	svcOld := newBillingSvc(ent, ev, map[string]bool{knownUUID: true}, expiredSub, nil)
	_ = processOne(svcOld, "evt-old", "EXPIRATION", knownUUID, "PRODUCTION", 100, "US")

	got, _ := ent.get(knownUUID, domain.EntitlementSourcePaid)
	if !got.IsActive(time.Now()) {
		t.Fatal("a stale older event must not revoke a fresher entitlement (monotonic guard)")
	}
}

func TestProcessEvent_EmptyBodyRefusesWrite(t *testing.T) {
	// A fully-empty RC body must not revoke; it returns a retryable error.
	ent, ev := newFakeEntRepo(), newFakeEventRepo()
	empty := &domain.RCSubscriber{Entitlements: map[string]domain.RCEntitlement{}, Subscriptions: map[string]domain.RCSubscription{}}
	svc := newBillingSvc(ent, ev, map[string]bool{knownUUID: true}, empty, nil)
	if err := processOne(svc, "evt-empty", "RENEWAL", knownUUID, "PRODUCTION", 100, "US"); err == nil {
		t.Fatal("empty subscriber body must return a retryable error, not silently process")
	}
	if _, ok := ent.get(knownUUID, domain.EntitlementSourcePaid); ok {
		t.Fatal("empty body must not write an entitlement")
	}
}

func TestProcessEvent_TransferDowngradesFromGrantsTo(t *testing.T) {
	// RC moves the subscription off knownUUID onto knownUUID2 and sends no further
	// event for the loser. The from-party is downgraded straight from the event
	// (its now-empty RC body is never consulted); the to-party is granted via REST.
	ent, ev := newFakeEntRepo(), newFakeEventRepo()
	future := time.Now().Add(720 * time.Hour)
	// from-party starts with active paid Plus from an older event.
	ent.rows[knownUUID] = map[string]domain.PlusEntitlement{
		domain.EntitlementSourcePaid: {
			UserID: knownUUID, Source: domain.EntitlementSourcePaid, Status: domain.EntitlementStatusActive,
			PeriodEnd: &future, Environment: domain.EnvironmentProduction, LastEventTimestampMs: 50,
		},
	}
	svc := newBillingSvc(ent, ev, map[string]bool{knownUUID: true, knownUUID2: true}, activeSubscriber(future, nil), nil)
	body := []byte(`{"api_version":"1.0","event":{"id":"evt-xfer","type":"TRANSFER","environment":"PRODUCTION","event_timestamp_ms":100,` +
		`"transferred_from":["` + knownUUID + `"],"transferred_to":["` + knownUUID2 + `"]}}`)
	if err := svc.ProcessEvent(context.Background(), billingwebhookevent.Event{
		RCEventID: "evt-xfer", EventType: "TRANSFER", Payload: body, EventTimestampMs: 100,
	}); err != nil {
		t.Fatalf("unexpected err: %v", err)
	}
	from, ok := ent.get(knownUUID, domain.EntitlementSourcePaid)
	if !ok || from.Status != domain.EntitlementStatusExpired || from.WillRenew {
		t.Fatalf("transferred_from party must be downgraded; got status=%q will_renew=%v", from.Status, from.WillRenew)
	}
	to, ok := ent.get(knownUUID2, domain.EntitlementSourcePaid)
	if !ok || to.Status != domain.EntitlementStatusActive {
		t.Fatalf("transferred_to party must be granted active Plus; got %+v", to)
	}
	if ev.status["evt-xfer"] != billingwebhookevent.StatusProcessed {
		t.Fatalf("expected processed, got %q", ev.status["evt-xfer"])
	}
}

func TestProcessEvent_SubscriptionPausedNoMutation(t *testing.T) {
	ent, ev := newFakeEntRepo(), newFakeEventRepo()
	svc := newBillingSvc(ent, ev, map[string]bool{knownUUID: true}, activeSubscriber(time.Now().Add(time.Hour), nil), nil)
	_ = processOne(svc, "evt-pause", "SUBSCRIPTION_PAUSED", knownUUID, "PRODUCTION", 100, "US")
	if ev.status["evt-pause"] != billingwebhookevent.StatusProcessed {
		t.Fatalf("SUBSCRIPTION_PAUSED should be processed (audit only), got %q", ev.status["evt-pause"])
	}
	if len(ent.rows[knownUUID]) != 0 {
		t.Fatal("SUBSCRIPTION_PAUSED must not revoke or mutate entitlements")
	}
}

func TestProcessEvent_SameMsDistinctEventApplies(t *testing.T) {
	// Distinct events at the same ms must both apply; only a re-delivery drops.
	ent, ev := newFakeEntRepo(), newFakeEventRepo()
	svc := newBillingSvc(ent, ev, map[string]bool{knownUUID: true}, activeSubscriber(time.Now().Add(720*time.Hour), nil), nil)
	_ = processOne(svc, "evt-a", "RENEWAL", knownUUID, "PRODUCTION", 100, "US")
	_ = processOne(svc, "evt-b", "RENEWAL", knownUUID, "PRODUCTION", 100, "US")
	got, _ := ent.get(knownUUID, domain.EntitlementSourcePaid)
	if got.LastEventID != "evt-b" {
		t.Fatalf("a same-ms distinct event must apply (not be dropped as stale); got last_event_id %q", got.LastEventID)
	}
}

// ============================================================
// ResolveEntitlement — priority + sandbox exclusion
// ============================================================

func TestResolveEntitlement_InTrialPeriod(t *testing.T) {
	// A paid row in its store free-trial phase resolves has_plus + in_trial, and
	// bounds the trial window so the client can render the countdown.
	ent := newFakeEntRepo()
	start := time.Now().Add(-2 * 24 * time.Hour)
	end := time.Now().Add(5 * 24 * time.Hour)
	ent.rows[knownUUID] = map[string]domain.PlusEntitlement{
		domain.EntitlementSourcePaid: {
			UserID: knownUUID, Source: "paid", Status: "active",
			PeriodStart: &start, PeriodEnd: &end, RCPeriodType: domain.RCPeriodTypeTrial,
			Environment: "PRODUCTION",
		},
	}
	svc := newBillingSvc(ent, newFakeEventRepo(), nil, nil, nil)
	st, err := svc.ResolveEntitlement(context.Background(), knownUUID)
	if err != nil {
		t.Fatal(err)
	}
	if !st.HasPlus || !st.InTrial {
		t.Fatalf("trial-period row should resolve has_plus=true in_trial=true; got %+v", st)
	}
	if st.TrialStartedAt == nil || !st.TrialStartedAt.Equal(start) {
		t.Fatalf("trial_started_at must be the period_start; got %v", st.TrialStartedAt)
	}
	if st.TrialEndsAt == nil || !st.TrialEndsAt.Equal(end) {
		t.Fatalf("trial_ends_at must be the period_end; got %v", st.TrialEndsAt)
	}
}

func TestResolveEntitlement_PaidNotInTrial(t *testing.T) {
	// A normal (converted) paid row grants Plus but is not in trial.
	ent := newFakeEntRepo()
	future := time.Now().Add(720 * time.Hour)
	ent.rows[knownUUID] = map[string]domain.PlusEntitlement{
		domain.EntitlementSourcePaid: {
			UserID: knownUUID, Source: "paid", Status: "active",
			PeriodEnd: &future, RCPeriodType: "normal", Environment: "PRODUCTION",
		},
	}
	svc := newBillingSvc(ent, newFakeEventRepo(), nil, nil, nil)
	st, _ := svc.ResolveEntitlement(context.Background(), knownUUID)
	if !st.HasPlus || st.InTrial || st.TrialEndsAt != nil {
		t.Fatalf("normal paid row should be has_plus=true in_trial=false trial_ends_at=nil; got %+v", st)
	}
}

func TestResolveEntitlement_Free(t *testing.T) {
	svc := newBillingSvc(newFakeEntRepo(), newFakeEventRepo(), nil, nil, nil)
	st, _ := svc.ResolveEntitlement(context.Background(), knownUUID)
	if st.HasPlus {
		t.Fatal("no rows => free")
	}
}

func TestResolveEntitlement_ExpiredIsFree(t *testing.T) {
	ent := newFakeEntRepo()
	past := time.Now().Add(-time.Hour)
	ent.rows[knownUUID] = map[string]domain.PlusEntitlement{
		domain.EntitlementSourcePaid: {UserID: knownUUID, Source: "paid", Status: "expired", PeriodEnd: &past, Environment: "PRODUCTION"},
	}
	svc := newBillingSvc(ent, newFakeEventRepo(), nil, nil, nil)
	st, _ := svc.ResolveEntitlement(context.Background(), knownUUID)
	if st.HasPlus {
		t.Fatal("expired entitlement => free")
	}
}

func TestResolveEntitlement_ServerTrialGrantsPlus(t *testing.T) {
	// A server-granted trial row (source='trial') has no rc_period_type at
	// all — InTrialPeriod must key off Source, not just RCPeriodType.
	ent := newFakeEntRepo()
	start := time.Now().Add(-2 * 24 * time.Hour)
	end := time.Now().Add(28 * 24 * time.Hour)
	ent.rows[knownUUID] = map[string]domain.PlusEntitlement{
		domain.EntitlementSourceTrial: {
			UserID: knownUUID, Source: domain.EntitlementSourceTrial, Status: "active",
			PeriodStart: &start, PeriodEnd: &end, Environment: "PRODUCTION",
		},
	}
	svc := newBillingSvc(ent, newFakeEventRepo(), nil, nil, nil)
	st, err := svc.ResolveEntitlement(context.Background(), knownUUID)
	if err != nil {
		t.Fatal(err)
	}
	if !st.HasPlus || !st.InTrial {
		t.Fatalf("server-granted trial row should resolve has_plus=true in_trial=true; got %+v", st)
	}
	if st.TrialEndsAt == nil || !st.TrialEndsAt.Equal(end) {
		t.Fatalf("trial_ends_at must be the period_end; got %v", st.TrialEndsAt)
	}
}

func TestResolveEntitlement_PaidWinsOverTrial(t *testing.T) {
	// A converted user can hold both rows (UNIQUE(user_id, source) permits
	// one of each); paid must win regardless of map iteration order, so the
	// countdown banner disappears the moment someone actually pays.
	ent := newFakeEntRepo()
	trialEnd := time.Now().Add(3 * 24 * time.Hour)
	paidEnd := time.Now().Add(365 * 24 * time.Hour)
	ent.rows[knownUUID] = map[string]domain.PlusEntitlement{
		domain.EntitlementSourceTrial: {
			UserID: knownUUID, Source: domain.EntitlementSourceTrial, Status: "active",
			PeriodEnd: &trialEnd, Environment: "PRODUCTION",
		},
		domain.EntitlementSourcePaid: {
			UserID: knownUUID, Source: domain.EntitlementSourcePaid, Status: "active",
			PeriodEnd: &paidEnd, RCPeriodType: "normal", Environment: "PRODUCTION",
		},
	}
	svc := newBillingSvc(ent, newFakeEventRepo(), nil, nil, nil)
	st, err := svc.ResolveEntitlement(context.Background(), knownUUID)
	if err != nil {
		t.Fatal(err)
	}
	if st.Source != domain.EntitlementSourcePaid || st.InTrial {
		t.Fatalf("paid must win over a live trial row; got source=%q in_trial=%v", st.Source, st.InTrial)
	}
}

func TestGrantTrial_InsertOnce(t *testing.T) {
	ent := newFakeEntRepo()
	svc := newBillingSvc(ent, newFakeEventRepo(), nil, nil, nil)

	if err := svc.GrantTrial(context.Background(), knownUUID); err != nil {
		t.Fatal(err)
	}
	first, ok := ent.get(knownUUID, domain.EntitlementSourceTrial)
	if !ok {
		t.Fatal("expected a trial row after first grant")
	}

	// Reconnect / second account: a second call must not move period_end.
	if err := svc.GrantTrial(context.Background(), knownUUID); err != nil {
		t.Fatal(err)
	}
	second, _ := ent.get(knownUUID, domain.EntitlementSourceTrial)
	if !second.PeriodEnd.Equal(*first.PeriodEnd) {
		t.Fatalf("second grant must be a no-op; period_end moved from %v to %v", first.PeriodEnd, second.PeriodEnd)
	}
}

func TestSyncUser_RefundTerminatesActiveTrial(t *testing.T) {
	// A refund/chargeback must terminate every non-terminal row, including an
	// unrelated card-less trial grant — Terminate is no longer scoped to
	// source='paid' (see plusentitlement.Repository.Terminate).
	ent, ev := newFakeEntRepo(), newFakeEventRepo()
	start := time.Now()
	end := start.Add(20 * 24 * time.Hour)
	ent.rows[knownUUID] = map[string]domain.PlusEntitlement{
		domain.EntitlementSourceTrial: {
			UserID: knownUUID, Source: domain.EntitlementSourceTrial, Status: domain.EntitlementStatusActive,
			PeriodStart: &start, PeriodEnd: &end, Environment: "PRODUCTION",
		},
	}

	refundedAt := time.Now()
	refundedSub := &domain.RCSubscriber{
		Entitlements: map[string]domain.RCEntitlement{},
		Subscriptions: map[string]domain.RCSubscription{
			"rc_monthly": {ExpiresDate: ptrTime(end), Store: "APP_STORE", RefundedAt: &refundedAt},
		},
	}
	svc := newBillingSvc(ent, ev, map[string]bool{knownUUID: true}, refundedSub, nil)

	if err := processOne(svc, "evt-refund", "REFUND", knownUUID, "PRODUCTION", 300, "US"); err != nil {
		t.Fatalf("unexpected err: %v", err)
	}

	got, ok := ent.get(knownUUID, domain.EntitlementSourceTrial)
	if !ok || got.Status != domain.EntitlementStatusRefunded {
		t.Fatalf("trial row must be terminated on refund; got %+v (ok=%v)", got, ok)
	}

	st, err := svc.ResolveEntitlement(context.Background(), knownUUID)
	if err != nil {
		t.Fatal(err)
	}
	if st.HasPlus {
		t.Fatal("refund must revoke Plus even though the trial period hasn't elapsed")
	}
}

func TestResolveEntitlement_SandboxExcludedInProd(t *testing.T) {
	ent := newFakeEntRepo()
	future := time.Now().Add(time.Hour)
	ent.rows[knownUUID] = map[string]domain.PlusEntitlement{
		domain.EntitlementSourcePaid: {UserID: knownUUID, Source: "paid", Status: "active", PeriodEnd: &future, Environment: "SANDBOX"},
	}
	svc := newBillingSvc(ent, newFakeEventRepo(), nil, nil, nil)
	st, _ := svc.ResolveEntitlement(context.Background(), knownUUID)
	if st.HasPlus {
		t.Fatal("sandbox entitlement must be excluded in production")
	}
}

// ============================================================
// FailEvent — backoff, DLQ, non-retryable short-circuit
// ============================================================

func TestFailEvent_RetryableSchedulesBackoff(t *testing.T) {
	ev := newFakeEventRepo()
	svc := newBillingSvc(newFakeEntRepo(), ev, nil, nil, nil)
	e := billingwebhookevent.Event{RCEventID: "evt-x", RetryCount: 0}
	svc.FailEvent(context.Background(), e, domain.NewUnavailableError("revenuecat", "GetSubscriber", errors.New("503")))
	if ev.failNext == nil {
		t.Fatal("a retryable failure under the cap must schedule next_retry_at")
	}
	if ev.status["evt-x"] != billingwebhookevent.StatusFailed {
		t.Fatalf("expected failed, got %q", ev.status["evt-x"])
	}
}

func TestFailEvent_NonRetryableDLQsImmediately(t *testing.T) {
	ev := newFakeEventRepo()
	svc := newBillingSvc(newFakeEntRepo(), ev, nil, nil, nil)
	e := billingwebhookevent.Event{RCEventID: "evt-401", RetryCount: 0}
	svc.FailEvent(context.Background(), e, domain.NewAuthenticationError("revenuecat", "GetSubscriber", errors.New("401")))
	if ev.failNext != nil {
		t.Fatal("a non-retryable provider error must DLQ immediately (no next_retry_at)")
	}
}

func TestFailEvent_ExhaustedRetriesDLQ(t *testing.T) {
	ev := newFakeEventRepo()
	svc := newBillingSvc(newFakeEntRepo(), ev, nil, nil, nil)
	// billingCfg sets WorkerMaxRetries=8; RetryCount=8 -> retry=9 > cap -> DLQ.
	e := billingwebhookevent.Event{RCEventID: "evt-dlq", RetryCount: 8}
	svc.FailEvent(context.Background(), e, domain.NewUnavailableError("revenuecat", "GetSubscriber", errors.New("503")))
	if ev.failNext != nil {
		t.Fatal("exhausted retries must DLQ (no next_retry_at)")
	}
}

// ============================================================
// Trial email scheduling
// ============================================================

type fakeTrialEmailDispatcher struct {
	mu          sync.Mutex
	dispatched  []domain.DispatchParams
	cancelCalls []struct{ userID, category string }
	// seenKeys mirrors notifications.dedup_key: permanent, never cleared by a
	// cancelled delivery. A repeat DedupKey is a silent no-op, same as
	// notification.go's `if !inserted { return nil }`.
	seenKeys map[string]bool
}

func (f *fakeTrialEmailDispatcher) Dispatch(_ context.Context, p domain.DispatchParams) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	if p.DedupKey != "" {
		if f.seenKeys == nil {
			f.seenKeys = map[string]bool{}
		}
		if f.seenKeys[p.DedupKey] {
			return nil
		}
		f.seenKeys[p.DedupKey] = true
	}
	f.dispatched = append(f.dispatched, p)
	return nil
}

func (f *fakeTrialEmailDispatcher) CancelCategoryDeliveries(_ context.Context, userID, category string) (int, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.cancelCalls = append(f.cancelCalls, struct{ userID, category string }{userID, category})
	return 0, nil
}

func (f *fakeTrialEmailDispatcher) dispatchCount() int {
	f.mu.Lock()
	defer f.mu.Unlock()
	return len(f.dispatched)
}

func (f *fakeTrialEmailDispatcher) cancelCount() int {
	f.mu.Lock()
	defer f.mu.Unlock()
	return len(f.cancelCalls)
}

func (f *fakeTrialEmailDispatcher) emailTypes() []string {
	f.mu.Lock()
	defer f.mu.Unlock()
	var out []string
	for _, p := range f.dispatched {
		if p.Data != nil {
			out = append(out, p.Data["email_type"])
		}
	}
	return out
}

func newBillingSvcWithDispatcher(ent *fakeEntRepo, ev *fakeEventRepo, users map[string]bool, sub *domain.RCSubscriber, d service.TrialEmailDispatcher) *service.BillingService {
	return service.NewBillingService(
		ent, ev, fakeUserFinder{known: users},
		fakeRCClient{sub: sub},
		billingCfg(), nil, d, slog.New(slog.DiscardHandler),
	)
}

func trialSubscriber(start, end time.Time) *domain.RCSubscriber {
	sub := activeSubscriber(end, func(s *domain.RCSubscription) {
		s.PeriodType = domain.RCPeriodTypeTrial
		s.PurchaseDate = ptrTime(start)
	})
	sub.Entitlements[plusEntID] = domain.RCEntitlement{
		ExpiresDate: ptrTime(end), ProductIdentifier: "rc_monthly", PurchaseDate: ptrTime(start),
	}
	return sub
}

func TestTrialEmails_ScheduledOnTrialGrant(t *testing.T) {
	ent, ev := newFakeEntRepo(), newFakeEventRepo()
	start := time.Now()
	end := start.Add(14 * 24 * time.Hour)
	disp := &fakeTrialEmailDispatcher{}
	svc := newBillingSvcWithDispatcher(ent, ev, map[string]bool{knownUUID: true}, trialSubscriber(start, end), disp)

	if err := processOne(svc, "evt-trial-sched", "INITIAL_PURCHASE", knownUUID, "PRODUCTION", 100, "US"); err != nil {
		t.Fatalf("unexpected err: %v", err)
	}

	// 3 lifecycle dispatches (welcome, halfway, threedays).
	// ended is NOT pre-dispatched; it fires reactively when the trial terminates.
	if got := disp.dispatchCount(); got != 3 {
		t.Errorf("expected 3 trial email dispatches, got %d", got)
	}
	// cancel-before-reinsert: one cancel call should precede dispatching.
	if got := disp.cancelCount(); got != 1 {
		t.Errorf("expected 1 cancel call (cancel-before-reinsert), got %d", got)
	}
	// Price fields from config must be carried on every dispatched notification.
	for _, p := range disp.dispatched {
		if p.Data["annual_price"] != "$49" {
			t.Errorf("email_type %s: annual_price = %q; want %q", p.Data["email_type"], p.Data["annual_price"], "$49")
		}
		if p.Data["monthly_price"] != "$4.99/mo" {
			t.Errorf("email_type %s: monthly_price = %q; want %q", p.Data["email_type"], p.Data["monthly_price"], "$4.99/mo")
		}
	}
}

func TestGrantTrial_SchedulesEndedEmail(t *testing.T) {
	// A card-less trial has no webhook to react to at expiry, so unlike the
	// store-trial path, its ended email is pre-scheduled at grant time.
	ent, ev := newFakeEntRepo(), newFakeEventRepo()
	disp := &fakeTrialEmailDispatcher{}
	svc := newBillingSvcWithDispatcher(ent, ev, nil, nil, disp)

	if err := svc.GrantTrial(context.Background(), knownUUID); err != nil {
		t.Fatal(err)
	}
	found := false
	for _, et := range disp.emailTypes() {
		if et == "ended" {
			found = true
		}
	}
	if !found {
		t.Fatalf("expected an ended email pre-scheduled on grant; got %v", disp.emailTypes())
	}

	// A second grant on an existing trial is a no-op insert; must not re-dispatch.
	disp.mu.Lock()
	disp.dispatched = nil
	disp.mu.Unlock()
	if err := svc.GrantTrial(context.Background(), knownUUID); err != nil {
		t.Fatal(err)
	}
	if got := disp.dispatchCount(); got != 0 {
		t.Fatalf("re-grant on an existing trial must not re-dispatch emails, got %d", got)
	}
}

func TestTrialEmails_CancelledOnNonTrialSync(t *testing.T) {
	ent, ev := newFakeEntRepo(), newFakeEventRepo()
	disp := &fakeTrialEmailDispatcher{}
	svc := newBillingSvcWithDispatcher(ent, ev, map[string]bool{knownUUID: true}, activeSubscriber(time.Now().Add(24*time.Hour), nil), disp)

	if err := processOne(svc, "evt-normal-cancel", "INITIAL_PURCHASE", knownUUID, "PRODUCTION", 100, "US"); err != nil {
		t.Fatalf("unexpected err: %v", err)
	}

	if got := disp.dispatchCount(); got != 0 {
		t.Errorf("expected no dispatches for a non-trial sync, got %d", got)
	}
	if got := disp.cancelCount(); got != 1 {
		t.Errorf("expected 1 cancel call for non-trial sync, got %d", got)
	}
}

func TestTrialEmails_SkippedWhenDispatcherNil(t *testing.T) {
	ent, ev := newFakeEntRepo(), newFakeEventRepo()
	start := time.Now()
	end := start.Add(14 * 24 * time.Hour)
	// nil dispatcher: verify processOne doesn't panic and the entitlement still writes.
	svc := newBillingSvc(ent, ev, map[string]bool{knownUUID: true}, trialSubscriber(start, end), nil)

	if err := processOne(svc, "evt-trial-nosched", "INITIAL_PURCHASE", knownUUID, "PRODUCTION", 100, "US"); err != nil {
		t.Fatalf("unexpected err: %v", err)
	}
	got, ok := ent.get(knownUUID, domain.EntitlementSourcePaid)
	if !ok || got.RCPeriodType != domain.RCPeriodTypeTrial {
		t.Fatal("entitlement should be written even when dispatcher is nil")
	}
}

func TestTrialEmails_EndedDispatchedOnTrialTerminate(t *testing.T) {
	ent, ev := newFakeEntRepo(), newFakeEventRepo()
	disp := &fakeTrialEmailDispatcher{}

	// Phase 1: grant with a future end so computeSync produces an upsert and seeds
	// the trial entitlement row that the pre-write peek will find later.
	start := time.Now()
	end := start.Add(14 * 24 * time.Hour)
	trialSvc := newBillingSvcWithDispatcher(ent, ev, map[string]bool{knownUUID: true}, trialSubscriber(start, end), disp)
	if err := processOne(trialSvc, "evt-trial-grant", "INITIAL_PURCHASE", knownUUID, "PRODUCTION", 100, "US"); err != nil {
		t.Fatalf("trial grant: %v", err)
	}
	disp.mu.Lock()
	disp.dispatched = nil // reset; only the ended dispatch matters below
	disp.mu.Unlock()

	// Phase 2: expiration — RC returns no active entitlement, triggering terminate.
	expiredSub := &domain.RCSubscriber{
		Entitlements: map[string]domain.RCEntitlement{},
		Subscriptions: map[string]domain.RCSubscription{
			"rc_monthly": {ExpiresDate: ptrTime(end), Store: "APP_STORE"},
		},
	}
	expirySvc := newBillingSvcWithDispatcher(ent, ev, map[string]bool{knownUUID: true}, expiredSub, disp)
	if err := processOne(expirySvc, "evt-trial-expire", "EXPIRATION", knownUUID, "PRODUCTION", 200, "US"); err != nil {
		t.Fatalf("expiration: %v", err)
	}

	types := disp.emailTypes()
	if len(types) != 1 {
		t.Fatalf("expected 1 dispatch after expiry, got %d", len(types))
	}
	if types[0] != "ended" {
		t.Errorf("expected ended email, got %q", types[0])
	}
}

func TestTrialEmails_EndedNotDispatchedOnPaidConversion(t *testing.T) {
	ent, ev := newFakeEntRepo(), newFakeEventRepo()
	disp := &fakeTrialEmailDispatcher{}

	// Grant a trial first.
	start := time.Now()
	end := start.Add(14 * 24 * time.Hour)
	trialSvc := newBillingSvcWithDispatcher(ent, ev, map[string]bool{knownUUID: true}, trialSubscriber(start, end), disp)
	if err := processOne(trialSvc, "evt-trial-grant", "INITIAL_PURCHASE", knownUUID, "PRODUCTION", 100, "US"); err != nil {
		t.Fatalf("trial grant: %v", err)
	}
	disp.mu.Lock()
	disp.dispatched = nil
	disp.mu.Unlock()

	// Simulate conversion: RENEWAL with period_type=NORMAL.
	paidSub := activeSubscriber(end, func(s *domain.RCSubscription) {
		s.PeriodType = "normal"
	})
	paidSvc := newBillingSvcWithDispatcher(ent, ev, map[string]bool{knownUUID: true}, paidSub, disp)
	if err := processOne(paidSvc, "evt-renewal", "RENEWAL", knownUUID, "PRODUCTION", 200, "US"); err != nil {
		t.Fatalf("renewal: %v", err)
	}

	for _, emailType := range disp.emailTypes() {
		if emailType == "ended" {
			t.Errorf("ended email must not fire on paid conversion")
		}
	}
}

func TestTrialEmails_EndedNotSwallowedAfterCancel(t *testing.T) {
	// A card-less trial pre-schedules its ended email at grant time. If the
	// user buys Plus and later cancels, the terminate path must still be able
	// to dispatch ended reactively — it must not collide with the already-
	// consumed pre-scheduled dedup key.
	ent, ev := newFakeEntRepo(), newFakeEventRepo()
	disp := &fakeTrialEmailDispatcher{}

	grantSvc := newBillingSvcWithDispatcher(ent, ev, nil, nil, disp)
	if err := grantSvc.GrantTrial(context.Background(), knownUUID); err != nil {
		t.Fatalf("grant: %v", err)
	}
	disp.mu.Lock()
	disp.dispatched = nil
	disp.mu.Unlock()

	paidEnd := time.Now().Add(10 * 24 * time.Hour)
	purchaseSvc := newBillingSvcWithDispatcher(ent, ev, map[string]bool{knownUUID: true}, activeSubscriber(paidEnd, nil), disp)
	if err := processOne(purchaseSvc, "evt-purchase", "INITIAL_PURCHASE", knownUUID, "PRODUCTION", 100, "US"); err != nil {
		t.Fatalf("purchase: %v", err)
	}
	disp.mu.Lock()
	disp.dispatched = nil
	disp.mu.Unlock()

	expiredSub := &domain.RCSubscriber{
		Entitlements:  map[string]domain.RCEntitlement{},
		Subscriptions: map[string]domain.RCSubscription{"rc_monthly": {ExpiresDate: ptrTime(paidEnd), Store: "APP_STORE"}},
	}
	cancelSvc := newBillingSvcWithDispatcher(ent, ev, map[string]bool{knownUUID: true}, expiredSub, disp)
	if err := processOne(cancelSvc, "evt-cancel", "EXPIRATION", knownUUID, "PRODUCTION", 200, "US"); err != nil {
		t.Fatalf("cancel: %v", err)
	}

	found := false
	for _, et := range disp.emailTypes() {
		if et == "ended" {
			found = true
		}
	}
	if !found {
		t.Fatalf("expected an ended email on cancel after purchase; got %v", disp.emailTypes())
	}
}

func TestSyncUser_NoPhantomEndedForExpiredTrial(t *testing.T) {
	// A card-less trial row is never terminated on natural expiry (IsActive is
	// the authoritative gate), so a lapsed one can linger indefinitely. An
	// unrelated paid cancellation must not pick it up and mail a stale
	// "trial ended" notice.
	ent, ev := newFakeEntRepo(), newFakeEventRepo()
	disp := &fakeTrialEmailDispatcher{}
	staleStart := time.Now().Add(-60 * 24 * time.Hour)
	staleEnd := time.Now().Add(-30 * 24 * time.Hour)
	ent.rows[knownUUID] = map[string]domain.PlusEntitlement{
		domain.EntitlementSourceTrial: {
			UserID: knownUUID, Source: domain.EntitlementSourceTrial, Status: domain.EntitlementStatusActive,
			PeriodStart: &staleStart, PeriodEnd: &staleEnd, Environment: "PRODUCTION",
		},
	}

	refundedAt := time.Now()
	paidEnd := time.Now().Add(5 * 24 * time.Hour)
	refundedSub := &domain.RCSubscriber{
		Entitlements: map[string]domain.RCEntitlement{},
		Subscriptions: map[string]domain.RCSubscription{
			"rc_monthly": {ExpiresDate: ptrTime(paidEnd), Store: "APP_STORE", RefundedAt: &refundedAt},
		},
	}
	svc := newBillingSvcWithDispatcher(ent, ev, map[string]bool{knownUUID: true}, refundedSub, disp)
	if err := processOne(svc, "evt-refund", "REFUND", knownUUID, "PRODUCTION", 300, "US"); err != nil {
		t.Fatalf("unexpected err: %v", err)
	}

	for _, et := range disp.emailTypes() {
		if et == "ended" {
			t.Fatalf("expired trial row must not trigger a phantom ended email; got %v", disp.emailTypes())
		}
	}
}

func TestTrialEmails_ShortTrial_WelcomeStillSent(t *testing.T) {
	// A 2-day trial is too short for the 3-day reminder but must still get a
	// welcome email. The old early-return guard skipped ALL emails for short trials.
	ent, ev := newFakeEntRepo(), newFakeEventRepo()
	start := time.Now()
	end := start.Add(48 * time.Hour) // < 3 days
	disp := &fakeTrialEmailDispatcher{}
	svc := newBillingSvcWithDispatcher(ent, ev, map[string]bool{knownUUID: true}, trialSubscriber(start, end), disp)

	if err := processOne(svc, "evt-short-trial", "INITIAL_PURCHASE", knownUUID, "PRODUCTION", 100, "US"); err != nil {
		t.Fatalf("unexpected err: %v", err)
	}

	types := disp.emailTypes()
	hasWelcome := false
	hasThreeDays := false
	for _, et := range types {
		switch et {
		case "welcome":
			hasWelcome = true
		case "threedays":
			hasThreeDays = true
		}
	}
	if !hasWelcome {
		t.Errorf("short trial must still dispatch the welcome email; got types: %v", types)
	}
	if hasThreeDays {
		t.Errorf("short trial must NOT dispatch the 3-day email; got types: %v", types)
	}
}

func TestTrialEmails_EndedDedupKey_DistinctAcrossYears(t *testing.T) {
	// The ended-email dedup key must use a unix timestamp, not a year-less date
	// string. "June 30" is the same string for 2025 and 2026 — the same user ending
	// a trial on the same calendar day in a different year must still receive the
	// second ended email.
	ent, ev := newFakeEntRepo(), newFakeEventRepo()
	disp := &fakeTrialEmailDispatcher{}

	// Phase 1: grant a trial and then expire it.
	start1 := time.Now()
	end1 := start1.Add(14 * 24 * time.Hour)
	trialSvc1 := newBillingSvcWithDispatcher(ent, ev, map[string]bool{knownUUID: true}, trialSubscriber(start1, end1), disp)
	if err := processOne(trialSvc1, "evt-grant-1", "INITIAL_PURCHASE", knownUUID, "PRODUCTION", 100, "US"); err != nil {
		t.Fatalf("grant: %v", err)
	}
	expiredSub1 := &domain.RCSubscriber{
		Entitlements:  map[string]domain.RCEntitlement{},
		Subscriptions: map[string]domain.RCSubscription{"rc_monthly": {ExpiresDate: ptrTime(end1), Store: "APP_STORE"}},
	}
	svc1 := newBillingSvcWithDispatcher(ent, ev, map[string]bool{knownUUID: true}, expiredSub1, disp)
	if err := processOne(svc1, "evt-expire-1", "EXPIRATION", knownUUID, "PRODUCTION", 200, "US"); err != nil {
		t.Fatalf("expire 1: %v", err)
	}

	var endedKey1 string
	for _, p := range disp.dispatched {
		if p.Data["email_type"] == "ended" {
			endedKey1 = p.DedupKey
			break
		}
	}
	if endedKey1 == "" {
		t.Fatal("expected an ended email from phase 1")
	}

	// Phase 2: grant a new trial with end2 = exactly one year after end1 but on the
	// same calendar date. The dedup key must differ because end2.Unix() != end1.Unix().
	disp.mu.Lock()
	disp.dispatched = nil
	disp.mu.Unlock()

	end2 := end1.AddDate(1, 0, 0) // same calendar date, different year
	start2 := end2.Add(-14 * 24 * time.Hour)
	trialSvc2 := newBillingSvcWithDispatcher(ent, ev, map[string]bool{knownUUID: true}, trialSubscriber(start2, end2), disp)
	if err := processOne(trialSvc2, "evt-grant-2", "INITIAL_PURCHASE", knownUUID, "PRODUCTION", 300, "US"); err != nil {
		t.Fatalf("grant 2: %v", err)
	}
	expiredSub2 := &domain.RCSubscriber{
		Entitlements:  map[string]domain.RCEntitlement{},
		Subscriptions: map[string]domain.RCSubscription{"rc_monthly": {ExpiresDate: ptrTime(end2), Store: "APP_STORE"}},
	}
	svc2 := newBillingSvcWithDispatcher(ent, ev, map[string]bool{knownUUID: true}, expiredSub2, disp)
	if err := processOne(svc2, "evt-expire-2", "EXPIRATION", knownUUID, "PRODUCTION", 400, "US"); err != nil {
		t.Fatalf("expire 2: %v", err)
	}

	var endedKey2 string
	for _, p := range disp.dispatched {
		if p.Data["email_type"] == "ended" {
			endedKey2 = p.DedupKey
			break
		}
	}
	if endedKey2 == "" {
		t.Fatal("expected an ended email from phase 2")
	}
	if endedKey1 == endedKey2 {
		t.Errorf("ended email dedup keys must differ across trial periods (unix-based), but both are %q", endedKey1)
	}
}

func TestTrialEmails_ResyncNewPeriod(t *testing.T) {
	// Verifies that the dedup key is scoped to periodEnd.Unix() so a re-grant
	// after cancellation creates fresh rows rather than silently hitting the
	// already-consumed key from the first grant.
	ent, ev := newFakeEntRepo(), newFakeEventRepo()
	disp := &fakeTrialEmailDispatcher{}

	// Phase 1: grant trial with periodEnd=T1.
	start1 := time.Now()
	end1 := start1.Add(14 * 24 * time.Hour)
	svc1 := newBillingSvcWithDispatcher(ent, ev, map[string]bool{knownUUID: true}, trialSubscriber(start1, end1), disp)
	if err := processOne(svc1, "evt-grant-1", "INITIAL_PURCHASE", knownUUID, "PRODUCTION", 100, "US"); err != nil {
		t.Fatalf("first grant: %v", err)
	}
	if got := disp.dispatchCount(); got != 3 {
		t.Fatalf("phase 1: expected 3 dispatches, got %d", got)
	}
	// All dedup keys must contain end1's unix timestamp.
	for _, p := range disp.dispatched {
		if p.DedupKey == "" {
			t.Errorf("phase 1: DedupKey must not be empty")
		}
	}
	phase1Keys := make([]string, len(disp.dispatched))
	for i, p := range disp.dispatched {
		phase1Keys[i] = p.DedupKey
	}

	// Reset dispatched for phase 2.
	disp.mu.Lock()
	disp.dispatched = nil
	disp.mu.Unlock()

	// Phase 2: re-grant with a different periodEnd=T2 (RC correction / new period).
	start2 := time.Now()
	end2 := start2.Add(7 * 24 * time.Hour) // shorter period → different Unix timestamp
	svc2 := newBillingSvcWithDispatcher(ent, ev, map[string]bool{knownUUID: true}, trialSubscriber(start2, end2), disp)
	if err := processOne(svc2, "evt-grant-2", "RENEWAL", knownUUID, "PRODUCTION", 200, "US"); err != nil {
		t.Fatalf("second grant: %v", err)
	}
	if got := disp.dispatchCount(); got != 3 {
		t.Fatalf("phase 2: expected 3 dispatches (fresh dedup keys), got %d", got)
	}
	// Phase 2 keys must differ from phase 1 keys (different period end).
	for _, p := range disp.dispatched {
		for _, k := range phase1Keys {
			if p.DedupKey == k {
				t.Errorf("phase 2 DedupKey %q collides with phase 1 key — dedup scoping broken", p.DedupKey)
			}
		}
	}
}

func TestGrantTrial_DurationFromConfig(t *testing.T) {
	// A non-positive PLUS_TRIAL_DURATION must fall back rather than grant a
	// window that has already expired at insert time.
	cases := []struct {
		name       string
		configured time.Duration
		want       time.Duration
	}{
		{"configured", 168 * time.Hour, 168 * time.Hour},
		{"unset falls back", 0, service.DefaultTrialDuration},
		{"negative falls back", -1 * time.Hour, service.DefaultTrialDuration},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			ent := newFakeEntRepo()
			cfg := billingCfg()
			cfg.PlusTrialDuration = tc.configured
			svc := service.NewBillingService(
				ent, newFakeEventRepo(), fakeUserFinder{}, fakeRCClient{},
				cfg, nil, nil, slog.New(slog.DiscardHandler),
			)

			before := time.Now().UTC()
			if err := svc.GrantTrial(context.Background(), knownUUID); err != nil {
				t.Fatal(err)
			}
			row, ok := ent.get(knownUUID, domain.EntitlementSourceTrial)
			if !ok {
				t.Fatal("no trial row written")
			}
			got := row.PeriodEnd.Sub(before)
			if got < tc.want-time.Minute || got > tc.want+time.Minute {
				t.Fatalf("trial window = %v, want ~%v", got, tc.want)
			}
		})
	}
}
