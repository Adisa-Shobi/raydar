package service_test

import (
	"context"
	"log/slog"
	"testing"
	"time"

	"github.com/shobi/stash-backend/internal/core/crypto"
	"github.com/shobi/stash-backend/internal/domain"
	"github.com/shobi/stash-backend/internal/provider/email"
	oauthrepo "github.com/shobi/stash-backend/internal/repository/oauth"
	"github.com/shobi/stash-backend/internal/service"
)

const oauthTestKeyHex = "0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef"

// --- Mock EmailProvider ---

type mockOAuthEmailProvider struct {
	refreshTok *domain.OAuthToken
	refreshErr *domain.ProviderError
}

func (m *mockOAuthEmailProvider) Name() string                  { return "gmail" }
func (m *mockOAuthEmailProvider) GetAuthURL(state string) string { return "https://example.com?state=" + state }
func (m *mockOAuthEmailProvider) ExchangeCode(_ context.Context, _ string) (*domain.OAuthToken, *domain.ProviderError) {
	return nil, nil
}
func (m *mockOAuthEmailProvider) RefreshToken(_ context.Context, _ string) (*domain.OAuthToken, *domain.ProviderError) {
	return m.refreshTok, m.refreshErr
}
func (m *mockOAuthEmailProvider) RevokeToken(_ context.Context, _ string) *domain.ProviderError {
	return nil
}
func (m *mockOAuthEmailProvider) Subscribe(_ context.Context, _ string) (*domain.EmailSubscription, *domain.ProviderError) {
	return nil, nil
}
func (m *mockOAuthEmailProvider) Unsubscribe(_ context.Context, _ string) *domain.ProviderError {
	return nil
}
func (m *mockOAuthEmailProvider) ListMessages(_ context.Context, _, _ string, _ int) ([]domain.EmailMessage, *domain.ProviderError) {
	return nil, nil
}
func (m *mockOAuthEmailProvider) GetMessage(_ context.Context, _, _ string) (*domain.EmailMessage, *domain.ProviderError) {
	return nil, nil
}
func (m *mockOAuthEmailProvider) ParseNotification(_ []byte) (*domain.PushNotification, *domain.ProviderError) {
	return nil, nil
}
func (m *mockOAuthEmailProvider) BuildSenderQuery(_ []string) string { return "" }

var _ email.EmailProvider = (*mockOAuthEmailProvider)(nil)

// --- Mock OAuth Repository ---

type oauthStoredConn struct {
	accessToken  []byte
	refreshToken []byte
	expiresAt    *time.Time
}

type mockOAuthRepo struct {
	connections map[string]oauthStoredConn
}

func newOAuthMockRepo() *mockOAuthRepo {
	return &mockOAuthRepo{connections: make(map[string]oauthStoredConn)}
}

func (r *mockOAuthRepo) Upsert(_ context.Context, userID, provider string, accessToken, refreshToken []byte, expiresAt *time.Time) error {
	r.connections[userID+":"+provider] = oauthStoredConn{accessToken, refreshToken, expiresAt}
	return nil
}

func (r *mockOAuthRepo) FindByUserAndProvider(_ context.Context, userID, provider string) (*oauthrepo.Connection, error) {
	c, ok := r.connections[userID+":"+provider]
	if !ok {
		return nil, nil
	}
	return &oauthrepo.Connection{
		ID: "conn-1", UserID: userID, Provider: provider,
		IsConnected:  true,
		AccessToken:  c.accessToken,
		RefreshToken: c.refreshToken,
		ExpiresAt:    c.expiresAt,
	}, nil
}

func (r *mockOAuthRepo) Delete(_ context.Context, userID, provider string) error {
	delete(r.connections, userID+":"+provider)
	return nil
}

func (r *mockOAuthRepo) ListProviders(_ context.Context, userID string) ([]string, error) {
	var providers []string
	prefix := userID + ":"
	for k := range r.connections {
		if len(k) > len(prefix) && k[:len(prefix)] == prefix {
			providers = append(providers, k[len(prefix):])
		}
	}
	return providers, nil
}

var _ oauthrepo.Repository = (*mockOAuthRepo)(nil)

// --- Helpers ---

func newTestEncryptor(t *testing.T) *crypto.AESEncryptor {
	t.Helper()
	enc, err := crypto.NewAESEncryptor(oauthTestKeyHex)
	if err != nil {
		t.Fatalf("creating encryptor: %v", err)
	}
	return enc
}

func seedConnection(t *testing.T, repo *mockOAuthRepo, enc *crypto.AESEncryptor, userID, provider, accessTok, refreshTok string, expiresAt *time.Time) {
	t.Helper()
	accessEnc, err := enc.Encrypt([]byte(accessTok))
	if err != nil {
		t.Fatalf("encrypting access token: %v", err)
	}
	refreshEnc, err := enc.Encrypt([]byte(refreshTok))
	if err != nil {
		t.Fatalf("encrypting refresh token: %v", err)
	}
	repo.connections[userID+":"+provider] = oauthStoredConn{
		accessToken:  accessEnc,
		refreshToken: refreshEnc,
		expiresAt:    expiresAt,
	}
}

// --- GetAccessToken Tests ---

func TestGetAccessToken_ValidToken(t *testing.T) {
	enc := newTestEncryptor(t)
	repo := newOAuthMockRepo()
	provider := &mockOAuthEmailProvider{}

	future := time.Now().Add(time.Hour)
	seedConnection(t, repo, enc, "user-1", "gmail", "my-access-token", "my-refresh-token", &future)

	svc := service.NewOAuthService(
		map[string]email.EmailProvider{"gmail": provider},
		repo, enc, slog.New(slog.DiscardHandler),
	)

	token, provErr := svc.GetAccessToken(context.Background(), "user-1", "gmail", false)
	if provErr != nil {
		t.Fatalf("unexpected error: %v", provErr)
	}
	if token != "my-access-token" {
		t.Errorf("token = %q, want %q", token, "my-access-token")
	}
}

func TestGetAccessToken_ExpiredToken_Refreshes(t *testing.T) {
	enc := newTestEncryptor(t)
	repo := newOAuthMockRepo()

	newExpiry := time.Now().Add(time.Hour)
	provider := &mockOAuthEmailProvider{
		refreshTok: &domain.OAuthToken{
			AccessToken:  "refreshed-access-token",
			RefreshToken: "refreshed-refresh-token",
			ExpiresAt:    newExpiry,
		},
	}

	expired := time.Now().Add(-time.Hour)
	seedConnection(t, repo, enc, "user-1", "gmail", "old-access-token", "my-refresh-token", &expired)

	svc := service.NewOAuthService(
		map[string]email.EmailProvider{"gmail": provider},
		repo, enc, slog.New(slog.DiscardHandler),
	)

	token, provErr := svc.GetAccessToken(context.Background(), "user-1", "gmail", false)
	if provErr != nil {
		t.Fatalf("unexpected error: %v", provErr)
	}
	if token != "refreshed-access-token" {
		t.Errorf("token = %q, want %q", token, "refreshed-access-token")
	}

	// Verify new tokens were persisted.
	conn := repo.connections["user-1:gmail"]
	decrypted, err := enc.Decrypt(conn.accessToken)
	if err != nil {
		t.Fatalf("decrypting stored access token: %v", err)
	}
	if string(decrypted) != "refreshed-access-token" {
		t.Errorf("stored access = %q, want %q", decrypted, "refreshed-access-token")
	}
}

func TestGetAccessToken_WithinExpiryBuffer_Refreshes(t *testing.T) {
	enc := newTestEncryptor(t)
	repo := newOAuthMockRepo()

	provider := &mockOAuthEmailProvider{
		refreshTok: &domain.OAuthToken{
			AccessToken:  "buffer-refreshed-token",
			RefreshToken: "new-refresh-token",
			ExpiresAt:    time.Now().Add(time.Hour),
		},
	}

	// Expires in 2 minutes — within the 5-minute buffer.
	almostExpired := time.Now().Add(2 * time.Minute)
	seedConnection(t, repo, enc, "user-1", "gmail", "soon-expiring-token", "my-refresh-token", &almostExpired)

	svc := service.NewOAuthService(
		map[string]email.EmailProvider{"gmail": provider},
		repo, enc, slog.New(slog.DiscardHandler),
	)

	token, provErr := svc.GetAccessToken(context.Background(), "user-1", "gmail", false)
	if provErr != nil {
		t.Fatalf("unexpected error: %v", provErr)
	}
	if token != "buffer-refreshed-token" {
		t.Errorf("token = %q, want %q", token, "buffer-refreshed-token")
	}
}

func TestGetAccessToken_ForceRefresh(t *testing.T) {
	enc := newTestEncryptor(t)
	repo := newOAuthMockRepo()

	provider := &mockOAuthEmailProvider{
		refreshTok: &domain.OAuthToken{
			AccessToken:  "force-refreshed-token",
			RefreshToken: "new-refresh-token",
			ExpiresAt:    time.Now().Add(time.Hour),
		},
	}

	// Token is not expired, but forceRefresh=true should still refresh.
	future := time.Now().Add(time.Hour)
	seedConnection(t, repo, enc, "user-1", "gmail", "still-valid-token", "my-refresh-token", &future)

	svc := service.NewOAuthService(
		map[string]email.EmailProvider{"gmail": provider},
		repo, enc, slog.New(slog.DiscardHandler),
	)

	token, provErr := svc.GetAccessToken(context.Background(), "user-1", "gmail", true)
	if provErr != nil {
		t.Fatalf("unexpected error: %v", provErr)
	}
	if token != "force-refreshed-token" {
		t.Errorf("token = %q, want %q", token, "force-refreshed-token")
	}
}

func TestGetAccessToken_NoConnection(t *testing.T) {
	enc := newTestEncryptor(t)
	repo := newOAuthMockRepo()
	provider := &mockOAuthEmailProvider{}

	svc := service.NewOAuthService(
		map[string]email.EmailProvider{"gmail": provider},
		repo, enc, slog.New(slog.DiscardHandler),
	)

	_, provErr := svc.GetAccessToken(context.Background(), "user-1", "gmail", false)
	if provErr == nil {
		t.Fatal("expected error, got nil")
	}
	if provErr.Kind != domain.ErrNotFound {
		t.Errorf("kind = %v, want %v", provErr.Kind, domain.ErrNotFound)
	}
}

func TestGetAccessToken_UnsupportedProvider(t *testing.T) {
	enc := newTestEncryptor(t)
	repo := newOAuthMockRepo()

	svc := service.NewOAuthService(
		map[string]email.EmailProvider{},
		repo, enc, slog.New(slog.DiscardHandler),
	)

	_, provErr := svc.GetAccessToken(context.Background(), "user-1", "outlook", false)
	if provErr == nil {
		t.Fatal("expected error, got nil")
	}
	if provErr.Kind != domain.ErrValidation {
		t.Errorf("kind = %v, want %v", provErr.Kind, domain.ErrValidation)
	}
}

func TestGetAccessToken_NoRefreshToken(t *testing.T) {
	enc := newTestEncryptor(t)
	repo := newOAuthMockRepo()
	provider := &mockOAuthEmailProvider{}

	// Seed with an expired token but no refresh token.
	accessEnc, _ := enc.Encrypt([]byte("expired-access"))
	expired := time.Now().Add(-time.Hour)
	repo.connections["user-1:gmail"] = oauthStoredConn{
		accessToken: accessEnc,
		expiresAt:   &expired,
	}

	svc := service.NewOAuthService(
		map[string]email.EmailProvider{"gmail": provider},
		repo, enc, slog.New(slog.DiscardHandler),
	)

	_, provErr := svc.GetAccessToken(context.Background(), "user-1", "gmail", false)
	if provErr == nil {
		t.Fatal("expected error, got nil")
	}
	if provErr.Kind != domain.ErrAuthentication {
		t.Errorf("kind = %v, want %v", provErr.Kind, domain.ErrAuthentication)
	}
}

func TestGetAccessToken_RefreshFails(t *testing.T) {
	enc := newTestEncryptor(t)
	repo := newOAuthMockRepo()

	provider := &mockOAuthEmailProvider{
		refreshErr: domain.NewAuthenticationError("gmail", "RefreshToken",
			nil),
	}

	expired := time.Now().Add(-time.Hour)
	seedConnection(t, repo, enc, "user-1", "gmail", "old-token", "my-refresh-token", &expired)

	svc := service.NewOAuthService(
		map[string]email.EmailProvider{"gmail": provider},
		repo, enc, slog.New(slog.DiscardHandler),
	)

	_, provErr := svc.GetAccessToken(context.Background(), "user-1", "gmail", false)
	if provErr == nil {
		t.Fatal("expected error, got nil")
	}
	if provErr.Kind != domain.ErrAuthentication {
		t.Errorf("kind = %v, want %v", provErr.Kind, domain.ErrAuthentication)
	}
}

func TestGetAccessToken_RefreshPreservesExistingRefreshToken(t *testing.T) {
	enc := newTestEncryptor(t)
	repo := newOAuthMockRepo()

	// Provider returns a new access token but NO refresh token (Google behavior).
	provider := &mockOAuthEmailProvider{
		refreshTok: &domain.OAuthToken{
			AccessToken:  "new-access-token",
			RefreshToken: "", // empty — provider omitted it
			ExpiresAt:    time.Now().Add(time.Hour),
		},
	}

	expired := time.Now().Add(-time.Hour)
	seedConnection(t, repo, enc, "user-1", "gmail", "old-access", "original-refresh-token", &expired)

	svc := service.NewOAuthService(
		map[string]email.EmailProvider{"gmail": provider},
		repo, enc, slog.New(slog.DiscardHandler),
	)

	token, provErr := svc.GetAccessToken(context.Background(), "user-1", "gmail", false)
	if provErr != nil {
		t.Fatalf("unexpected error: %v", provErr)
	}
	if token != "new-access-token" {
		t.Errorf("token = %q, want %q", token, "new-access-token")
	}

	// The stored refresh token must still be the original, not empty.
	conn := repo.connections["user-1:gmail"]
	decrypted, err := enc.Decrypt(conn.refreshToken)
	if err != nil {
		t.Fatalf("decrypting stored refresh token: %v", err)
	}
	if string(decrypted) != "original-refresh-token" {
		t.Errorf("stored refresh token = %q, want %q", decrypted, "original-refresh-token")
	}
}
