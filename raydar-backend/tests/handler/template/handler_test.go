package template_test

import (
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
	templateHandler "github.com/shobi/raydar-backend/internal/handler/template"
	"github.com/shobi/raydar-backend/internal/service"
)

// --- Mock Repository ---

type mockTemplateRepo struct {
	mu        sync.Mutex
	templates []domain.ParsingTemplate
	regions   []domain.Region
}

func newMockTemplateRepo() *mockTemplateRepo {
	return &mockTemplateRepo{}
}

func (m *mockTemplateRepo) FindByID(_ context.Context, id string) (*domain.ParsingTemplate, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	for i := range m.templates {
		if m.templates[i].ID == id {
			t := m.templates[i]
			return &t, nil
		}
	}
	return nil, nil
}

func (m *mockTemplateRepo) FindCurrentIDsByBankEmails(_ context.Context, _ []string) (map[string]string, error) {
	return nil, nil
}

func (m *mockTemplateRepo) FindByBankEmail(_ context.Context, bankEmail string) (*domain.ParsingTemplate, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	for i := range m.templates {
		if m.templates[i].BankEmail == bankEmail && m.templates[i].IsCurrent {
			t := m.templates[i]
			return &t, nil
		}
	}
	return nil, nil
}

func (m *mockTemplateRepo) List(_ context.Context, regionCode, _ string, limit int, _ bool) ([]domain.ParsingTemplate, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	var results []domain.ParsingTemplate
	for _, t := range m.templates {
		if !t.IsCurrent {
			continue
		}
		if regionCode != "" {
			hasRegion := false
			for _, r := range t.Regions {
				if r == regionCode {
					hasRegion = true
					break
				}
			}
			if !hasRegion {
				continue
			}
		}
		results = append(results, t)
	}
	if len(results) > limit+1 {
		results = results[:limit+1]
	}
	return results, nil
}

func (m *mockTemplateRepo) ListRegions(_ context.Context) ([]domain.Region, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.regions, nil
}

func (m *mockTemplateRepo) Create(_ context.Context, t domain.ParsingTemplate, _ []string) (*domain.ParsingTemplate, error) {
	return &t, nil
}

func (m *mockTemplateRepo) UpdateRules(_ context.Context, _ string, t domain.ParsingTemplate, _ []string) (*domain.ParsingTemplate, error) {
	return &t, nil
}

func (m *mockTemplateRepo) Delete(_ context.Context, _ string) error {
	return nil
}

func (m *mockTemplateRepo) DeleteByID(_ context.Context, _ string) error {
	return nil
}

func (m *mockTemplateRepo) RevertVersion(_ context.Context, _, _ string) error {
	return nil
}

func (m *mockTemplateRepo) Publish(_ context.Context, _ string) (*domain.ParsingTemplate, bool, error) {
	return nil, false, nil
}

func (m *mockTemplateRepo) seed(templates ...domain.ParsingTemplate) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.templates = append(m.templates, templates...)
}

func (m *mockTemplateRepo) seedRegions(regions ...domain.Region) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.regions = append(m.regions, regions...)
}

// --- Helpers ---

func discardLogger() *slog.Logger {
	return slog.New(slog.DiscardHandler)
}

func setupApp(repo *mockTemplateRepo) *fiber.App {
	svc := service.NewTemplateService(repo, discardLogger())
	h := templateHandler.NewHandler(svc)

	app := fiber.New()

	fakeAuth := func(c *fiber.Ctx) error {
		c.Locals("user", &domain.AuthUser{ID: "user-1", Email: "test@example.com"})
		return c.Next()
	}

	h.RegisterRoutes(app.Group("/api/v1"), fakeAuth)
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
			t.Errorf("failed to close response body: %v", err)
		}
	}()
	var result map[string]any
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}
	return result
}

func makeTemplate(id, providerName, senderEmail string, version int, regions []string) domain.ParsingTemplate {
	rules, _ := json.Marshal(domain.ParsingRules{
		Variants: []domain.TypeVariant{{
			Type:          "debit",
			AmountPattern: ptr(`KES[\d,]+\.\d{2}`),
			MerchantExtraction: &domain.MerchantExtraction{
				Type:    "regex",
				Pattern: `from (.+)`,
			},
			DateFormats: []string{"02/01/2006"},
		}},
	})
	logoURL := "https://example.com/logos/" + providerName + ".png"
	return domain.ParsingTemplate{
		ID:           id,
		ProviderName: providerName,
		BankEmail:    senderEmail,
		Version:      version,
		IsCurrent:    true,
		LogoURL:      &logoURL,
		ParsingRules: rules,
		Regions:      regions,
		CreatedAt:    time.Now(),
	}
}

// --- Tests ---

func TestListTemplates(t *testing.T) {
	repo := newMockTemplateRepo()
	repo.seed(
		makeTemplate("tpl-1", "M-Pesa", "mpesa@safaricom.co.ke", 1, []string{"east_africa"}),
		makeTemplate("tpl-2", "Airtel Money", "money@airtel.com", 1, []string{"east_africa"}),
	)
	app := setupApp(repo)

	resp := doRequest(app, http.MethodGet, "/api/v1/templates/")
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status = %d, want %d", resp.StatusCode, http.StatusOK)
	}

	body := parseJSON(t, resp)
	templates, ok := body["templates"].([]any)
	if !ok {
		t.Fatal("response missing 'templates' array")
		return
	}
	if len(templates) != 2 {
		t.Errorf("len(templates) = %d, want 2", len(templates))
	}

	pagination, ok := body["pagination"].(map[string]any)
	if !ok {
		t.Fatal("response missing 'pagination' object")
		return
	}
	if pagination["has_more"] != false {
		t.Errorf("has_more = %v, want false", pagination["has_more"])
	}
}

func TestListTemplates_RegionFilter(t *testing.T) {
	repo := newMockTemplateRepo()
	repo.seed(
		makeTemplate("tpl-1", "M-Pesa", "mpesa@safaricom.co.ke", 1, []string{"east_africa"}),
		makeTemplate("tpl-2", "MTN MoMo", "momo@mtn.com", 1, []string{"west_africa"}),
		makeTemplate("tpl-3", "Airtel Money", "money@airtel.com", 1, []string{"east_africa", "west_africa"}),
	)
	app := setupApp(repo)

	resp := doRequest(app, http.MethodGet, "/api/v1/templates/?region=east_africa")
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status = %d, want %d", resp.StatusCode, http.StatusOK)
	}

	body := parseJSON(t, resp)
	templates := body["templates"].([]any)
	if len(templates) != 2 {
		t.Errorf("len(templates) = %d, want 2 (only east_africa)", len(templates))
	}
}

func TestListTemplates_Pagination(t *testing.T) {
	repo := newMockTemplateRepo()
	repo.seed(
		makeTemplate("tpl-1", "M-Pesa", "mpesa@safaricom.co.ke", 1, []string{"east_africa"}),
		makeTemplate("tpl-2", "MTN MoMo", "momo@mtn.com", 1, []string{"west_africa"}),
		makeTemplate("tpl-3", "Airtel Money", "money@airtel.com", 1, []string{"east_africa"}),
	)
	app := setupApp(repo)

	resp := doRequest(app, http.MethodGet, "/api/v1/templates/?limit=2")
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status = %d, want %d", resp.StatusCode, http.StatusOK)
	}

	body := parseJSON(t, resp)
	templates := body["templates"].([]any)
	if len(templates) != 2 {
		t.Errorf("len(templates) = %d, want 2", len(templates))
	}

	pagination := body["pagination"].(map[string]any)
	if pagination["has_more"] != true {
		t.Errorf("has_more = %v, want true", pagination["has_more"])
	}
	if pagination["limit"] != float64(2) {
		t.Errorf("limit = %v, want 2", pagination["limit"])
	}
}

func TestGetTemplate(t *testing.T) {
	repo := newMockTemplateRepo()
	tpl := makeTemplate("tpl-1", "M-Pesa", "mpesa@safaricom.co.ke", 1, []string{"east_africa"})
	repo.seed(tpl)
	app := setupApp(repo)

	resp := doRequest(app, http.MethodGet, "/api/v1/templates/tpl-1")
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status = %d, want %d", resp.StatusCode, http.StatusOK)
	}

	body := parseJSON(t, resp)
	if body["id"] != "tpl-1" {
		t.Errorf("id = %v, want %q", body["id"], "tpl-1")
	}
	if body["provider_name"] != "M-Pesa" {
		t.Errorf("provider_name = %v, want %q", body["provider_name"], "M-Pesa")
	}
	if body["bank_email"] != "mpesa@safaricom.co.ke" {
		t.Errorf("bank_email = %v, want %q", body["bank_email"], "mpesa@safaricom.co.ke")
	}
	if body["version"] != float64(1) {
		t.Errorf("version = %v, want 1", body["version"])
	}
	if body["is_current"] != true {
		t.Errorf("is_current = %v, want true", body["is_current"])
	}
	if body["logo_url"] != "https://example.com/logos/M-Pesa.png" {
		t.Errorf("logo_url = %v, want %q", body["logo_url"], "https://example.com/logos/M-Pesa.png")
	}
	if _, exists := body["parsing_rules"]; exists {
		t.Error("parsing_rules should not be in the response")
	}

	regions, ok := body["regions"].([]any)
	if !ok {
		t.Fatal("response missing 'regions' array")
		return
	}
	if len(regions) != 1 || regions[0] != "east_africa" {
		t.Errorf("regions = %v, want [east_africa]", regions)
	}
}

func TestGetTemplate_NotFound(t *testing.T) {
	app := setupApp(newMockTemplateRepo())

	resp := doRequest(app, http.MethodGet, "/api/v1/templates/nonexistent")
	if resp.StatusCode != http.StatusNotFound {
		t.Fatalf("status = %d, want %d", resp.StatusCode, http.StatusNotFound)
	}
	if err := resp.Body.Close(); err != nil {
		t.Errorf("failed to close response body: %v", err)
	}
}

func TestListRegions(t *testing.T) {
	repo := newMockTemplateRepo()
	repo.seedRegions(
		domain.Region{Code: "east_africa", Name: "East Africa"},
		domain.Region{Code: "west_africa", Name: "West Africa"},
	)
	app := setupApp(repo)

	resp := doRequest(app, http.MethodGet, "/api/v1/templates/regions")
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status = %d, want %d", resp.StatusCode, http.StatusOK)
	}

	body := parseJSON(t, resp)
	regions, ok := body["regions"].([]any)
	if !ok {
		t.Fatal("response missing 'regions' array")
		return
	}
	if len(regions) != 2 {
		t.Errorf("len(regions) = %d, want 2", len(regions))
	}

	first := regions[0].(map[string]any)
	if first["code"] != "east_africa" {
		t.Errorf("first region code = %v, want %q", first["code"], "east_africa")
	}
	if first["name"] != "East Africa" {
		t.Errorf("first region name = %v, want %q", first["name"], "East Africa")
	}
}

func ptr[T any](v T) *T { return &v }
