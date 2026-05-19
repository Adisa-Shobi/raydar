package oauth_test

import (
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gofiber/fiber/v2"

	"github.com/shobi/raydar-backend/internal/core/crypto"
	"github.com/shobi/raydar-backend/internal/domain"
	oauthhandler "github.com/shobi/raydar-backend/internal/handler/oauth"
	"github.com/shobi/raydar-backend/internal/provider"
	"github.com/shobi/raydar-backend/internal/provider/email"
	"github.com/shobi/raydar-backend/internal/provider/oauth"
	emailproviderrepo "github.com/shobi/raydar-backend/internal/repository/emailprovider"
	oauthrepo "github.com/shobi/raydar-backend/internal/repository/oauth"
	"github.com/shobi/raydar-backend/internal/service"
)

const testEncKeyHex = "0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef"

// --- Mock OAuthProvider ---

type mockOAuthProvider struct {
	name        string
	authURL     string
	exchangeTok *domain.OAuthToken
	exchangeErr *domain.ProviderError
	revokeErr   *domain.ProviderError
}

func (m *mockOAuthProvider) Name() string                { return m.name }
func (m *mockOAuthProvider) GetAuthURL(state string) string { return m.authURL + "?state=" + state }
func (m *mockOAuthProvider) ExchangeCode(_ context.Context, _ string) (*domain.OAuthToken, *domain.ProviderError) {
	return m.exchangeTok, m.exchangeErr
}
func (m *mockOAuthProvider) RefreshToken(_ context.Context, _ string) (*domain.OAuthToken, *domain.ProviderError) {
	return nil, nil
}
func (m *mockOAuthProvider) RevokeToken(_ context.Context, _ string) *domain.ProviderError {
	return m.revokeErr
}

var _ oauth.OAuthProvider = (*mockOAuthProvider)(nil)

// --- Mock OAuth Repository ---

type storedConn struct {
	accessToken  []byte
	refreshToken []byte
	expiresAt    *time.Time
}

type mockOAuthRepo struct {
	connections map[string]storedConn
}

func newMockRepo() *mockOAuthRepo {
	return &mockOAuthRepo{connections: make(map[string]storedConn)}
}

func (r *mockOAuthRepo) Upsert(_ context.Context, userID, provider string, accessToken, refreshToken []byte, expiresAt *time.Time, _ *string) error {
	r.connections[userID+":"+provider] = storedConn{accessToken, refreshToken, expiresAt}
	return nil
}

func (r *mockOAuthRepo) FindByUserAndProvider(_ context.Context, userID, provider string) (*oauthrepo.Connection, error) {
	c, ok := r.connections[userID+":"+provider]
	if !ok {
		return nil, nil
	}
	return &oauthrepo.Connection{
		ID: "conn-1", UserID: userID, Provider: provider,
		IsConnected: true, AccessToken: c.accessToken, RefreshToken: c.refreshToken,
	}, nil
}

func (r *mockOAuthRepo) FindUserIDByConnectedEmail(_ context.Context, _ string) (string, error) {
	return "", nil
}

func (r *mockOAuthRepo) Delete(_ context.Context, userID, provider string) error {
	key := userID + ":" + provider
	if _, ok := r.connections[key]; !ok {
		return oauthrepo.ErrNotFound
	}
	delete(r.connections, key)
	return nil
}

func (r *mockOAuthRepo) ListProviders(_ context.Context, userID string) ([]oauthrepo.ConnectedEmail, error) {
	var result []oauthrepo.ConnectedEmail
	prefix := userID + ":"
	for k := range r.connections {
		if len(k) > len(prefix) && k[:len(prefix)] == prefix {
			result = append(result, oauthrepo.ConnectedEmail{Provider: k[len(prefix):]})
		}
	}
	return result, nil
}

func (r *mockOAuthRepo) UpdateSubscription(_ context.Context, _, _, _ string) error {
	return nil
}

func (r *mockOAuthRepo) UpdateLastSync(_ context.Context, _, _ string) error { return nil }
func (r *mockOAuthRepo) UpdateLastSyncTo(_ context.Context, _, _ string, _ time.Time) error {
	return nil
}

func (r *mockOAuthRepo) GetLastSync(_ context.Context, _, _ string) (*time.Time, error) {
	return nil, nil
}

func (r *mockOAuthRepo) ListConnectedEmails(_ context.Context) ([]oauthrepo.ConnectedEmail, error) {
	return nil, nil
}

func (r *mockOAuthRepo) ListConnected(_ context.Context) ([]oauthrepo.Connection, error) {
	return nil, nil
}

var _ oauthrepo.Repository = (*mockOAuthRepo)(nil)

// --- Mock EmailProvider Repository ---

type mockEmailProviderRepo struct {
	providers []emailproviderrepo.EmailProvider
}

func (m *mockEmailProviderRepo) ListActive(_ context.Context) ([]emailproviderrepo.EmailProvider, error) {
	return m.providers, nil
}

var _ emailproviderrepo.Repository = (*mockEmailProviderRepo)(nil)

// --- Mock EmailProvider (for registry) ---

type mockEmailProvider struct {
	name          string
	oauthProvider string
}

func (m *mockEmailProvider) Name() string          { return m.name }
func (m *mockEmailProvider) OAuthProvider() string  { return m.oauthProvider }
func (m *mockEmailProvider) Subscribe(_ context.Context, _ string) (*domain.EmailSubscription, *domain.ProviderError) {
	return nil, nil
}
func (m *mockEmailProvider) Unsubscribe(_ context.Context, _ string) *domain.ProviderError {
	return nil
}
func (m *mockEmailProvider) ListMessages(_ context.Context, _, _ string, _ int) ([]domain.EmailMessage, *domain.ProviderError) {
	return nil, nil
}
func (m *mockEmailProvider) GetMessage(_ context.Context, _, _ string) (*domain.EmailMessage, *domain.ProviderError) {
	return nil, nil
}
func (m *mockEmailProvider) ParseNotification(_ []byte) (*domain.PushNotification, *domain.ProviderError) {
	return nil, nil
}
func (m *mockEmailProvider) BuildSenderQuery(_ []string) string { return "" }
func (m *mockEmailProvider) BuildSubjectQuery(_ string) string  { return "" }

var _ email.EmailProvider = (*mockEmailProvider)(nil)

// --- Helpers ---

func discardLogger() *slog.Logger { return slog.New(slog.DiscardHandler) }

func fakeAuth(userID string) fiber.Handler {
	return func(c *fiber.Ctx) error {
		c.Locals("user", &domain.AuthUser{ID: userID, Email: "test@test.com"})
		return c.Next()
	}
}

func newOAuthRegistry(name string, p oauth.OAuthProvider) *provider.Registry[oauth.OAuthProvider] {
	reg := provider.NewRegistry[oauth.OAuthProvider]()
	_ = reg.Register(name, p)
	return reg
}

type testHarness struct {
	app      *fiber.App
	enc      *crypto.AESEncryptor
	repo     *mockOAuthRepo
	provider *mockOAuthProvider
}

func setup(t *testing.T) testHarness {
	t.Helper()
	enc, err := crypto.NewAESEncryptor(testEncKeyHex)
	if err != nil {
		t.Fatalf("creating encryptor: %v", err)
	}

	mock := &mockOAuthProvider{
		name:    "gmail",
		authURL: "https://accounts.google.com/o/oauth2/auth",
		exchangeTok: &domain.OAuthToken{
			AccessToken:  "access-tok-123",
			RefreshToken: "refresh-tok-456",
			ExpiresAt:    time.Now().Add(time.Hour),
		},
	}

	repo := newMockRepo()
	providers := newOAuthRegistry("gmail", mock)

	svc := service.NewOAuthService(providers, repo, enc, discardLogger())
	epRepo := &mockEmailProviderRepo{}
	emailReg := provider.NewRegistry[email.EmailProvider]()
	_ = emailReg.Register("gmail", &mockEmailProvider{name: "gmail", oauthProvider: "google"})
	handler := oauthhandler.NewHandler(svc, nil, epRepo, emailReg, discardLogger())

	app := fiber.New()
	handler.RegisterRoutes(app.Group("/api/v1"), fakeAuth("user-1"))

	return testHarness{app: app, enc: enc, repo: repo, provider: mock}
}

func doReq(app *fiber.App, method, path string) *http.Response {
	req := httptest.NewRequest(method, path, nil)
	resp, _ := app.Test(req, -1)
	return resp
}

func parseJSON(t *testing.T, resp *http.Response) map[string]any {
	t.Helper()
	defer func() {
		if err := resp.Body.Close(); err != nil {
			t.Errorf("close body: %v", err)
		}
	}()
	b, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatalf("read body: %v", err)
	}
	var result map[string]any
	if err := json.Unmarshal(b, &result); err != nil {
		t.Fatalf("decode: %v (body: %s)", err, b)
	}
	return result
}

// --- Tests ---

func TestConnectReturnsAuthURL(t *testing.T) {
	h := setup(t)
	resp := doReq(h.app, http.MethodPost, "/api/v1/oauth/connect/gmail")

	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status = %d, want 200", resp.StatusCode)
	}

	body := parseJSON(t, resp)
	url, ok := body["url"].(string)
	if !ok || url == "" {
		t.Fatal("response missing url field")
		return
	}
	if len(url) < 10 {
		t.Errorf("url too short: %q", url)
	}
}

func TestConnectUnsupportedProvider(t *testing.T) {
	h := setup(t)
	resp := doReq(h.app, http.MethodPost, "/api/v1/oauth/connect/outlook")

	if resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("status = %d, want 400", resp.StatusCode)
	}
	body := parseJSON(t, resp)
	errObj := body["error"].(map[string]any)
	if errObj["code"] != "VALIDATION_ERROR" {
		t.Errorf("code = %v, want VALIDATION_ERROR", errObj["code"])
	}
}

func TestCallbackStoresEncryptedTokens(t *testing.T) {
	h := setup(t)

	// First get the auth URL to extract the state.
	resp := doReq(h.app, http.MethodPost, "/api/v1/oauth/connect/gmail")
	parseJSON(t, resp) // consume body

	// Build a valid state for "user-1" via the service.
	svc := service.NewOAuthService(
		newOAuthRegistry("gmail", h.provider),
		h.repo, h.enc, discardLogger(),
	)
	state := mustConnectAndExtractState(t, svc, "user-1")

	resp = doReq(h.app, http.MethodGet, "/api/v1/oauth/callback/gmail?code=authcode123&state="+state)
	if resp.StatusCode != http.StatusOK {
		b, _ := io.ReadAll(resp.Body)
		t.Fatalf("status = %d, want 200, body: %s", resp.StatusCode, b)
	}

	parseJSON(t, resp) // consume body

	// Verify tokens were stored encrypted.
	conn := h.repo.connections["user-1:gmail"]
	if conn.accessToken == nil {
		t.Fatal("access token not stored")
		return
	}

	// Decrypt and verify.
	plainAccess, err := h.enc.Decrypt(conn.accessToken)
	if err != nil {
		t.Fatalf("decrypt access token: %v", err)
	}
	if string(plainAccess) != "access-tok-123" {
		t.Errorf("access token = %q, want %q", plainAccess, "access-tok-123")
	}

	plainRefresh, err := h.enc.Decrypt(conn.refreshToken)
	if err != nil {
		t.Fatalf("decrypt refresh token: %v", err)
	}
	if string(plainRefresh) != "refresh-tok-456" {
		t.Errorf("refresh token = %q, want %q", plainRefresh, "refresh-tok-456")
	}
}

func TestCallbackMissingParams(t *testing.T) {
	h := setup(t)
	resp := doReq(h.app, http.MethodGet, "/api/v1/oauth/callback/gmail")

	if resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("status = %d, want 400", resp.StatusCode)
	}
	body := parseJSON(t, resp)
	errObj := body["error"].(map[string]any)
	if errObj["code"] != "VALIDATION_ERROR" {
		t.Errorf("code = %v, want VALIDATION_ERROR", errObj["code"])
	}
}

func TestDisconnectRemovesConnection(t *testing.T) {
	h := setup(t)

	// Pre-populate a connection.
	enc, _ := h.enc.Encrypt([]byte("access-tok"))
	h.repo.connections["user-1:gmail"] = storedConn{accessToken: enc}

	resp := doReq(h.app, http.MethodPost, "/api/v1/oauth/disconnect/gmail")
	if resp.StatusCode != http.StatusOK {
		b, _ := io.ReadAll(resp.Body)
		t.Fatalf("status = %d, want 200, body: %s", resp.StatusCode, b)
	}
	parseJSON(t, resp) // consume body

	if _, exists := h.repo.connections["user-1:gmail"]; exists {
		t.Error("connection still exists after disconnect")
	}
}

func TestDisconnectNotConnected(t *testing.T) {
	h := setup(t)
	resp := doReq(h.app, http.MethodPost, "/api/v1/oauth/disconnect/gmail")

	if resp.StatusCode != http.StatusNotFound {
		t.Fatalf("status = %d, want 404", resp.StatusCode)
	}
	parseJSON(t, resp)
}

func TestStatusReturnsConnectedProviders(t *testing.T) {
	h := setup(t)

	// No connections yet.
	resp := doReq(h.app, http.MethodGet, "/api/v1/oauth/status")
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status = %d, want 200", resp.StatusCode)
	}
	body := parseJSON(t, resp)
	providers := body["providers"].([]any)
	if len(providers) != 0 {
		t.Errorf("expected empty providers, got %v", providers)
	}

	// Add a connection.
	h.repo.connections["user-1:gmail"] = storedConn{accessToken: []byte("enc")}

	resp = doReq(h.app, http.MethodGet, "/api/v1/oauth/status")
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status = %d, want 200", resp.StatusCode)
	}
	body = parseJSON(t, resp)
	providers = body["providers"].([]any)
	if len(providers) != 1 {
		t.Errorf("providers = %v, want 1 entry", providers)
	} else {
		p := providers[0].(map[string]any)
		if p["provider"] != "gmail" {
			t.Errorf("providers[0].provider = %v, want gmail", p["provider"])
		}
	}
}

func TestEmailProvidersReturnsAvailableFlag(t *testing.T) {
	enc, err := crypto.NewAESEncryptor(testEncKeyHex)
	if err != nil {
		t.Fatalf("creating encryptor: %v", err)
	}

	mock := &mockOAuthProvider{
		name:    "gmail",
		authURL: "https://accounts.google.com/o/oauth2/auth",
	}

	repo := newMockRepo()
	providers := newOAuthRegistry("gmail", mock)
	svc := service.NewOAuthService(providers, repo, enc, discardLogger())

	epRepo := &mockEmailProviderRepo{
		providers: []emailproviderrepo.EmailProvider{
			{Code: "gmail", Name: "Gmail", LogoURL: "https://example.com/gmail.png"},
			{Code: "outlook", Name: "Microsoft Outlook", LogoURL: "https://example.com/outlook.png"},
		},
	}

	emailReg := provider.NewRegistry[email.EmailProvider]()
	_ = emailReg.Register("gmail", &mockEmailProvider{name: "gmail", oauthProvider: "google"})
	handler := oauthhandler.NewHandler(svc, nil, epRepo, emailReg, discardLogger())
	app := fiber.New()
	handler.RegisterRoutes(app.Group("/api/v1"), fakeAuth("user-1"))

	resp := doReq(app, http.MethodGet, "/api/v1/oauth/email-providers")
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status = %d, want 200", resp.StatusCode)
	}

	body := parseJSON(t, resp)
	items, ok := body["providers"].([]any)
	if !ok {
		t.Fatal("response missing providers array")
	}
	if len(items) != 2 {
		t.Fatalf("len(providers) = %d, want 2", len(items))
	}

	gmail := items[0].(map[string]any)
	if gmail["code"] != "gmail" {
		t.Errorf("providers[0].code = %v, want gmail", gmail["code"])
	}
	if gmail["available"] != true {
		t.Errorf("providers[0].available = %v, want true", gmail["available"])
	}
	if gmail["logo_url"] != "https://example.com/gmail.png" {
		t.Errorf("providers[0].logo_url = %v, want https://example.com/gmail.png", gmail["logo_url"])
	}
	if gmail["oauth_provider"] != "google" {
		t.Errorf("providers[0].oauth_provider = %v, want google", gmail["oauth_provider"])
	}

	outlook := items[1].(map[string]any)
	if outlook["code"] != "outlook" {
		t.Errorf("providers[1].code = %v, want outlook", outlook["code"])
	}
	if outlook["available"] != false {
		t.Errorf("providers[1].available = %v, want false", outlook["available"])
	}
	if outlook["oauth_provider"] != nil {
		t.Errorf("providers[1].oauth_provider = %v, want nil", outlook["oauth_provider"])
	}
}

// mustConnectAndExtractState calls Connect to get a URL and extracts the encrypted state.
func mustConnectAndExtractState(t *testing.T, svc *service.OAuthService, userID string) string {
	t.Helper()
	url, provErr := svc.Connect(userID, "gmail")
	if provErr != nil {
		t.Fatalf("Connect: %v", provErr)
	}
	// URL looks like "https://accounts.google.com/o/oauth2/auth?state=<encoded>"
	// The mock returns authURL + "?state=" + state directly.
	// Parse the state param.
	const prefix = "?state="
	for i := 0; i < len(url); i++ {
		if i+len(prefix) <= len(url) && url[i:i+len(prefix)] == prefix {
			// State runs until next & or end.
			rest := url[i+len(prefix):]
			end := len(rest)
			for j := 0; j < len(rest); j++ {
				if rest[j] == '&' {
					end = j
					break
				}
			}
			return rest[:end]
		}
	}
	t.Fatal("state not found in URL: " + url)
	return ""
}
