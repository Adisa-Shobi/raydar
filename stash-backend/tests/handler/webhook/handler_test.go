package webhook_test

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gofiber/fiber/v2"

	"github.com/shobi/stash-backend/internal/core/crypto"
	"github.com/shobi/stash-backend/internal/domain"
	webhookhandler "github.com/shobi/stash-backend/internal/handler/webhook"
	"github.com/shobi/stash-backend/internal/provider"
	"github.com/shobi/stash-backend/internal/provider/email"
	"github.com/shobi/stash-backend/internal/provider/oauth"
	oauthrepo "github.com/shobi/stash-backend/internal/repository/oauth"
	"github.com/shobi/stash-backend/internal/service"
)

const webhookTestKeyHex = "0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef"

// --- Mock EmailProvider ---

type mockEmailProvider struct {
	parseNotif *domain.PushNotification
	parseErr   *domain.ProviderError
}

func (m *mockEmailProvider) Name() string { return "gmail" }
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
func (m *mockEmailProvider) ParseNotification(data []byte) (*domain.PushNotification, *domain.ProviderError) {
	return m.parseNotif, m.parseErr
}
func (m *mockEmailProvider) BuildSenderQuery(_ []string) string { return "" }

var _ email.EmailProvider = (*mockEmailProvider)(nil)

// --- Mock Repository ---

type mockRepo struct{}

func (r *mockRepo) Upsert(_ context.Context, _, _ string, _, _ []byte, _ *time.Time) error {
	return nil
}
func (r *mockRepo) FindByUserAndProvider(_ context.Context, _, _ string) (*oauthrepo.Connection, error) {
	return nil, nil
}
func (r *mockRepo) Delete(_ context.Context, _, _ string) error                  { return nil }
func (r *mockRepo) ListProviders(_ context.Context, _ string) ([]string, error)  { return nil, nil }
func (r *mockRepo) UpdateSubscription(_ context.Context, _, _, _ string) error   { return nil }
func (r *mockRepo) ListConnected(_ context.Context) ([]oauthrepo.Connection, error) {
	return nil, nil
}

var _ oauthrepo.Repository = (*mockRepo)(nil)

// --- Helpers ---

func discardLogger() *slog.Logger { return slog.New(slog.DiscardHandler) }

func encodePubSub(emailAddr string, historyID uint64) string {
	inner, _ := json.Marshal(map[string]any{
		"emailAddress": emailAddr,
		"historyId":    historyID,
	})
	envelope, _ := json.Marshal(map[string]any{
		"message": map[string]any{
			"data": base64.StdEncoding.EncodeToString(inner),
		},
	})
	return string(envelope)
}

func setupWebhook(emailProv *mockEmailProvider) *fiber.App {
	enc, _ := crypto.NewAESEncryptor(webhookTestKeyHex)
	repo := &mockRepo{}

	oauthSvc := service.NewOAuthService(
		provider.NewRegistry[oauth.OAuthProvider](), repo, enc, discardLogger())
	emailReg := provider.NewRegistry[email.EmailProvider]()
	_ = emailReg.Register("gmail", emailProv)
	emailSvc := service.NewEmailService(emailReg, oauthSvc, repo, discardLogger(), nil)

	app := fiber.New()
	wh := webhookhandler.NewHandler(emailSvc, discardLogger())
	wh.RegisterRoutes(app)

	return app
}

// --- Tests ---

func TestWebhook_ValidNotification(t *testing.T) {
	prov := &mockEmailProvider{
		parseNotif: &domain.PushNotification{
			EmailAddress: "user@gmail.com",
			HistoryID:    12345,
		},
	}

	app := setupWebhook(prov)
	body := encodePubSub("user@gmail.com", 12345)
	req := httptest.NewRequest(http.MethodPost, "/webhooks/gmail", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")

	resp, err := app.Test(req, -1)
	if err != nil {
		t.Fatalf("request failed: %v", err)
	}
	defer func() { _ = resp.Body.Close() }()

	if resp.StatusCode != http.StatusOK {
		t.Errorf("status = %d, want 200", resp.StatusCode)
	}
}

func TestWebhook_InvalidPayload(t *testing.T) {
	prov := &mockEmailProvider{
		parseErr: domain.NewValidationError("gmail", "ParseNotification", "invalid pub/sub envelope", nil),
	}

	app := setupWebhook(prov)
	req := httptest.NewRequest(http.MethodPost, "/webhooks/gmail", strings.NewReader("not json"))
	req.Header.Set("Content-Type", "application/json")

	resp, err := app.Test(req, -1)
	if err != nil {
		t.Fatalf("request failed: %v", err)
	}
	defer func() { _ = resp.Body.Close() }()

	if resp.StatusCode != http.StatusBadRequest {
		t.Errorf("status = %d, want 400", resp.StatusCode)
	}
}

func TestWebhook_UnknownProvider(t *testing.T) {
	prov := &mockEmailProvider{}

	app := setupWebhook(prov)
	req := httptest.NewRequest(http.MethodPost, "/webhooks/outlook", strings.NewReader("{}"))
	req.Header.Set("Content-Type", "application/json")

	resp, err := app.Test(req, -1)
	if err != nil {
		t.Fatalf("request failed: %v", err)
	}
	defer func() { _ = resp.Body.Close() }()

	if resp.StatusCode != http.StatusBadRequest {
		t.Errorf("status = %d, want 400", resp.StatusCode)
	}
}
