package service_test

import (
	"context"
	"fmt"
	"log/slog"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/shobi/raydar-backend/internal/domain"
	userRepo "github.com/shobi/raydar-backend/internal/repository/user"
	"github.com/shobi/raydar-backend/internal/service"
)

// --- Mock NotificationProvider ---

type mockNotificationProvider struct {
	mu      sync.Mutex
	sent    []domain.Notification
	sendErr *domain.ProviderError
}

func (m *mockNotificationProvider) Name() string { return "mock" }

func (m *mockNotificationProvider) SupportsType(_ domain.NotificationType) bool { return true }

func (m *mockNotificationProvider) Send(_ context.Context, n domain.Notification) (*domain.DeliveryReceipt, *domain.ProviderError) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.sendErr != nil {
		return nil, m.sendErr
	}
	m.sent = append(m.sent, n)
	return &domain.DeliveryReceipt{ReceiptID: "msg-1", Provider: "mock", SentAt: time.Now()}, nil
}

func (m *mockNotificationProvider) CheckStatus(_ context.Context, _ string) (*domain.DeliveryStatus, *domain.ProviderError) {
	return nil, nil
}

func (m *mockNotificationProvider) sentCount() int {
	m.mu.Lock()
	defer m.mu.Unlock()
	return len(m.sent)
}

func (m *mockNotificationProvider) lastSent() domain.Notification {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.sent[len(m.sent)-1]
}

// --- Mock SpendingTracker ---

type mockSpendingTracker struct {
	mu         sync.Mutex
	totals     map[string]float64
	found      map[string]bool
	addErr     error
	getErr     error
	setErr     error
	deleteNoop bool // when true, Delete is a no-op (simulates concurrent reseed)
}

func newMockSpendingTracker() *mockSpendingTracker {
	return &mockSpendingTracker{
		totals: make(map[string]float64),
		found:  make(map[string]bool),
	}
}

func spendKey(userID, baseCurrency, month string) string {
	return userID + ":" + baseCurrency + ":" + month
}

func (t *mockSpendingTracker) Add(_ context.Context, userID, baseCurrency, month string, amount float64) (float64, error) {
	t.mu.Lock()
	defer t.mu.Unlock()
	if t.addErr != nil {
		return 0, t.addErr
	}
	key := spendKey(userID, baseCurrency, month)
	t.totals[key] += amount
	return t.totals[key], nil
}

func (t *mockSpendingTracker) Get(_ context.Context, userID, baseCurrency, month string) (float64, bool, error) {
	t.mu.Lock()
	defer t.mu.Unlock()
	if t.getErr != nil {
		return 0, false, t.getErr
	}
	key := spendKey(userID, baseCurrency, month)
	total, ok := t.totals[key], t.found[key]
	return total, ok, nil
}

func (t *mockSpendingTracker) Set(_ context.Context, userID, baseCurrency, month string, total float64, _ time.Duration) error {
	t.mu.Lock()
	defer t.mu.Unlock()
	if t.setErr != nil {
		return t.setErr
	}
	key := spendKey(userID, baseCurrency, month)
	t.totals[key] = total
	t.found[key] = true
	return nil
}

func (t *mockSpendingTracker) Delete(_ context.Context, userID, baseCurrency, month string) error {
	t.mu.Lock()
	defer t.mu.Unlock()
	if t.deleteNoop {
		return nil
	}
	key := spendKey(userID, baseCurrency, month)
	delete(t.totals, key)
	delete(t.found, key)
	return nil
}

// --- Mock AlertDedup ---

type mockAlertDedup struct {
	mu   sync.Mutex
	keys map[string]bool
}

func newMockAlertDedup() *mockAlertDedup {
	return &mockAlertDedup{keys: make(map[string]bool)}
}

func (d *mockAlertDedup) AlreadySent(_ context.Context, key string) bool {
	d.mu.Lock()
	defer d.mu.Unlock()
	return d.keys[key]
}

func (d *mockAlertDedup) MarkSent(_ context.Context, key string, _ time.Duration) error {
	d.mu.Lock()
	defer d.mu.Unlock()
	d.keys[key] = true
	return nil
}

// --- Mock UserSettingsService (via mock user repo) ---

type notifMockUserRepo struct {
	settings *domain.UserSettings
}

func (r *notifMockUserRepo) FindByEmail(_ context.Context, _ string) (*userRepo.User, error) {
	return nil, nil
}
func (r *notifMockUserRepo) FindByID(_ context.Context, _ string) (*userRepo.User, error) {
	return nil, nil
}
func (r *notifMockUserRepo) Insert(_ context.Context, _, _ string) (string, error) {
	return "", nil
}
func (r *notifMockUserRepo) InsertSocialUser(_ context.Context, _, _, _ string) (string, error) {
	return "", nil
}
func (r *notifMockUserRepo) UpdatePasswordHash(_ context.Context, _, _ string) error {
	return nil
}
func (r *notifMockUserRepo) GetSettings(_ context.Context, _ string) (*domain.UserSettings, error) {
	if r.settings == nil {
		return nil, nil
	}
	return r.settings, nil
}
func (r *notifMockUserRepo) UpdateSettings(_ context.Context, _ string, _ domain.UpdateSettingsParams) (*domain.UserSettings, error) {
	return r.settings, nil
}
func (r *notifMockUserRepo) SetEmailVerified(_ context.Context, _ string, _ bool) error {
	return nil
}
func (r *notifMockUserRepo) SetOnboardingComplete(_ context.Context, _ string, _ bool) error {
	return nil
}

// --- Mock TransactionRepo ---

type mockTxnRepo struct {
	sumByCurrency    map[string]float64
	sumByCurrencyErr error
	sumCalls         atomic.Int32
}

func (r *mockTxnRepo) ExistsByMessageID(_ context.Context, _, _ string) (bool, error) {
	return false, nil
}
func (r *mockTxnRepo) Create(_ context.Context, _ domain.CreateTransactionParams) (*domain.Transaction, error) {
	return nil, nil
}
func (r *mockTxnRepo) FindByID(_ context.Context, _ string) (*domain.Transaction, error) {
	return nil, nil
}
func (r *mockTxnRepo) List(_ context.Context, _, _ string, _ int, _ domain.TransactionFilters) ([]domain.Transaction, error) {
	return nil, nil
}
func (r *mockTxnRepo) UpdateReview(_ context.Context, _, _ string, _ *string, _ *float64, _ *string) (*domain.Transaction, error) {
	return nil, nil
}
func (r *mockTxnRepo) ListReviewQueue(_ context.Context, _, _ string, _ int) ([]domain.Transaction, error) {
	return nil, nil
}
func (r *mockTxnRepo) CountReviewQueue(_ context.Context, _ string) (int, error) {
	return 0, nil
}
func (r *mockTxnRepo) SumByCurrency(_ context.Context, _ string, _, _ time.Time) (map[string]float64, error) {
	r.sumCalls.Add(1)
	if r.sumByCurrencyErr != nil {
		return nil, r.sumByCurrencyErr
	}
	return r.sumByCurrency, nil
}
func (r *mockTxnRepo) SumByCategoryAndCurrency(_ context.Context, _ string, _, _ time.Time) ([]domain.CategoryCurrencySum, error) {
	return nil, nil
}

// --- Helpers ---

func defaultSettings() *domain.UserSettings {
	return &domain.UserSettings{
		Timezone:     "UTC",
		DateFormat:   "yyyy-MM-dd",
		BaseCurrency: "USD",
		NotificationPreferences: domain.NotificationPreferences{
			SpendingAlerts:            true,
			LargeTransactionThreshold: 100.0,
			MonthlySpendingLimit:      1000.0,
		},
	}
}

func newTestTransactionService(
	prov *mockNotificationProvider,
	settings *domain.UserSettings,
	erProv *mockExchangeRateProvider,
	cache *mockRateCache,
	txnRepo *mockTxnRepo,
	tracker *mockSpendingTracker,
	dedup *mockAlertDedup,
) *service.TransactionService {
	uRepo := &notifMockUserRepo{settings: settings}
	uSettingsSvc := service.NewUserSettingsService(uRepo, slog.New(slog.DiscardHandler))

	var erSvc *service.ExchangeRateService
	if erProv != nil && cache != nil {
		erSvc = service.NewExchangeRateService(erProv, cache, 24*time.Hour, slog.New(slog.DiscardHandler))
	}

	notifSvc := service.NewNotificationService(
		prov, dedup,
		slog.New(slog.DiscardHandler),
	)

	return service.NewTransactionService(txnRepo, nil, nil, erSvc, uSettingsSvc, notifSvc, tracker, slog.New(slog.DiscardHandler))
}

func baseTxn() *domain.Transaction {
	merchant := "Test Store"
	return &domain.Transaction{
		ID:               "txn-1",
		UserID:           "user-1",
		Amount:           150.0,
		OriginalCurrency: "USD",
		MerchantName:     &merchant,
		TransactionDate:  time.Now(),
	}
}

// ============================================================
// Large Transaction Tests
// ============================================================

func TestCheckLargeTransaction_BelowThreshold(t *testing.T) {
	prov := &mockNotificationProvider{}
	txn := baseTxn()
	txn.Amount = 50.0 // below 100 threshold

	svc := newTestTransactionService(prov, defaultSettings(), nil, nil, &mockTxnRepo{}, newMockSpendingTracker(), newMockAlertDedup())
	svc.CheckLargeTransaction(t.Context(), "user-1", txn)

	if prov.sentCount() != 0 {
		t.Errorf("expected no alerts, got %d", prov.sentCount())
	}
}

func TestCheckLargeTransaction_AtThreshold(t *testing.T) {
	prov := &mockNotificationProvider{}
	txn := baseTxn()
	txn.Amount = 100.0 // exactly at threshold

	svc := newTestTransactionService(prov, defaultSettings(), nil, nil, &mockTxnRepo{}, newMockSpendingTracker(), newMockAlertDedup())
	svc.CheckLargeTransaction(t.Context(), "user-1", txn)

	if prov.sentCount() != 1 {
		t.Fatalf("expected 1 alert, got %d", prov.sentCount())
	}
}

func TestCheckLargeTransaction_AlertsDisabled(t *testing.T) {
	prov := &mockNotificationProvider{}
	settings := defaultSettings()
	settings.NotificationPreferences.SpendingAlerts = false
	txn := baseTxn()

	svc := newTestTransactionService(prov, settings, nil, nil, &mockTxnRepo{}, newMockSpendingTracker(), newMockAlertDedup())
	svc.CheckLargeTransaction(t.Context(), "user-1", txn)

	if prov.sentCount() != 0 {
		t.Errorf("expected no alerts when disabled, got %d", prov.sentCount())
	}
}

func TestCheckLargeTransaction_ZeroThreshold(t *testing.T) {
	prov := &mockNotificationProvider{}
	settings := defaultSettings()
	settings.NotificationPreferences.LargeTransactionThreshold = 0
	txn := baseTxn()

	svc := newTestTransactionService(prov, settings, nil, nil, &mockTxnRepo{}, newMockSpendingTracker(), newMockAlertDedup())
	svc.CheckLargeTransaction(t.Context(), "user-1", txn)

	if prov.sentCount() != 0 {
		t.Errorf("expected no alerts with zero threshold, got %d", prov.sentCount())
	}
}

func TestCheckLargeTransaction_DedupPreventsRepeat(t *testing.T) {
	prov := &mockNotificationProvider{}
	dedup := newMockAlertDedup()
	dedup.keys["raydar:txn_alert:user-1:txn-1"] = true // already sent
	txn := baseTxn()

	svc := newTestTransactionService(prov, defaultSettings(), nil, nil, &mockTxnRepo{}, newMockSpendingTracker(), dedup)
	svc.CheckLargeTransaction(t.Context(), "user-1", txn)

	if prov.sentCount() != 0 {
		t.Errorf("expected no duplicate alert, got %d", prov.sentCount())
	}
}

func TestCheckLargeTransaction_ConvertsCurrency(t *testing.T) {
	prov := &mockNotificationProvider{}
	erProv := &mockExchangeRateProvider{fetchAllRates: defaultRates()}
	cache := newMockRateCache()

	txn := baseTxn()
	txn.Amount = 20000           // 20000 KES
	txn.OriginalCurrency = "KES" // ~130 USD at 153.50

	svc := newTestTransactionService(prov, defaultSettings(), erProv, cache, &mockTxnRepo{}, newMockSpendingTracker(), newMockAlertDedup())
	svc.CheckLargeTransaction(t.Context(), "user-1", txn)

	if prov.sentCount() != 1 {
		t.Fatalf("expected 1 alert after currency conversion, got %d", prov.sentCount())
	}
}

func TestCheckLargeTransaction_ConversionFails_NoAlert(t *testing.T) {
	prov := &mockNotificationProvider{}
	erProv := &mockExchangeRateProvider{
		fetchAllErr: domain.NewUnavailableError("mock", "FetchAllRates", fmt.Errorf("timeout")),
	}
	cache := newMockRateCache()

	txn := baseTxn()
	txn.Amount = 20000
	txn.OriginalCurrency = "KES"

	svc := newTestTransactionService(prov, defaultSettings(), erProv, cache, &mockTxnRepo{}, newMockSpendingTracker(), newMockAlertDedup())
	svc.CheckLargeTransaction(t.Context(), "user-1", txn)

	if prov.sentCount() != 0 {
		t.Errorf("expected no alert when conversion fails, got %d", prov.sentCount())
	}
}

func TestCheckLargeTransaction_SameCurrency(t *testing.T) {
	prov := &mockNotificationProvider{}
	txn := baseTxn()
	txn.Amount = 150.0
	txn.OriginalCurrency = "USD" // same as base

	svc := newTestTransactionService(prov, defaultSettings(), nil, nil, &mockTxnRepo{}, newMockSpendingTracker(), newMockAlertDedup())
	svc.CheckLargeTransaction(t.Context(), "user-1", txn)

	if prov.sentCount() != 1 {
		t.Fatalf("expected 1 alert for same-currency txn, got %d", prov.sentCount())
	}
}

func TestCheckLargeTransaction_TopicFormat(t *testing.T) {
	prov := &mockNotificationProvider{}
	txn := baseTxn()

	svc := newTestTransactionService(prov, defaultSettings(), nil, nil, &mockTxnRepo{}, newMockSpendingTracker(), newMockAlertDedup())
	svc.CheckLargeTransaction(t.Context(), "user-1", txn)

	if prov.sentCount() != 1 {
		t.Fatalf("expected 1 alert, got %d", prov.sentCount())
	}
	if prov.lastSent().Topic != "user-user-1-alerts" {
		t.Errorf("topic = %q, want %q", prov.lastSent().Topic, "user-user-1-alerts")
	}
}

func TestCheckLargeTransaction_IncludesMerchant(t *testing.T) {
	prov := &mockNotificationProvider{}
	txn := baseTxn()
	merchant := "Naivas Supermarket"
	txn.MerchantName = &merchant

	svc := newTestTransactionService(prov, defaultSettings(), nil, nil, &mockTxnRepo{}, newMockSpendingTracker(), newMockAlertDedup())
	svc.CheckLargeTransaction(t.Context(), "user-1", txn)

	if prov.sentCount() != 1 {
		t.Fatalf("expected 1 alert, got %d", prov.sentCount())
	}
	body := prov.lastSent().Body
	if !strings.Contains(body, "Naivas Supermarket") {
		t.Errorf("body should include merchant name, got: %q", body)
	}
}

// ============================================================
// Monthly Spending Tests
// ============================================================

func TestCheckMonthlySpending_BelowThreshold(t *testing.T) {
	prov := &mockNotificationProvider{}
	tracker := newMockSpendingTracker()
	// Pre-seed: warm hit at 500 of 1000 limit
	now := time.Now().UTC()
	month := now.Format("2006-01")
	tracker.totals[spendKey("user-1", "USD", month)] = 500.0
	tracker.found[spendKey("user-1", "USD", month)] = true

	txn := baseTxn()
	txn.Amount = 50.0 // total becomes 550, well below 80% (800)

	svc := newTestTransactionService(prov, defaultSettings(), nil, nil, &mockTxnRepo{}, tracker, newMockAlertDedup())
	svc.CheckMonthlySpending(t.Context(), "user-1", txn, false)

	if prov.sentCount() != 0 {
		t.Errorf("expected no alert below 80%%, got %d", prov.sentCount())
	}
}

func TestCheckMonthlySpending_Approaching(t *testing.T) {
	prov := &mockNotificationProvider{}
	tracker := newMockSpendingTracker()
	now := time.Now().UTC()
	month := now.Format("2006-01")
	tracker.totals[spendKey("user-1", "USD", month)] = 750.0
	tracker.found[spendKey("user-1", "USD", month)] = true

	txn := baseTxn()
	txn.Amount = 100.0 // total becomes 850, >= 80% (800) but < 100% (1000)

	svc := newTestTransactionService(prov, defaultSettings(), nil, nil, &mockTxnRepo{}, tracker, newMockAlertDedup())
	svc.CheckMonthlySpending(t.Context(), "user-1", txn, false)

	if prov.sentCount() != 1 {
		t.Fatalf("expected 1 approaching alert, got %d", prov.sentCount())
	}
	n := prov.lastSent()
	if n.Data["level"] != "approaching" {
		t.Errorf("level = %q, want %q", n.Data["level"], "approaching")
	}
}

func TestCheckMonthlySpending_Exceeded(t *testing.T) {
	prov := &mockNotificationProvider{}
	tracker := newMockSpendingTracker()
	now := time.Now().UTC()
	month := now.Format("2006-01")
	tracker.totals[spendKey("user-1", "USD", month)] = 900.0
	tracker.found[spendKey("user-1", "USD", month)] = true

	txn := baseTxn()
	txn.Amount = 150.0 // total becomes 1050, >= 100% (1000)

	svc := newTestTransactionService(prov, defaultSettings(), nil, nil, &mockTxnRepo{}, tracker, newMockAlertDedup())
	svc.CheckMonthlySpending(t.Context(), "user-1", txn, false)

	if prov.sentCount() != 1 {
		t.Fatalf("expected 1 exceeded alert, got %d", prov.sentCount())
	}
	n := prov.lastSent()
	if n.Data["level"] != "exceeded" {
		t.Errorf("level = %q, want %q", n.Data["level"], "exceeded")
	}
}

func TestCheckMonthlySpending_ZeroLimit(t *testing.T) {
	prov := &mockNotificationProvider{}
	settings := defaultSettings()
	settings.NotificationPreferences.MonthlySpendingLimit = 0
	txn := baseTxn()

	svc := newTestTransactionService(prov, settings, nil, nil, &mockTxnRepo{}, newMockSpendingTracker(), newMockAlertDedup())
	svc.CheckMonthlySpending(t.Context(), "user-1", txn, false)

	if prov.sentCount() != 0 {
		t.Errorf("expected no alert with zero limit, got %d", prov.sentCount())
	}
}

func TestCheckMonthlySpending_ColdStart_SeedsFromSQL(t *testing.T) {
	prov := &mockNotificationProvider{}
	erProv := &mockExchangeRateProvider{fetchAllRates: defaultRates()}
	cache := newMockRateCache()
	tracker := newMockSpendingTracker()
	// tracker has no data — cold start

	// SQL sum already includes the current txn (persisted before CheckMonthlySpending runs)
	txnRepo := &mockTxnRepo{
		sumByCurrency: map[string]float64{"USD": 1050.0},
	}

	txn := baseTxn()
	txn.Amount = 150.0 // not added again on cold start; seed total (1050) used directly

	svc := newTestTransactionService(prov, defaultSettings(), erProv, cache, txnRepo, tracker, newMockAlertDedup())
	svc.CheckMonthlySpending(t.Context(), "user-1", txn, false)

	if prov.sentCount() != 1 {
		t.Fatalf("expected 1 alert after cold start seed, got %d", prov.sentCount())
	}
	if prov.lastSent().Data["level"] != "exceeded" {
		t.Errorf("level = %q, want %q", prov.lastSent().Data["level"], "exceeded")
	}
}

func TestCheckMonthlySpending_ColdStart_ConvertsBatch(t *testing.T) {
	prov := &mockNotificationProvider{}
	erProv := &mockExchangeRateProvider{fetchAllRates: defaultRates()}
	cache := newMockRateCache()
	tracker := newMockSpendingTracker()

	// SQL sum already includes the current txn; ~100 + 900 = ~1000 USD total
	txnRepo := &mockTxnRepo{
		sumByCurrency: map[string]float64{
			"KES": 15350.0, // ~100 USD at 153.50
			"USD": 900.0,
		},
	}

	txn := baseTxn()
	txn.Amount = 50.0 // not added again on cold start; seed total (~1000) used directly

	svc := newTestTransactionService(prov, defaultSettings(), erProv, cache, txnRepo, tracker, newMockAlertDedup())
	svc.CheckMonthlySpending(t.Context(), "user-1", txn, false)

	if prov.sentCount() != 1 {
		t.Fatalf("expected 1 alert after batch conversion seed, got %d", prov.sentCount())
	}
}

func TestCheckMonthlySpending_ColdStart_NoDoubleCount(t *testing.T) {
	// Regression: on cold start the SQL sum already includes the current txn.
	// If the code incorrectly calls Add after seeding, the txn amount is counted
	// twice, pushing the total over the 80% threshold and firing a spurious alert.
	prov := &mockNotificationProvider{}
	erProv := &mockExchangeRateProvider{fetchAllRates: defaultRates()}
	cache := newMockRateCache()
	tracker := newMockSpendingTracker()
	// tracker has no data — cold start

	// SQL sum is 799 (includes the current 50 txn).
	// 799 < 800 (80% of 1000 limit) → no alert expected.
	// But if Add is called: 799 + 50 = 849 >= 800 → spurious alert.
	txnRepo := &mockTxnRepo{
		sumByCurrency: map[string]float64{"USD": 799.0},
	}

	txn := baseTxn()
	txn.Amount = 50.0

	svc := newTestTransactionService(prov, defaultSettings(), erProv, cache, txnRepo, tracker, newMockAlertDedup())
	svc.CheckMonthlySpending(t.Context(), "user-1", txn, false)

	if prov.sentCount() != 0 {
		t.Errorf("expected no alert (seed=799 < 80%% of 1000), got %d — double-counting bug?", prov.sentCount())
	}
}

func TestCheckMonthlySpending_WarmHit(t *testing.T) {
	prov := &mockNotificationProvider{}
	tracker := newMockSpendingTracker()
	now := time.Now().UTC()
	month := now.Format("2006-01")
	tracker.totals[spendKey("user-1", "USD", month)] = 850.0
	tracker.found[spendKey("user-1", "USD", month)] = true

	txnRepo := &mockTxnRepo{
		sumByCurrency: map[string]float64{"USD": 9999.0}, // should NOT be used
	}

	txn := baseTxn()
	txn.Amount = 100.0 // total becomes 950, >= 80%

	svc := newTestTransactionService(prov, defaultSettings(), nil, nil, txnRepo, tracker, newMockAlertDedup())
	svc.CheckMonthlySpending(t.Context(), "user-1", txn, false)

	if prov.sentCount() != 1 {
		t.Fatalf("expected 1 alert from warm cache, got %d", prov.sentCount())
	}
}

func TestCheckMonthlySpending_DedupPreventsRepeat(t *testing.T) {
	prov := &mockNotificationProvider{}
	tracker := newMockSpendingTracker()
	now := time.Now().UTC()
	month := now.Format("2006-01")
	tracker.totals[spendKey("user-1", "USD", month)] = 900.0
	tracker.found[spendKey("user-1", "USD", month)] = true

	dedup := newMockAlertDedup()
	dedup.keys[fmt.Sprintf("raydar:monthly_alert:user-1:%s:exceeded", month)] = true

	txn := baseTxn()
	txn.Amount = 150.0

	svc := newTestTransactionService(prov, defaultSettings(), nil, nil, &mockTxnRepo{}, tracker, dedup)
	svc.CheckMonthlySpending(t.Context(), "user-1", txn, false)

	if prov.sentCount() != 0 {
		t.Errorf("expected no duplicate monthly alert, got %d", prov.sentCount())
	}
}

func TestCheckMonthlySpending_ConversionFails_NoAlert(t *testing.T) {
	prov := &mockNotificationProvider{}
	erProv := &mockExchangeRateProvider{
		fetchAllErr: domain.NewUnavailableError("mock", "FetchAllRates", fmt.Errorf("timeout")),
	}
	cache := newMockRateCache()

	txn := baseTxn()
	txn.OriginalCurrency = "KES"

	svc := newTestTransactionService(prov, defaultSettings(), erProv, cache, &mockTxnRepo{}, newMockSpendingTracker(), newMockAlertDedup())
	svc.CheckMonthlySpending(t.Context(), "user-1", txn, false)

	if prov.sentCount() != 0 {
		t.Errorf("expected no alert when conversion fails, got %d", prov.sentCount())
	}
}

func TestCheckMonthlySpending_ColdStart_ConcurrentNoRace(t *testing.T) {
	prov := &mockNotificationProvider{}
	erProv := &mockExchangeRateProvider{fetchAllRates: defaultRates()}
	cache := newMockRateCache()
	tracker := newMockSpendingTracker()
	txnRepo := &mockTxnRepo{
		sumByCurrency: map[string]float64{"USD": 1050.0},
	}

	svc := newTestTransactionService(prov, defaultSettings(), erProv, cache, txnRepo, tracker, newMockAlertDedup())

	const N = 5
	var wg sync.WaitGroup
	wg.Add(N)

	barrier := make(chan struct{})
	for i := 0; i < N; i++ {
		go func() {
			defer wg.Done()
			<-barrier
			txn := baseTxn()
			txn.ID = fmt.Sprintf("txn-%d", i)
			svc.CheckMonthlySpending(t.Context(), "user-1", txn, false)
		}()
	}

	close(barrier)
	wg.Wait()

	calls := txnRepo.sumCalls.Load()
	if calls != 1 {
		t.Errorf("expected 1 SumByCurrency call (singleflight dedup), got %d", calls)
	}

	now := time.Now().UTC()
	month := now.Format("2006-01")
	total, found, err := tracker.Get(context.Background(), "user-1", "USD", month)
	if err != nil {
		t.Fatalf("tracker.Get error: %v", err)
	}
	if !found {
		t.Fatal("expected tracker to have seeded data")
		return
	}
	if total < 1050.0 {
		t.Errorf("expected seeded total >= 1050, got %.2f (stale undercount)", total)
	}
}

// ============================================================
// ForceColdStart Tests
// ============================================================

func TestCheckMonthlySpending_ForceColdStart_ReseedsAndAlerts(t *testing.T) {
	prov := &mockNotificationProvider{}
	erProv := &mockExchangeRateProvider{fetchAllRates: defaultRates()}
	cache := newMockRateCache()
	tracker := newMockSpendingTracker()
	now := time.Now().UTC()
	month := now.Format("2006-01")

	// Stale cache says 500 (below threshold)
	tracker.totals[spendKey("user-1", "USD", month)] = 500.0
	tracker.found[spendKey("user-1", "USD", month)] = true

	// DB reflects corrected total that crosses threshold
	txnRepo := &mockTxnRepo{
		sumByCurrency: map[string]float64{"USD": 1050.0},
	}

	svc := newTestTransactionService(prov, defaultSettings(), erProv, cache, txnRepo, tracker, newMockAlertDedup())
	svc.CheckMonthlySpending(t.Context(), "user-1", nil, true)

	if prov.sentCount() != 1 {
		t.Fatalf("expected 1 alert after force cold start, got %d", prov.sentCount())
	}
	if prov.lastSent().Data["level"] != "exceeded" {
		t.Errorf("level = %q, want %q", prov.lastSent().Data["level"], "exceeded")
	}
}

func TestCheckMonthlySpending_ForceColdStart_BelowThreshold(t *testing.T) {
	prov := &mockNotificationProvider{}
	erProv := &mockExchangeRateProvider{fetchAllRates: defaultRates()}
	cache := newMockRateCache()
	tracker := newMockSpendingTracker()
	now := time.Now().UTC()
	month := now.Format("2006-01")

	// Stale cache
	tracker.totals[spendKey("user-1", "USD", month)] = 900.0
	tracker.found[spendKey("user-1", "USD", month)] = true

	// DB reflects corrected total below threshold
	txnRepo := &mockTxnRepo{
		sumByCurrency: map[string]float64{"USD": 400.0},
	}

	svc := newTestTransactionService(prov, defaultSettings(), erProv, cache, txnRepo, tracker, newMockAlertDedup())
	svc.CheckMonthlySpending(t.Context(), "user-1", nil, true)

	if prov.sentCount() != 0 {
		t.Errorf("expected no alert when reseeded total is below threshold, got %d", prov.sentCount())
	}
}

func TestCheckMonthlySpending_ForceColdStart_DedupPreventsRepeat(t *testing.T) {
	prov := &mockNotificationProvider{}
	erProv := &mockExchangeRateProvider{fetchAllRates: defaultRates()}
	cache := newMockRateCache()
	tracker := newMockSpendingTracker()
	now := time.Now().UTC()
	month := now.Format("2006-01")

	dedup := newMockAlertDedup()
	dedup.keys[fmt.Sprintf("raydar:monthly_alert:user-1:%s:exceeded", month)] = true

	txnRepo := &mockTxnRepo{
		sumByCurrency: map[string]float64{"USD": 1050.0},
	}

	svc := newTestTransactionService(prov, defaultSettings(), erProv, cache, txnRepo, tracker, dedup)
	svc.CheckMonthlySpending(t.Context(), "user-1", nil, true)

	if prov.sentCount() != 0 {
		t.Errorf("expected no duplicate alert on force cold start, got %d", prov.sentCount())
	}
}

func TestCheckMonthlySpending_ForceColdStart_ConcurrentReseed(t *testing.T) {
	// Regression: when forceColdStart=true, Delete removes the cache key, but a
	// concurrent ingestion goroutine re-seeds it before our Get. The old code
	// would enter the else branch and dereference *convertedAmount (nil) → panic.
	prov := &mockNotificationProvider{}
	tracker := newMockSpendingTracker()
	now := time.Now().UTC()
	month := now.Format("2006-01")

	// Simulate a concurrent process re-populating the cache between Delete and Get.
	// The tracker already has data, so Get returns found=true after Delete would have
	// cleared it — but since we're calling with forceColdStart, Delete runs first,
	// and we pre-seed here to mimic the race window.
	tracker.totals[spendKey("user-1", "USD", month)] = 1050.0
	tracker.found[spendKey("user-1", "USD", month)] = true

	// Override Delete to be a no-op so the pre-seeded data survives, simulating
	// a concurrent process repopulating between Delete and Get.
	tracker.deleteNoop = true

	svc := newTestTransactionService(prov, defaultSettings(), nil, nil, &mockTxnRepo{}, tracker, newMockAlertDedup())

	// txn=nil with forceColdStart=true — convertedAmount stays nil.
	// Must not panic.
	svc.CheckMonthlySpending(t.Context(), "user-1", nil, true)

	// The cached total (1050) exceeds the 1000 limit → should fire an exceeded alert.
	if prov.sentCount() != 1 {
		t.Fatalf("expected 1 alert from concurrent reseed, got %d", prov.sentCount())
	}
	if prov.lastSent().Data["level"] != "exceeded" {
		t.Errorf("level = %q, want %q", prov.lastSent().Data["level"], "exceeded")
	}
}
