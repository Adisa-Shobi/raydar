package service_test

import (
	"context"
	"log/slog"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/shobi/raydar-backend/internal/core/crypto"
	"github.com/shobi/raydar-backend/internal/domain"
	"github.com/shobi/raydar-backend/internal/provider"
	"github.com/shobi/raydar-backend/internal/provider/email"
	"github.com/shobi/raydar-backend/internal/provider/oauth"
	oauthrepo "github.com/shobi/raydar-backend/internal/repository/oauth"
	"github.com/shobi/raydar-backend/internal/service"
)

const emailTestKeyHex = "0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef"

// --- Mock EmailProvider ---

type mockEmailProvider struct {
	subscribeSub   *domain.EmailSubscription
	subscribeErr   *domain.ProviderError
	unsubErr       *domain.ProviderError
	parseNotif     *domain.PushNotification
	parseErr       *domain.ProviderError
	subscribeCount atomic.Int32
	subscribeDelay time.Duration
	subscribeFunc  func(ctx context.Context, token string) (*domain.EmailSubscription, *domain.ProviderError)
}

func (m *mockEmailProvider) Name() string          { return "gmail" }
func (m *mockEmailProvider) OAuthProvider() string { return "google" }
func (m *mockEmailProvider) Subscribe(ctx context.Context, token string) (*domain.EmailSubscription, *domain.ProviderError) {
	m.subscribeCount.Add(1)
	if m.subscribeDelay > 0 {
		time.Sleep(m.subscribeDelay)
	}
	if m.subscribeFunc != nil {
		return m.subscribeFunc(ctx, token)
	}
	return m.subscribeSub, m.subscribeErr
}
func (m *mockEmailProvider) Unsubscribe(_ context.Context, _ string) *domain.ProviderError {
	return m.unsubErr
}
func (m *mockEmailProvider) ListMessages(_ context.Context, _, _ string, _ int) ([]domain.EmailMessage, *domain.ProviderError) {
	return nil, nil
}
func (m *mockEmailProvider) GetMessage(_ context.Context, _, _ string) (*domain.EmailMessage, *domain.ProviderError) {
	return nil, nil
}
func (m *mockEmailProvider) GetMessageMetadata(_ context.Context, _, _ string) (*domain.EmailMessage, *domain.ProviderError) {
	return nil, nil
}
func (m *mockEmailProvider) ParseNotification(data []byte) (*domain.PushNotification, *domain.ProviderError) {
	return m.parseNotif, m.parseErr
}
func (m *mockEmailProvider) BuildSenderQueries(_, _ []string) []string { return nil }
func (m *mockEmailProvider) BuildSubjectQuery(_ string) string  { return "" }
func (m *mockEmailProvider) BuildDiscoveryQuery(_ int64) string { return "" }

var _ email.EmailProvider = (*mockEmailProvider)(nil)

// --- Mock OAuthProvider (for OAuthService dependency) ---

type mockEmailOAuthProvider struct{}

func (m *mockEmailOAuthProvider) Name() string { return "google" }
func (m *mockEmailOAuthProvider) GetAuthURL(state string) string {
	return "https://example.com?state=" + state
}
func (m *mockEmailOAuthProvider) ExchangeCode(_ context.Context, _ string) (*domain.OAuthToken, *domain.ProviderError) {
	return nil, nil
}
func (m *mockEmailOAuthProvider) RefreshToken(_ context.Context, _ string) (*domain.OAuthToken, *domain.ProviderError) {
	return nil, nil
}
func (m *mockEmailOAuthProvider) RevokeToken(_ context.Context, _ string) *domain.ProviderError {
	return nil
}

var _ oauth.OAuthProvider = (*mockEmailOAuthProvider)(nil)

// --- Mock Repository ---

type emailStoredConn struct {
	accessToken    []byte
	refreshToken   []byte
	expiresAt      *time.Time
	subscriptionID string
}

type mockEmailRepo struct {
	mu            sync.Mutex
	connections   map[string]emailStoredConn
	subscriptions map[string]string // key -> subscriptionID
}

func newEmailMockRepo() *mockEmailRepo {
	return &mockEmailRepo{
		connections:   make(map[string]emailStoredConn),
		subscriptions: make(map[string]string),
	}
}

func (r *mockEmailRepo) Upsert(_ context.Context, userID, prov string, accessToken, refreshToken []byte, expiresAt *time.Time, _ *string) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.connections[userID+":"+prov] = emailStoredConn{accessToken, refreshToken, expiresAt, ""}
	return nil
}

func (r *mockEmailRepo) FindByUserAndProvider(_ context.Context, userID, prov string) (*oauthrepo.Connection, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	c, ok := r.connections[userID+":"+prov]
	if !ok {
		return nil, nil
	}
	return &oauthrepo.Connection{
		ID: "conn-1", UserID: userID, Provider: prov,
		IsConnected:  true,
		AccessToken:  c.accessToken,
		RefreshToken: c.refreshToken,
		ExpiresAt:    c.expiresAt,
	}, nil
}

func (r *mockEmailRepo) FindUserIDByConnectedEmail(_ context.Context, _ string) (string, error) {
	return "", nil
}

func (r *mockEmailRepo) Delete(_ context.Context, userID, prov string) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	delete(r.connections, userID+":"+prov)
	return nil
}

func (r *mockEmailRepo) ListProviders(_ context.Context, userID string) ([]oauthrepo.ConnectedEmail, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	var result []oauthrepo.ConnectedEmail
	prefix := userID + ":"
	for k := range r.connections {
		if len(k) > len(prefix) && k[:len(prefix)] == prefix {
			result = append(result, oauthrepo.ConnectedEmail{Provider: k[len(prefix):]})
		}
	}
	return result, nil
}

func (r *mockEmailRepo) UpdateSubscription(_ context.Context, userID, prov, subscriptionID string) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.subscriptions[userID+":"+prov] = subscriptionID
	return nil
}

func (r *mockEmailRepo) UpdateLastSync(_ context.Context, _, _ string) error { return nil }
func (r *mockEmailRepo) UpdateLastSyncTo(_ context.Context, _, _ string, _ time.Time) error {
	return nil
}

func (r *mockEmailRepo) GetLastSync(_ context.Context, _, _ string) (*time.Time, error) {
	return nil, nil
}

func (r *mockEmailRepo) ListConnectedEmails(_ context.Context) ([]oauthrepo.ConnectedEmail, error) {
	return nil, nil
}

func (r *mockEmailRepo) ListConnected(_ context.Context) ([]oauthrepo.Connection, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	var conns []oauthrepo.Connection
	for k, c := range r.connections {
		for i, ch := range k {
			if ch == ':' {
				conns = append(conns, oauthrepo.Connection{
					UserID:      k[:i],
					Provider:    k[i+1:],
					IsConnected: true,
					AccessToken: c.accessToken,
				})
				break
			}
		}
	}
	return conns, nil
}

var _ oauthrepo.Repository = (*mockEmailRepo)(nil)

// --- Helpers ---

func emailLogger() *slog.Logger { return slog.New(slog.DiscardHandler) }

func emailEncryptor(t *testing.T) *crypto.AESEncryptor {
	t.Helper()
	enc, err := crypto.NewAESEncryptor(emailTestKeyHex)
	if err != nil {
		t.Fatalf("creating encryptor: %v", err)
	}
	return enc
}

// seedEmailConn seeds a connection under the given key (typically the OAuth
// provider name, since that is what the DB stores).
func seedEmailConn(t *testing.T, repo *mockEmailRepo, enc *crypto.AESEncryptor, userID, provKey string) {
	t.Helper()
	accessEnc, _ := enc.Encrypt([]byte("access-token"))
	refreshEnc, _ := enc.Encrypt([]byte("refresh-token"))
	future := time.Now().Add(time.Hour)
	repo.connections[userID+":"+provKey] = emailStoredConn{
		accessToken:  accessEnc,
		refreshToken: refreshEnc,
		expiresAt:    &future,
	}
}

// newEmailOAuthRegistry registers the mock OAuth provider under "google".
func newEmailOAuthRegistry() *provider.Registry[oauth.OAuthProvider] {
	reg := provider.NewRegistry[oauth.OAuthProvider]()
	_ = reg.Register("google", &mockEmailOAuthProvider{})
	return reg
}

// newEmailProviderRegistry registers the mock email provider under "gmail".
func newEmailProviderRegistry(p email.EmailProvider) *provider.Registry[email.EmailProvider] {
	reg := provider.NewRegistry[email.EmailProvider]()
	_ = reg.Register("gmail", p)
	return reg
}

// --- Tests ---

func TestSubscribeWatch_Success(t *testing.T) {
	enc := emailEncryptor(t)
	repo := newEmailMockRepo()
	// DB stores connection under the OAuth provider name.
	seedEmailConn(t, repo, enc, "user-1", "google")

	emailProv := &mockEmailProvider{
		subscribeSub: &domain.EmailSubscription{
			SubscriptionID: "hist-123",
			ExpiresAt:      time.Now().Add(7 * 24 * time.Hour),
		},
	}

	oauthSvc := service.NewOAuthService(newEmailOAuthRegistry(), repo, enc, emailLogger())
	emailSvc := service.NewEmailService(newEmailProviderRegistry(emailProv), oauthSvc, repo, emailLogger())

	// Called with the OAuth provider name (what the handler receives from the URL).
	provErr := emailSvc.SubscribeWatch(context.Background(), "user-1", "google")
	if provErr != nil {
		t.Fatalf("unexpected error: %v", provErr)
	}

	subID, ok := repo.subscriptions["user-1:google"]
	if !ok {
		t.Fatal("subscription not stored")
		return
	}
	if subID != "hist-123" {
		t.Errorf("subscription ID = %q, want %q", subID, "hist-123")
	}
}

func TestSubscribeWatch_ProviderError(t *testing.T) {
	enc := emailEncryptor(t)
	repo := newEmailMockRepo()
	seedEmailConn(t, repo, enc, "user-1", "google")

	emailProv := &mockEmailProvider{
		subscribeErr: domain.NewUnavailableError("gmail", "Subscribe", nil),
	}

	oauthSvc := service.NewOAuthService(newEmailOAuthRegistry(), repo, enc, emailLogger())
	emailSvc := service.NewEmailService(newEmailProviderRegistry(emailProv), oauthSvc, repo, emailLogger())

	provErr := emailSvc.SubscribeWatch(context.Background(), "user-1", "google")
	if provErr == nil {
		t.Fatal("expected error, got nil")
		return
	}
	if provErr.Kind != domain.ErrUnavailable {
		t.Errorf("kind = %v, want %v", provErr.Kind, domain.ErrUnavailable)
	}
}

func TestSubscribeWatch_UnknownProvider(t *testing.T) {
	enc := emailEncryptor(t)
	repo := newEmailMockRepo()

	oauthSvc := service.NewOAuthService(
		provider.NewRegistry[oauth.OAuthProvider](), repo, enc, emailLogger())
	emailSvc := service.NewEmailService(
		provider.NewRegistry[email.EmailProvider](), oauthSvc, repo, emailLogger())

	provErr := emailSvc.SubscribeWatch(context.Background(), "user-1", "outlook")
	if provErr == nil {
		t.Fatal("expected error, got nil")
		return
	}
	if provErr.Kind != domain.ErrValidation {
		t.Errorf("kind = %v, want %v", provErr.Kind, domain.ErrValidation)
	}
}

func TestUnsubscribeWatch_NoErrors(t *testing.T) {
	enc := emailEncryptor(t)
	repo := newEmailMockRepo()
	seedEmailConn(t, repo, enc, "user-1", "google")

	emailProv := &mockEmailProvider{}
	oauthSvc := service.NewOAuthService(newEmailOAuthRegistry(), repo, enc, emailLogger())
	emailSvc := service.NewEmailService(newEmailProviderRegistry(emailProv), oauthSvc, repo, emailLogger())

	// Should not panic (best-effort).
	emailSvc.UnsubscribeWatch(context.Background(), "user-1", "google")
}

func TestRenewWatches_RenewsAllConnections(t *testing.T) {
	enc := emailEncryptor(t)
	repo := newEmailMockRepo()
	// DB stores under OAuth provider name.
	seedEmailConn(t, repo, enc, "user-1", "google")
	seedEmailConn(t, repo, enc, "user-2", "google")

	emailProv := &mockEmailProvider{
		subscribeSub: &domain.EmailSubscription{
			SubscriptionID: "renewed",
			ExpiresAt:      time.Now().Add(7 * 24 * time.Hour),
		},
	}

	oauthSvc := service.NewOAuthService(newEmailOAuthRegistry(), repo, enc, emailLogger())
	emailSvc := service.NewEmailService(newEmailProviderRegistry(emailProv), oauthSvc, repo, emailLogger())

	emailSvc.RenewWatches(context.Background())

	if len(repo.subscriptions) != 2 {
		t.Errorf("expected 2 subscriptions, got %d", len(repo.subscriptions))
	}
}

func TestSubscribeWatch_ResolvesEmailProviderFromOAuth(t *testing.T) {
	enc := emailEncryptor(t)
	repo := newEmailMockRepo()
	// Connection stored under OAuth name "google".
	seedEmailConn(t, repo, enc, "user-1", "google")

	emailProv := &mockEmailProvider{
		subscribeSub: &domain.EmailSubscription{
			SubscriptionID: "mapped-sub",
			ExpiresAt:      time.Now().Add(7 * 24 * time.Hour),
		},
	}

	oauthSvc := service.NewOAuthService(newEmailOAuthRegistry(), repo, enc, emailLogger())

	// resolveEmailProvider scans the registry for a provider whose OAuthProvider() matches.
	emailSvc := service.NewEmailService(newEmailProviderRegistry(emailProv), oauthSvc, repo, emailLogger())

	provErr := emailSvc.SubscribeWatch(context.Background(), "user-1", "google")
	if provErr != nil {
		t.Fatalf("unexpected error: %v", provErr)
	}

	// Verify subscription stored under the OAuth provider name.
	if _, ok := repo.subscriptions["user-1:google"]; !ok {
		t.Fatal("subscription not stored under OAuth provider name")
		return
	}
}

func TestRenewWatches_ConcurrentCalls_SingleFlight(t *testing.T) {
	enc := emailEncryptor(t)
	repo := newEmailMockRepo()
	seedEmailConn(t, repo, enc, "user-1", "google")

	emailProv := &mockEmailProvider{
		subscribeSub: &domain.EmailSubscription{
			SubscriptionID: "sf-renewed",
			ExpiresAt:      time.Now().Add(7 * 24 * time.Hour),
		},
		subscribeDelay: 50 * time.Millisecond,
	}

	oauthSvc := service.NewOAuthService(newEmailOAuthRegistry(), repo, enc, emailLogger())
	emailSvc := service.NewEmailService(newEmailProviderRegistry(emailProv), oauthSvc, repo, emailLogger())

	const n = 50
	var wg sync.WaitGroup
	wg.Add(n)
	start := make(chan struct{})

	for range n {
		go func() {
			defer wg.Done()
			<-start
			emailSvc.RenewWatches(context.Background())
		}()
	}
	close(start)
	wg.Wait()

	if got := emailProv.subscribeCount.Load(); got != 1 {
		t.Errorf("Subscribe called %d times, want 1", got)
	}
}

func TestRenewWatches_CallerCancelledDoesNotBreakOthers(t *testing.T) {
	enc := emailEncryptor(t)
	repo := newEmailMockRepo()
	seedEmailConn(t, repo, enc, "user-1", "google")

	emailProv := &mockEmailProvider{
		subscribeFunc: func(ctx context.Context, _ string) (*domain.EmailSubscription, *domain.ProviderError) {
			if ctx.Err() != nil {
				return nil, domain.NewUnavailableError("gmail", "Subscribe", ctx.Err())
			}
			return &domain.EmailSubscription{
				SubscriptionID: "ctx-ok",
				ExpiresAt:      time.Now().Add(7 * 24 * time.Hour),
			}, nil
		},
	}

	oauthSvc := service.NewOAuthService(newEmailOAuthRegistry(), repo, enc, emailLogger())
	emailSvc := service.NewEmailService(newEmailProviderRegistry(emailProv), oauthSvc, repo, emailLogger())

	ctx, cancel := context.WithCancel(context.Background())
	cancel() // cancel immediately

	emailSvc.RenewWatches(ctx)

	if got := emailProv.subscribeCount.Load(); got != 1 {
		t.Errorf("Subscribe called %d times, want 1", got)
	}
	if _, ok := repo.subscriptions["user-1:google"]; !ok {
		t.Fatal("subscription not stored despite cancelled caller context")
		return
	}
}
