package ingestion_test

import (
	"context"
	"sync"
	"testing"
	"time"

	"github.com/shopspring/decimal"

	"github.com/shobi/raydar-backend/internal/domain"
	mailerPkg "github.com/shobi/raydar-backend/internal/mailer"
	"github.com/shobi/raydar-backend/internal/provider"
	"github.com/shobi/raydar-backend/internal/provider/email"
	notifrepo "github.com/shobi/raydar-backend/internal/repository/notification"
	oauthrepo "github.com/shobi/raydar-backend/internal/repository/oauth"
	userRepo "github.com/shobi/raydar-backend/internal/repository/user"
	"github.com/shobi/raydar-backend/internal/service"
	"github.com/shobi/raydar-backend/internal/worker/ingestion"
	"github.com/shobi/raydar-backend/internal/worker/job"
	"github.com/shobi/raydar-backend/tests/testhelpers/emailprov"
)

// alertTxnRepo builds a real domain.Transaction from CreateTransactionParams
// (mockTransactionRepo always returns a bare {ID: "txn-1"} stub), so the
// alert-dispatch logic under test — which reads Amount, TransactionType and
// TransactionDate off the created transaction — has real data to key off.
// TransactionDate is pinned to "now" regardless of what the email parser
// derived, so these tests exercise dispatch gating, not date parsing.
type alertTxnRepo struct {
	mockTransactionRepo
}

func (r *alertTxnRepo) Create(_ context.Context, params domain.CreateTransactionParams) (*domain.Transaction, error) {
	return &domain.Transaction{
		ID:               "txn-1",
		UserID:           params.UserID,
		Amount:           params.Amount,
		OriginalCurrency: params.OriginalCurrency,
		TransactionDate:  time.Now(),
		TransactionType:  params.TransactionType,
		EmailMessageID:   params.EmailMessageID,
	}, nil
}

// alertNotifProvider is a minimal push-provider + notification-repo fake,
// just enough to count dispatched alerts.
type alertNotifProvider struct {
	mu           sync.Mutex
	sent         int
	lastInserted *notifrepo.InsertParams
	inserted     []notifrepo.InsertParams
}

func (p *alertNotifProvider) sentCount() int {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.sent
}

// categoryCount counts only notifications of the given category. ProcessJob
// also fires an unrelated "new_transactions" summary notification whenever
// imported > 0 (processjob.go), so raw sentCount conflates the two.
func (p *alertNotifProvider) categoryCount(category string) int {
	p.mu.Lock()
	defer p.mu.Unlock()
	n := 0
	for _, ins := range p.inserted {
		if ins.Category == category {
			n++
		}
	}
	return n
}

func (p *alertNotifProvider) Name() string                                { return "mock" }
func (p *alertNotifProvider) SupportsType(_ domain.NotificationType) bool { return true }
func (p *alertNotifProvider) Send(_ context.Context, _ domain.Notification) (*domain.DeliveryReceipt, *domain.ProviderError) {
	return &domain.DeliveryReceipt{ReceiptID: "msg-1", Provider: "mock", SentAt: time.Now()}, nil
}
func (p *alertNotifProvider) CheckStatus(_ context.Context, _ string) (*domain.DeliveryStatus, *domain.ProviderError) {
	return nil, nil
}
func (p *alertNotifProvider) InsertNotification(_ context.Context, params notifrepo.InsertParams) (bool, string, error) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.sent++
	cp := params
	p.lastInserted = &cp
	p.inserted = append(p.inserted, cp)
	return true, "n1", nil
}

func (p *alertNotifProvider) last() notifrepo.InsertParams {
	p.mu.Lock()
	defer p.mu.Unlock()
	return *p.lastInserted
}
func (p *alertNotifProvider) InsertDelivery(_ context.Context, _, _, _ string, _ *time.Time) error {
	return nil
}
func (p *alertNotifProvider) ClaimDueDeliveries(_ context.Context, _ int, _ time.Duration) ([]notifrepo.DueDelivery, error) {
	return nil, nil
}
func (p *alertNotifProvider) CancelDeliveries(_ context.Context, _, _ string) (int, error) {
	return 0, nil
}
func (p *alertNotifProvider) MarkSent(_ context.Context, _, _, _ string) error { return nil }
func (p *alertNotifProvider) MarkFailed(_ context.Context, _ string, _ int, _ *time.Time, _ string) error {
	return nil
}
func (p *alertNotifProvider) List(_ context.Context, _, _ string, _ int) ([]notifrepo.Item, error) {
	return nil, nil
}
func (p *alertNotifProvider) UnreadCount(_ context.Context, _ string) (int, error) { return 0, nil }
func (p *alertNotifProvider) LastNotifiedAt(_ context.Context, _, _ string) (*time.Time, error) {
	return nil, nil
}
func (p *alertNotifProvider) MarkRead(_ context.Context, _, _ string) error { return nil }
func (p *alertNotifProvider) MarkAllRead(_ context.Context, _ string) error { return nil }
func (p *alertNotifProvider) Archive(_ context.Context, _, _ string) error  { return nil }

// alertUserRepo supplies fixed settings: base currency KES (matches the
// mpesa fixture's parsed currency, so convertToBase short-circuits without
// needing an exchange rate service) and a large-transaction threshold low
// enough that the fixture's amount trips it.
type alertUserRepo struct{}

func (r *alertUserRepo) FindByEmail(_ context.Context, _ string) (*userRepo.User, error) {
	return nil, nil
}
func (r *alertUserRepo) FindByID(_ context.Context, _ string) (*userRepo.User, error) {
	return nil, nil
}
func (r *alertUserRepo) Insert(_ context.Context, _, _, _ string) (string, error) { return "", nil }
func (r *alertUserRepo) InsertSocialUser(_ context.Context, _, _, _, _ string) (string, error) {
	return "", nil
}
func (r *alertUserRepo) UpdatePasswordHash(_ context.Context, _, _ string) error { return nil }
func (r *alertUserRepo) GetSettings(_ context.Context, _ string) (*domain.UserSettings, error) {
	return &domain.UserSettings{
		Timezone:     "UTC",
		BaseCurrency: "KES",
		NotificationPreferences: domain.NotificationPreferences{
			Channels: map[string]domain.ChannelPrefs{
				"large_transaction": {Push: true, Email: false, InApp: true},
				"monthly_spending":  {Push: true, Email: false, InApp: true},
			},
			Thresholds: domain.NotificationThresholds{
				LargeTransactionThreshold: 100.0,
				MonthlySpendingLimit:      1000000.0, // high — isolates the large-txn alert under test
			},
		},
	}, nil
}
func (r *alertUserRepo) UpdateSettings(_ context.Context, _ string, _ domain.UpdateSettingsParams) (*domain.UserSettings, error) {
	return nil, nil
}
func (r *alertUserRepo) SetEmailVerified(_ context.Context, _ string, _ bool) error      { return nil }
func (r *alertUserRepo) SetOnboardingComplete(_ context.Context, _ string, _ bool) error { return nil }
func (r *alertUserRepo) SoftDelete(_ context.Context, _ string) error                    { return nil }
func (r *alertUserRepo) Reactivate(_ context.Context, _ string) error                    { return nil }
func (r *alertUserRepo) PurgeDeletedBefore(_ context.Context, _ time.Time) ([]string, error) {
	return nil, nil
}
func (r *alertUserRepo) ListActiveTimezones(_ context.Context) ([]userRepo.UserTimezone, error) {
	return nil, nil
}

func newAlertTxnSvc(prov *alertNotifProvider) *service.TransactionService {
	return newAlertTxnSvcWithTracker(prov, nil)
}

func newAlertTxnSvcWithTracker(prov *alertNotifProvider, tracker service.SpendingTracker) *service.TransactionService {
	uSettingsSvc := service.NewUserSettingsService(&alertUserRepo{}, discardLogger())
	notifSvc := service.NewNotificationService(
		prov, nil, mailerPkg.Senders{Updates: "updates@test.com", Accounts: "accounts@test.com"}, prov, uSettingsSvc, nil, nil, discardLogger(),
	)
	return service.NewTransactionService(&alertTxnRepo{}, nil, nil, nil, uSettingsSvc, notifSvc, tracker, nil, discardLogger())
}

// deleteTrackingSpendingTracker only needs to prove InvalidateCurrentMonthSpend
// reached the tracker's Delete — Add/Get/Set aren't exercised by that path.
type deleteTrackingSpendingTracker struct {
	mu      sync.Mutex
	deletes int
}

func (t *deleteTrackingSpendingTracker) Add(_ context.Context, _, _, _ string, _ decimal.Decimal, _ int32) (decimal.Decimal, error) {
	return decimal.Zero, nil
}
func (t *deleteTrackingSpendingTracker) Get(_ context.Context, _, _, _ string, _ int32) (decimal.Decimal, bool, error) {
	return decimal.Zero, false, nil
}
func (t *deleteTrackingSpendingTracker) Set(_ context.Context, _, _, _ string, _ decimal.Decimal, _ int32, _ time.Duration) error {
	return nil
}
func (t *deleteTrackingSpendingTracker) Delete(_ context.Context, _, _, _ string) error {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.deletes++
	return nil
}
func (t *deleteTrackingSpendingTracker) deleteCount() int {
	t.mu.Lock()
	defer t.mu.Unlock()
	return t.deletes
}

// mpesaScanFixture wires an oauth/sender/email/template setup that parses to
// one above-threshold debit transaction, for both the scan and live paths.
func mpesaScanFixture(t *testing.T, txnSvc *service.TransactionService) (*ingestion.Service, *oauthrepo.ConnectedEmail) {
	t.Helper()
	oauthRepo := &processJobOAuthRepo{
		providers: []oauthrepo.ConnectedEmail{{Provider: "google", Email: "user@test.com"}},
	}
	oauthSvc := newOAuthSvc(t, oauthRepo)

	tplID := "tpl-mpesa-001"
	tplRepo := &mockTemplateRepo{
		templates: map[string]*domain.ParsingTemplate{
			tplID: {ID: tplID, ParsingRules: mpesaParsingRules(t)},
		},
	}
	tplSvc := service.NewTemplateService(tplRepo, discardLogger())

	emailProv := &emailprov.Fake{
		Messages: []domain.EmailMessage{{MessageID: "msg-large"}},
		GetMessageFn: func(id string) (*domain.EmailMessage, *domain.ProviderError) {
			return &domain.EmailMessage{
				MessageID: id, From: "mpesa@safaricom.co.ke",
				Subject: "receipt", Body: "Ksh1500.00 sent to JANE DOE on 5/3/26",
				ReceivedAt: time.Now(),
			}, nil
		},
	}
	emailReg := provider.NewRegistry[email.EmailProvider]()
	_ = emailReg.Register("gmail", emailProv)

	senderRepo := &mockSenderRepo{
		configs: []domain.SenderConfiguration{{
			ID: "sc-1", EmailPattern: "mpesa@safaricom.co.ke", TemplateID: &tplID,
		}},
	}

	svc := ingestion.NewService(
		nil, // pool — tests skip the RLS tx (runAsUserIfPool becomes a passthrough)
		emailReg, oauthSvc, oauthRepo, senderRepo, &alertTxnRepo{},
		nil, &mockQueue{}, &mockDirtyFlagger{}, "immediate", tplSvc, txnSvc, discardLogger(),
	)
	return svc, nil
}

// TestRunScan_SuppressesPerTransactionAlerts is the backfill-suppression
// guarantee: a scan (onboarding / adding a datasource) must not fire
// per-transaction large-txn/monthly-spend alerts about historical
// transactions, even when one is well above the threshold.
func TestRunScan_SuppressesPerTransactionAlerts(t *testing.T) {
	prov := &alertNotifProvider{}
	txnSvc := newAlertTxnSvc(prov)
	svc, _ := mpesaScanFixture(t, txnSvc)

	total, err := svc.RunScan(context.Background(), "user-1", 0, nil, nil)
	if err != nil {
		t.Fatalf("RunScan: %v", err)
	}
	if total != 1 {
		t.Fatalf("expected 1 transaction created, got %d", total)
	}
	if got := prov.sentCount(); got != 0 {
		t.Errorf("expected 0 per-transaction alerts during a scan, got %d", got)
	}
}

// TestProcessJob_LiveSyncStillAlerts guards the flip side: suppression must
// be scan-only. A single live-sync transaction above the threshold should
// still dispatch its large-transaction alert.
func TestProcessJob_LiveSyncStillAlerts(t *testing.T) {
	prov := &alertNotifProvider{}
	txnSvc := newAlertTxnSvc(prov)
	svc, _ := mpesaScanFixture(t, txnSvc)

	if err := svc.ProcessJob(context.Background(), ingestion.Job{
		ProviderName: "gmail",
		EmailAddress: "user@test.com",
	}, nil); err != nil {
		t.Fatalf("ProcessJob: %v", err)
	}

	if got := prov.categoryCount(domain.CategoryLargeTransaction); got != 1 {
		t.Errorf("expected 1 live large-transaction alert, got %d", got)
	}
}

// TestNewScanProcessor_DispatchesCompletionAndInvalidatesCache is the payoff
// side of suppression: after a scan finishes, exactly one "scan complete"
// notification goes out (not one per imported transaction), and the
// current-month spend cache is invalidated so the next live check re-seeds
// from SQL instead of trusting a total that predates the import.
func TestNewScanProcessor_DispatchesCompletionAndInvalidatesCache(t *testing.T) {
	prov := &alertNotifProvider{}
	tracker := &deleteTrackingSpendingTracker{}
	txnSvc := newAlertTxnSvcWithTracker(prov, tracker)
	svc, _ := mpesaScanFixture(t, txnSvc)

	processor := ingestion.NewScanProcessor(svc, discardLogger())
	st := &job.JobStatus{JobID: "job-1", UserID: "user-1"}

	if err := processor(context.Background(), st, nil); err != nil {
		t.Fatalf("scan processor: %v", err)
	}

	if got := prov.sentCount(); got != 1 {
		t.Fatalf("expected exactly 1 completion notification, got %d", got)
	}
	last := prov.last()
	if last.Category != domain.CategoryUpdates {
		t.Errorf("category = %q, want %q", last.Category, domain.CategoryUpdates)
	}
	if last.DedupKey == "" {
		t.Error("expected a non-empty dedup key so a retry can't double-send")
	}
	if got := tracker.deleteCount(); got != 1 {
		t.Errorf("expected 1 spend-cache invalidation, got %d", got)
	}
}

// alwaysExistsTransactionRepo makes every message look already-imported, so
// processMessages's exists-check short-circuits before Create is ever called.
type alwaysExistsTransactionRepo struct {
	mockTransactionRepo
}

func (r *alwaysExistsTransactionRepo) ExistsByEmailMessageID(_ context.Context, _, _ string) (bool, error) {
	return true, nil
}

// TestProcessJob_AllMessagesAlreadyExist_NoNewTransactionsAlert guards finding
// #2: SyncOverlapSeconds deliberately re-lists some already-imported mail on
// every routine poll. A poll where every message already exists must import
// zero and dispatch no "new transactions" alert, not just avoid double-storing.
func TestProcessJob_AllMessagesAlreadyExist_NoNewTransactionsAlert(t *testing.T) {
	prov := &alertNotifProvider{}
	txnSvc := newAlertTxnSvc(prov)

	oauthRepo := &processJobOAuthRepo{lastSync: nil}
	oauthSvc := newOAuthSvc(t, oauthRepo)

	tplID := "tpl-1"
	tplRepo := &mockTemplateRepo{
		templates: map[string]*domain.ParsingTemplate{
			tplID: {ID: tplID, ParsingRules: mpesaParsingRules(t)},
		},
	}
	tplSvc := service.NewTemplateService(tplRepo, discardLogger())

	emailProv := &emailprov.Fake{
		Messages: []domain.EmailMessage{
			{MessageID: "msg-1", From: "mpesa@safaricom.co.ke"},
			{MessageID: "msg-2", From: "mpesa@safaricom.co.ke"},
		},
		GetMessageFn: func(id string) (*domain.EmailMessage, *domain.ProviderError) {
			return &domain.EmailMessage{
				MessageID: id, From: "mpesa@safaricom.co.ke",
				Body: "Ksh200.00 sent to ALICE on 5/3/26",
			}, nil
		},
	}
	emailReg := provider.NewRegistry[email.EmailProvider]()
	_ = emailReg.Register("gmail", emailProv)

	senderRepo := &mockSenderRepo{
		configs: []domain.SenderConfiguration{{
			ID: "sc-1", EmailPattern: "mpesa@safaricom.co.ke", TemplateID: &tplID,
		}},
	}

	svc := ingestion.NewService(
		nil, // pool — tests skip the RLS tx
		emailReg, oauthSvc, oauthRepo, senderRepo, &alwaysExistsTransactionRepo{},
		nil, &mockQueue{}, &mockDirtyFlagger{}, "immediate", tplSvc, txnSvc, discardLogger(),
	)

	if err := svc.ProcessJob(context.Background(), ingestion.Job{
		ProviderName: "gmail",
		EmailAddress: "user@test.com",
	}, nil); err != nil {
		t.Fatalf("ProcessJob error: %v", err)
	}

	// NotifyNewTransactions dispatches inline within ProcessJob (no detached
	// goroutine involved), so no polling needed here.
	if got := prov.sentCount(); got != 0 {
		t.Errorf("expected 0 notifications when every message already existed, got %d", got)
	}
}
