package ingestion_test

import (
	"context"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/shobi/stash-backend/internal/core/crypto"
	"github.com/shobi/stash-backend/internal/domain"
	"github.com/shobi/stash-backend/internal/provider"
	"github.com/shobi/stash-backend/internal/provider/email"
	"github.com/shobi/stash-backend/internal/provider/oauth"
	oauthrepo "github.com/shobi/stash-backend/internal/repository/oauth"
	senderrepo "github.com/shobi/stash-backend/internal/repository/senderconfig"
	txnrepo "github.com/shobi/stash-backend/internal/repository/transaction"
	"github.com/shobi/stash-backend/internal/service"
	"github.com/shobi/stash-backend/internal/worker/ingestion"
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

// --- Mock sender config repo ---

type mockSenderRepo struct{}

func (r *mockSenderRepo) ListActiveAddresses(_ context.Context, _, _ string) ([]string, error) {
	return []string{"sender@example.com"}, nil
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

type mockTransactionRepo struct{}

func (r *mockTransactionRepo) ExistsByMessageID(_ context.Context, _, _ string) (bool, error) {
	return false, nil
}

var _ txnrepo.Repository = (*mockTransactionRepo)(nil)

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
func (r *processJobOAuthRepo) ListProviders(_ context.Context, _ string) ([]string, error) {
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

// --- Tests ---

func TestProcessJob_UsesLastSyncInQuery(t *testing.T) {
	enc, err := crypto.NewAESEncryptor(testKeyHex)
	if err != nil {
		t.Fatal(err)
	}

	lastSync := time.Date(2026, 3, 5, 10, 0, 0, 0, time.UTC)
	oauthRepo := &processJobOAuthRepo{lastSync: &lastSync}

	oauthReg := provider.NewRegistry[oauth.OAuthProvider]()
	_ = oauthReg.Register("google", &mockOAuthProvider{})
	oauthSvc := service.NewOAuthService(oauthReg, oauthRepo, enc, discardLogger())

	emailProv := &capturingEmailProvider{}
	emailReg := provider.NewRegistry[email.EmailProvider]()
	_ = emailReg.Register("gmail", emailProv)

	svc := ingestion.NewService(
		emailReg, oauthSvc,
		oauthRepo, &mockSenderRepo{}, &mockTransactionRepo{},
		&mockQueue{}, &mockDirtyFlagger{}, "immediate", discardLogger(),
	)

	if err := svc.ProcessJob(context.Background(), ingestion.Job{
		ProviderName: "gmail",
		EmailAddress: "user@test.com",
	}); err != nil {
		t.Fatalf("ProcessJob returned unexpected error: %v", err)
	}

	expected := fmt.Sprintf("after:%d", lastSync.Unix())
	if !strings.Contains(emailProv.capturedQuery, expected) {
		t.Errorf("query %q does not contain %q", emailProv.capturedQuery, expected)
	}
}

func TestProcessJob_NoLastSync_DefaultsToToday(t *testing.T) {
	enc, err := crypto.NewAESEncryptor(testKeyHex)
	if err != nil {
		t.Fatal(err)
	}

	oauthRepo := &processJobOAuthRepo{lastSync: nil}

	oauthReg := provider.NewRegistry[oauth.OAuthProvider]()
	_ = oauthReg.Register("google", &mockOAuthProvider{})
	oauthSvc := service.NewOAuthService(oauthReg, oauthRepo, enc, discardLogger())

	emailProv := &capturingEmailProvider{}
	emailReg := provider.NewRegistry[email.EmailProvider]()
	_ = emailReg.Register("gmail", emailProv)

	svc := ingestion.NewService(
		emailReg, oauthSvc,
		oauthRepo, &mockSenderRepo{}, &mockTransactionRepo{},
		&mockQueue{}, &mockDirtyFlagger{}, "immediate", discardLogger(),
	)

	if err := svc.ProcessJob(context.Background(), ingestion.Job{
		ProviderName: "gmail",
		EmailAddress: "user@test.com",
	}); err != nil {
		t.Fatalf("ProcessJob returned unexpected error: %v", err)
	}

	now := time.Now().UTC()
	startOfToday := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.UTC).Unix()
	expected := fmt.Sprintf("after:%d", startOfToday)
	if !strings.Contains(emailProv.capturedQuery, expected) {
		t.Errorf("query %q does not contain %q", emailProv.capturedQuery, expected)
	}
}
