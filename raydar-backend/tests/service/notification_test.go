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

	"github.com/shopspring/decimal"

	"github.com/google/uuid"

	"github.com/shobi/raydar-backend/internal/domain"
	mailerPkg "github.com/shobi/raydar-backend/internal/mailer"
	notifrepo "github.com/shobi/raydar-backend/internal/repository/notification"
	txnrepo "github.com/shobi/raydar-backend/internal/repository/transaction"
	userRepo "github.com/shobi/raydar-backend/internal/repository/user"
	"github.com/shobi/raydar-backend/internal/service"
)

// --- Mock notification provider + repository ---
//
// Dispatch no longer calls the push provider synchronously — it writes a queued
// delivery row that the worker later sends. This fake implements BOTH the push
// provider and the notification repository so the existing assertions keep working:
// sentCount() counts queued push deliveries, lastSent() reflects the last inserted
// notification, and dedup is enforced on dedup_key (seed() pre-marks one as sent).
type mockNotificationProvider struct {
	mu             sync.Mutex
	seen           map[string]bool // dedup keys already inserted
	lastInserted   *notifrepo.InsertParams
	lastDeliverAt  *time.Time // deliver_at of the last queued push delivery
	queuedPush     int
	nextID         int
	lastNotifiedAt map[string]time.Time // category -> override for LastNotifiedAt
}

// setLastNotified seeds LastNotifiedAt(category) for frequency-cap tests.
func (m *mockNotificationProvider) setLastNotified(category string, at time.Time) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.lastNotifiedAt == nil {
		m.lastNotifiedAt = make(map[string]time.Time)
	}
	m.lastNotifiedAt[category] = at
}

// --- notification.NotificationProvider (Send is unused: the worker isn't run) ---

func (m *mockNotificationProvider) Name() string                                { return "mock" }
func (m *mockNotificationProvider) SupportsType(_ domain.NotificationType) bool { return true }

func (m *mockNotificationProvider) Send(_ context.Context, _ domain.Notification) (*domain.DeliveryReceipt, *domain.ProviderError) {
	return &domain.DeliveryReceipt{ReceiptID: "msg-1", Provider: "mock", SentAt: time.Now()}, nil
}

func (m *mockNotificationProvider) CheckStatus(_ context.Context, _ string) (*domain.DeliveryStatus, *domain.ProviderError) {
	return nil, nil
}

// --- notifrepo.Repository ---

func (m *mockNotificationProvider) InsertNotification(_ context.Context, p notifrepo.InsertParams) (bool, string, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.seen == nil {
		m.seen = make(map[string]bool)
	}
	if p.DedupKey != "" && m.seen[p.DedupKey] {
		return false, "", nil // dedup: no re-insert, no re-send
	}
	if p.DedupKey != "" {
		m.seen[p.DedupKey] = true
	}
	m.nextID++
	cp := p
	m.lastInserted = &cp
	return true, fmt.Sprintf("n%d", m.nextID), nil
}

func (m *mockNotificationProvider) InsertDelivery(_ context.Context, _, channel, status string, deliverAt *time.Time) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if channel == domain.ChannelPush && status == notifrepo.StatusQueued {
		m.queuedPush++
		m.lastDeliverAt = deliverAt
	}
	return nil
}

func (m *mockNotificationProvider) ClaimDueDeliveries(_ context.Context, _ int, _ time.Duration) ([]notifrepo.DueDelivery, error) {
	return nil, nil
}
func (m *mockNotificationProvider) CancelDeliveries(_ context.Context, _, _ string) (int, error) {
	return 0, nil
}
func (m *mockNotificationProvider) MarkSent(_ context.Context, _, _, _ string) error { return nil }
func (m *mockNotificationProvider) MarkFailed(_ context.Context, _ string, _ int, _ *time.Time, _ string) error {
	return nil
}
func (m *mockNotificationProvider) List(_ context.Context, _, _ string, _ int) ([]notifrepo.Item, error) {
	return nil, nil
}
func (m *mockNotificationProvider) UnreadCount(_ context.Context, _ string) (int, error) {
	return 0, nil
}
func (m *mockNotificationProvider) LastNotifiedAt(_ context.Context, _, category string) (*time.Time, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	t, ok := m.lastNotifiedAt[category]
	if !ok {
		return nil, nil
	}
	return &t, nil
}
func (m *mockNotificationProvider) MarkRead(_ context.Context, _, _ string) error { return nil }
func (m *mockNotificationProvider) MarkAllRead(_ context.Context, _ string) error { return nil }
func (m *mockNotificationProvider) Archive(_ context.Context, _, _ string) error  { return nil }

// --- assertion helpers ---

func (m *mockNotificationProvider) sentCount() int {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.queuedPush
}

func (m *mockNotificationProvider) lastSent() domain.Notification {
	m.mu.Lock()
	defer m.mu.Unlock()
	p := m.lastInserted
	return domain.Notification{
		Type:  domain.NotificationPush,
		Topic: domain.AlertTopicForUser(p.UserID),
		Title: p.Title,
		Body:  p.Body,
		Data:  p.Data,
	}
}

func (m *mockNotificationProvider) seed(dedupKey string) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.seen == nil {
		m.seen = make(map[string]bool)
	}
	m.seen[dedupKey] = true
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

func (t *mockSpendingTracker) Add(_ context.Context, userID, baseCurrency, month string, amount decimal.Decimal, _ int32) (decimal.Decimal, error) {
	t.mu.Lock()
	defer t.mu.Unlock()
	if t.addErr != nil {
		return decimal.Zero, t.addErr
	}
	key := spendKey(userID, baseCurrency, month)
	t.totals[key] += amount.InexactFloat64()
	return decimal.NewFromFloat(t.totals[key]), nil
}

func (t *mockSpendingTracker) Get(_ context.Context, userID, baseCurrency, month string, _ int32) (decimal.Decimal, bool, error) {
	t.mu.Lock()
	defer t.mu.Unlock()
	if t.getErr != nil {
		return decimal.Zero, false, t.getErr
	}
	key := spendKey(userID, baseCurrency, month)
	total, ok := t.totals[key], t.found[key]
	return decimal.NewFromFloat(total), ok, nil
}

func (t *mockSpendingTracker) Set(_ context.Context, userID, baseCurrency, month string, total decimal.Decimal, _ int32, _ time.Duration) error {
	t.mu.Lock()
	defer t.mu.Unlock()
	if t.setErr != nil {
		return t.setErr
	}
	key := spendKey(userID, baseCurrency, month)
	t.totals[key] = total.InexactFloat64()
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
func (r *notifMockUserRepo) Insert(_ context.Context, _, _, _ string) (string, error) {
	return "", nil
}
func (r *notifMockUserRepo) InsertSocialUser(_ context.Context, _, _, _, _ string) (string, error) {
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

func (r *notifMockUserRepo) SoftDelete(_ context.Context, _ string) error { return nil }
func (r *notifMockUserRepo) Reactivate(_ context.Context, _ string) error { return nil }
func (r *notifMockUserRepo) PurgeDeletedBefore(_ context.Context, _ time.Time) ([]string, error) {
	return nil, nil
}
func (r *notifMockUserRepo) ListActiveTimezones(_ context.Context) ([]userRepo.UserTimezone, error) {
	return nil, nil
}

// --- Mock TransactionRepo ---

type mockTxnRepo struct {
	sumByCurrency    map[string]decimal.Decimal
	sumByCurrencyErr error
	sumCalls         atomic.Int32

	baselineByDay   []domain.DayCurrencySum
	currentByDay    []domain.DayCurrencySum
	monthsWithSpend int

	manualMu       sync.Mutex
	manualByClient map[string]*domain.Transaction
}

func (r *mockTxnRepo) Create(_ context.Context, _ domain.CreateTransactionParams) (*domain.Transaction, error) {
	return nil, nil
}
func (r *mockTxnRepo) CreateManual(_ context.Context, params domain.CreateManualTransactionParams) (*domain.Transaction, bool, error) {
	r.manualMu.Lock()
	defer r.manualMu.Unlock()
	if r.manualByClient == nil {
		r.manualByClient = make(map[string]*domain.Transaction)
	}
	key := params.ClientEntryID.String()
	if existing, ok := r.manualByClient[key]; ok {
		return existing, false, nil
	}
	txn := &domain.Transaction{
		ID:               "txn-manual-" + key,
		UserID:           params.UserID,
		Amount:           params.Amount,
		OriginalCurrency: params.Currency,
		MerchantName:     params.MerchantName,
		TransactionDate:  params.OccurredAt,
		TransactionType:  domain.TxTypeDebit,
	}
	r.manualByClient[key] = txn
	return txn, true, nil
}
func (r *mockTxnRepo) FindByID(_ context.Context, _ string) (*domain.Transaction, error) {
	return nil, nil
}

func (r *mockTxnRepo) ExistsByEmailMessageID(_ context.Context, _, _ string) (bool, error) {
	return false, nil
}

func (r *mockTxnRepo) ExistingEmailMessageIDs(_ context.Context, _ string, _ []string) (map[string]struct{}, error) {
	return nil, nil
}

func (r *mockTxnRepo) DistinctCurrencies(_ context.Context, _ string) ([]string, error) {
	return nil, nil
}

func (r *mockTxnRepo) List(_ context.Context, _, _ string, _ int, _ domain.TransactionFilters, _ txnrepo.ConversionRates) ([]domain.Transaction, error) {
	return nil, nil
}
func (r *mockTxnRepo) UpdateReview(_ context.Context, _, _ string, _ *string, _ decimal.NullDecimal, _ *string) (*domain.Transaction, error) {
	return nil, nil
}
func (r *mockTxnRepo) ListTransactionReview(_ context.Context, _, _ string, _ int) ([]domain.Transaction, error) {
	return nil, nil
}
func (r *mockTxnRepo) CountTransactionReview(_ context.Context, _ string) (int, error) {
	return 0, nil
}
func (r *mockTxnRepo) SumByCurrency(_ context.Context, _ string, _, _ time.Time) (map[string]decimal.Decimal, error) {
	r.sumCalls.Add(1)
	if r.sumByCurrencyErr != nil {
		return nil, r.sumByCurrencyErr
	}
	return r.sumByCurrency, nil
}
func (r *mockTxnRepo) SumByCategoryAndCurrency(_ context.Context, _ string, _, _ time.Time) ([]domain.CategoryCurrencySum, error) {
	return nil, nil
}

func (r *mockTxnRepo) BaselineSpendByDay(_ context.Context, _ string, _ int, _ time.Time) ([]domain.DayCurrencySum, error) {
	return r.baselineByDay, nil
}

func (r *mockTxnRepo) CurrentMonthSpendByDay(_ context.Context, _ string, _ time.Time) ([]domain.DayCurrencySum, error) {
	return r.currentByDay, nil
}

func (r *mockTxnRepo) MonthsWithSpend(_ context.Context, _ string, _ int, _ time.Time) (int, error) {
	return r.monthsWithSpend, nil
}

// --- Helpers ---

func defaultSettings() *domain.UserSettings {
	return &domain.UserSettings{
		Timezone:     "UTC",
		DateFormat:   "yyyy-MM-dd",
		BaseCurrency: "USD",
		NotificationPreferences: domain.NotificationPreferences{
			Channels: map[string]domain.ChannelPrefs{
				"large_transaction": {Push: true, Email: false, InApp: true},
				"monthly_spending":  {Push: true, Email: false, InApp: true},
			},
			Thresholds: domain.NotificationThresholds{
				LargeTransactionThreshold: 100.0,
				MonthlySpendingLimit:      1000.0,
			},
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
) *service.TransactionService {
	uRepo := &notifMockUserRepo{settings: settings}
	uSettingsSvc := service.NewUserSettingsService(uRepo, slog.New(slog.DiscardHandler))

	var erSvc *service.ExchangeRateService
	if erProv != nil && cache != nil {
		erSvc = service.NewExchangeRateService(erProv, cache, 24*time.Hour, slog.New(slog.DiscardHandler))
	}

	// prov doubles as the push provider and the notification repo (pool=nil →
	// Dispatch writes run on the provided ctx).
	notifSvc := service.NewNotificationService(
		prov, nil, mailerPkg.Senders{Updates: "updates@test.com", Accounts: "accounts@test.com"}, prov, uSettingsSvc, nil, nil, slog.New(slog.DiscardHandler),
	)

	return service.NewTransactionService(txnRepo, nil, nil, erSvc, uSettingsSvc, notifSvc, tracker, nil, slog.New(slog.DiscardHandler))
}

func baseTxn() *domain.Transaction {
	merchant := "Test Store"
	return &domain.Transaction{
		ID:               "txn-1",
		UserID:           "user-1",
		Amount:           decimal.NewFromFloat(150.0),
		OriginalCurrency: "USD",
		MerchantName:     &merchant,
		TransactionDate:  time.Now(),
		TransactionType:  domain.TxTypeDebit,
	}
}

// ============================================================
// Large Transaction Tests
// ============================================================

func TestCheckLargeTransaction_BelowThreshold(t *testing.T) {
	prov := &mockNotificationProvider{}
	txn := baseTxn()
	txn.Amount = decimal.NewFromFloat(50.0) // below 100 threshold

	svc := newTestTransactionService(prov, defaultSettings(), nil, nil, &mockTxnRepo{}, newMockSpendingTracker())
	svc.CheckLargeTransaction(t.Context(), "user-1", txn)

	if prov.sentCount() != 0 {
		t.Errorf("expected no alerts, got %d", prov.sentCount())
	}
}

func TestCheckLargeTransaction_AtThreshold(t *testing.T) {
	prov := &mockNotificationProvider{}
	txn := baseTxn()
	txn.Amount = decimal.NewFromFloat(100.0) // exactly at threshold

	svc := newTestTransactionService(prov, defaultSettings(), nil, nil, &mockTxnRepo{}, newMockSpendingTracker())
	svc.CheckLargeTransaction(t.Context(), "user-1", txn)

	if prov.sentCount() != 1 {
		t.Fatalf("expected 1 alert, got %d", prov.sentCount())
	}
}

func TestCheckLargeTransaction_AlertsDisabled(t *testing.T) {
	prov := &mockNotificationProvider{}
	settings := defaultSettings()
	// All channels off for large_transaction disables it.
	settings.NotificationPreferences.Channels["large_transaction"] = domain.ChannelPrefs{}
	txn := baseTxn()

	svc := newTestTransactionService(prov, settings, nil, nil, &mockTxnRepo{}, newMockSpendingTracker())
	svc.CheckLargeTransaction(t.Context(), "user-1", txn)

	if prov.sentCount() != 0 {
		t.Errorf("expected no alerts when disabled, got %d", prov.sentCount())
	}
}

func TestCheckLargeTransaction_ZeroThreshold(t *testing.T) {
	prov := &mockNotificationProvider{}
	settings := defaultSettings()
	settings.NotificationPreferences.Thresholds.LargeTransactionThreshold = 0
	txn := baseTxn()

	svc := newTestTransactionService(prov, settings, nil, nil, &mockTxnRepo{}, newMockSpendingTracker())
	svc.CheckLargeTransaction(t.Context(), "user-1", txn)

	if prov.sentCount() != 0 {
		t.Errorf("expected no alerts with zero threshold, got %d", prov.sentCount())
	}
}

func TestCheckLargeTransaction_DedupPreventsRepeat(t *testing.T) {
	prov := &mockNotificationProvider{}
	prov.seed("raydar:txn_alert:user-1:txn-1") // already sent
	txn := baseTxn()

	svc := newTestTransactionService(prov, defaultSettings(), nil, nil, &mockTxnRepo{}, newMockSpendingTracker())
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
	txn.Amount = decimal.NewFromFloat(20000) // 20000 KES
	txn.OriginalCurrency = "KES"             // ~130 USD at 153.50

	svc := newTestTransactionService(prov, defaultSettings(), erProv, cache, &mockTxnRepo{}, newMockSpendingTracker())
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
	txn.Amount = decimal.NewFromFloat(20000)
	txn.OriginalCurrency = "KES"

	svc := newTestTransactionService(prov, defaultSettings(), erProv, cache, &mockTxnRepo{}, newMockSpendingTracker())
	svc.CheckLargeTransaction(t.Context(), "user-1", txn)

	if prov.sentCount() != 0 {
		t.Errorf("expected no alert when conversion fails, got %d", prov.sentCount())
	}
}

func TestCheckLargeTransaction_SameCurrency(t *testing.T) {
	prov := &mockNotificationProvider{}
	txn := baseTxn()
	txn.Amount = decimal.NewFromFloat(150.0)
	txn.OriginalCurrency = "USD" // same as base

	svc := newTestTransactionService(prov, defaultSettings(), nil, nil, &mockTxnRepo{}, newMockSpendingTracker())
	svc.CheckLargeTransaction(t.Context(), "user-1", txn)

	if prov.sentCount() != 1 {
		t.Fatalf("expected 1 alert for same-currency txn, got %d", prov.sentCount())
	}
}

func TestCheckLargeTransaction_TopicFormat(t *testing.T) {
	prov := &mockNotificationProvider{}
	txn := baseTxn()

	svc := newTestTransactionService(prov, defaultSettings(), nil, nil, &mockTxnRepo{}, newMockSpendingTracker())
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

	svc := newTestTransactionService(prov, defaultSettings(), nil, nil, &mockTxnRepo{}, newMockSpendingTracker())
	svc.CheckLargeTransaction(t.Context(), "user-1", txn)

	if prov.sentCount() != 1 {
		t.Fatalf("expected 1 alert, got %d", prov.sentCount())
	}
	body := prov.lastSent().Body
	if !strings.Contains(body, "Naivas Supermarket") {
		t.Errorf("body should include merchant name, got: %q", body)
	}
}

func TestCheckLargeTransaction_Credit_NoAlert(t *testing.T) {
	prov := &mockNotificationProvider{}
	txn := baseTxn()
	txn.TransactionType = domain.TxTypeCredit

	svc := newTestTransactionService(prov, defaultSettings(), nil, nil, &mockTxnRepo{}, newMockSpendingTracker())
	svc.CheckLargeTransaction(t.Context(), "user-1", txn)

	if prov.sentCount() != 0 {
		t.Errorf("expected no alert for a large credit, got %d", prov.sentCount())
	}
}

func TestCheckLargeTransaction_Reversal_NoAlert(t *testing.T) {
	prov := &mockNotificationProvider{}
	txn := baseTxn()
	txn.TransactionType = domain.TxTypeReversal

	svc := newTestTransactionService(prov, defaultSettings(), nil, nil, &mockTxnRepo{}, newMockSpendingTracker())
	svc.CheckLargeTransaction(t.Context(), "user-1", txn)

	if prov.sentCount() != 0 {
		t.Errorf("expected no alert for a reversal, got %d", prov.sentCount())
	}
}

func TestCheckLargeTransaction_StaleTransaction_NoAlert(t *testing.T) {
	prov := &mockNotificationProvider{}
	txn := baseTxn()
	txn.TransactionDate = time.Now().Add(-73 * time.Hour)

	svc := newTestTransactionService(prov, defaultSettings(), nil, nil, &mockTxnRepo{}, newMockSpendingTracker())
	svc.CheckLargeTransaction(t.Context(), "user-1", txn)

	if prov.sentCount() != 0 {
		t.Errorf("expected no alert for a transaction older than 72h, got %d", prov.sentCount())
	}
}

func TestCheckLargeTransaction_RecentTransaction_Alerts(t *testing.T) {
	prov := &mockNotificationProvider{}
	txn := baseTxn()
	txn.TransactionDate = time.Now().Add(-1 * time.Hour)

	svc := newTestTransactionService(prov, defaultSettings(), nil, nil, &mockTxnRepo{}, newMockSpendingTracker())
	svc.CheckLargeTransaction(t.Context(), "user-1", txn)

	if prov.sentCount() != 1 {
		t.Fatalf("expected 1 alert for a recent transaction, got %d", prov.sentCount())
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
	txn.Amount = decimal.NewFromFloat(50.0) // total becomes 550, well below 80% (800)

	svc := newTestTransactionService(prov, defaultSettings(), nil, nil, &mockTxnRepo{}, tracker)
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
	txn.Amount = decimal.NewFromFloat(100.0) // total becomes 850, >= 80% (800) but < 100% (1000)

	svc := newTestTransactionService(prov, defaultSettings(), nil, nil, &mockTxnRepo{}, tracker)
	svc.CheckMonthlySpending(t.Context(), "user-1", txn, false)

	if prov.sentCount() != 1 {
		t.Fatalf("expected 1 approaching alert, got %d", prov.sentCount())
	}
	n := prov.lastSent()
	if n.Data["level"] != "approaching" {
		t.Errorf("level = %q, want %q", n.Data["level"], "approaching")
	}
	if n.Data["route"] != "/budget" {
		t.Errorf("route = %q, want /budget", n.Data["route"])
	}
	if strings.Contains(strings.ToLower(n.Body), "limit") || strings.Contains(n.Body, "%") {
		t.Errorf("body still has binary-threshold language: %q", n.Body)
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
	txn.Amount = decimal.NewFromFloat(150.0) // total becomes 1050, >= 100% (1000)

	svc := newTestTransactionService(prov, defaultSettings(), nil, nil, &mockTxnRepo{}, tracker)
	svc.CheckMonthlySpending(t.Context(), "user-1", txn, false)

	if prov.sentCount() != 1 {
		t.Fatalf("expected 1 exceeded alert, got %d", prov.sentCount())
	}
	n := prov.lastSent()
	if n.Data["level"] != "exceeded" {
		t.Errorf("level = %q, want %q", n.Data["level"], "exceeded")
	}
	if n.Data["route"] != "/budget" {
		t.Errorf("route = %q, want /budget", n.Data["route"])
	}
	if strings.Contains(strings.ToLower(n.Body), "limit") || strings.Contains(n.Body, "%") {
		t.Errorf("body still has binary-threshold language: %q", n.Body)
	}
}

func TestCheckMonthlySpending_ZeroLimit(t *testing.T) {
	prov := &mockNotificationProvider{}
	settings := defaultSettings()
	settings.NotificationPreferences.Thresholds.MonthlySpendingLimit = 0
	txn := baseTxn()

	svc := newTestTransactionService(prov, settings, nil, nil, &mockTxnRepo{}, newMockSpendingTracker())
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
		sumByCurrency: map[string]decimal.Decimal{"USD": decimal.NewFromFloat(1050.0)},
	}

	txn := baseTxn()
	txn.Amount = decimal.NewFromFloat(150.0) // not added again on cold start; seed total (1050) used directly

	svc := newTestTransactionService(prov, defaultSettings(), erProv, cache, txnRepo, tracker)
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
		sumByCurrency: map[string]decimal.Decimal{
			"KES": decimal.NewFromFloat(15350.0), // ~100 USD at 153.50
			"USD": decimal.NewFromFloat(900.0),
		},
	}

	txn := baseTxn()
	txn.Amount = decimal.NewFromFloat(50.0) // not added again on cold start; seed total (~1000) used directly

	svc := newTestTransactionService(prov, defaultSettings(), erProv, cache, txnRepo, tracker)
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
		sumByCurrency: map[string]decimal.Decimal{"USD": decimal.NewFromFloat(799.0)},
	}

	txn := baseTxn()
	txn.Amount = decimal.NewFromFloat(50.0)

	svc := newTestTransactionService(prov, defaultSettings(), erProv, cache, txnRepo, tracker)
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
		sumByCurrency: map[string]decimal.Decimal{"USD": decimal.NewFromFloat(9999.0)}, // should NOT be used
	}

	txn := baseTxn()
	txn.Amount = decimal.NewFromFloat(100.0) // total becomes 950, >= 80%

	svc := newTestTransactionService(prov, defaultSettings(), nil, nil, txnRepo, tracker)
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

	prov.seed(fmt.Sprintf("raydar:monthly_alert:user-1:%s:exceeded", month))

	txn := baseTxn()
	txn.Amount = decimal.NewFromFloat(150.0)

	svc := newTestTransactionService(prov, defaultSettings(), nil, nil, &mockTxnRepo{}, tracker)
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

	svc := newTestTransactionService(prov, defaultSettings(), erProv, cache, &mockTxnRepo{}, newMockSpendingTracker())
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
		sumByCurrency: map[string]decimal.Decimal{"USD": decimal.NewFromFloat(1050.0)},
	}

	svc := newTestTransactionService(prov, defaultSettings(), erProv, cache, txnRepo, tracker)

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
	total, found, err := tracker.Get(context.Background(), "user-1", "USD", month, 2)
	if err != nil {
		t.Fatalf("tracker.Get error: %v", err)
	}
	if !found {
		t.Fatal("expected tracker to have seeded data")
		return
	}
	if total.InexactFloat64() < 1050.0 {
		t.Errorf("expected seeded total >= 1050, got %.2f (stale undercount)", total.InexactFloat64())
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
		sumByCurrency: map[string]decimal.Decimal{"USD": decimal.NewFromFloat(1050.0)},
	}

	svc := newTestTransactionService(prov, defaultSettings(), erProv, cache, txnRepo, tracker)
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
		sumByCurrency: map[string]decimal.Decimal{"USD": decimal.NewFromFloat(400.0)},
	}

	svc := newTestTransactionService(prov, defaultSettings(), erProv, cache, txnRepo, tracker)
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

	prov.seed(fmt.Sprintf("raydar:monthly_alert:user-1:%s:exceeded", month))

	txnRepo := &mockTxnRepo{
		sumByCurrency: map[string]decimal.Decimal{"USD": decimal.NewFromFloat(1050.0)},
	}

	svc := newTestTransactionService(prov, defaultSettings(), erProv, cache, txnRepo, tracker)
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

	svc := newTestTransactionService(prov, defaultSettings(), nil, nil, &mockTxnRepo{}, tracker)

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

func TestCheckMonthlySpending_Credit_NoAlertNoTrackerChange(t *testing.T) {
	prov := &mockNotificationProvider{}
	tracker := newMockSpendingTracker()
	now := time.Now().UTC()
	month := now.Format("2006-01")
	tracker.totals[spendKey("user-1", "USD", month)] = 900.0
	tracker.found[spendKey("user-1", "USD", month)] = true

	txn := baseTxn()
	txn.TransactionType = domain.TxTypeCredit
	txn.Amount = decimal.NewFromFloat(500.0) // would push well over the limit if wrongly counted

	svc := newTestTransactionService(prov, defaultSettings(), nil, nil, &mockTxnRepo{}, tracker)
	svc.CheckMonthlySpending(t.Context(), "user-1", txn, false)

	if prov.sentCount() != 0 {
		t.Errorf("expected no alert for a credit, got %d", prov.sentCount())
	}
	total, _, _ := tracker.Get(t.Context(), "user-1", "USD", month, 2)
	if !total.Equal(decimal.NewFromFloat(900.0)) {
		t.Errorf("expected tracker total unchanged at 900, got %s", total.String())
	}
}

func TestCheckMonthlySpending_Reversal_SubtractsFromTotal(t *testing.T) {
	prov := &mockNotificationProvider{}
	tracker := newMockSpendingTracker()
	now := time.Now().UTC()
	month := now.Format("2006-01")
	tracker.totals[spendKey("user-1", "USD", month)] = 900.0
	tracker.found[spendKey("user-1", "USD", month)] = true

	txn := baseTxn()
	txn.TransactionType = domain.TxTypeReversal
	txn.Amount = decimal.NewFromFloat(200.0)

	svc := newTestTransactionService(prov, defaultSettings(), nil, nil, &mockTxnRepo{}, tracker)
	svc.CheckMonthlySpending(t.Context(), "user-1", txn, false)

	if prov.sentCount() != 0 {
		t.Errorf("expected no alert once a reversal drops the total below threshold, got %d", prov.sentCount())
	}
	total, _, _ := tracker.Get(t.Context(), "user-1", "USD", month, 2)
	if !total.Equal(decimal.NewFromFloat(700.0)) {
		t.Errorf("expected tracker total 700 after reversal, got %s", total.String())
	}
}

// ============================================================
// renderEmailBody — CategoryTrial routing + fallback
// ============================================================

type fakeMailer struct {
	lastMsg domain.MailMessage
	called  int
}

func (f *fakeMailer) Name() string { return "fake" }
func (f *fakeMailer) Send(_ context.Context, msg domain.MailMessage) (*domain.MailReceipt, *domain.ProviderError) {
	f.lastMsg = msg
	f.called++
	return &domain.MailReceipt{}, nil
}

func newNotifSvcWithRenderer(prov *mockNotificationProvider, fm *fakeMailer) *service.NotificationService {
	uRepo := &notifMockUserRepo{settings: defaultSettings()}
	uSettingsSvc := service.NewUserSettingsService(uRepo, slog.New(slog.DiscardHandler))
	renderer := mailerPkg.NewRenderer("test.raydarhq.com")
	return service.NewNotificationService(
		prov, fm, mailerPkg.Senders{Updates: "updates@test.com", Accounts: "accounts@test.com"}, prov, uSettingsSvc, nil, renderer, slog.New(slog.DiscardHandler),
	)
}

func TestSendDelivery_TrialEmail_UsesTemplateHTML(t *testing.T) {
	prov := &mockNotificationProvider{}
	fm := &fakeMailer{}
	notifSvc := newNotifSvcWithRenderer(prov, fm)

	d := notifrepo.DueDelivery{
		ID:       "del-1",
		Channel:  domain.ChannelEmail,
		Category: domain.CategoryTrial,
		UserID:   "user-1",
		Email:    "user@example.com",
		Title:    "Your trial has started",
		Body:     "plain fallback body",
		Data: map[string]string{
			"email_type":     "welcome",
			"trial_end_date": "June 30",
		},
	}

	if err := notifSvc.SendDelivery(context.Background(), d); err != nil {
		t.Fatalf("SendDelivery returned error: %v", err)
	}
	if fm.called != 1 {
		t.Fatalf("expected mailer called once, got %d", fm.called)
	}
	// Rendered template output is a full HTML document, not a bare <p> fallback.
	if !strings.Contains(fm.lastMsg.HTMLBody, "<!DOCTYPE") {
		t.Error("HTMLBody should be the rendered trial template, not the plain-text fallback")
	}
	if !strings.Contains(fm.lastMsg.HTMLBody, "June 30") {
		t.Error("HTMLBody should include the TrialEndDate interpolated by the template")
	}
}

func TestSendDelivery_TrialEmail_UnknownType_FallsBackToPlain(t *testing.T) {
	prov := &mockNotificationProvider{}
	fm := &fakeMailer{}
	notifSvc := newNotifSvcWithRenderer(prov, fm)

	d := notifrepo.DueDelivery{
		ID:       "del-2",
		Channel:  domain.ChannelEmail,
		Category: domain.CategoryTrial,
		UserID:   "user-1",
		Email:    "user@example.com",
		Title:    "Trial update",
		Body:     "Your trial is active",
		Data: map[string]string{
			"email_type":     "unknown-type", // RenderTrialEmail returns error for this
			"trial_end_date": "June 30",
		},
	}

	if err := notifSvc.SendDelivery(context.Background(), d); err != nil {
		t.Fatalf("SendDelivery returned error: %v", err)
	}
	if fm.called != 1 {
		t.Fatalf("expected mailer called once, got %d", fm.called)
	}
	// Fallback: body escaped and wrapped in <p>.
	if !strings.Contains(fm.lastMsg.HTMLBody, "<p>") {
		t.Error("HTMLBody should fall back to plain body wrapped in <p>")
	}
	if strings.Contains(fm.lastMsg.HTMLBody, "<!DOCTYPE") {
		t.Error("HTMLBody should not be a full template document on render-error fallback")
	}
}

func TestSendDelivery_UsesTemplateHTML(t *testing.T) {
	cases := []struct {
		name     string
		category string
		data     map[string]string
	}{
		{"template_rejected", domain.CategoryTemplateRejected, map[string]string{"bank_name": "GTBank"}},
		{"updates_scan_complete", domain.CategoryUpdates, nil},
		{"large_transaction", domain.CategoryLargeTransaction, nil},
		{"monthly_spending", domain.CategoryMonthlySpending, nil},
		{"weekly_brief", domain.CategoryWeeklyBrief, nil},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			prov := &mockNotificationProvider{}
			fm := &fakeMailer{}
			notifSvc := newNotifSvcWithRenderer(prov, fm)

			d := notifrepo.DueDelivery{
				ID:       "del-" + tc.name,
				Channel:  domain.ChannelEmail,
				Category: tc.category,
				UserID:   "user-1",
				Email:    "user@example.com",
				Title:    "Notification",
				Body:     "plain fallback body",
				Data:     tc.data,
			}

			if err := notifSvc.SendDelivery(context.Background(), d); err != nil {
				t.Fatalf("SendDelivery returned error: %v", err)
			}
			if fm.called != 1 {
				t.Fatalf("expected mailer called once, got %d", fm.called)
			}
			// Rendered template output is a full HTML document, not a bare <p> fallback.
			if !strings.Contains(fm.lastMsg.HTMLBody, "<!DOCTYPE") {
				t.Errorf("%s: HTMLBody should be the rendered template, not the plain-text fallback", tc.name)
			}
		})
	}
}

// The spending tracker is a cumulative counter and the pending-spend queues on
// iOS and Flutter both repost the same client_entry_id whenever a 201 is lost,
// so a repost that returns the existing row must not add to it a second time.
func TestCreateManual_RepostDoesNotDoubleCountSpending(t *testing.T) {
	prov := &mockNotificationProvider{}
	tracker := newMockSpendingTracker()
	month := time.Now().UTC().Format("2006-01")
	key := spendKey("user-1", "USD", month)
	tracker.totals[key] = 0
	tracker.found[key] = true

	repo := &mockTxnRepo{}
	svc := newTestTransactionService(prov, defaultSettings(), nil, nil, repo, tracker)

	params := domain.CreateManualTransactionParams{
		UserID:        "user-1",
		ClientEntryID: uuid.MustParse("33333333-3333-3333-3333-333333333333"),
		Amount:        decimal.NewFromInt(100),
		Currency:      "USD",
		OccurredAt:    time.Now().UTC(),
	}

	for i := 0; i < 3; i++ {
		if _, provErr := svc.CreateManual(t.Context(), params); provErr != nil {
			t.Fatalf("CreateManual #%d: %v", i+1, provErr)
		}
	}

	// The check runs in a goroutine; wait for the total to settle.
	var total float64
	for i := 0; i < 100; i++ {
		time.Sleep(10 * time.Millisecond)
		tracker.mu.Lock()
		total = tracker.totals[key]
		tracker.mu.Unlock()
		if total >= 100 {
			break
		}
	}
	if total != 100 {
		t.Errorf("monthly total = %v, want 100 (two reposts must not be counted)", total)
	}
}
