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
	"time"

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
func (m *mockUserRepo) Insert(_ context.Context, _, _, _ string) (string, error) { return "", nil }
func (m *mockUserRepo) InsertSocialUser(_ context.Context, _, _, _, _ string) (string, error) {
	return "", nil
}
func (m *mockUserRepo) UpdatePasswordHash(_ context.Context, _, _ string) error         { return nil }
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
	if params.CountryOfResidence != nil {
		s.CountryOfResidence = *params.CountryOfResidence
	}
	if params.CountriesOfBanking != nil {
		s.CountriesOfBanking = append([]string(nil), (*params.CountriesOfBanking)...)
	}
	if params.NotificationPreferences != nil {
		s.NotificationPreferences = *params.NotificationPreferences
	}
	cp := *s
	return &cp, nil
}

func (m *mockUserRepo) SoftDelete(_ context.Context, _ string) error { return nil }
func (m *mockUserRepo) Reactivate(_ context.Context, _ string) error { return nil }
func (m *mockUserRepo) PurgeDeletedBefore(_ context.Context, _ time.Time) ([]string, error) {
	return nil, nil
}
func (m *mockUserRepo) ListActiveTimezones(_ context.Context) ([]userRepo.UserTimezone, error) {
	return nil, nil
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
			Channels: map[string]domain.ChannelPrefs{
				"large_transaction": {Push: true, Email: false, InApp: true},
				"weekly_brief":      {Push: false, Email: true, InApp: true},
			},
			Thresholds: domain.NotificationThresholds{
				LargeTransactionThreshold: 100,
				MonthlySpendingLimit:      0,
			},
		},
	}
}

func setupApp(repo *mockUserRepo) *fiber.App {
	svc := service.NewUserSettingsService(repo, discardLogger())
	h := userHandler.NewHandler(svc, nil)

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
	if body["country_of_residence"] != "" {
		t.Errorf("country_of_residence = %v, want empty string", body["country_of_residence"])
	}
	banking, ok := body["countries_of_banking"].([]any)
	if !ok {
		t.Fatalf("countries_of_banking is not an array: %v", body["countries_of_banking"])
	}
	if len(banking) != 0 {
		t.Errorf("countries_of_banking = %v, want empty array", banking)
	}

	notif, ok := body["notification_preferences"].(map[string]any)
	if !ok {
		t.Fatal("response missing 'notification_preferences' object")
		return
	}
	thresholds, ok := notif["thresholds"].(map[string]any)
	if !ok {
		t.Fatal("response missing 'thresholds' object")
		return
	}
	if thresholds["large_transaction_threshold"] != float64(100) {
		t.Errorf("large_transaction_threshold = %v, want 100", thresholds["large_transaction_threshold"])
	}
	channels, ok := notif["channels"].(map[string]any)
	if !ok {
		t.Fatal("response missing 'channels' object")
		return
	}
	lt, ok := channels["large_transaction"].(map[string]any)
	if !ok {
		t.Fatal("response missing 'large_transaction' channel prefs")
		return
	}
	if lt["push"] != true {
		t.Errorf("large_transaction.push = %v, want true", lt["push"])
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

func TestUpdateSettings_BaseCurrencyWithPrefsPreserved(t *testing.T) {
	repo := newMockRepo()
	seeded := defaultSettings()
	seeded.NotificationPreferences.Thresholds.MonthlySpendingLimit = 500
	repo.seed("user-1", seeded)
	app := setupApp(repo)

	// Sending base_currency + notification_preferences in one request: the
	// currency change must not wipe the supplied thresholds.
	resp := doPatch(app, "/api/v1/user/settings", map[string]any{
		"base_currency": "KES",
		"notification_preferences": map[string]any{
			"channels": map[string]any{},
			"thresholds": map[string]any{
				"monthly_spending_limit": 500,
			},
		},
	})
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status = %d, want %d", resp.StatusCode, http.StatusOK)
	}

	body := parseJSON(t, resp)
	if body["base_currency"] != "KES" {
		t.Errorf("base_currency = %v, want %q", body["base_currency"], "KES")
	}
	notif := body["notification_preferences"].(map[string]any)
	thresholds := notif["thresholds"].(map[string]any)
	if thresholds["monthly_spending_limit"] != float64(500) {
		t.Errorf("monthly_spending_limit = %v, want 500", thresholds["monthly_spending_limit"])
	}
}

func TestUpdateSettings_NotificationPreferences(t *testing.T) {
	repo := newMockRepo()
	repo.seed("user-1", defaultSettings())
	app := setupApp(repo)

	resp := doPatch(app, "/api/v1/user/settings", map[string]any{
		"notification_preferences": map[string]any{
			"channels": map[string]any{
				"large_transaction": map[string]any{"push": false, "email": true, "in_app": true},
			},
			"thresholds": map[string]any{
				"large_transaction_threshold": 500,
				"monthly_spending_limit":      0,
			},
		},
	})
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status = %d, want %d", resp.StatusCode, http.StatusOK)
	}

	body := parseJSON(t, resp)
	notif := body["notification_preferences"].(map[string]any)
	thresholds := notif["thresholds"].(map[string]any)
	if thresholds["large_transaction_threshold"] != float64(500) {
		t.Errorf("large_transaction_threshold = %v, want 500", thresholds["large_transaction_threshold"])
	}
	channels := notif["channels"].(map[string]any)
	lt := channels["large_transaction"].(map[string]any)
	if lt["push"] != false {
		t.Errorf("large_transaction.push = %v, want false", lt["push"])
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

func TestUpdateSettings_CountryOfResidence(t *testing.T) {
	repo := newMockRepo()
	repo.seed("user-1", defaultSettings())
	app := setupApp(repo)

	resp := doPatch(app, "/api/v1/user/settings", map[string]any{
		"country_of_residence": "US",
	})
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status = %d, want %d", resp.StatusCode, http.StatusOK)
	}

	body := parseJSON(t, resp)
	if body["country_of_residence"] != "US" {
		t.Errorf("country_of_residence = %v, want %q", body["country_of_residence"], "US")
	}
}

func TestUpdateSettings_CountriesOfBanking(t *testing.T) {
	repo := newMockRepo()
	repo.seed("user-1", defaultSettings())
	app := setupApp(repo)

	resp := doPatch(app, "/api/v1/user/settings", map[string]any{
		"countries_of_banking": []string{"US", "NG"},
	})
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status = %d, want %d", resp.StatusCode, http.StatusOK)
	}

	body := parseJSON(t, resp)
	banking, ok := body["countries_of_banking"].([]any)
	if !ok {
		t.Fatalf("countries_of_banking is not array: %v", body["countries_of_banking"])
	}
	if len(banking) != 2 || banking[0] != "US" || banking[1] != "NG" {
		t.Errorf("countries_of_banking = %v, want [US NG]", banking)
	}
}

func TestUpdateSettings_CountryOfResidence_LowercaseRejected(t *testing.T) {
	repo := newMockRepo()
	repo.seed("user-1", defaultSettings())
	app := setupApp(repo)

	// Strict alpha-2: lowercase is rejected by go-playground/validator.
	resp := doPatch(app, "/api/v1/user/settings", map[string]any{
		"country_of_residence": "us",
	})
	if resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("status = %d, want 400", resp.StatusCode)
	}
}

func TestUpdateSettings_CountryOfResidence_TooLongRejected(t *testing.T) {
	repo := newMockRepo()
	repo.seed("user-1", defaultSettings())
	app := setupApp(repo)

	resp := doPatch(app, "/api/v1/user/settings", map[string]any{
		"country_of_residence": "USA",
	})
	if resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("status = %d, want 400", resp.StatusCode)
	}
}

func TestUpdateSettings_CountryOfResidence_UnknownCodeRejected(t *testing.T) {
	repo := newMockRepo()
	repo.seed("user-1", defaultSettings())
	app := setupApp(repo)

	// "ZZ" is well-formed but not a real ISO 3166-1 alpha-2 code.
	resp := doPatch(app, "/api/v1/user/settings", map[string]any{
		"country_of_residence": "ZZ",
	})
	if resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("status = %d, want 400", resp.StatusCode)
	}
}

func TestUpdateSettings_CountriesOfBanking_BadElementRejected(t *testing.T) {
	repo := newMockRepo()
	repo.seed("user-1", defaultSettings())
	app := setupApp(repo)

	// dive,iso3166_1_alpha2 should reject the whole request when any element
	// is invalid.
	resp := doPatch(app, "/api/v1/user/settings", map[string]any{
		"countries_of_banking": []string{"US", "X"},
	})
	if resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("status = %d, want 400", resp.StatusCode)
	}
}

func TestUpdateSettings_CountriesOfBanking_Dedupes(t *testing.T) {
	repo := newMockRepo()
	repo.seed("user-1", defaultSettings())
	app := setupApp(repo)

	resp := doPatch(app, "/api/v1/user/settings", map[string]any{
		"countries_of_banking": []string{"US", "US", "NG"},
	})
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status = %d, want %d", resp.StatusCode, http.StatusOK)
	}

	body := parseJSON(t, resp)
	banking := body["countries_of_banking"].([]any)
	if len(banking) != 2 || banking[0] != "US" || banking[1] != "NG" {
		t.Errorf("countries_of_banking = %v, want [US NG] after dedupe", banking)
	}
}

func TestUpdateSettings_CountryFields_PartialPreserves(t *testing.T) {
	repo := newMockRepo()
	seeded := defaultSettings()
	seeded.CountryOfResidence = "GB"
	seeded.CountriesOfBanking = []string{"GB", "NG"}
	repo.seed("user-1", seeded)
	app := setupApp(repo)

	// Update only country_of_residence — countries_of_banking must remain.
	resp := doPatch(app, "/api/v1/user/settings", map[string]any{
		"country_of_residence": "US",
	})
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status = %d, want %d", resp.StatusCode, http.StatusOK)
	}

	body := parseJSON(t, resp)
	if body["country_of_residence"] != "US" {
		t.Errorf("country_of_residence = %v, want US", body["country_of_residence"])
	}
	banking := body["countries_of_banking"].([]any)
	if len(banking) != 2 || banking[0] != "GB" || banking[1] != "NG" {
		t.Errorf("countries_of_banking = %v, want [GB NG] (preserved)", banking)
	}
}

func TestUpdateSettings_CountryOfResidence_EmptyStringRejected(t *testing.T) {
	repo := newMockRepo()
	repo.seed("user-1", defaultSettings())
	app := setupApp(repo)

	// Empty string is well-formed JSON but not a valid ISO code. validator
	// dereferences the non-nil pointer and iso3166_1_alpha2 rejects "".
	resp := doPatch(app, "/api/v1/user/settings", map[string]any{
		"country_of_residence": "",
	})
	if resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("status = %d, want 400", resp.StatusCode)
	}
}

func TestUpdateSettings_CountriesOfBanking_EmptyArrayClears(t *testing.T) {
	repo := newMockRepo()
	seeded := defaultSettings()
	seeded.CountriesOfBanking = []string{"US", "NG"}
	repo.seed("user-1", seeded)
	app := setupApp(repo)

	// PATCH semantic: explicit empty array replaces the existing list.
	resp := doPatch(app, "/api/v1/user/settings", map[string]any{
		"countries_of_banking": []string{},
	})
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status = %d, want %d", resp.StatusCode, http.StatusOK)
	}

	body := parseJSON(t, resp)
	banking := body["countries_of_banking"].([]any)
	if len(banking) != 0 {
		t.Errorf("countries_of_banking = %v, want empty after clear", banking)
	}
}

func TestUpdateSettings_CountryOfResidence_WhitespaceTrimmed(t *testing.T) {
	repo := newMockRepo()
	repo.seed("user-1", defaultSettings())
	app := setupApp(repo)

	// trimStrings strips surrounding whitespace from *string fields before
	// validation. The validator then accepts the trimmed "US".
	resp := doPatch(app, "/api/v1/user/settings", map[string]any{
		"country_of_residence": " US ",
	})
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status = %d, want %d", resp.StatusCode, http.StatusOK)
	}

	body := parseJSON(t, resp)
	if body["country_of_residence"] != "US" {
		t.Errorf("country_of_residence = %v, want US", body["country_of_residence"])
	}
}

func TestUpdateSettings_CountriesOfBanking_WhitespaceTrimmed(t *testing.T) {
	repo := newMockRepo()
	repo.seed("user-1", defaultSettings())
	app := setupApp(repo)

	// trimStrings also walks string slice elements (and the slice inside
	// *[]string). Without that, " US " would reach the iso3166 check raw
	// and fail.
	resp := doPatch(app, "/api/v1/user/settings", map[string]any{
		"countries_of_banking": []string{" US ", " NG "},
	})
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status = %d, want %d", resp.StatusCode, http.StatusOK)
	}

	body := parseJSON(t, resp)
	banking := body["countries_of_banking"].([]any)
	if len(banking) != 2 || banking[0] != "US" || banking[1] != "NG" {
		t.Errorf("countries_of_banking = %v, want [US NG]", banking)
	}
}
