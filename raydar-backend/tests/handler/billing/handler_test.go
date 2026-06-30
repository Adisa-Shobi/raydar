package billing_test

import (
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gofiber/fiber/v2"

	"github.com/shobi/raydar-backend/internal/core/config"
	"github.com/shobi/raydar-backend/internal/domain"
	billingHandler "github.com/shobi/raydar-backend/internal/handler/billing"
	"github.com/shobi/raydar-backend/internal/service"
)

// setupApp wires the billing routes with a fake auth and an always-404 gate.
// Nil repos are safe: the exercised paths never reach them.
func setupApp() *fiber.App {
	svc := service.NewBillingService(nil, nil, nil, nil, config.RevenueCatConfig{}, nil, nil, slog.New(slog.DiscardHandler))
	h := billingHandler.NewHandler(svc, slog.New(slog.DiscardHandler))

	app := fiber.New()
	fakeAuth := func(c *fiber.Ctx) error {
		c.Locals("user", &domain.AuthUser{ID: "user-1"})
		return c.Next()
	}
	gateOff := func(c *fiber.Ctx) error { return fiber.NewError(http.StatusNotFound) }
	h.RegisterRoutes(app.Group("/api/v1"), fakeAuth, gateOff)
	return app
}

// The entitlements read sits behind the Plus gate: 404 when off.
func TestEntitlements_GatedWhenPlusOff(t *testing.T) {
	app := setupApp()
	resp, _ := app.Test(httptest.NewRequest(http.MethodGet, "/api/v1/billing/entitlements", nil), -1)
	if resp.StatusCode != http.StatusNotFound {
		t.Fatalf("entitlements must 404 when FlagPlusPaywall is off, got %d", resp.StatusCode)
	}
}

// The webhook is registered outside the gated group, so RevenueCat keeps
// recording while Plus is off. A missing auth header returns 401 (the webhook's
// own header-auth) and never 404 — confirming the Plus gate isn't in front of it.
func TestWebhook_NotGated(t *testing.T) {
	app := setupApp()
	resp, _ := app.Test(httptest.NewRequest(http.MethodPost, "/api/v1/billing/revenuecat/webhook", nil), -1)
	if resp.StatusCode == http.StatusNotFound {
		t.Fatal("webhook must NOT be behind the Plus gate")
	}
	if resp.StatusCode != http.StatusUnauthorized {
		t.Fatalf("unauthenticated webhook should fail closed with 401, got %d", resp.StatusCode)
	}
}
