package webhook_test

import (
	"context"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gofiber/fiber/v2"

	"github.com/shobi/raydar-backend/internal/domain"
	webhookhandler "github.com/shobi/raydar-backend/internal/handler/webhook"
)

// --- Mock NotificationHandler ---

type mockNotificationHandler struct {
	err *domain.ProviderError
}

func (m *mockNotificationHandler) HandleNotification(_ context.Context, _ string, _ []byte) *domain.ProviderError {
	return m.err
}

var _ webhookhandler.NotificationHandler = (*mockNotificationHandler)(nil)

// --- Helpers ---

func discardLogger() *slog.Logger { return slog.New(slog.DiscardHandler) }

func setupWebhook(nh *mockNotificationHandler) *fiber.App {
	app := fiber.New()
	wh := webhookhandler.NewHandler(nh, discardLogger())
	wh.RegisterRoutes(app,
		webhookhandler.ProviderRoute{Name: "gmail"},
		webhookhandler.ProviderRoute{Name: "outlook"},
	)
	return app
}

// --- Tests ---

func TestWebhook_ValidNotification(t *testing.T) {
	nh := &mockNotificationHandler{}

	app := setupWebhook(nh)
	req := httptest.NewRequest(http.MethodPost, "/webhooks/gmail", strings.NewReader(`{}`))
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
	nh := &mockNotificationHandler{
		err: domain.NewValidationError("gmail", "ParseNotification", "invalid pub/sub envelope", nil),
	}

	app := setupWebhook(nh)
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
	nh := &mockNotificationHandler{
		err: domain.NewValidationError("email_ingestion", "HandleNotification", "unsupported email provider: outlook", nil),
	}

	app := setupWebhook(nh)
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
