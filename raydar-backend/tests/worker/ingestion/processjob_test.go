package ingestion_test

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"testing"
	"time"

	"github.com/shopspring/decimal"

	"github.com/shobi/raydar-backend/internal/core/access"
	"github.com/shobi/raydar-backend/internal/core/crypto"
	"github.com/shobi/raydar-backend/internal/core/featureflags"
	"github.com/shobi/raydar-backend/internal/domain"
	"github.com/shobi/raydar-backend/internal/provider"
	"github.com/shobi/raydar-backend/internal/provider/email"
	"github.com/shobi/raydar-backend/internal/provider/oauth"
	oauthrepo "github.com/shobi/raydar-backend/internal/repository/oauth"
	"github.com/shobi/raydar-backend/internal/repository/parsingfailure"
	senderrepo "github.com/shobi/raydar-backend/internal/repository/senderconfig"
	templaterepo "github.com/shobi/raydar-backend/internal/repository/template"
	txnrepo "github.com/shobi/raydar-backend/internal/repository/transaction"
	"github.com/shobi/raydar-backend/internal/service"
	"github.com/shobi/raydar-backend/internal/worker/ingestion"
	"github.com/shobi/raydar-backend/tests/testhelpers/emailprov"
	"github.com/shobi/raydar-backend/tests/testhelpers/extractorprov"
)

const testKeyHex = "0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef"

// --- Mock sender config repo ---

type mockSenderRepo struct {
	configs []domain.SenderConfiguration
}

func (r *mockSenderRepo) ListActiveAddresses(_ context.Context, _, _ string) ([]string, error) {
	addrs := make([]string, len(r.configs))
	for i, c := range r.configs {
		addrs[i] = c.EmailPattern
	}
	return addrs, nil
}
func (r *mockSenderRepo) ListActiveConfigs(_ context.Context, _, _ string) ([]domain.SenderConfiguration, error) {
	return r.configs, nil
}
func (r *mockSenderRepo) Create(_ context.Context, _, _, _, _ string) (*domain.SenderConfiguration, error) {
	return nil, nil
}
func (r *mockSenderRepo) FindByID(_ context.Context, _ string) (*domain.SenderConfiguration, error) {
	return nil, nil
}
func (r *mockSenderRepo) FindByUserAndEmail(_ context.Context, _, _ string) (*domain.SenderConfiguration, error) {
	return nil, nil
}
func (r *mockSenderRepo) List(_ context.Context, _, _ string, _ int) ([]domain.SenderConfiguration, error) {
	return nil, nil
}
func (r *mockSenderRepo) Update(_ context.Context, _ string, _, _, _ *string, _ *bool) (*domain.SenderConfiguration, error) {
	return nil, nil
}
func (r *mockSenderRepo) Delete(_ context.Context, _ string) error { return nil }
func (r *mockSenderRepo) BulkCreate(_ context.Context, _ string, _ []senderrepo.BulkItem) ([]domain.SenderConfiguration, error) {
	return nil, nil
}
func (r *mockSenderRepo) CreateWithTemplate(_ context.Context, _, _, _, _, _ string, _ int) (*domain.SenderConfiguration, error) {
	return nil, nil
}
func (r *mockSenderRepo) CountActive(_ context.Context, _ string) (int, error) {
	count := 0
	for _, c := range r.configs {
		if c.IsActive {
			count++
		}
	}
	return count, nil
}
func (r *mockSenderRepo) CountExisting(_ context.Context, _ string, _ []string) (int, error) {
	return 0, nil
}

func (r *mockSenderRepo) LockUser(_ context.Context, _ string) error {
	return nil
}

var _ senderrepo.Repository = (*mockSenderRepo)(nil)

// --- Mock transaction repo ---

type mockTransactionRepo struct {
	created []domain.CreateTransactionParams
}

func (r *mockTransactionRepo) Create(_ context.Context, params domain.CreateTransactionParams) (*domain.Transaction, error) {
	r.created = append(r.created, params)
	return &domain.Transaction{ID: "txn-1"}, nil
}
func (r *mockTransactionRepo) CreateManual(_ context.Context, _ domain.CreateManualTransactionParams) (*domain.Transaction, bool, error) {
	return nil, false, nil
}

func (r *mockTransactionRepo) FindByID(_ context.Context, _ string) (*domain.Transaction, error) {
	return nil, nil
}

func (r *mockTransactionRepo) ExistsByEmailMessageID(_ context.Context, _, _ string) (bool, error) {
	return false, nil
}

func (r *mockTransactionRepo) ExistingEmailMessageIDs(_ context.Context, _ string, _ []string) (map[string]struct{}, error) {
	return nil, nil
}

func (r *mockTransactionRepo) DistinctCurrencies(_ context.Context, _ string) ([]string, error) {
	return nil, nil
}

func (r *mockTransactionRepo) List(_ context.Context, _, _ string, _ int, _ domain.TransactionFilters, _ txnrepo.ConversionRates) ([]domain.Transaction, error) {
	return nil, nil
}

func (r *mockTransactionRepo) UpdateReview(_ context.Context, _, _ string, _ *string, _ decimal.NullDecimal, _ *string) (*domain.Transaction, error) {
	return nil, nil
}

func (r *mockTransactionRepo) ListTransactionReview(_ context.Context, _, _ string, _ int) ([]domain.Transaction, error) {
	return nil, nil
}
func (r *mockTransactionRepo) CountTransactionReview(_ context.Context, _ string) (int, error) {
	return 0, nil
}

func (r *mockTransactionRepo) SumByCurrency(_ context.Context, _ string, _, _ time.Time) (map[string]decimal.Decimal, error) {
	return nil, nil
}

func (r *mockTransactionRepo) SumByCategoryAndCurrency(_ context.Context, _ string, _, _ time.Time) ([]domain.CategoryCurrencySum, error) {
	return nil, nil
}

func (r *mockTransactionRepo) BaselineSpendByDay(_ context.Context, _ string, _ int, _ time.Time) ([]domain.DayCurrencySum, error) {
	return nil, nil
}

func (r *mockTransactionRepo) CurrentMonthSpendByDay(_ context.Context, _ string, _ time.Time) ([]domain.DayCurrencySum, error) {
	return nil, nil
}

func (r *mockTransactionRepo) MonthsWithSpend(_ context.Context, _ string, _ int, _ time.Time) (int, error) {
	return 0, nil
}

var _ txnrepo.Repository = (*mockTransactionRepo)(nil)

// --- Fake parsing-failure repo ---

// fakeFailureRepo records inserted failures in memory so tests can assert on
// CountByMessage's bounded-retry behavior without a real database.
type fakeFailureRepo struct {
	inserted []parsingfailure.Failure
}

func (r *fakeFailureRepo) Insert(_ context.Context, f parsingfailure.Failure) error {
	r.inserted = append(r.inserted, f)
	return nil
}

func (r *fakeFailureRepo) StatsForTemplate(_ context.Context, _ string) (parsingfailure.Stats, error) {
	return parsingfailure.Stats{}, nil
}

func (r *fakeFailureRepo) CountByMessage(_ context.Context, emailMessageID, errorType string) (int, error) {
	count := 0
	for _, f := range r.inserted {
		if f.EmailMessageID == emailMessageID && f.ErrorType == errorType {
			count++
		}
	}
	return count, nil
}

func (r *fakeFailureRepo) PermanentlyFailedMessageIDs(_ context.Context, ids []string, minFailures int) (map[string]struct{}, error) {
	want := make(map[string]struct{}, len(ids))
	for _, id := range ids {
		want[id] = struct{}{}
	}
	counts := make(map[string]int)
	for _, f := range r.inserted {
		if f.ErrorType == "transient" {
			continue
		}
		if _, ok := want[f.EmailMessageID]; !ok {
			continue
		}
		counts[f.EmailMessageID]++
	}
	failed := make(map[string]struct{})
	for id, count := range counts {
		if count >= minFailures {
			failed[id] = struct{}{}
		}
	}
	return failed, nil
}

var _ parsingfailure.Repository = (*fakeFailureRepo)(nil)

// --- Mock template repo ---

type mockTemplateRepo struct {
	templates map[string]*domain.ParsingTemplate
}

func (r *mockTemplateRepo) FindByID(_ context.Context, id string) (*domain.ParsingTemplate, error) {
	if t, ok := r.templates[id]; ok {
		return t, nil
	}
	return nil, nil
}
func (r *mockTemplateRepo) FindCurrentIDsByBankEmails(_ context.Context, _ []string) (map[string]string, error) {
	return nil, nil
}
func (r *mockTemplateRepo) FindByBankEmail(_ context.Context, _ string) (*domain.ParsingTemplate, error) {
	return nil, nil
}
func (r *mockTemplateRepo) List(_ context.Context, _, _ string, _ int, _ bool) ([]domain.ParsingTemplate, error) {
	return nil, nil
}
func (r *mockTemplateRepo) ListRegions(_ context.Context) ([]domain.Region, error) {
	return nil, nil
}

func (r *mockTemplateRepo) Create(_ context.Context, t domain.ParsingTemplate, _ []string) (*domain.ParsingTemplate, error) {
	return &t, nil
}

func (r *mockTemplateRepo) UpdateRules(_ context.Context, _ string, t domain.ParsingTemplate, _ []string) (*domain.ParsingTemplate, error) {
	return &t, nil
}

func (r *mockTemplateRepo) Delete(_ context.Context, _ string) error {
	return nil
}

func (r *mockTemplateRepo) DeleteByID(_ context.Context, _ string) error {
	return nil
}

func (r *mockTemplateRepo) RevertVersion(_ context.Context, _, _ string) error {
	return nil
}

func (r *mockTemplateRepo) Publish(_ context.Context, _ string) (*domain.ParsingTemplate, bool, error) {
	return nil, false, nil
}

var _ templaterepo.Repository = (*mockTemplateRepo)(nil)

// --- Mock OAuth repo for ProcessJob ---

type processJobOAuthRepo struct {
	lastSync          *time.Time
	lastSyncToUpdates []time.Time
	lastSyncCalled    bool
	providers         []oauthrepo.ConnectedEmail // returned by ListProviders (onboarding scan)
}

func (r *processJobOAuthRepo) Upsert(_ context.Context, _, _ string, _, _ []byte, _ *time.Time, _ *string) error {
	return nil
}
func (r *processJobOAuthRepo) FindByUserAndProvider(_ context.Context, userID, prov string) (*oauthrepo.Connection, error) {
	enc, _ := crypto.NewAESEncryptor(testKeyHex)
	accessEnc, _ := enc.Encrypt([]byte("access-token"))
	refreshEnc, _ := enc.Encrypt([]byte("refresh-token"))
	future := time.Now().Add(time.Hour)
	return &oauthrepo.Connection{
		ID: "conn-1", UserID: userID, Provider: prov,
		IsConnected: true, AccessToken: accessEnc,
		RefreshToken: refreshEnc, ExpiresAt: &future,
	}, nil
}
func (r *processJobOAuthRepo) FindUserIDByConnectedEmail(_ context.Context, _ string) (string, error) {
	return "user-1", nil
}
func (r *processJobOAuthRepo) Delete(_ context.Context, _, _ string) error { return nil }
func (r *processJobOAuthRepo) ListProviders(_ context.Context, _ string) ([]oauthrepo.ConnectedEmail, error) {
	return r.providers, nil
}
func (r *processJobOAuthRepo) UpdateSubscription(_ context.Context, _, _, _ string) error { return nil }
func (r *processJobOAuthRepo) UpdateLastSync(_ context.Context, _, _ string) error {
	r.lastSyncCalled = true
	return nil
}
func (r *processJobOAuthRepo) UpdateLastSyncTo(_ context.Context, _, _ string, t time.Time) error {
	r.lastSyncToUpdates = append(r.lastSyncToUpdates, t)
	return nil
}
func (r *processJobOAuthRepo) GetLastSync(_ context.Context, _, _ string) (*time.Time, error) {
	return r.lastSync, nil
}
func (r *processJobOAuthRepo) ListConnectedEmails(_ context.Context) ([]oauthrepo.ConnectedEmail, error) {
	return nil, nil
}
func (r *processJobOAuthRepo) ListConnected(_ context.Context) ([]oauthrepo.Connection, error) {
	return nil, nil
}

var _ oauthrepo.Repository = (*processJobOAuthRepo)(nil)

// --- Mock OAuthProvider ---

type mockOAuthProvider struct {
	RefreshTokenFn func(ctx context.Context, refreshToken string) (*domain.OAuthToken, *domain.ProviderError)
}

func (m *mockOAuthProvider) Name() string                   { return "google" }
func (m *mockOAuthProvider) GetAuthURL(state string) string { return "" }
func (m *mockOAuthProvider) ExchangeCode(_ context.Context, _ string) (*domain.OAuthToken, *domain.ProviderError) {
	return nil, nil
}
func (m *mockOAuthProvider) RefreshToken(ctx context.Context, refreshToken string) (*domain.OAuthToken, *domain.ProviderError) {
	if m.RefreshTokenFn != nil {
		return m.RefreshTokenFn(ctx, refreshToken)
	}
	return nil, nil
}
func (m *mockOAuthProvider) RevokeToken(_ context.Context, _ string) *domain.ProviderError {
	return nil
}

var _ oauth.OAuthProvider = (*mockOAuthProvider)(nil)

// --- Helpers ---

func newOAuthSvc(t *testing.T, oauthRepo oauthrepo.Repository) *service.OAuthService {
	t.Helper()
	return newOAuthSvcWithProvider(t, oauthRepo, &mockOAuthProvider{})
}

// newOAuthSvcWithProvider is newOAuthSvc with a caller-supplied OAuthProvider,
// for tests that need to control RefreshToken's behavior (e.g. mid-batch
// token expiry).
func newOAuthSvcWithProvider(t *testing.T, oauthRepo oauthrepo.Repository, oauthProv oauth.OAuthProvider) *service.OAuthService {
	t.Helper()
	enc, err := crypto.NewAESEncryptor(testKeyHex)
	if err != nil {
		t.Fatal(err)
		return nil
	}
	oauthReg := provider.NewRegistry[oauth.OAuthProvider]()
	_ = oauthReg.Register("google", oauthProv)
	return service.NewOAuthService(oauthReg, oauthRepo, enc, slog.New(slog.DiscardHandler))
}

func mpesaParsingRules(t *testing.T) json.RawMessage {
	t.Helper()
	currency := "KES"
	rules := domain.ParsingRules{
		Variants: []domain.TypeVariant{{
			Type:               "debit",
			AmountPattern:      ptr(`Ksh([\d,]+\.\d{2})`),
			MerchantExtraction: &domain.MerchantExtraction{Type: "regex", Pattern: `sent to ([A-Z ]+) on`},
			DateFormats:        []string{"2/1/06"},
			Currency:           &currency,
		}},
	}
	b, err := json.Marshal(rules)
	if err != nil {
		t.Fatal(err)
		return nil
	}
	return b
}

// --- Tests ---

func TestProcessJob_UsesLastSyncInQuery(t *testing.T) {
	lastSync := time.Date(2026, 3, 5, 10, 0, 0, 0, time.UTC)
	oauthRepo := &processJobOAuthRepo{lastSync: &lastSync}
	oauthSvc := newOAuthSvc(t, oauthRepo)

	emailProv := &emailprov.Fake{}
	emailReg := provider.NewRegistry[email.EmailProvider]()
	_ = emailReg.Register("gmail", emailProv)

	svc := ingestion.NewService(
		nil, // pool — tests skip the RLS tx
		emailReg, oauthSvc,
		oauthRepo, &mockSenderRepo{configs: []domain.SenderConfiguration{{EmailPattern: "sender@example.com"}}},
		&mockTransactionRepo{},
		nil, &mockQueue{}, &mockDirtyFlagger{}, "immediate", nil, nil, discardLogger(),
	)

	if err := svc.ProcessJob(context.Background(), ingestion.Job{
		ProviderName: "gmail",
		EmailAddress: "user@test.com",
	}, nil); err != nil {
		t.Fatalf("ProcessJob returned unexpected error: %v", err)
	}

	expected := fmt.Sprintf("after:%d", lastSync.Unix()-ingestion.SyncOverlapSeconds)
	if !strings.Contains(emailProv.CapturedQuery(), expected) {
		t.Errorf("query %q does not contain %q", emailProv.CapturedQuery(), expected)
	}
}

func TestProcessJob_NoLastSync_DefaultsToToday(t *testing.T) {
	oauthRepo := &processJobOAuthRepo{lastSync: nil}
	oauthSvc := newOAuthSvc(t, oauthRepo)

	emailProv := &emailprov.Fake{}
	emailReg := provider.NewRegistry[email.EmailProvider]()
	_ = emailReg.Register("gmail", emailProv)

	svc := ingestion.NewService(
		nil, // pool — tests skip the RLS tx
		emailReg, oauthSvc,
		oauthRepo, &mockSenderRepo{configs: []domain.SenderConfiguration{{EmailPattern: "sender@example.com"}}},
		&mockTransactionRepo{},
		nil, &mockQueue{}, &mockDirtyFlagger{}, "immediate", nil, nil, discardLogger(),
	)

	if err := svc.ProcessJob(context.Background(), ingestion.Job{
		ProviderName: "gmail",
		EmailAddress: "user@test.com",
	}, nil); err != nil {
		t.Fatalf("ProcessJob returned unexpected error: %v", err)
	}

	now := time.Now().UTC()
	startOfToday := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.UTC).Unix()
	expected := fmt.Sprintf("after:%d", startOfToday)
	if !strings.Contains(emailProv.CapturedQuery(), expected) {
		t.Errorf("query %q does not contain %q", emailProv.CapturedQuery(), expected)
	}
}

func TestProcessJob_MixedSendersSplitIntoTwoQueries(t *testing.T) {
	oauthRepo := &processJobOAuthRepo{lastSync: nil}
	oauthSvc := newOAuthSvc(t, oauthRepo)

	emailProv := &emailprov.Fake{}
	emailReg := provider.NewRegistry[email.EmailProvider]()
	_ = emailReg.Register("gmail", emailProv)

	templateID := "tmpl-1"
	svc := ingestion.NewService(
		nil, // pool — tests skip the RLS tx
		emailReg, oauthSvc,
		oauthRepo, &mockSenderRepo{configs: []domain.SenderConfiguration{
			{EmailPattern: "bank@example.com", TemplateID: &templateID},
			{EmailPattern: "wallet@example.com"},
		}},
		&mockTransactionRepo{},
		nil, &mockQueue{}, &mockDirtyFlagger{}, "immediate", nil, nil, discardLogger(),
	)

	if err := svc.ProcessJob(context.Background(), ingestion.Job{
		ProviderName: "gmail",
		EmailAddress: "user@test.com",
	}, nil); err != nil {
		t.Fatalf("ProcessJob returned unexpected error: %v", err)
	}

	queries := emailProv.CapturedQueries()
	if len(queries) != 2 {
		t.Fatalf("expected 2 queries for a mixed sender set, got %d: %q", len(queries), queries)
	}
	if !anyQueryContains(queries, "from:bank@example.com") {
		t.Errorf("no query for the template-backed sender: %q", queries)
	}
	if anyQueryContains(queries, "bank@example.com -category:promotions") {
		t.Errorf("template-backed sender must not be promo-excluded: %q", queries)
	}
	if !anyQueryContains(queries, "from:wallet@example.com -category:promotions") {
		t.Errorf("no promo-excluded query for the AI-path sender: %q", queries)
	}
}

func TestProcessJob_TemplateOnlySendersProduceOneQuery(t *testing.T) {
	oauthRepo := &processJobOAuthRepo{lastSync: nil}
	oauthSvc := newOAuthSvc(t, oauthRepo)

	emailProv := &emailprov.Fake{}
	emailReg := provider.NewRegistry[email.EmailProvider]()
	_ = emailReg.Register("gmail", emailProv)

	templateID := "tmpl-1"
	svc := ingestion.NewService(
		nil, // pool — tests skip the RLS tx
		emailReg, oauthSvc,
		oauthRepo, &mockSenderRepo{configs: []domain.SenderConfiguration{
			{EmailPattern: "bank@example.com", TemplateID: &templateID},
		}},
		&mockTransactionRepo{},
		nil, &mockQueue{}, &mockDirtyFlagger{}, "immediate", nil, nil, discardLogger(),
	)

	if err := svc.ProcessJob(context.Background(), ingestion.Job{
		ProviderName: "gmail",
		EmailAddress: "user@test.com",
	}, nil); err != nil {
		t.Fatalf("ProcessJob returned unexpected error: %v", err)
	}

	queries := emailProv.CapturedQueries()
	if len(queries) != 1 {
		t.Fatalf("expected 1 query for an all-template sender set, got %d: %q", len(queries), queries)
	}
	if strings.Contains(queries[0], "-category:promotions") {
		t.Errorf("template-only query must be byte-identical to pre-change behavior, got %q", queries[0])
	}
}

func TestProcessJob_TemplateParseAndPersist(t *testing.T) {
	oauthRepo := &processJobOAuthRepo{lastSync: nil}
	oauthSvc := newOAuthSvc(t, oauthRepo)

	tplID := "tpl-mpesa-001"
	category := "transfers"
	tplRepo := &mockTemplateRepo{
		templates: map[string]*domain.ParsingTemplate{
			tplID: {
				ID:              tplID,
				ProviderName:    "M-PESA",
				BankEmail:       "mpesa@safaricom.co.ke",
				Version:         1,
				IsCurrent:       true,
				CategoryDefault: &category,
				ParsingRules:    mpesaParsingRules(t),
			},
		},
	}
	tplSvc := service.NewTemplateService(tplRepo, slog.New(slog.DiscardHandler))

	msgBody := "Ksh1,234.56 sent to JOHN DOE on 5/3/26 at 10:00 AM."
	emailProv := &emailprov.Fake{
		Messages: []domain.EmailMessage{{MessageID: "msg-1", From: "M-PESA <mpesa@safaricom.co.ke>"}},
		GetMessageFn: func(id string) (*domain.EmailMessage, *domain.ProviderError) {
			return &domain.EmailMessage{
				MessageID:  id,
				From:       "M-PESA <mpesa@safaricom.co.ke>",
				Subject:    "M-PESA Transaction",
				Body:       msgBody,
				ReceivedAt: time.Date(2026, 3, 5, 10, 0, 0, 0, time.UTC),
			}, nil
		},
	}
	emailReg := provider.NewRegistry[email.EmailProvider]()
	_ = emailReg.Register("gmail", emailProv)

	txnRepo := &mockTransactionRepo{}
	senderRepo := &mockSenderRepo{
		configs: []domain.SenderConfiguration{{
			ID:           "sc-1",
			EmailPattern: "mpesa@safaricom.co.ke",
			TemplateID:   &tplID,
		}},
	}

	svc := ingestion.NewService(
		nil, // pool — tests skip the RLS tx
		emailReg, oauthSvc, oauthRepo, senderRepo, txnRepo,
		nil, &mockQueue{}, &mockDirtyFlagger{}, "immediate", tplSvc, nil, discardLogger(),
	)

	if err := svc.ProcessJob(context.Background(), ingestion.Job{
		ProviderName: "gmail",
		EmailAddress: "user@test.com",
	}, nil); err != nil {
		t.Fatalf("ProcessJob error: %v", err)
	}

	if len(txnRepo.created) != 1 {
		t.Fatalf("expected 1 transaction created, got %d", len(txnRepo.created))
	}

	txn := txnRepo.created[0]
	if !txn.Amount.Equal(decimal.NewFromFloat(1234.56)) {
		t.Errorf("amount = %v, want 1234.56", txn.Amount)
	}
	if txn.OriginalCurrency != "KES" {
		t.Errorf("currency = %q, want KES", txn.OriginalCurrency)
	}
	if txn.MerchantName != "JOHN DOE" {
		t.Errorf("merchant = %q, want JOHN DOE", txn.MerchantName)
	}
	if txn.ParsingMethod != "template" {
		t.Errorf("parsing_method = %q, want template", txn.ParsingMethod)
	}
	if txn.SenderConfigurationID != "sc-1" {
		t.Errorf("sender_config_id = %q, want sc-1", txn.SenderConfigurationID)
	}
	if txn.Category != "transfers" {
		t.Errorf("category = %q, want transfers", txn.Category)
	}
}

func TestProcessJob_NoTemplate_SkipsMessage(t *testing.T) {
	oauthRepo := &processJobOAuthRepo{lastSync: nil}
	oauthSvc := newOAuthSvc(t, oauthRepo)

	emailProv := &emailprov.Fake{
		Messages: []domain.EmailMessage{{MessageID: "msg-1", From: "mpesa@safaricom.co.ke"}},
		GetMessageFn: func(id string) (*domain.EmailMessage, *domain.ProviderError) {
			return &domain.EmailMessage{
				MessageID: id, From: "mpesa@safaricom.co.ke",
				Subject: "test", Body: "Ksh100.00 sent",
				ReceivedAt: time.Now(),
			}, nil
		},
	}
	emailReg := provider.NewRegistry[email.EmailProvider]()
	_ = emailReg.Register("gmail", emailProv)

	txnRepo := &mockTransactionRepo{}
	senderRepo := &mockSenderRepo{
		configs: []domain.SenderConfiguration{{
			ID:           "sc-1",
			EmailPattern: "mpesa@safaricom.co.ke",
			TemplateID:   nil, // no template
		}},
	}

	svc := ingestion.NewService(
		nil, // pool — tests skip the RLS tx
		emailReg, oauthSvc, oauthRepo, senderRepo, txnRepo,
		nil, &mockQueue{}, &mockDirtyFlagger{}, "immediate", nil, nil, discardLogger(),
	)

	if err := svc.ProcessJob(context.Background(), ingestion.Job{
		ProviderName: "gmail",
		EmailAddress: "user@test.com",
	}, nil); err != nil {
		t.Fatalf("ProcessJob error: %v", err)
	}

	if len(txnRepo.created) != 0 {
		t.Errorf("expected 0 transactions, got %d", len(txnRepo.created))
	}
}

func TestProcessJob_ParseFailure_ContinuesToNext(t *testing.T) {
	oauthRepo := &processJobOAuthRepo{lastSync: nil}
	oauthSvc := newOAuthSvc(t, oauthRepo)

	tplID := "tpl-mpesa-001"
	tplRepo := &mockTemplateRepo{
		templates: map[string]*domain.ParsingTemplate{
			tplID: {
				ID:           tplID,
				ParsingRules: mpesaParsingRules(t),
			},
		},
	}
	tplSvc := service.NewTemplateService(tplRepo, slog.New(slog.DiscardHandler))

	emailProv := &emailprov.Fake{
		Messages: []domain.EmailMessage{
			{MessageID: "msg-bad", From: "mpesa@safaricom.co.ke"},
			{MessageID: "msg-good", From: "mpesa@safaricom.co.ke"},
		},
		GetMessageFn: func(id string) (*domain.EmailMessage, *domain.ProviderError) {
			if id == "msg-bad" {
				return &domain.EmailMessage{
					MessageID: id, From: "mpesa@safaricom.co.ke",
					Subject: "bad", Body: "no amount here",
					ReceivedAt: time.Now(),
				}, nil
			}
			return &domain.EmailMessage{
				MessageID: id, From: "mpesa@safaricom.co.ke",
				Subject: "good", Body: "Ksh500.00 sent to JANE DOE on 5/3/26",
				ReceivedAt: time.Now(),
			}, nil
		},
	}
	emailReg := provider.NewRegistry[email.EmailProvider]()
	_ = emailReg.Register("gmail", emailProv)

	txnRepo := &mockTransactionRepo{}
	senderRepo := &mockSenderRepo{
		configs: []domain.SenderConfiguration{{
			ID:           "sc-1",
			EmailPattern: "mpesa@safaricom.co.ke",
			TemplateID:   &tplID,
		}},
	}

	svc := ingestion.NewService(
		nil, // pool — tests skip the RLS tx
		emailReg, oauthSvc, oauthRepo, senderRepo, txnRepo,
		nil, &mockQueue{}, &mockDirtyFlagger{}, "immediate", tplSvc, nil, discardLogger(),
	)

	if err := svc.ProcessJob(context.Background(), ingestion.Job{
		ProviderName: "gmail",
		EmailAddress: "user@test.com",
	}, nil); err != nil {
		t.Fatalf("ProcessJob error: %v", err)
	}

	if len(txnRepo.created) != 1 {
		t.Fatalf("expected 1 transaction (bad skipped, good persisted), got %d", len(txnRepo.created))
	}
	if !txnRepo.created[0].Amount.Equal(decimal.NewFromFloat(500.00)) {
		t.Errorf("amount = %v, want 500.00", txnRepo.created[0].Amount)
	}
}

// TestProcessJob_CreateFailure_DoesNotBlockOtherMessages guards against the
// batch running in one shared transaction: a DB error on one message must
// not abort every message after it in the same scan.
func TestProcessJob_CreateFailure_DoesNotBlockOtherMessages(t *testing.T) {
	oauthRepo := &processJobOAuthRepo{lastSync: nil}
	oauthSvc := newOAuthSvc(t, oauthRepo)

	tplID := "tpl-mpesa-001"
	tplRepo := &mockTemplateRepo{
		templates: map[string]*domain.ParsingTemplate{
			tplID: {
				ID:           tplID,
				ParsingRules: mpesaParsingRules(t),
			},
		},
	}
	tplSvc := service.NewTemplateService(tplRepo, slog.New(slog.DiscardHandler))

	emailProv := &emailprov.Fake{
		Messages: []domain.EmailMessage{
			{MessageID: "msg-bad", From: "mpesa@safaricom.co.ke"},
			{MessageID: "msg-good", From: "mpesa@safaricom.co.ke"},
		},
		GetMessageFn: func(id string) (*domain.EmailMessage, *domain.ProviderError) {
			return &domain.EmailMessage{
				MessageID: id, From: "mpesa@safaricom.co.ke",
				Subject: "test", Body: "Ksh500.00 sent to JANE DOE on 5/3/26",
				ReceivedAt: time.Now(),
			}, nil
		},
	}
	emailReg := provider.NewRegistry[email.EmailProvider]()
	_ = emailReg.Register("gmail", emailProv)

	txnRepo := &failOnceTransactionRepo{failMessageID: "msg-bad"}
	senderRepo := &mockSenderRepo{
		configs: []domain.SenderConfiguration{{
			ID:           "sc-1",
			EmailPattern: "mpesa@safaricom.co.ke",
			TemplateID:   &tplID,
		}},
	}

	svc := ingestion.NewService(
		nil, // pool — tests skip the RLS tx
		emailReg, oauthSvc, oauthRepo, senderRepo, txnRepo,
		nil, &mockQueue{}, &mockDirtyFlagger{}, "immediate", tplSvc, nil, discardLogger(),
	)

	if err := svc.ProcessJob(context.Background(), ingestion.Job{
		ProviderName: "gmail",
		EmailAddress: "user@test.com",
	}, nil); err != nil {
		t.Fatalf("ProcessJob error: %v", err)
	}

	if len(txnRepo.created) != 1 {
		t.Fatalf("expected msg-good to still be persisted despite msg-bad's DB error, got %d created", len(txnRepo.created))
	}
	if txnRepo.created[0].EmailMessageID != "msg-good" {
		t.Errorf("created message = %q, want msg-good", txnRepo.created[0].EmailMessageID)
	}
}

// failOnceTransactionRepo fails Create for one specific message ID and
// succeeds for all others, simulating a single bad row in an otherwise
// healthy batch.
type failOnceTransactionRepo struct {
	mockTransactionRepo
	failMessageID string
}

func (r *failOnceTransactionRepo) Create(ctx context.Context, params domain.CreateTransactionParams) (*domain.Transaction, error) {
	if params.EmailMessageID == r.failMessageID {
		return nil, fmt.Errorf("simulated db error")
	}
	return r.mockTransactionRepo.Create(ctx, params)
}

// TestProcessJob_TokenExpiredMidBatch_RefreshesAndContinues guards against a
// batch outliving its access token: the first GetMessage call for msg-2 hits
// a 401, the token is refreshed once, and the retried call succeeds — no
// message is skipped.
func TestProcessJob_TokenExpiredMidBatch_RefreshesAndContinues(t *testing.T) {
	oauthRepo := &processJobOAuthRepo{lastSync: nil}
	oauthProv := &mockOAuthProvider{
		RefreshTokenFn: func(_ context.Context, _ string) (*domain.OAuthToken, *domain.ProviderError) {
			return &domain.OAuthToken{AccessToken: "refreshed-token", ExpiresAt: time.Now().Add(time.Hour)}, nil
		},
	}
	oauthSvc := newOAuthSvcWithProvider(t, oauthRepo, oauthProv)

	tplID := "tpl-mpesa-001"
	tplRepo := &mockTemplateRepo{
		templates: map[string]*domain.ParsingTemplate{
			tplID: {ID: tplID, ParsingRules: mpesaParsingRules(t)},
		},
	}
	tplSvc := service.NewTemplateService(tplRepo, slog.New(slog.DiscardHandler))

	var expiredOnce bool
	emailProv := &emailprov.Fake{
		Messages: []domain.EmailMessage{{MessageID: "msg-1", From: "mpesa@safaricom.co.ke"}},
		GetMessageFn: func(id string) (*domain.EmailMessage, *domain.ProviderError) {
			if !expiredOnce {
				expiredOnce = true
				return nil, domain.NewAuthenticationError("gmail", "GetMessage", fmt.Errorf("token expired"))
			}
			return &domain.EmailMessage{
				MessageID: id, From: "mpesa@safaricom.co.ke",
				Subject: "test", Body: "Ksh500.00 sent to JANE DOE on 5/3/26",
				ReceivedAt: time.Now(),
			}, nil
		},
	}
	emailReg := provider.NewRegistry[email.EmailProvider]()
	_ = emailReg.Register("gmail", emailProv)

	txnRepo := &mockTransactionRepo{}
	senderRepo := &mockSenderRepo{
		configs: []domain.SenderConfiguration{{
			ID:           "sc-1",
			EmailPattern: "mpesa@safaricom.co.ke",
			TemplateID:   &tplID,
		}},
	}

	svc := ingestion.NewService(
		nil, // pool — tests skip the RLS tx
		emailReg, oauthSvc, oauthRepo, senderRepo, txnRepo,
		nil, &mockQueue{}, &mockDirtyFlagger{}, "immediate", tplSvc, nil, discardLogger(),
	)

	if err := svc.ProcessJob(context.Background(), ingestion.Job{
		ProviderName: "gmail",
		EmailAddress: "user@test.com",
	}, nil); err != nil {
		t.Fatalf("ProcessJob error: %v", err)
	}

	if len(txnRepo.created) != 1 {
		t.Fatalf("expected msg-1 to be persisted after token refresh, got %d created", len(txnRepo.created))
	}
	if len(oauthRepo.lastSyncToUpdates) != 1 {
		t.Errorf("expected last_sync to advance after a successful refresh, got %d updates", len(oauthRepo.lastSyncToUpdates))
	}
}

// TestProcessJob_TokenRefreshFails_HaltsBatchWithoutAdvancingLastSync guards
// against the original bug: a dead token used to be treated as "not found"
// (message skipped, batch kept going, last_sync advanced past the rest of the
// inbox). It must instead halt the batch as retryable so the caller retries
// once the user reconnects.
func TestProcessJob_TokenRefreshFails_HaltsBatchWithoutAdvancingLastSync(t *testing.T) {
	oauthRepo := &processJobOAuthRepo{lastSync: nil}
	oauthProv := &mockOAuthProvider{
		RefreshTokenFn: func(_ context.Context, _ string) (*domain.OAuthToken, *domain.ProviderError) {
			return nil, domain.NewAuthenticationError("google", "RefreshToken", fmt.Errorf("refresh token revoked"))
		},
	}
	oauthSvc := newOAuthSvcWithProvider(t, oauthRepo, oauthProv)

	emailProv := &emailprov.Fake{
		Messages: []domain.EmailMessage{
			{MessageID: "msg-1", From: "mpesa@safaricom.co.ke"},
			{MessageID: "msg-2", From: "mpesa@safaricom.co.ke"},
		},
		GetMessageFn: func(id string) (*domain.EmailMessage, *domain.ProviderError) {
			return nil, domain.NewAuthenticationError("gmail", "GetMessage", fmt.Errorf("token expired"))
		},
	}
	emailReg := provider.NewRegistry[email.EmailProvider]()
	_ = emailReg.Register("gmail", emailProv)

	txnRepo := &mockTransactionRepo{}
	senderRepo := &mockSenderRepo{
		configs: []domain.SenderConfiguration{{
			ID:           "sc-1",
			EmailPattern: "mpesa@safaricom.co.ke",
		}},
	}

	svc := ingestion.NewService(
		nil, // pool — tests skip the RLS tx
		emailReg, oauthSvc, oauthRepo, senderRepo, txnRepo,
		nil, &mockQueue{}, &mockDirtyFlagger{}, "immediate", nil, nil, discardLogger(),
	)

	err := svc.ProcessJob(context.Background(), ingestion.Job{
		ProviderName: "gmail",
		EmailAddress: "user@test.com",
	}, nil)
	if err == nil {
		t.Fatal("expected ProcessJob to return an error when the token can't be refreshed")
	}
	if len(oauthRepo.lastSyncToUpdates) != 0 {
		t.Errorf("last_sync must not advance past an inbox we couldn't fetch, got %d updates", len(oauthRepo.lastSyncToUpdates))
	}
	if len(txnRepo.created) != 0 {
		t.Errorf("expected no messages processed, got %d", len(txnRepo.created))
	}
}

// TestProcessJob_SyncPointBeforeProcessing verifies that UpdateLastSyncTo is
// called with a timestamp captured before ListMessages, not after processing.
func TestProcessJob_SyncPointBeforeProcessing(t *testing.T) {
	oauthRepo := &processJobOAuthRepo{lastSync: nil}
	oauthSvc := newOAuthSvc(t, oauthRepo)

	before := time.Now()

	emailProv := &emailprov.Fake{}
	emailReg := provider.NewRegistry[email.EmailProvider]()
	_ = emailReg.Register("gmail", emailProv)

	svc := ingestion.NewService(
		nil, // pool — tests skip the RLS tx
		emailReg, oauthSvc, oauthRepo,
		&mockSenderRepo{configs: []domain.SenderConfiguration{{EmailPattern: "sender@example.com"}}},
		&mockTransactionRepo{},
		nil, &mockQueue{}, &mockDirtyFlagger{}, "immediate", nil, nil, discardLogger(),
	)

	if err := svc.ProcessJob(context.Background(), ingestion.Job{
		ProviderName: "gmail",
		EmailAddress: "user@test.com",
	}, nil); err != nil {
		t.Fatalf("ProcessJob error: %v", err)
	}

	after := time.Now()

	if len(oauthRepo.lastSyncToUpdates) != 1 {
		t.Fatalf("expected UpdateLastSyncTo called once, got %d", len(oauthRepo.lastSyncToUpdates))
	}
	syncPoint := oauthRepo.lastSyncToUpdates[0]
	if syncPoint.Before(before) || syncPoint.After(after) {
		t.Errorf("syncPoint %v outside expected range [%v, %v]", syncPoint, before, after)
	}
	if oauthRepo.lastSyncCalled {
		t.Error("UpdateLastSync (without To) should not be called")
	}
}

// TestProcessJob_ListMessagesError_DoesNotUpdateLastSync verifies the cursor is
// not advanced when the Gmail API call fails.
func TestProcessJob_ListMessagesError_DoesNotUpdateLastSync(t *testing.T) {
	lastSync := time.Date(2026, 3, 5, 10, 0, 0, 0, time.UTC)
	oauthRepo := &processJobOAuthRepo{lastSync: &lastSync}
	oauthSvc := newOAuthSvc(t, oauthRepo)

	emailProv := &emailprov.Fake{
		ListErr: domain.NewInternalError("gmail", "ListMessages", fmt.Errorf("api error")),
	}
	emailReg := provider.NewRegistry[email.EmailProvider]()
	_ = emailReg.Register("gmail", emailProv)

	svc := ingestion.NewService(
		nil, // pool — tests skip the RLS tx
		emailReg, oauthSvc, oauthRepo,
		&mockSenderRepo{configs: []domain.SenderConfiguration{{EmailPattern: "sender@example.com"}}},
		&mockTransactionRepo{},
		nil, &mockQueue{}, &mockDirtyFlagger{}, "immediate", nil, nil, discardLogger(),
	)

	err := svc.ProcessJob(context.Background(), ingestion.Job{
		ProviderName: "gmail",
		EmailAddress: "user@test.com",
	}, nil)
	if err == nil {
		t.Fatal("expected error from ProcessJob, got nil")
	}
	if len(oauthRepo.lastSyncToUpdates) != 0 {
		t.Errorf("UpdateLastSyncTo should not be called on ListMessages error, got %d calls", len(oauthRepo.lastSyncToUpdates))
	}
}

// TestProcessJob_EmptyMessages_UpdatesLastSync verifies the cursor advances even
// when no emails are returned, preventing repeated empty-window scans.
func TestProcessJob_EmptyMessages_UpdatesLastSync(t *testing.T) {
	oauthRepo := &processJobOAuthRepo{lastSync: nil}
	oauthSvc := newOAuthSvc(t, oauthRepo)

	emailProv := &emailprov.Fake{}
	emailReg := provider.NewRegistry[email.EmailProvider]()
	_ = emailReg.Register("gmail", emailProv)

	svc := ingestion.NewService(
		nil, // pool — tests skip the RLS tx
		emailReg, oauthSvc, oauthRepo,
		&mockSenderRepo{configs: []domain.SenderConfiguration{{EmailPattern: "sender@example.com"}}},
		&mockTransactionRepo{},
		nil, &mockQueue{}, &mockDirtyFlagger{}, "immediate", nil, nil, discardLogger(),
	)

	if err := svc.ProcessJob(context.Background(), ingestion.Job{
		ProviderName: "gmail",
		EmailAddress: "user@test.com",
	}, nil); err != nil {
		t.Fatalf("ProcessJob error: %v", err)
	}

	if len(oauthRepo.lastSyncToUpdates) != 1 {
		t.Errorf("expected UpdateLastSyncTo called once for empty batch, got %d", len(oauthRepo.lastSyncToUpdates))
	}
}

// TestProcessJob_OverlapAppliedToLastSync verifies the 5-second overlap is
// subtracted from lastSync when building the query epoch.
func TestProcessJob_OverlapAppliedToLastSync(t *testing.T) {
	lastSync := time.Date(2026, 3, 5, 10, 0, 0, 0, time.UTC)
	oauthRepo := &processJobOAuthRepo{lastSync: &lastSync}
	oauthSvc := newOAuthSvc(t, oauthRepo)

	emailProv := &emailprov.Fake{}
	emailReg := provider.NewRegistry[email.EmailProvider]()
	_ = emailReg.Register("gmail", emailProv)

	svc := ingestion.NewService(
		nil, // pool — tests skip the RLS tx
		emailReg, oauthSvc, oauthRepo,
		&mockSenderRepo{configs: []domain.SenderConfiguration{{EmailPattern: "sender@example.com"}}},
		&mockTransactionRepo{},
		nil, &mockQueue{}, &mockDirtyFlagger{}, "immediate", nil, nil, discardLogger(),
	)

	if err := svc.ProcessJob(context.Background(), ingestion.Job{
		ProviderName: "gmail",
		EmailAddress: "user@test.com",
	}, nil); err != nil {
		t.Fatalf("ProcessJob error: %v", err)
	}

	expected := fmt.Sprintf("after:%d", lastSync.Unix()-ingestion.SyncOverlapSeconds)
	if !strings.Contains(emailProv.CapturedQuery(), expected) {
		t.Errorf("query %q does not contain overlap-adjusted epoch %q", emailProv.CapturedQuery(), expected)
	}
}

// TestProcessJob_OnConflict_NotCountedAsProcessed verifies that a duplicate
// email (Create returns nil on conflict) does not increment processed count
// and does not trigger txnSvc goroutines.
func TestProcessJob_OnConflict_NotCountedAsProcessed(t *testing.T) {
	oauthRepo := &processJobOAuthRepo{lastSync: nil}
	oauthSvc := newOAuthSvc(t, oauthRepo)

	tplID := "tpl-1"
	tplRepo := &mockTemplateRepo{
		templates: map[string]*domain.ParsingTemplate{
			tplID: {
				ID:           tplID,
				ParsingRules: mpesaParsingRules(t),
			},
		},
	}
	tplSvc := service.NewTemplateService(tplRepo, discardLogger())

	emailProv := &emailprov.Fake{
		Messages: []domain.EmailMessage{{MessageID: "msg-dup", From: "mpesa@safaricom.co.ke"}},
		GetMessageFn: func(id string) (*domain.EmailMessage, *domain.ProviderError) {
			return &domain.EmailMessage{
				MessageID: id, From: "mpesa@safaricom.co.ke",
				Body: "Ksh200.00 sent to ALICE on 5/3/26",
			}, nil
		},
	}
	emailReg := provider.NewRegistry[email.EmailProvider]()
	_ = emailReg.Register("gmail", emailProv)

	// Simulate ON CONFLICT DO NOTHING: Create returns (nil, nil).
	conflictRepo := &conflictTransactionRepo{}
	senderRepo := &mockSenderRepo{
		configs: []domain.SenderConfiguration{{
			ID:           "sc-1",
			EmailPattern: "mpesa@safaricom.co.ke",
			TemplateID:   &tplID,
		}},
	}

	svc := ingestion.NewService(
		nil, // pool — tests skip the RLS tx
		emailReg, oauthSvc, oauthRepo, senderRepo, conflictRepo,
		nil, &mockQueue{}, &mockDirtyFlagger{}, "immediate", tplSvc, nil, discardLogger(),
	)

	if err := svc.ProcessJob(context.Background(), ingestion.Job{
		ProviderName: "gmail",
		EmailAddress: "user@test.com",
	}, nil); err != nil {
		t.Fatalf("ProcessJob error: %v", err)
	}

	if conflictRepo.createCalls != 1 {
		t.Errorf("expected Create called once, got %d", conflictRepo.createCalls)
	}
}

// conflictTransactionRepo simulates ON CONFLICT DO NOTHING (returns nil, nil).
type conflictTransactionRepo struct {
	createCalls int
}

func (r *conflictTransactionRepo) Create(_ context.Context, _ domain.CreateTransactionParams) (*domain.Transaction, error) {
	r.createCalls++
	return nil, nil // ON CONFLICT DO NOTHING
}
func (r *conflictTransactionRepo) CreateManual(_ context.Context, _ domain.CreateManualTransactionParams) (*domain.Transaction, bool, error) {
	return nil, false, nil
}
func (r *conflictTransactionRepo) FindByID(_ context.Context, _ string) (*domain.Transaction, error) {
	return nil, nil
}

func (r *conflictTransactionRepo) ExistsByEmailMessageID(_ context.Context, _, _ string) (bool, error) {
	// Let the ON CONFLICT test still hit Create, so pretend it doesn't exist yet
	return false, nil
}

func (r *conflictTransactionRepo) ExistingEmailMessageIDs(_ context.Context, _ string, _ []string) (map[string]struct{}, error) {
	return nil, nil
}

func (r *conflictTransactionRepo) DistinctCurrencies(_ context.Context, _ string) ([]string, error) {
	return nil, nil
}

func (r *conflictTransactionRepo) List(_ context.Context, _, _ string, _ int, _ domain.TransactionFilters, _ txnrepo.ConversionRates) ([]domain.Transaction, error) {
	return nil, nil
}
func (r *conflictTransactionRepo) UpdateReview(_ context.Context, _, _ string, _ *string, _ decimal.NullDecimal, _ *string) (*domain.Transaction, error) {
	return nil, nil
}
func (r *conflictTransactionRepo) ListTransactionReview(_ context.Context, _, _ string, _ int) ([]domain.Transaction, error) {
	return nil, nil
}
func (r *conflictTransactionRepo) CountTransactionReview(_ context.Context, _ string) (int, error) {
	return 0, nil
}
func (r *conflictTransactionRepo) SumByCurrency(_ context.Context, _ string, _, _ time.Time) (map[string]decimal.Decimal, error) {
	return nil, nil
}
func (r *conflictTransactionRepo) SumByCategoryAndCurrency(_ context.Context, _ string, _, _ time.Time) ([]domain.CategoryCurrencySum, error) {
	return nil, nil
}

func (r *conflictTransactionRepo) BaselineSpendByDay(_ context.Context, _ string, _ int, _ time.Time) ([]domain.DayCurrencySum, error) {
	return nil, nil
}

func (r *conflictTransactionRepo) CurrentMonthSpendByDay(_ context.Context, _ string, _ time.Time) ([]domain.DayCurrencySum, error) {
	return nil, nil
}

func (r *conflictTransactionRepo) MonthsWithSpend(_ context.Context, _ string, _ int, _ time.Time) (int, error) {
	return 0, nil
}

var _ txnrepo.Repository = (*conflictTransactionRepo)(nil)

// TestProcessJob_UpdateLastSyncTo_IsMonotonic verifies that if last_sync has
// already been advanced by a concurrent job, a stale syncPoint does not
// overwrite it. The mock simulates the conditional SQL predicate.
func TestProcessJob_UpdateLastSyncTo_IsMonotonic(t *testing.T) {
	newerSync := time.Now().Add(10 * time.Second)
	oauthRepo := &monotonicOAuthRepo{currentLastSync: newerSync}
	oauthSvc := newOAuthSvc(t, oauthRepo)

	emailProv := &emailprov.Fake{}
	emailReg := provider.NewRegistry[email.EmailProvider]()
	_ = emailReg.Register("gmail", emailProv)

	svc := ingestion.NewService(
		nil, // pool — tests skip the RLS tx
		emailReg, oauthSvc, oauthRepo,
		&mockSenderRepo{configs: []domain.SenderConfiguration{{EmailPattern: "sender@example.com"}}},
		&mockTransactionRepo{},
		nil, &mockQueue{}, &mockDirtyFlagger{}, "immediate", nil, nil, discardLogger(),
	)

	if err := svc.ProcessJob(context.Background(), ingestion.Job{
		ProviderName: "gmail",
		EmailAddress: "user@test.com",
	}, nil); err != nil {
		t.Fatalf("ProcessJob error: %v", err)
	}

	// UpdateLastSyncTo was called, but the stored value should not have regressed.
	if oauthRepo.storedLastSync.Before(newerSync) {
		t.Errorf("last_sync regressed: stored %v is before the pre-existing %v", oauthRepo.storedLastSync, newerSync)
	}
}

// monotonicOAuthRepo simulates the SQL monotonic predicate: UpdateLastSyncTo
// is a no-op when the incoming time is not newer than the current value.
type monotonicOAuthRepo struct {
	processJobOAuthRepo
	currentLastSync time.Time
	storedLastSync  time.Time
}

func (r *monotonicOAuthRepo) GetLastSync(_ context.Context, _, _ string) (*time.Time, error) {
	return &r.currentLastSync, nil
}

func (r *monotonicOAuthRepo) UpdateLastSyncTo(_ context.Context, _, _ string, t time.Time) error {
	if t.After(r.currentLastSync) {
		r.storedLastSync = t
	} else {
		r.storedLastSync = r.currentLastSync // no-op: keep current
	}
	return nil
}

// --- Submission fork tests ---

// recordingSubmissionIngester captures AttachForward calls and can simulate
// stale-token / transient-failure responses.
type recordingSubmissionIngester struct {
	calls           []recordedAttach
	respond         func(token string) error
	activeIntent    bool  // HasActiveIntent return
	activeIntentErr error // HasActiveIntent error injection
}

type recordedAttach struct {
	userID  string
	token   string
	subject string
	msgID   string
}

func (r *recordingSubmissionIngester) AttachForward(_ context.Context, userID, token string, msg *domain.EmailMessage) error {
	r.calls = append(r.calls, recordedAttach{userID: userID, token: token, subject: msg.Subject, msgID: msg.MessageID})
	if r.respond != nil {
		return r.respond(token)
	}
	return nil
}

func (r *recordingSubmissionIngester) HasActiveIntent(_ context.Context, _ string) (bool, error) {
	if r.activeIntentErr != nil {
		return false, r.activeIntentErr
	}
	return r.activeIntent, nil
}

// buildSubmissionTestSvc wires a worker service with the submission fork
// enabled. Returns the service, the recording ingester, and the txn repo so
// tests can assert "fork ran AND txn parser did not".
func buildSubmissionTestSvc(
	t *testing.T,
	messages []domain.EmailMessage,
	getMessage func(id string) (*domain.EmailMessage, *domain.ProviderError),
	respond func(token string) error,
) (*ingestion.Service, *recordingSubmissionIngester, *mockTransactionRepo) {
	t.Helper()
	oauthRepo := &processJobOAuthRepo{lastSync: nil}
	oauthSvc := newOAuthSvc(t, oauthRepo)

	emailProv := &emailprov.Fake{Messages: messages, GetMessageFn: getMessage}
	emailReg := provider.NewRegistry[email.EmailProvider]()
	_ = emailReg.Register("gmail", emailProv)

	txnRepo := &mockTransactionRepo{}
	senderRepo := &mockSenderRepo{
		// A sender_configuration that would match the From of the test messages
		// so we can prove the fork SKIPS the transaction path when a token is
		// present (otherwise we'd be testing the absence of sender config).
		configs: []domain.SenderConfiguration{{
			ID:           "sc-bank",
			EmailPattern: "alerts@bank.com",
			TemplateID:   nil, // doesn't matter — fork should return before this is read
		}},
	}

	ingester := &recordingSubmissionIngester{respond: respond, activeIntent: true}

	svc := ingestion.NewService(
		nil, // pool — tests skip the RLS tx
		emailReg, oauthSvc, oauthRepo, senderRepo, txnRepo,
		nil, &mockQueue{}, &mockDirtyFlagger{}, "immediate", nil, nil, discardLogger(),
	).WithSubmissions(ingester, service.ExtractSubmissionToken)

	return svc, ingester, txnRepo
}

// TestProcessJob_SubmissionFork_RoutesByToken verifies that a forwarded
// message with a token in the subject lands in the submission service and
// never touches the transaction parser.
func TestProcessJob_SubmissionFork_RoutesByToken(t *testing.T) {
	const token = "RDR-AAAA-BBBB-CCCC"
	msgs := []domain.EmailMessage{{MessageID: "m1", From: "alerts@bank.com"}}
	getMsg := func(id string) (*domain.EmailMessage, *domain.ProviderError) {
		return &domain.EmailMessage{
			MessageID:  id,
			From:       "alerts@bank.com",
			Subject:    "Fwd: " + token + " — receipt",
			Body:       "Hi, your account was debited.",
			ReceivedAt: time.Now(),
		}, nil
	}
	svc, ingester, txnRepo := buildSubmissionTestSvc(t, msgs, getMsg, nil)

	if err := svc.ProcessJob(context.Background(), ingestion.Job{
		ProviderName: "gmail", EmailAddress: "user@test.com",
	}, nil); err != nil {
		t.Fatalf("ProcessJob: %v", err)
	}
	if len(ingester.calls) != 1 {
		t.Fatalf("expected 1 AttachForward call, got %d", len(ingester.calls))
	}
	if ingester.calls[0].token != token {
		t.Fatalf("token: got %q want %q", ingester.calls[0].token, token)
	}
	if len(txnRepo.created) != 0 {
		t.Fatalf("transaction parser should NOT have been called for forwarded email, got %d txns",
			len(txnRepo.created))
	}
}

// TestProcessJob_SubmissionFork_NoToken_KeepsExistingPath verifies the
// presence of the fork doesn't regress the transaction path when the message
// has no token in its subject.
func TestProcessJob_SubmissionFork_NoToken_KeepsExistingPath(t *testing.T) {
	msgs := []domain.EmailMessage{{MessageID: "m1", From: "alerts@bank.com"}}
	getMsg := func(id string) (*domain.EmailMessage, *domain.ProviderError) {
		return &domain.EmailMessage{
			MessageID:  id,
			From:       "alerts@bank.com",
			Subject:    "Account debit notification", // no token
			Body:       "Hi, your account was debited.",
			ReceivedAt: time.Now(),
		}, nil
	}
	svc, ingester, _ := buildSubmissionTestSvc(t, msgs, getMsg, nil)

	if err := svc.ProcessJob(context.Background(), ingestion.Job{
		ProviderName: "gmail", EmailAddress: "user@test.com",
	}, nil); err != nil {
		t.Fatalf("ProcessJob: %v", err)
	}
	if len(ingester.calls) != 0 {
		t.Fatalf("expected 0 AttachForward calls for tokenless subject, got %d", len(ingester.calls))
	}
}

// TestProcessJob_SubmissionFork_StaleTokenIsBenign verifies the stale-token
// sentinel does not get logged as an error and the message is treated as
// processed (the worker continues, the next message in the batch runs).
func TestProcessJob_SubmissionFork_StaleTokenIsBenign(t *testing.T) {
	const token = "RDR-CCCC-DDDD-EEEE"
	msgs := []domain.EmailMessage{
		{MessageID: "m1", From: "alerts@bank.com"},
		{MessageID: "m2", From: "alerts@bank.com"},
	}
	getMsg := func(id string) (*domain.EmailMessage, *domain.ProviderError) {
		return &domain.EmailMessage{
			MessageID:  id,
			From:       "alerts@bank.com",
			Subject:    "Fwd: " + token,
			Body:       "stale",
			ReceivedAt: time.Now(),
		}, nil
	}
	respond := func(_ string) error { return service.ErrStaleSubmissionToken }
	svc, ingester, txnRepo := buildSubmissionTestSvc(t, msgs, getMsg, respond)

	if err := svc.ProcessJob(context.Background(), ingestion.Job{
		ProviderName: "gmail", EmailAddress: "user@test.com",
	}, nil); err != nil {
		t.Fatalf("ProcessJob: %v", err)
	}
	if len(ingester.calls) != 2 {
		t.Fatalf("expected both messages to reach AttachForward, got %d", len(ingester.calls))
	}
	if len(txnRepo.created) != 0 {
		t.Fatalf("stale tokens must not fall through to txn parser, got %d txns", len(txnRepo.created))
	}
}

// TestProcessJob_SubmissionScan_TokenExpiredMidScan_RefreshesAndContinues
// mirrors TestProcessJob_TokenExpiredMidBatch_RefreshesAndContinues for the
// submission-scan fork: a 401 on GetMessage must refresh the token once and
// retry, not silently drop the forwarded email.
func TestProcessJob_SubmissionScan_TokenExpiredMidScan_RefreshesAndContinues(t *testing.T) {
	const token = "RDR-AAAA-BBBB-CCCC"
	oauthRepo := &processJobOAuthRepo{lastSync: nil}
	oauthProv := &mockOAuthProvider{
		RefreshTokenFn: func(_ context.Context, _ string) (*domain.OAuthToken, *domain.ProviderError) {
			return &domain.OAuthToken{AccessToken: "refreshed-token", ExpiresAt: time.Now().Add(time.Hour)}, nil
		},
	}
	oauthSvc := newOAuthSvcWithProvider(t, oauthRepo, oauthProv)

	var expiredOnce bool
	emailProv := &emailprov.Fake{
		Messages: []domain.EmailMessage{{MessageID: "m1", From: "alerts@bank.com"}},
		GetMessageFn: func(id string) (*domain.EmailMessage, *domain.ProviderError) {
			if !expiredOnce {
				expiredOnce = true
				return nil, domain.NewAuthenticationError("gmail", "GetMessage", fmt.Errorf("token expired"))
			}
			return &domain.EmailMessage{
				MessageID:  id,
				From:       "alerts@bank.com",
				Subject:    "Fwd: " + token,
				Body:       "Hi, your account was debited.",
				ReceivedAt: time.Now(),
			}, nil
		},
	}
	emailReg := provider.NewRegistry[email.EmailProvider]()
	_ = emailReg.Register("gmail", emailProv)

	txnRepo := &mockTransactionRepo{}
	// No sender configs: the transaction scan's query is empty and it never
	// touches GetMessage, so the 401 below is guaranteed to happen on the
	// submission scan's own fetch, not get consumed by the other path first.
	senderRepo := &mockSenderRepo{}
	ingester := &recordingSubmissionIngester{activeIntent: true}

	svc := ingestion.NewService(
		nil, // pool — tests skip the RLS tx
		emailReg, oauthSvc, oauthRepo, senderRepo, txnRepo,
		nil, &mockQueue{}, &mockDirtyFlagger{}, "immediate", nil, nil, discardLogger(),
	).WithSubmissions(ingester, service.ExtractSubmissionToken)

	if err := svc.ProcessJob(context.Background(), ingestion.Job{
		ProviderName: "gmail", EmailAddress: "user@test.com",
	}, nil); err != nil {
		t.Fatalf("ProcessJob: %v", err)
	}
	if len(ingester.calls) != 1 {
		t.Fatalf("expected the forwarded email to reach AttachForward after token refresh, got %d calls", len(ingester.calls))
	}
	if ingester.calls[0].token != token {
		t.Fatalf("token: got %q want %q", ingester.calls[0].token, token)
	}
}

// anyQueryContains reports whether any captured query contains substr.
func anyQueryContains(queries []string, substr string) bool {
	for _, q := range queries {
		if strings.Contains(q, substr) {
			return true
		}
	}
	return false
}

// TestProcessJob_TransactionAndSubmissionScansAreSeparate verifies the two
// scans run as distinct Gmail fetches: the transaction (sender) query never
// carries subject:RDR-, and the submission query never carries the sender
// filter. With a live intent, both queries fire.
func TestProcessJob_TransactionAndSubmissionScansAreSeparate(t *testing.T) {
	oauthRepo := &processJobOAuthRepo{lastSync: nil}
	oauthSvc := newOAuthSvc(t, oauthRepo)

	emailProv := &emailprov.Fake{}
	emailReg := provider.NewRegistry[email.EmailProvider]()
	_ = emailReg.Register("gmail", emailProv)

	svc := ingestion.NewService(
		nil, // pool — tests skip the RLS tx
		emailReg, oauthSvc, oauthRepo,
		&mockSenderRepo{configs: []domain.SenderConfiguration{{EmailPattern: "sender@example.com"}}},
		&mockTransactionRepo{},
		nil, &mockQueue{}, &mockDirtyFlagger{}, "immediate", nil, nil, discardLogger(),
	).WithSubmissions(&recordingSubmissionIngester{activeIntent: true}, service.ExtractSubmissionToken)

	if err := svc.ProcessJob(context.Background(), ingestion.Job{
		ProviderName: "gmail", EmailAddress: "user@test.com",
	}, nil); err != nil {
		t.Fatalf("ProcessJob: %v", err)
	}
	queries := emailProv.CapturedQueries()
	if len(queries) != 2 {
		t.Fatalf("expected 2 queries (transaction + submission), got %d: %q", len(queries), queries)
	}
	var senderQ, subQ string
	for _, q := range queries {
		switch {
		case strings.Contains(q, "from:sender@example.com"):
			senderQ = q
		case strings.Contains(q, "subject:RDR"):
			subQ = q
		}
	}
	if senderQ == "" {
		t.Fatalf("no sender-only query captured: %q", queries)
	}
	if strings.Contains(senderQ, "subject:RDR") {
		t.Fatalf("transaction query must NOT contain subject:RDR, got %q", senderQ)
	}
	if subQ == "" {
		t.Fatalf("no submission query captured: %q", queries)
	}
	if strings.Contains(subQ, "from:") {
		t.Fatalf("submission query must NOT contain a sender filter, got %q", subQ)
	}
}

// TestProcessJob_SubmissionScanRunsWithNoSenderConfigs: a user with zero sender
// configs and a live intent still gets a submission scan (and only that — no
// transaction fetch fires).
func TestProcessJob_SubmissionScanRunsWithNoSenderConfigs(t *testing.T) {
	oauthRepo := &processJobOAuthRepo{lastSync: nil}
	oauthSvc := newOAuthSvc(t, oauthRepo)

	emailProv := &emailprov.Fake{}
	emailReg := provider.NewRegistry[email.EmailProvider]()
	_ = emailReg.Register("gmail", emailProv)

	svc := ingestion.NewService(
		nil, // pool — tests skip the RLS tx
		emailReg, oauthSvc, oauthRepo,
		&mockSenderRepo{configs: nil}, // zero configs
		&mockTransactionRepo{},
		nil, &mockQueue{}, &mockDirtyFlagger{}, "immediate", nil, nil, discardLogger(),
	).WithSubmissions(&recordingSubmissionIngester{activeIntent: true}, service.ExtractSubmissionToken)

	if err := svc.ProcessJob(context.Background(), ingestion.Job{
		ProviderName: "gmail", EmailAddress: "user@test.com",
	}, nil); err != nil {
		t.Fatalf("ProcessJob: %v", err)
	}
	queries := emailProv.CapturedQueries()
	if len(queries) != 1 {
		t.Fatalf("expected exactly 1 query (submission only), got %d: %q", len(queries), queries)
	}
	if !strings.Contains(queries[0], "subject:RDR") {
		t.Fatalf("expected submission query, got %q", queries[0])
	}
}

// TestProcessJob_NoSubmissionScan_WhenNoActiveIntent: the submission fork is
// wired but the user has no live intent, so no RDR- fetch happens. This is the
// gate that stops scanning RDR- for users not mid-submission.
func TestProcessJob_NoSubmissionScan_WhenNoActiveIntent(t *testing.T) {
	oauthRepo := &processJobOAuthRepo{lastSync: nil}
	oauthSvc := newOAuthSvc(t, oauthRepo)

	emailProv := &emailprov.Fake{}
	emailReg := provider.NewRegistry[email.EmailProvider]()
	_ = emailReg.Register("gmail", emailProv)

	ingester := &recordingSubmissionIngester{activeIntent: false}
	svc := ingestion.NewService(
		nil, // pool — tests skip the RLS tx
		emailReg, oauthSvc, oauthRepo,
		&mockSenderRepo{configs: []domain.SenderConfiguration{{EmailPattern: "sender@example.com"}}},
		&mockTransactionRepo{},
		nil, &mockQueue{}, &mockDirtyFlagger{}, "immediate", nil, nil, discardLogger(),
	).WithSubmissions(ingester, service.ExtractSubmissionToken)

	if err := svc.ProcessJob(context.Background(), ingestion.Job{
		ProviderName: "gmail", EmailAddress: "user@test.com",
	}, nil); err != nil {
		t.Fatalf("ProcessJob: %v", err)
	}
	if anyQueryContains(emailProv.CapturedQueries(), "subject:RDR") {
		t.Fatalf("submission scan must not run without an active intent: %q", emailProv.CapturedQueries())
	}
	if len(ingester.calls) != 0 {
		t.Fatalf("AttachForward should not be called without an active intent, got %d", len(ingester.calls))
	}
}

// TestProcessJob_SubmissionScanSkipped_OnActiveIntentError: an error from the
// active-intent check must never block transaction ingestion — the submission
// scan is skipped, the transaction scan still runs, and ProcessJob succeeds.
func TestProcessJob_SubmissionScanSkipped_OnActiveIntentError(t *testing.T) {
	oauthRepo := &processJobOAuthRepo{lastSync: nil}
	oauthSvc := newOAuthSvc(t, oauthRepo)

	emailProv := &emailprov.Fake{}
	emailReg := provider.NewRegistry[email.EmailProvider]()
	_ = emailReg.Register("gmail", emailProv)

	ingester := &recordingSubmissionIngester{activeIntentErr: errors.New("db down")}
	svc := ingestion.NewService(
		nil, // pool — tests skip the RLS tx
		emailReg, oauthSvc, oauthRepo,
		&mockSenderRepo{configs: []domain.SenderConfiguration{{EmailPattern: "sender@example.com"}}},
		&mockTransactionRepo{},
		nil, &mockQueue{}, &mockDirtyFlagger{}, "immediate", nil, nil, discardLogger(),
	).WithSubmissions(ingester, service.ExtractSubmissionToken)

	if err := svc.ProcessJob(context.Background(), ingestion.Job{
		ProviderName: "gmail", EmailAddress: "user@test.com",
	}, nil); err != nil {
		t.Fatalf("ProcessJob should not fail on active-intent error: %v", err)
	}
	if !anyQueryContains(emailProv.CapturedQueries(), "from:sender@example.com") {
		t.Fatalf("transaction scan must still run, got %q", emailProv.CapturedQueries())
	}
	if anyQueryContains(emailProv.CapturedQueries(), "subject:RDR") {
		t.Fatalf("submission scan must be skipped on active-intent error: %q", emailProv.CapturedQueries())
	}
}

// TestProcessJob_StillSkipsWhenNeitherSenderNorSubmission preserves the
// existing short-circuit when nothing is wired.
func TestProcessJob_StillSkipsWhenNeitherSenderNorSubmission(t *testing.T) {
	oauthRepo := &processJobOAuthRepo{lastSync: nil}
	oauthSvc := newOAuthSvc(t, oauthRepo)

	emailProv := &emailprov.Fake{}
	emailReg := provider.NewRegistry[email.EmailProvider]()
	_ = emailReg.Register("gmail", emailProv)

	svc := ingestion.NewService(
		nil, // pool — tests skip the RLS tx
		emailReg, oauthSvc, oauthRepo,
		&mockSenderRepo{configs: nil}, &mockTransactionRepo{},
		nil, &mockQueue{}, &mockDirtyFlagger{}, "immediate", nil, nil, discardLogger(),
	) // no WithSubmissions

	if err := svc.ProcessJob(context.Background(), ingestion.Job{
		ProviderName: "gmail", EmailAddress: "user@test.com",
	}, nil); err != nil {
		t.Fatalf("ProcessJob: %v", err)
	}
	if emailProv.CapturedQuery() != "" {
		t.Fatalf("ProcessJob should have skipped, but captured query: %q", emailProv.CapturedQuery())
	}
}

// TestProcessUserScan_NeverScansSubmissionSubject verifies onboarding imports
// transactions only: even with the submission fork wired AND a live intent, the
// onboarding scan must never include subject:RDR- (that's the worker's job).
// This is the fix for the user-reported "2 emails found at onboarding" bug.
func TestProcessUserScan_NeverScansSubmissionSubject(t *testing.T) {
	oauthRepo := &processJobOAuthRepo{
		lastSync:  nil,
		providers: []oauthrepo.ConnectedEmail{{Provider: "google", Email: "user@test.com"}},
	}
	oauthSvc := newOAuthSvc(t, oauthRepo)

	emailProv := &emailprov.Fake{}
	emailReg := provider.NewRegistry[email.EmailProvider]()
	_ = emailReg.Register("gmail", emailProv)

	svc := ingestion.NewService(
		nil, // pool — tests skip the RLS tx
		emailReg, oauthSvc, oauthRepo,
		&mockSenderRepo{configs: []domain.SenderConfiguration{{EmailPattern: "sender@example.com"}}},
		&mockTransactionRepo{},
		nil, &mockQueue{}, &mockDirtyFlagger{}, "immediate", nil, nil, discardLogger(),
	).WithSubmissions(&recordingSubmissionIngester{activeIntent: true}, service.ExtractSubmissionToken)

	if _, err := svc.RunScan(context.Background(), "user-1", 0, nil, nil); err != nil {
		t.Fatalf("RunScan: %v", err)
	}
	if anyQueryContains(emailProv.CapturedQueries(), "subject:RDR") {
		t.Fatalf("onboarding scan must never include subject:RDR, got %q", emailProv.CapturedQueries())
	}
	if !anyQueryContains(emailProv.CapturedQueries(), "from:sender@example.com") {
		t.Fatalf("onboarding should still run the sender query, got %q", emailProv.CapturedQueries())
	}
}

// countErrFailureRepo simulates a DB error on CountByMessage (e.g. connection
// blip), independent of how many failures have actually been recorded.
type countErrFailureRepo struct {
	fakeFailureRepo
}

func (r *countErrFailureRepo) CountByMessage(_ context.Context, _, _ string) (int, error) {
	return 0, fmt.Errorf("simulated db error")
}

// TestProcessJob_TransientAIFailure_CountErrorRetriesInsteadOfDropping guards
// against a DB error on the retry-count lookup being misread as "cap
// exceeded": that would silently drop the message and advance last_sync past
// it, permanently losing data. A count error must be treated as "unknown",
// which means retry.
func TestProcessJob_TransientAIFailure_CountErrorRetriesInsteadOfDropping(t *testing.T) {
	oauthRepo := &processJobOAuthRepo{lastSync: nil}
	oauthSvc := newOAuthSvc(t, oauthRepo)

	emailProv := &emailprov.Fake{
		Messages: []domain.EmailMessage{{MessageID: "msg-poison", From: "biller@example.com"}},
		GetMessageFn: func(id string) (*domain.EmailMessage, *domain.ProviderError) {
			return &domain.EmailMessage{
				MessageID: id, From: "biller@example.com",
				Subject: "receipt", Body: "1 USD",
				ReceivedAt: time.Now(),
			}, nil
		},
	}
	emailReg := provider.NewRegistry[email.EmailProvider]()
	_ = emailReg.Register("gmail", emailProv)

	senderRepo := &mockSenderRepo{
		configs: []domain.SenderConfiguration{{
			ID:           "sc-1",
			EmailPattern: "biller@example.com",
			TemplateID:   nil, // no template -> routes to AI fallback
		}},
	}
	failureRepo := &countErrFailureRepo{}
	extProv := &extractorprov.Fake{
		ExtractStructuredFn: func(_ context.Context, _ string, _ map[string]interface{}, _ map[string][]string) (*domain.StructuredExtraction, *domain.ProviderError) {
			return nil, domain.NewUnavailableError("mlworker", "extract_structured", fmt.Errorf("timeout"))
		},
	}
	txnParser := service.NewTransactionParser(extProv, nil, nil, discardLogger(), nil)
	gate := access.NewAccessGate(nil, "", nil, discardLogger())

	svc := ingestion.NewService(
		nil, // pool — tests skip the RLS tx
		emailReg, oauthSvc, oauthRepo, senderRepo, &mockTransactionRepo{},
		failureRepo, &mockQueue{}, &mockDirtyFlagger{}, "immediate", nil, nil, discardLogger(),
	).WithAI(gate, txnParser)

	job := ingestion.Job{ProviderName: "gmail", EmailAddress: "user@test.com"}

	if err := svc.ProcessJob(context.Background(), job, nil); err == nil {
		t.Fatal("expected a retryable error when the failure count lookup itself errors, got nil")
	}
	if len(oauthRepo.lastSyncToUpdates) != 0 {
		t.Fatalf("last_sync must not advance when we can't confirm the retry cap was hit, got %d updates", len(oauthRepo.lastSyncToUpdates))
	}
}

// TestProcessJob_TransientAIFailure_CapsRetriesThenAdvances guards against a
// single message that fails the same way on every AI-parse attempt (e.g. one
// that reliably exceeds ml-worker's timeout) blocking last_sync forever: the
// job should keep returning a retryable error (and NOT advance last_sync)
// for up to maxTransientAttempts calls, then give up on that message and
// advance normally.
func TestProcessJob_TransientAIFailure_CapsRetriesThenAdvances(t *testing.T) {
	oauthRepo := &processJobOAuthRepo{lastSync: nil}
	oauthSvc := newOAuthSvc(t, oauthRepo)

	emailProv := &emailprov.Fake{
		Messages: []domain.EmailMessage{{MessageID: "msg-poison", From: "biller@example.com"}},
		GetMessageFn: func(id string) (*domain.EmailMessage, *domain.ProviderError) {
			return &domain.EmailMessage{
				MessageID: id, From: "biller@example.com",
				Subject: "receipt", Body: "1 USD",
				ReceivedAt: time.Now(),
			}, nil
		},
	}
	emailReg := provider.NewRegistry[email.EmailProvider]()
	_ = emailReg.Register("gmail", emailProv)

	senderRepo := &mockSenderRepo{
		configs: []domain.SenderConfiguration{{
			ID:           "sc-1",
			EmailPattern: "biller@example.com",
			TemplateID:   nil, // no template -> routes to AI fallback
		}},
	}
	failureRepo := &fakeFailureRepo{}
	extProv := &extractorprov.Fake{
		ExtractStructuredFn: func(_ context.Context, _ string, _ map[string]interface{}, _ map[string][]string) (*domain.StructuredExtraction, *domain.ProviderError) {
			return nil, domain.NewUnavailableError("mlworker", "extract_structured", fmt.Errorf("timeout"))
		},
	}
	txnParser := service.NewTransactionParser(extProv, nil, nil, discardLogger(), nil)
	gate := access.NewAccessGate(nil, "", nil, discardLogger())

	svc := ingestion.NewService(
		nil, // pool — tests skip the RLS tx
		emailReg, oauthSvc, oauthRepo, senderRepo, &mockTransactionRepo{},
		failureRepo, &mockQueue{}, &mockDirtyFlagger{}, "immediate", nil, nil, discardLogger(),
	).WithAI(gate, txnParser)

	job := ingestion.Job{ProviderName: "gmail", EmailAddress: "user@test.com"}

	for attempt := 1; attempt <= 3; attempt++ {
		if err := svc.ProcessJob(context.Background(), job, nil); err == nil {
			t.Fatalf("attempt %d: expected retryable error, got nil", attempt)
		}
		if len(oauthRepo.lastSyncToUpdates) != 0 {
			t.Fatalf("attempt %d: last_sync must not advance while retrying", attempt)
		}
	}

	// One more attempt past the cap: the message is now treated as a
	// permanent failure, and the job should succeed and advance last_sync.
	if err := svc.ProcessJob(context.Background(), job, nil); err != nil {
		t.Fatalf("attempt 4: expected the job to give up on the message and succeed, got %v", err)
	}
	if len(oauthRepo.lastSyncToUpdates) != 1 {
		t.Fatalf("attempt 4: expected last_sync to advance once the poison message is given up on, got %d updates", len(oauthRepo.lastSyncToUpdates))
	}
}

func TestProcessJob_BulkMail_AIPath_SkipsAndRecordsFailure(t *testing.T) {
	oauthRepo := &processJobOAuthRepo{lastSync: nil}
	oauthSvc := newOAuthSvc(t, oauthRepo)

	emailProv := &emailprov.Fake{
		Messages: []domain.EmailMessage{{MessageID: "msg-1", From: "promo@example.com"}},
		GetMessageFn: func(id string) (*domain.EmailMessage, *domain.ProviderError) {
			return &domain.EmailMessage{
				MessageID:  id,
				From:       "promo@example.com",
				Subject:    "You've been approved for a ₦20bn commercial paper",
				Body:       "Make payment of $500 to invest today",
				ReceivedAt: time.Now(),
				BulkReason: "list-id",
			}, nil
		},
	}
	emailReg := provider.NewRegistry[email.EmailProvider]()
	_ = emailReg.Register("gmail", emailProv)

	senderRepo := &mockSenderRepo{
		configs: []domain.SenderConfiguration{{
			ID:           "sc-1",
			EmailPattern: "promo@example.com",
			TemplateID:   nil,
		}},
	}
	failureRepo := &fakeFailureRepo{}
	extProv := &extractorprov.Fake{
		ExtractStructuredFn: func(_ context.Context, _ string, _ map[string]interface{}, _ map[string][]string) (*domain.StructuredExtraction, *domain.ProviderError) {
			t.Fatal("ExtractStructured must not be called for a bulk-mail-gated message")
			return nil, nil
		},
	}
	txnParser := service.NewTransactionParser(extProv, nil, nil, discardLogger(), nil)
	gate := access.NewAccessGate(nil, "", nil, discardLogger())

	svc := ingestion.NewService(
		nil, // pool — tests skip the RLS tx
		emailReg, oauthSvc, oauthRepo, senderRepo, &mockTransactionRepo{},
		failureRepo, &mockQueue{}, &mockDirtyFlagger{}, "immediate", nil, nil, discardLogger(),
	).WithAI(gate, txnParser)

	job := ingestion.Job{ProviderName: "gmail", EmailAddress: "user@test.com"}
	if err := svc.ProcessJob(context.Background(), job, nil); err != nil {
		t.Fatalf("expected job to succeed (gate skip is not an error), got %v", err)
	}

	if len(failureRepo.inserted) != 1 {
		t.Fatalf("expected 1 recorded failure, got %d", len(failureRepo.inserted))
	}
	f := failureRepo.inserted[0]
	if f.ErrorType != "bulk_mail" {
		t.Errorf("error_type = %q, want bulk_mail", f.ErrorType)
	}
	if !strings.Contains(f.ErrorMessage, "list-id") {
		t.Errorf("error_message = %q, want it to contain the bulk reason", f.ErrorMessage)
	}
	if f.TemplateID != nil {
		t.Errorf("template_id = %v, want nil (AI path)", f.TemplateID)
	}

	if len(oauthRepo.lastSyncToUpdates) != 1 {
		t.Errorf("expected last_sync to advance once (gated skip still succeeds the job), got %d updates", len(oauthRepo.lastSyncToUpdates))
	}
}

func TestProcessJob_BulkMail_TemplatePath_StillParses(t *testing.T) {
	oauthRepo := &processJobOAuthRepo{lastSync: nil}
	oauthSvc := newOAuthSvc(t, oauthRepo)

	tplID := "tpl-mpesa-001"
	tplRepo := &mockTemplateRepo{
		templates: map[string]*domain.ParsingTemplate{
			tplID: {
				ID:           tplID,
				ProviderName: "M-PESA",
				BankEmail:    "mpesa@safaricom.co.ke",
				Version:      1,
				IsCurrent:    true,
				ParsingRules: mpesaParsingRules(t),
			},
		},
	}
	tplSvc := service.NewTemplateService(tplRepo, slog.New(slog.DiscardHandler))

	msgBody := "Ksh1,234.56 sent to JOHN DOE on 5/3/26 at 10:00 AM."
	emailProv := &emailprov.Fake{
		Messages: []domain.EmailMessage{{MessageID: "msg-1", From: "M-PESA <mpesa@safaricom.co.ke>"}},
		GetMessageFn: func(id string) (*domain.EmailMessage, *domain.ProviderError) {
			return &domain.EmailMessage{
				MessageID:  id,
				From:       "M-PESA <mpesa@safaricom.co.ke>",
				Subject:    "M-PESA Transaction",
				Body:       msgBody,
				ReceivedAt: time.Date(2026, 3, 5, 10, 0, 0, 0, time.UTC),
				BulkReason: "list-id",
			}, nil
		},
	}
	emailReg := provider.NewRegistry[email.EmailProvider]()
	_ = emailReg.Register("gmail", emailProv)

	txnRepo := &mockTransactionRepo{}
	senderRepo := &mockSenderRepo{
		configs: []domain.SenderConfiguration{{
			ID:           "sc-1",
			EmailPattern: "mpesa@safaricom.co.ke",
			TemplateID:   &tplID,
		}},
	}

	svc := ingestion.NewService(
		nil, // pool — tests skip the RLS tx
		emailReg, oauthSvc, oauthRepo, senderRepo, txnRepo,
		nil, &mockQueue{}, &mockDirtyFlagger{}, "immediate", tplSvc, nil, discardLogger(),
	)

	if err := svc.ProcessJob(context.Background(), ingestion.Job{
		ProviderName: "gmail",
		EmailAddress: "user@test.com",
	}, nil); err != nil {
		t.Fatalf("ProcessJob error: %v", err)
	}

	if len(txnRepo.created) != 1 {
		t.Fatalf("expected 1 transaction created despite bulk-mail header on template path, got %d", len(txnRepo.created))
	}
}

// fakeFF lets a single flag be forced on or off; anything else falls back to
// the flag's own Default.
type fakeFF struct{ on map[string]bool }

func (f fakeFF) IsEnabled(_ context.Context, flag featureflags.Flag, _ featureflags.EvalContext) bool {
	if v, ok := f.on[flag.Key]; ok {
		return v
	}
	return flag.Default
}
func (f fakeFF) Close() error { return nil }

// fakeResolver returns a fixed entitlement state, or a fixed error if set —
// resolveErr takes precedence, mirroring how ResolveEntitlement itself fails.
type fakeResolver struct {
	state      domain.EntitlementState
	resolveErr error
}

func (f *fakeResolver) ResolveEntitlement(_ context.Context, _ string) (domain.EntitlementState, error) {
	if f.resolveErr != nil {
		return domain.EntitlementState{}, f.resolveErr
	}
	return f.state, nil
}

// newGatedTestService builds the same empty-inbox harness as
// TestProcessJob_EmptyMessages_UpdatesLastSync, but wired to an AccessGate so
// the trial-enforcement guard at the top of ProcessJob can be exercised in
// isolation — no messages ever reach the parser, so lastSyncToUpdates is a
// clean signal for "did ingestion run at all."
func newGatedTestService(t *testing.T, ff featureflags.FeatureFlags, resolver access.Resolver) (*ingestion.Service, *processJobOAuthRepo) {
	t.Helper()
	oauthRepo := &processJobOAuthRepo{lastSync: nil}
	oauthSvc := newOAuthSvc(t, oauthRepo)

	emailProv := &emailprov.Fake{}
	emailReg := provider.NewRegistry[email.EmailProvider]()
	_ = emailReg.Register("gmail", emailProv)

	svc := ingestion.NewService(
		nil, // pool — tests skip the RLS tx
		emailReg, oauthSvc, oauthRepo,
		&mockSenderRepo{configs: []domain.SenderConfiguration{{EmailPattern: "sender@example.com"}}},
		&mockTransactionRepo{},
		nil, &mockQueue{}, &mockDirtyFlagger{}, "immediate", nil, nil, discardLogger(),
	).WithAI(access.NewAccessGate(ff, "", resolver, discardLogger()), nil)

	return svc, oauthRepo
}

func TestProcessJob_TrialGate_FlagOff_IngestsRegardlessOfEntitlement(t *testing.T) {
	ff := fakeFF{on: map[string]bool{featureflags.FlagEnforceTrialGate.Key: false}}
	resolver := &fakeResolver{state: domain.FreeEntitlement()} // no Plus
	svc, oauthRepo := newGatedTestService(t, ff, resolver)

	err := svc.ProcessJob(context.Background(), ingestion.Job{ProviderName: "gmail", EmailAddress: "user@test.com"}, nil)
	if err != nil {
		t.Fatalf("ProcessJob error: %v", err)
	}
	if len(oauthRepo.lastSyncToUpdates) != 1 {
		t.Fatalf("flag off must ingest regardless of entitlement; got %d last_sync updates", len(oauthRepo.lastSyncToUpdates))
	}
}

func TestProcessJob_TrialGate_FlagOn_NoPlus_SkipsIngestion(t *testing.T) {
	ff := fakeFF{on: map[string]bool{featureflags.FlagEnforceTrialGate.Key: true}}
	resolver := &fakeResolver{state: domain.FreeEntitlement()}
	svc, oauthRepo := newGatedTestService(t, ff, resolver)

	err := svc.ProcessJob(context.Background(), ingestion.Job{ProviderName: "gmail", EmailAddress: "user@test.com"}, nil)
	if err != nil {
		t.Fatalf("a lapsed trial should be a clean skip, not an error: %v", err)
	}
	if len(oauthRepo.lastSyncToUpdates) != 0 {
		t.Fatalf("no Plus + flag on must not touch last_sync; got %d updates", len(oauthRepo.lastSyncToUpdates))
	}
}

func TestProcessJob_TrialGate_FlagOn_HasPlus_Ingests(t *testing.T) {
	ff := fakeFF{on: map[string]bool{featureflags.FlagEnforceTrialGate.Key: true}}
	resolver := &fakeResolver{state: domain.EntitlementState{HasPlus: true}}
	svc, oauthRepo := newGatedTestService(t, ff, resolver)

	err := svc.ProcessJob(context.Background(), ingestion.Job{ProviderName: "gmail", EmailAddress: "user@test.com"}, nil)
	if err != nil {
		t.Fatalf("ProcessJob error: %v", err)
	}
	if len(oauthRepo.lastSyncToUpdates) != 1 {
		t.Fatalf("has Plus must ingest; got %d last_sync updates", len(oauthRepo.lastSyncToUpdates))
	}
}

func TestProcessJob_TrialGate_ResolverError_RetriesRatherThanDrops(t *testing.T) {
	ff := fakeFF{on: map[string]bool{featureflags.FlagEnforceTrialGate.Key: true}}
	resolver := &fakeResolver{resolveErr: fmt.Errorf("db unavailable")}
	svc, oauthRepo := newGatedTestService(t, ff, resolver)

	err := svc.ProcessJob(context.Background(), ingestion.Job{ProviderName: "gmail", EmailAddress: "user@test.com"}, nil)
	if err == nil {
		t.Fatal("a resolver failure must return an error so asynq retries, not silently drop the push")
	}
	if len(oauthRepo.lastSyncToUpdates) != 0 {
		t.Fatalf("resolver error must not touch last_sync; got %d updates", len(oauthRepo.lastSyncToUpdates))
	}
}

func ptr[T any](v T) *T { return &v }
