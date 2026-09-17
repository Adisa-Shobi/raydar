package budget_test

import (
	"context"
	"testing"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/shopspring/decimal"

	"github.com/shobi/raydar-backend/internal/domain"
	budgetHandler "github.com/shobi/raydar-backend/internal/handler/budget"
	"github.com/shobi/raydar-backend/internal/repository/transaction"
	"github.com/shobi/raydar-backend/internal/repository/user"
	"github.com/shobi/raydar-backend/internal/service"

	"log/slog"
	"net/http"
	"net/http/httptest"

	"encoding/json"
)

// mockTransactionRepo implements transaction.Repository. Only the three
// budget-relevant methods are configurable; everything else is unused by
// GetBudgetPace and returns zero values.
type mockTransactionRepo struct {
	monthsWithSpend int
	baselineByDay   []domain.DayCurrencySum
	currentByDay    []domain.DayCurrencySum
}

func (m *mockTransactionRepo) Create(_ context.Context, _ domain.CreateTransactionParams) (*domain.Transaction, error) {
	return nil, nil
}
func (m *mockTransactionRepo) CreateManual(_ context.Context, _ domain.CreateManualTransactionParams) (*domain.Transaction, bool, error) {
	return nil, false, nil
}
func (m *mockTransactionRepo) FindByID(_ context.Context, _ string) (*domain.Transaction, error) {
	return nil, nil
}
func (m *mockTransactionRepo) ExistsByEmailMessageID(_ context.Context, _, _ string) (bool, error) {
	return false, nil
}
func (m *mockTransactionRepo) ExistingEmailMessageIDs(_ context.Context, _ string, _ []string) (map[string]struct{}, error) {
	return nil, nil
}
func (m *mockTransactionRepo) DistinctCurrencies(_ context.Context, _ string) ([]string, error) {
	return nil, nil
}
func (m *mockTransactionRepo) List(_ context.Context, _, _ string, _ int, _ domain.TransactionFilters, _ transaction.ConversionRates) ([]domain.Transaction, error) {
	return nil, nil
}
func (m *mockTransactionRepo) UpdateReview(_ context.Context, _, _ string, _ *string, _ decimal.NullDecimal, _ *string) (*domain.Transaction, error) {
	return nil, nil
}
func (m *mockTransactionRepo) ListTransactionReview(_ context.Context, _, _ string, _ int) ([]domain.Transaction, error) {
	return nil, nil
}
func (m *mockTransactionRepo) CountTransactionReview(_ context.Context, _ string) (int, error) {
	return 0, nil
}
func (m *mockTransactionRepo) SumByCurrency(_ context.Context, _ string, _, _ time.Time) (map[string]decimal.Decimal, error) {
	return nil, nil
}
func (m *mockTransactionRepo) SumByCategoryAndCurrency(_ context.Context, _ string, _, _ time.Time) ([]domain.CategoryCurrencySum, error) {
	return nil, nil
}
func (m *mockTransactionRepo) BaselineSpendByDay(_ context.Context, _ string, _ int, _ time.Time) ([]domain.DayCurrencySum, error) {
	return m.baselineByDay, nil
}
func (m *mockTransactionRepo) CurrentMonthSpendByDay(_ context.Context, _ string, _ time.Time) ([]domain.DayCurrencySum, error) {
	return m.currentByDay, nil
}
func (m *mockTransactionRepo) MonthsWithSpend(_ context.Context, _ string, _ int, _ time.Time) (int, error) {
	return m.monthsWithSpend, nil
}

// mockUserRepo implements user.Repository with a configurable GetSettings return.
type mockUserRepo struct {
	settings *domain.UserSettings
}

func (m *mockUserRepo) FindByEmail(_ context.Context, _ string) (*user.User, error) { return nil, nil }
func (m *mockUserRepo) FindByID(_ context.Context, _ string) (*user.User, error)    { return nil, nil }
func (m *mockUserRepo) Insert(_ context.Context, _, _, _ string) (string, error)    { return "", nil }
func (m *mockUserRepo) InsertSocialUser(_ context.Context, _, _, _, _ string) (string, error) {
	return "", nil
}
func (m *mockUserRepo) UpdatePasswordHash(_ context.Context, _, _ string) error         { return nil }
func (m *mockUserRepo) SetEmailVerified(_ context.Context, _ string, _ bool) error      { return nil }
func (m *mockUserRepo) SetOnboardingComplete(_ context.Context, _ string, _ bool) error { return nil }
func (m *mockUserRepo) GetSettings(_ context.Context, _ string) (*domain.UserSettings, error) {
	return m.settings, nil
}
func (m *mockUserRepo) UpdateSettings(_ context.Context, _ string, _ domain.UpdateSettingsParams) (*domain.UserSettings, error) {
	return m.settings, nil
}
func (m *mockUserRepo) SoftDelete(_ context.Context, _ string) error { return nil }
func (m *mockUserRepo) Reactivate(_ context.Context, _ string) error { return nil }
func (m *mockUserRepo) PurgeDeletedBefore(_ context.Context, _ time.Time) ([]string, error) {
	return nil, nil
}
func (m *mockUserRepo) ListActiveTimezones(_ context.Context) ([]user.UserTimezone, error) {
	return nil, nil
}

var _ user.Repository = (*mockUserRepo)(nil)
var _ transaction.Repository = (*mockTransactionRepo)(nil)

func discardLogger() *slog.Logger { return slog.New(slog.DiscardHandler) }

func setupApp(repo *mockTransactionRepo, settings *domain.UserSettings) *fiber.App {
	usSvc := service.NewUserSettingsService(&mockUserRepo{settings: settings}, discardLogger())
	txnSvc := service.NewTransactionService(repo, nil, nil, nil, usSvc, nil, nil, nil, discardLogger())
	h := budgetHandler.NewHandler(txnSvc, discardLogger())

	app := fiber.New()
	fakeAuth := func(c *fiber.Ctx) error {
		c.Locals("user", &domain.AuthUser{ID: "user-1", Email: "test@example.com"})
		return c.Next()
	}
	gateOn := func(c *fiber.Ctx) error { return c.Next() }
	h.RegisterRoutes(app.Group("/api/v1"), fakeAuth, gateOn)
	return app
}

func doRequest(app *fiber.App, method, path string) *http.Response {
	req := httptest.NewRequest(method, path, nil)
	req.Header.Set("Content-Type", "application/json")
	resp, _ := app.Test(req, -1)
	return resp
}

func parseJSON(t *testing.T, resp *http.Response) map[string]any {
	t.Helper()
	defer func() {
		if err := resp.Body.Close(); err != nil {
			t.Fatalf("close response body: %v", err)
		}
	}()
	var result map[string]any
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	return result
}

func defaultSettings() *domain.UserSettings {
	return &domain.UserSettings{BaseCurrency: "USD", Timezone: "UTC"}
}

func TestOverview_Ahead(t *testing.T) {
	repo := &mockTransactionRepo{
		monthsWithSpend: 3,
		baselineByDay:   []domain.DayCurrencySum{{Day: 1, Currency: "USD", Total: decimal.NewFromInt(300)}},
		currentByDay:    []domain.DayCurrencySum{{Day: 1, Currency: "USD", Total: decimal.NewFromInt(130)}},
	}
	app := setupApp(repo, defaultSettings())

	resp := doRequest(app, http.MethodGet, "/api/v1/budget/overview")
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status = %d, want 200", resp.StatusCode)
	}
	body := parseJSON(t, resp)

	if body["status"] != domain.BudgetStatusAhead {
		t.Fatalf("status = %v, want %s", body["status"], domain.BudgetStatusAhead)
	}
	if amount := moneyAmount(t, body, "expected_mtd"); amount != "100.00" {
		t.Fatalf("expected_mtd.amount = %v, want 100.00", amount)
	}
	if amount := moneyAmount(t, body, "actual_mtd"); amount != "130.00" {
		t.Fatalf("actual_mtd.amount = %v, want 130.00", amount)
	}
	if body["currency"] != "USD" {
		t.Fatalf("currency = %v, want USD", body["currency"])
	}
	if body["baseline_available"] != true {
		t.Fatalf("baseline_available = %v, want true", body["baseline_available"])
	}
	daysLeft, ok := body["days_left"].(float64)
	if !ok || daysLeft < 0 || daysLeft > 31 {
		t.Fatalf("days_left = %v, want in [0,31]", body["days_left"])
	}

	// Series: all spend/baseline is fixture'd to day 1, so it's flat from day 1 on —
	// checking day 1 and the last point covers the whole curve.
	series, ok := body["series"].([]any)
	if !ok || len(series) == 0 {
		t.Fatalf("series = %v, want non-empty array", body["series"])
	}
	first := series[0].(map[string]any)
	if first["day"] != 1.0 || first["actual"] != "130.00" || first["expected"] != "100.00" {
		t.Fatalf("series[0] = %v, want day 1, actual 130.00, expected 100.00", first)
	}
	last := series[len(series)-1].(map[string]any)
	if last["expected"] != "100.00" {
		t.Fatalf("series last.expected = %v, want 100.00 (flat after day 1)", last["expected"])
	}
}

// moneyAmount extracts the "amount" field of a money.Amount-shaped response field.
func moneyAmount(t *testing.T, body map[string]any, key string) string {
	t.Helper()
	m, ok := body[key].(map[string]any)
	if !ok {
		t.Fatalf("%s = %v, want a money object", key, body[key])
	}
	amount, ok := m["amount"].(string)
	if !ok {
		t.Fatalf("%s.amount = %v, want a string", key, m["amount"])
	}
	return amount
}

func TestOverview_BuildingBaseline(t *testing.T) {
	repo := &mockTransactionRepo{
		monthsWithSpend: 1,
		baselineByDay:   []domain.DayCurrencySum{{Day: 1, Currency: "USD", Total: decimal.NewFromInt(100)}},
		currentByDay:    []domain.DayCurrencySum{{Day: 1, Currency: "USD", Total: decimal.NewFromInt(50)}},
	}
	app := setupApp(repo, defaultSettings())

	resp := doRequest(app, http.MethodGet, "/api/v1/budget/overview")
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status = %d, want 200", resp.StatusCode)
	}
	body := parseJSON(t, resp)

	if body["status"] != domain.BudgetStatusBuildingBaseline {
		t.Fatalf("status = %v, want %s", body["status"], domain.BudgetStatusBuildingBaseline)
	}
	if body["baseline_available"] != false {
		t.Fatalf("baseline_available = %v, want false", body["baseline_available"])
	}
	if body["pace_ratio"] != 0.0 {
		t.Fatalf("pace_ratio = %v, want 0", body["pace_ratio"])
	}

	// Building baseline: no typical curve to compare against yet.
	series, ok := body["series"].([]any)
	if !ok || len(series) == 0 {
		t.Fatalf("series = %v, want non-empty array", body["series"])
	}
	for _, raw := range series {
		point := raw.(map[string]any)
		if _, has := point["expected"]; has {
			t.Fatalf("series point %v has expected, want none while building baseline", point)
		}
	}
	last := series[len(series)-1].(map[string]any)
	if last["actual"] != "50.00" {
		t.Fatalf("series last.actual = %v, want 50.00", last["actual"])
	}
}

func TestOverview_RequiresAuth(t *testing.T) {
	repo := &mockTransactionRepo{}
	usSvc := service.NewUserSettingsService(&mockUserRepo{settings: defaultSettings()}, discardLogger())
	txnSvc := service.NewTransactionService(repo, nil, nil, nil, usSvc, nil, nil, nil, discardLogger())
	h := budgetHandler.NewHandler(txnSvc, discardLogger())

	app := fiber.New()
	noAuth := func(c *fiber.Ctx) error {
		return fiber.NewError(fiber.StatusUnauthorized)
	}
	gateOn := func(c *fiber.Ctx) error { return c.Next() }
	h.RegisterRoutes(app.Group("/api/v1"), noAuth, gateOn)

	resp := doRequest(app, http.MethodGet, "/api/v1/budget/overview")
	if resp.StatusCode != http.StatusUnauthorized {
		t.Fatalf("status = %d, want 401", resp.StatusCode)
	}
}

func TestOverview_NotFoundWhenFeatureGateOff(t *testing.T) {
	repo := &mockTransactionRepo{}
	usSvc := service.NewUserSettingsService(&mockUserRepo{settings: defaultSettings()}, discardLogger())
	txnSvc := service.NewTransactionService(repo, nil, nil, nil, usSvc, nil, nil, nil, discardLogger())
	h := budgetHandler.NewHandler(txnSvc, discardLogger())

	app := fiber.New()
	fakeAuth := func(c *fiber.Ctx) error {
		c.Locals("user", &domain.AuthUser{ID: "user-1", Email: "test@example.com"})
		return c.Next()
	}
	gateOff := func(c *fiber.Ctx) error { return fiber.NewError(http.StatusNotFound) }
	h.RegisterRoutes(app.Group("/api/v1"), fakeAuth, gateOff)

	resp := doRequest(app, http.MethodGet, "/api/v1/budget/overview")
	if resp.StatusCode != http.StatusNotFound {
		t.Fatalf("status = %d, want 404", resp.StatusCode)
	}
}
