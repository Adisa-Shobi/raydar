package service_test

import (
	"context"
	"errors"
	"log/slog"
	"strconv"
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
	rows           map[string]map[string]domain.PlusEntitlement // userID -> source -> ent
	upsertErr      error
	createTrialErr error
	expireErr      error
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
		RCProductID: p.RCProductID, IsFamilyShare: p.IsFamilyShare,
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
		if src != domain.EntitlementSourcePaid {
			continue
		}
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

func (f *fakeEntRepo) CreateTrial(_ context.Context, p plusentitlement.TrialParams) (bool, error) {
	if f.createTrialErr != nil {
		return false, f.createTrialErr
	}
	if f.rows[p.UserID] == nil {
		f.rows[p.UserID] = map[string]domain.PlusEntitlement{}
	}
	if _, ok := f.rows[p.UserID][domain.EntitlementSourceTrial]; ok {
		return false, nil // lifetime-once: trial already exists
	}
	f.rows[p.UserID][domain.EntitlementSourceTrial] = domain.PlusEntitlement{
		UserID: p.UserID, Source: domain.EntitlementSourceTrial, Status: domain.EntitlementStatusActive,
		PeriodStart: &p.PeriodStart, PeriodEnd: &p.PeriodEnd, WillRenew: false, Environment: p.Environment,
	}
	return true, nil
}

func (f *fakeEntRepo) ExpireTrials(_ context.Context, now time.Time) (int64, error) {
	if f.expireErr != nil {
		return 0, f.expireErr
	}
	var n int64
	for userID, bySource := range f.rows {
		e, ok := bySource[domain.EntitlementSourceTrial]
		if !ok || e.Status != domain.EntitlementStatusActive || e.PeriodEnd == nil {
			continue
		}
		if !e.PeriodEnd.After(now) { // period_end <= now
			e.Status = domain.EntitlementStatusExpiredTrial
			e.WillRenew = false
			f.rows[userID][domain.EntitlementSourceTrial] = e
			n++
		}
	}
	return n, nil
}

func (f *fakeEntRepo) ExpireTrialForUser(_ context.Context, userID string) error {
	if f.expireErr != nil {
		return f.expireErr
	}
	e, ok := f.rows[userID][domain.EntitlementSourceTrial]
	if ok && e.Status == domain.EntitlementStatusActive {
		e.Status = domain.EntitlementStatusExpiredTrial
		e.WillRenew = false
		f.rows[userID][domain.EntitlementSourceTrial] = e
	}
	return nil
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
	}
}

const testTrialDuration = 7 * 24 * time.Hour

func plusCfg() config.PlusConfig {
	return config.PlusConfig{TrialDuration: testTrialDuration, TrialSweepInterval: 24 * time.Hour}
}

func newBillingSvc(ent *fakeEntRepo, ev *fakeEventRepo, users map[string]bool, sub *domain.RCSubscriber, rcErr *domain.ProviderError) *service.BillingService {
	return service.NewBillingService(
		ent, ev, fakeUserFinder{known: users},
		fakeRCClient{sub: sub, err: rcErr},
		billingCfg(), plusCfg(), nil, slog.New(slog.DiscardHandler),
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
	svc := service.NewBillingService(newFakeEntRepo(), newFakeEventRepo(), fakeUserFinder{}, fakeRCClient{}, config.RevenueCatConfig{}, config.PlusConfig{}, nil, slog.New(slog.DiscardHandler))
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

func TestResolveEntitlement_Priority(t *testing.T) {
	// Paid outranks trial when both are active.
	ent := newFakeEntRepo()
	future := time.Now().Add(time.Hour)
	ent.rows[knownUUID] = map[string]domain.PlusEntitlement{
		domain.EntitlementSourcePaid:  {UserID: knownUUID, Source: "paid", Status: "active", PeriodEnd: &future, Environment: "PRODUCTION"},
		domain.EntitlementSourceTrial: {UserID: knownUUID, Source: "trial", Status: "active", PeriodEnd: &future, Environment: "PRODUCTION"},
	}
	svc := newBillingSvc(ent, newFakeEventRepo(), nil, nil, nil)
	st, err := svc.ResolveEntitlement(context.Background(), knownUUID)
	if err != nil {
		t.Fatal(err)
	}
	if !st.HasPlus || st.Source != domain.EntitlementSourcePaid {
		t.Fatalf("paid must win over trial; got has_plus=%v source=%q", st.HasPlus, st.Source)
	}
}

func TestResolveEntitlement_Trial(t *testing.T) {
	ent := newFakeEntRepo()
	future := time.Now().Add(time.Hour)
	ent.rows[knownUUID] = map[string]domain.PlusEntitlement{
		domain.EntitlementSourceTrial: {UserID: knownUUID, Source: "trial", Status: "active", PeriodEnd: &future, Environment: "PRODUCTION"},
	}
	svc := newBillingSvc(ent, newFakeEventRepo(), nil, nil, nil)
	st, err := svc.ResolveEntitlement(context.Background(), knownUUID)
	if err != nil {
		t.Fatal(err)
	}
	if !st.HasPlus || st.Source != domain.EntitlementSourceTrial || !st.InTrial {
		t.Fatalf("trial should resolve has_plus=true source=trial in_trial=true; got %+v", st)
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
