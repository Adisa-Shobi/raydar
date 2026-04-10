package ingestion_test

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"strings"
	"testing"
	"time"

	"github.com/shobi/raydar-backend/internal/core/crypto"
	"github.com/shobi/raydar-backend/internal/domain"
	"github.com/shobi/raydar-backend/internal/provider"
	"github.com/shobi/raydar-backend/internal/provider/email"
	"github.com/shobi/raydar-backend/internal/provider/oauth"
	oauthrepo "github.com/shobi/raydar-backend/internal/repository/oauth"
	senderrepo "github.com/shobi/raydar-backend/internal/repository/senderconfig"
	templaterepo "github.com/shobi/raydar-backend/internal/repository/template"
	txnrepo "github.com/shobi/raydar-backend/internal/repository/transaction"
	"github.com/shobi/raydar-backend/internal/service"
	"github.com/shobi/raydar-backend/internal/worker/ingestion"
)

const testKeyHex = "0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef"

// --- capturingEmailProvider records the query passed to ListMessages ---

type capturingEmailProvider struct {
	capturedQuery string
}

func (p *capturingEmailProvider) Name() string          { return "gmail" }
func (p *capturingEmailProvider) OAuthProvider() string  { return "google" }
func (p *capturingEmailProvider) Subscribe(_ context.Context, _ string) (*domain.EmailSubscription, *domain.ProviderError) {
	return nil, nil
}
func (p *capturingEmailProvider) Unsubscribe(_ context.Context, _ string) *domain.ProviderError {
	return nil
}
func (p *capturingEmailProvider) ListMessages(_ context.Context, _, query string, _ int) ([]domain.EmailMessage, *domain.ProviderError) {
	p.capturedQuery = query
	return nil, nil
}
func (p *capturingEmailProvider) GetMessage(_ context.Context, _, _ string) (*domain.EmailMessage, *domain.ProviderError) {
	return nil, nil
}
func (p *capturingEmailProvider) ParseNotification(_ []byte) (*domain.PushNotification, *domain.ProviderError) {
	return nil, nil
}
func (p *capturingEmailProvider) BuildSenderQuery(addresses []string) string {
	return "from:" + strings.Join(addresses, " OR from:")
}

var _ email.EmailProvider = (*capturingEmailProvider)(nil)

// --- fullFlowEmailProvider returns messages and supports GetMessage ---

type fullFlowEmailProvider struct {
	messages   []domain.EmailMessage
	getMessage func(id string) (*domain.EmailMessage, *domain.ProviderError)
}

func (p *fullFlowEmailProvider) Name() string          { return "gmail" }
func (p *fullFlowEmailProvider) OAuthProvider() string  { return "google" }
func (p *fullFlowEmailProvider) Subscribe(_ context.Context, _ string) (*domain.EmailSubscription, *domain.ProviderError) {
	return nil, nil
}
func (p *fullFlowEmailProvider) Unsubscribe(_ context.Context, _ string) *domain.ProviderError {
	return nil
}
func (p *fullFlowEmailProvider) ListMessages(_ context.Context, _, _ string, _ int) ([]domain.EmailMessage, *domain.ProviderError) {
	return p.messages, nil
}
func (p *fullFlowEmailProvider) GetMessage(_ context.Context, _, id string) (*domain.EmailMessage, *domain.ProviderError) {
	return p.getMessage(id)
}
func (p *fullFlowEmailProvider) ParseNotification(_ []byte) (*domain.PushNotification, *domain.ProviderError) {
	return nil, nil
}
func (p *fullFlowEmailProvider) BuildSenderQuery(addresses []string) string {
	return "from:" + strings.Join(addresses, " OR from:")
}

var _ email.EmailProvider = (*fullFlowEmailProvider)(nil)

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

var _ senderrepo.Repository = (*mockSenderRepo)(nil)

// --- Mock transaction repo ---

type mockTransactionRepo struct {
	created []domain.CreateTransactionParams
}

func (r *mockTransactionRepo) ExistsByMessageID(_ context.Context, _, _ string) (bool, error) {
	return false, nil
}

func (r *mockTransactionRepo) Create(_ context.Context, params domain.CreateTransactionParams) (*domain.Transaction, error) {
	r.created = append(r.created, params)
	return &domain.Transaction{ID: "txn-1"}, nil
}

func (r *mockTransactionRepo) FindByID(_ context.Context, _ string) (*domain.Transaction, error) {
	return nil, nil
}

func (r *mockTransactionRepo) List(_ context.Context, _, _ string, _ int, _ domain.TransactionFilters) ([]domain.Transaction, error) {
	return nil, nil
}

func (r *mockTransactionRepo) UpdateReview(_ context.Context, _, _ string, _ *string, _ *float64, _ *string) (*domain.Transaction, error) {
	return nil, nil
}

func (r *mockTransactionRepo) ListReviewQueue(_ context.Context, _, _ string, _ int) ([]domain.Transaction, error) {
	return nil, nil
}
func (r *mockTransactionRepo) CountReviewQueue(_ context.Context, _ string) (int, error) {
	return 0, nil
}

func (r *mockTransactionRepo) SumByCurrency(_ context.Context, _ string, _, _ time.Time) (map[string]float64, error) {
	return nil, nil
}

func (r *mockTransactionRepo) SumByCategoryAndCurrency(_ context.Context, _ string, _, _ time.Time) ([]domain.CategoryCurrencySum, error) {
	return nil, nil
}

var _ txnrepo.Repository = (*mockTransactionRepo)(nil)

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
func (r *mockTemplateRepo) FindBySenderEmail(_ context.Context, _ string) (*domain.ParsingTemplate, error) {
	return nil, nil
}
func (r *mockTemplateRepo) List(_ context.Context, _, _ string, _ int) ([]domain.ParsingTemplate, error) {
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

var _ templaterepo.Repository = (*mockTemplateRepo)(nil)

// --- Mock OAuth repo for ProcessJob ---

type processJobOAuthRepo struct {
	lastSync *time.Time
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
func (r *processJobOAuthRepo) FindUserIDByConnectedEmail(_ context.Context, email string) (string, error) {
	return "user-1", nil
}
func (r *processJobOAuthRepo) Delete(_ context.Context, _, _ string) error { return nil }
func (r *processJobOAuthRepo) ListProviders(_ context.Context, _ string) ([]oauthrepo.ConnectedEmail, error) {
	return nil, nil
}
func (r *processJobOAuthRepo) UpdateSubscription(_ context.Context, _, _, _ string) error {
	return nil
}
func (r *processJobOAuthRepo) UpdateLastSync(_ context.Context, _, _ string) error { return nil }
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

type mockOAuthProvider struct{}

func (m *mockOAuthProvider) Name() string                    { return "google" }
func (m *mockOAuthProvider) GetAuthURL(state string) string  { return "" }
func (m *mockOAuthProvider) ExchangeCode(_ context.Context, _ string) (*domain.OAuthToken, *domain.ProviderError) {
	return nil, nil
}
func (m *mockOAuthProvider) RefreshToken(_ context.Context, _ string) (*domain.OAuthToken, *domain.ProviderError) {
	return nil, nil
}
func (m *mockOAuthProvider) RevokeToken(_ context.Context, _ string) *domain.ProviderError {
	return nil
}

var _ oauth.OAuthProvider = (*mockOAuthProvider)(nil)

// --- Helpers ---

func newOAuthSvc(t *testing.T, oauthRepo oauthrepo.Repository) *service.OAuthService {
	t.Helper()
	enc, err := crypto.NewAESEncryptor(testKeyHex)
	if err != nil {
		t.Fatal(err)
		return nil
	}
	oauthReg := provider.NewRegistry[oauth.OAuthProvider]()
	_ = oauthReg.Register("google", &mockOAuthProvider{})
	return service.NewOAuthService(oauthReg, oauthRepo, enc, slog.New(slog.DiscardHandler))
}

func mpesaParsingRules(t *testing.T) json.RawMessage {
	t.Helper()
	currency := "KES"
	rules := domain.ParsingRules{
		AmountPattern:      `Ksh([\d,]+\.\d{2})`,
		MerchantExtraction: domain.MerchantExtraction{Type: "regex", Pattern: `sent to ([A-Z ]+) on`},
		DateFormats:        []string{"2/1/06"},
		Currency:           &currency,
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

	emailProv := &capturingEmailProvider{}
	emailReg := provider.NewRegistry[email.EmailProvider]()
	_ = emailReg.Register("gmail", emailProv)

	svc := ingestion.NewService(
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

	expected := fmt.Sprintf("after:%d", lastSync.Unix())
	if !strings.Contains(emailProv.capturedQuery, expected) {
		t.Errorf("query %q does not contain %q", emailProv.capturedQuery, expected)
	}
}

func TestProcessJob_NoLastSync_DefaultsToToday(t *testing.T) {
	oauthRepo := &processJobOAuthRepo{lastSync: nil}
	oauthSvc := newOAuthSvc(t, oauthRepo)

	emailProv := &capturingEmailProvider{}
	emailReg := provider.NewRegistry[email.EmailProvider]()
	_ = emailReg.Register("gmail", emailProv)

	svc := ingestion.NewService(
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
	if !strings.Contains(emailProv.capturedQuery, expected) {
		t.Errorf("query %q does not contain %q", emailProv.capturedQuery, expected)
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
				SenderEmail:     "mpesa@safaricom.co.ke",
				Version:         1,
				IsCurrent:       true,
				CategoryDefault: &category,
				ParsingRules:    mpesaParsingRules(t),
			},
		},
	}
	tplSvc := service.NewTemplateService(tplRepo, slog.New(slog.DiscardHandler))

	msgBody := "Ksh1,234.56 sent to JOHN DOE on 5/3/26 at 10:00 AM."
	emailProv := &fullFlowEmailProvider{
		messages: []domain.EmailMessage{{MessageID: "msg-1", From: "M-PESA <mpesa@safaricom.co.ke>"}},
		getMessage: func(id string) (*domain.EmailMessage, *domain.ProviderError) {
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
	if txn.Amount != 1234.56 {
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

	emailProv := &fullFlowEmailProvider{
		messages: []domain.EmailMessage{{MessageID: "msg-1", From: "mpesa@safaricom.co.ke"}},
		getMessage: func(id string) (*domain.EmailMessage, *domain.ProviderError) {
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

	emailProv := &fullFlowEmailProvider{
		messages: []domain.EmailMessage{
			{MessageID: "msg-bad", From: "mpesa@safaricom.co.ke"},
			{MessageID: "msg-good", From: "mpesa@safaricom.co.ke"},
		},
		getMessage: func(id string) (*domain.EmailMessage, *domain.ProviderError) {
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
	if txnRepo.created[0].Amount != 500.00 {
		t.Errorf("amount = %v, want 500.00", txnRepo.created[0].Amount)
	}
}
