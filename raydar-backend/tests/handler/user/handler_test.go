package user_test

import (
	"bytes"
	"context"
	"encoding/json"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"

	"github.com/gofiber/fiber/v2"

	"github.com/shobi/raydar-backend/internal/domain"
	userHandler "github.com/shobi/raydar-backend/internal/handler/user"
	userRepo "github.com/shobi/raydar-backend/internal/repository/user"
	"github.com/shobi/raydar-backend/internal/service"
)

// --- Mock Repository ---

type mockUserRepo struct {
	mu       sync.Mutex
	settings map[string]*domain.UserSettings
}

func newMockRepo() *mockUserRepo {
	return &mockUserRepo{
		settings: make(map[string]*domain.UserSettings),
	}
}

func (m *mockUserRepo) seed(userID string, s domain.UserSettings) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.settings[userID] = &s
}

// Stubs for unused user.Repository methods.
func (m *mockUserRepo) FindByEmail(_ context.Context, _ string) (*userRepo.User, error) {
	return nil, nil
}
func (m *mockUserRepo) FindByID(_ context.Context, _ string) (*userRepo.User, error) {
	return nil, nil
}
func (m *mockUserRepo) Insert(_ context.Context, _, _ string) (string, error) { return "", nil }
func (m *mockUserRepo) InsertSocialUser(_ context.Context, _, _, _ string) (string, error) {
	return "", nil
}
func (m *mockUserRepo) UpdatePasswordHash(_ context.Context, _, _ string) error { return nil }
func (m *mockUserRepo) SetEmailVerified(_ context.Context, _ string, _ bool) error      { return nil }
func (m *mockUserRepo) SetOnboardingComplete(_ context.Context, _ string, _ bool) error { return nil }

func (m *mockUserRepo) GetSettings(_ context.Context, userID string) (*domain.UserSettings, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	s, ok := m.settings[userID]
	if !ok {
		return nil, nil
	}
	cp := *s
	return &cp, nil
}

func (m *mockUserRepo) UpdateSettings(_ context.Context, userID string, params domain.UpdateSettingsParams) (*domain.UserSettings, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	s, ok := m.settings[userID]
	if !ok {
		return nil, nil
	}
	if params.Timezone != nil {
		s.Timezone = *params.Timezone
	}
	if params.DateFormat != nil {
		s.DateFormat = *params.DateFormat
	}
	if params.BaseCurrency != nil {
		s.BaseCurrency = *params.BaseCurrency
	}
	if params.NotificationPreferences != nil {
		s.NotificationPreferences = *params.NotificationPreferences
	}
	cp := *s
	return &cp, nil
}

var _ userRepo.Repository = (*mockUserRepo)(nil)

// --- Helpers ---

func discardLogger() *slog.Logger {
	return slog.New(slog.DiscardHandler)
}

func defaultSettings() domain.UserSettings {
	return domain.UserSettings{
		Timezone:     "UTC",
		DateFormat:   "yyyy-MM-dd",
		BaseCurrency: "USD",
		NotificationPreferences: domain.NotificationPreferences{
			WeeklyBrief:               true,
			SpendingAlerts:            true,
			LargeTransactionThreshold: 100,
			ReviewNeeded:              false,
		},
	}
}

func setupApp(repo *mockUserRepo) *fiber.App {
	svc := service.NewUserSettingsService(repo, discardLogger())
	h := userHandler.NewHandler(svc)

	app := fiber.New()

	fakeAuth := func(c *fiber.Ctx) error {
		c.Locals("user", &domain.AuthUser{ID: "user-1", Email: "test@example.com"})
		return c.Next()
	}

	h.RegisterRoutes(app.Group("/api/v1"), fakeAuth)
	return app
}

func doGet(app *fiber.App, path string) *http.Response {
	req := httptest.NewRequest(http.MethodGet, path, nil)
	resp, _ := app.Test(req, -1)
	return resp
}

func doPatch(app *fiber.App, path string, body any) *http.Response {
	b, _ := json.Marshal(body)
	req := httptest.NewRequest(http.MethodPatch, path, bytes.NewReader(b))
	req.Header.Set("Content-Type", "application/json")
	resp, _ := app.Test(req, -1)
	return resp
}

func parseJSON(t *testing.T, resp *http.Response) map[string]any {
	t.Helper()
	defer func() {
		if err := resp.Body.Close(); err != nil {
			t.Errorf("failed to close response body: %v", err)
		}
	}()
	var result map[string]any
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}
	return result
}

// --- Tests ---

func TestGetSettings(t *testing.T) {
	repo := newMockRepo()
	repo.seed("user-1", defaultSettings())
	app := setupApp(repo)

	resp := doGet(app, "/api/v1/user/settings")
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status = %d, want %d", resp.StatusCode, http.StatusOK)
	}

	body := parseJSON(t, resp)
	if body["timezone"] != "UTC" {
		t.Errorf("timezone = %v, want %q", body["timezone"], "UTC")
	}
	if body["date_format"] != "yyyy-MM-dd" {
		t.Errorf("date_format = %v, want %q", body["date_format"], "yyyy-MM-dd")
	}
	if body["base_currency"] != "USD" {
		t.Errorf("base_currency = %v, want %q", body["base_currency"], "USD")
	}

	notif, ok := body["notification_preferences"].(map[string]any)
	if !ok {
		t.Fatal("response missing 'notification_preferences' object")
		return
	}
	if notif["weekly_brief"] != true {
		t.Errorf("weekly_brief = %v, want true", notif["weekly_brief"])
	}
	if notif["spending_alerts"] != true {
		t.Errorf("spending_alerts = %v, want true", notif["spending_alerts"])
	}
	if notif["large_transaction_threshold"] != float64(100) {
		t.Errorf("large_transaction_threshold = %v, want 100", notif["large_transaction_threshold"])
	}
	if notif["review_needed"] != false {
		t.Errorf("review_needed = %v, want false", notif["review_needed"])
	}
}

func TestGetSettings_NotFound(t *testing.T) {
	repo := newMockRepo()
	// No settings seeded for user-1
	app := setupApp(repo)

	resp := doGet(app, "/api/v1/user/settings")
	if resp.StatusCode != http.StatusNotFound {
		t.Fatalf("status = %d, want %d", resp.StatusCode, http.StatusNotFound)
	}
	if err := resp.Body.Close(); err != nil {
		t.Errorf("failed to close response body: %v", err)
	}
}

func TestUpdateSettings_Timezone(t *testing.T) {
	repo := newMockRepo()
	repo.seed("user-1", defaultSettings())
	app := setupApp(repo)

	resp := doPatch(app, "/api/v1/user/settings", map[string]any{
		"timezone": "Africa/Nairobi",
	})
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status = %d, want %d", resp.StatusCode, http.StatusOK)
	}

	body := parseJSON(t, resp)
	if body["timezone"] != "Africa/Nairobi" {
		t.Errorf("timezone = %v, want %q", body["timezone"], "Africa/Nairobi")
	}
	// Other fields should remain unchanged
	if body["base_currency"] != "USD" {
		t.Errorf("base_currency = %v, want %q (unchanged)", body["base_currency"], "USD")
	}
	if body["date_format"] != "yyyy-MM-dd" {
		t.Errorf("date_format = %v, want %q (unchanged)", body["date_format"], "yyyy-MM-dd")
	}
}

func TestUpdateSettings_BaseCurrency(t *testing.T) {
	repo := newMockRepo()
	repo.seed("user-1", defaultSettings())
	app := setupApp(repo)

	resp := doPatch(app, "/api/v1/user/settings", map[string]any{
		"base_currency": "KES",
	})
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status = %d, want %d", resp.StatusCode, http.StatusOK)
	}

	body := parseJSON(t, resp)
	if body["base_currency"] != "KES" {
		t.Errorf("base_currency = %v, want %q", body["base_currency"], "KES")
	}
}

func TestUpdateSettings_NotificationPreferences(t *testing.T) {
	repo := newMockRepo()
	repo.seed("user-1", defaultSettings())
	app := setupApp(repo)

	resp := doPatch(app, "/api/v1/user/settings", map[string]any{
		"notification_preferences": map[string]any{
			"weekly_brief":                false,
			"spending_alerts":             true,
			"large_transaction_threshold": 500,
			"review_needed":              true,
		},
	})
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status = %d, want %d", resp.StatusCode, http.StatusOK)
	}

	body := parseJSON(t, resp)
	notif := body["notification_preferences"].(map[string]any)
	if notif["weekly_brief"] != false {
		t.Errorf("weekly_brief = %v, want false", notif["weekly_brief"])
	}
	if notif["large_transaction_threshold"] != float64(500) {
		t.Errorf("large_transaction_threshold = %v, want 500", notif["large_transaction_threshold"])
	}
	if notif["review_needed"] != true {
		t.Errorf("review_needed = %v, want true", notif["review_needed"])
	}
}

func TestUpdateSettings_MultipleFields(t *testing.T) {
	repo := newMockRepo()
	repo.seed("user-1", defaultSettings())
	app := setupApp(repo)

	resp := doPatch(app, "/api/v1/user/settings", map[string]any{
		"timezone":      "America/New_York",
		"date_format":   "dd/MM/yyyy",
		"base_currency": "EUR",
	})
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status = %d, want %d", resp.StatusCode, http.StatusOK)
	}

	body := parseJSON(t, resp)
	if body["timezone"] != "America/New_York" {
		t.Errorf("timezone = %v, want %q", body["timezone"], "America/New_York")
	}
	if body["date_format"] != "dd/MM/yyyy" {
		t.Errorf("date_format = %v, want %q", body["date_format"], "dd/MM/yyyy")
	}
	if body["base_currency"] != "EUR" {
		t.Errorf("base_currency = %v, want %q", body["base_currency"], "EUR")
	}
}

func TestUpdateSettings_NotFound(t *testing.T) {
	repo := newMockRepo()
	// No settings seeded for user-1
	app := setupApp(repo)

	resp := doPatch(app, "/api/v1/user/settings", map[string]any{
		"timezone": "UTC",
	})
	if resp.StatusCode != http.StatusNotFound {
		t.Fatalf("status = %d, want %d", resp.StatusCode, http.StatusNotFound)
	}
	if err := resp.Body.Close(); err != nil {
		t.Errorf("failed to close response body: %v", err)
	}
}

func TestUpdateSettings_EmptyBody(t *testing.T) {
	repo := newMockRepo()
	repo.seed("user-1", defaultSettings())
	app := setupApp(repo)

	// Empty object — no fields to update, should return current settings unchanged
	resp := doPatch(app, "/api/v1/user/settings", map[string]any{})
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status = %d, want %d", resp.StatusCode, http.StatusOK)
	}

	body := parseJSON(t, resp)
	if body["timezone"] != "UTC" {
		t.Errorf("timezone = %v, want %q (unchanged)", body["timezone"], "UTC")
	}
	if body["base_currency"] != "USD" {
		t.Errorf("base_currency = %v, want %q (unchanged)", body["base_currency"], "USD")
	}
}
