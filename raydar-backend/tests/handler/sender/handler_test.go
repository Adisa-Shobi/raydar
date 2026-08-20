package sender_test

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
	"time"

	"github.com/gofiber/fiber/v2"

	"github.com/shobi/raydar-backend/internal/domain"
	senderHandler "github.com/shobi/raydar-backend/internal/handler/sender"
	"github.com/shobi/raydar-backend/internal/repository/senderconfig"
	templateRepo "github.com/shobi/raydar-backend/internal/repository/template"
	"github.com/shobi/raydar-backend/internal/service"
)

// --- Mock Repository ---

type mockRepo struct {
	mu      sync.Mutex
	configs map[string]*domain.SenderConfiguration
	nextID  int
}

func newMockRepo() *mockRepo {
	return &mockRepo{configs: make(map[string]*domain.SenderConfiguration)}
}

func (m *mockRepo) ListActiveAddresses(_ context.Context, userID, emailProvider string) ([]string, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	var addrs []string
	for _, sc := range m.configs {
		if sc.UserID == userID && sc.EmailProvider == emailProvider && sc.IsActive {
			addrs = append(addrs, sc.EmailPattern)
		}
	}
	return addrs, nil
}

func (m *mockRepo) ListActiveConfigs(_ context.Context, userID, emailProvider string) ([]domain.SenderConfiguration, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	var configs []domain.SenderConfiguration
	for _, sc := range m.configs {
		if sc.UserID == userID && sc.EmailProvider == emailProvider && sc.IsActive {
			configs = append(configs, *sc)
		}
	}
	return configs, nil
}

func (m *mockRepo) Create(_ context.Context, userID, providerName, emailProvider, emailPattern string) (*domain.SenderConfiguration, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.nextID++
	now := time.Now()
	sc := &domain.SenderConfiguration{
		ID:            fmt.Sprintf("sc-%d", m.nextID),
		UserID:        userID,
		ProviderName:  providerName,
		EmailProvider: emailProvider,
		EmailPattern:  emailPattern,
		IsActive:      true,
		CreatedAt:     now,
		UpdatedAt:     now,
	}
	m.configs[sc.ID] = sc
	return sc, nil
}

func (m *mockRepo) FindByID(_ context.Context, id string) (*domain.SenderConfiguration, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	sc, ok := m.configs[id]
	if !ok {
		return nil, nil
	}
	return sc, nil
}

func (m *mockRepo) FindByUserAndEmail(_ context.Context, userID, emailPattern string) (*domain.SenderConfiguration, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	for _, sc := range m.configs {
		if sc.UserID == userID && sc.EmailPattern == emailPattern {
			return sc, nil
		}
	}
	return nil, nil
}

func (m *mockRepo) List(_ context.Context, userID, _ string, limit int) ([]domain.SenderConfiguration, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	var results []domain.SenderConfiguration
	for _, sc := range m.configs {
		if sc.UserID == userID {
			results = append(results, *sc)
		}
	}
	// Sort by created_at desc (mock doesn't need real sorting for basic tests)
	if len(results) > limit+1 {
		results = results[:limit+1]
	}
	return results, nil
}

func (m *mockRepo) Update(_ context.Context, id string, providerName, emailProvider, emailPattern *string, isActive *bool) (*domain.SenderConfiguration, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	sc, ok := m.configs[id]
	if !ok {
		return nil, nil
	}
	if providerName != nil {
		sc.ProviderName = *providerName
	}
	if emailProvider != nil {
		sc.EmailProvider = *emailProvider
	}
	if emailPattern != nil {
		sc.EmailPattern = *emailPattern
	}
	if isActive != nil {
		sc.IsActive = *isActive
	}
	sc.UpdatedAt = time.Now()
	return sc, nil
}

func (m *mockRepo) Delete(_ context.Context, id string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if _, ok := m.configs[id]; !ok {
		return senderconfig.ErrNotFound
	}
	delete(m.configs, id)
	return nil
}

func (m *mockRepo) BulkCreate(_ context.Context, userID string, items []senderconfig.BulkItem) ([]domain.SenderConfiguration, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	var results []domain.SenderConfiguration
	for _, item := range items {
		// Check for existing (idempotent)
		var existing *domain.SenderConfiguration
		for _, sc := range m.configs {
			if sc.UserID == userID && sc.EmailPattern == item.EmailPattern {
				existing = sc
				break
			}
		}
		if existing != nil {
			results = append(results, *existing)
			continue
		}
		m.nextID++
		now := time.Now()
		sc := &domain.SenderConfiguration{
			ID:            fmt.Sprintf("sc-%d", m.nextID),
			UserID:        userID,
			ProviderName:  item.ProviderName,
			EmailProvider: item.EmailProvider,
			EmailPattern:  item.EmailPattern,
			IsActive:      true,
			CreatedAt:     now,
			UpdatedAt:     now,
		}
		m.configs[sc.ID] = sc
		results = append(results, *sc)
	}
	return results, nil
}

func (m *mockRepo) CreateWithTemplate(_ context.Context, userID, providerName, emailProvider, emailPattern, templateID string, templateVersion int) (*domain.SenderConfiguration, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	// Upsert: check for existing config with same user+email
	for _, sc := range m.configs {
		if sc.UserID == userID && sc.EmailPattern == emailPattern {
			sc.ProviderName = providerName
			sc.EmailProvider = emailProvider
			sc.TemplateID = &templateID
			sc.TemplateVersion = &templateVersion
			sc.UpdatedAt = time.Now()
			return sc, nil
		}
	}
	m.nextID++
	now := time.Now()
	sc := &domain.SenderConfiguration{
		ID:              fmt.Sprintf("sc-%d", m.nextID),
		UserID:          userID,
		ProviderName:    providerName,
		EmailProvider:   emailProvider,
		EmailPattern:    emailPattern,
		IsActive:        true,
		TemplateID:      &templateID,
		TemplateVersion: &templateVersion,
		CreatedAt:       now,
		UpdatedAt:       now,
	}
	m.configs[sc.ID] = sc
	return sc, nil
}

func (m *mockRepo) CountActive(_ context.Context, userID string) (int, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	count := 0
	for _, sc := range m.configs {
		if sc.UserID == userID && sc.IsActive {
			count++
		}
	}
	return count, nil
}

func (m *mockRepo) CountExisting(_ context.Context, userID string, emailPatterns []string) (int, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	want := make(map[string]struct{}, len(emailPatterns))
	for _, p := range emailPatterns {
		want[p] = struct{}{}
	}
	count := 0
	for _, sc := range m.configs {
		if sc.UserID != userID {
			continue
		}
		if _, ok := want[sc.EmailPattern]; ok {
			count++
		}
	}
	return count, nil
}

func (m *mockRepo) LockUser(_ context.Context, _ string) error {
	return nil
}

// --- Mock Template Repository ---

type mockTemplateRepo struct {
	mu        sync.Mutex
	templates []domain.ParsingTemplate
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

func (m *mockTemplateRepo) List(_ context.Context, _, _ string, limit int, _ bool) ([]domain.ParsingTemplate, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	results := make([]domain.ParsingTemplate, len(m.templates))
	copy(results, m.templates)
	if len(results) > limit+1 {
		results = results[:limit+1]
	}
	return results, nil
}

func (m *mockTemplateRepo) ListRegions(_ context.Context) ([]domain.Region, error) {
	return nil, nil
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

// Verify interface compliance.
var _ templateRepo.Repository = (*mockTemplateRepo)(nil)

// --- Helpers ---

func discardLogger() *slog.Logger {
	return slog.New(slog.DiscardHandler)
}

// testSenderMaxActive matches the production default (SENDER_MAX_ACTIVE),
// large enough not to interfere with tests that aren't exercising the cap.
const testSenderMaxActive = 10

func setupApp(repo senderconfig.Repository, tplRepo ...templateRepo.Repository) *fiber.App {
	svc := service.NewSenderService(repo, discardLogger(), testSenderMaxActive)

	var tplSvc *service.TemplateService
	if len(tplRepo) > 0 && tplRepo[0] != nil {
		tplSvc = service.NewTemplateService(tplRepo[0], discardLogger())
	}

	h := senderHandler.NewHandler(svc, tplSvc)

	app := fiber.New()

	// Fake auth middleware that injects a test user.
	fakeAuth := func(c *fiber.Ctx) error {
		c.Locals("user", &domain.AuthUser{ID: "user-1", Email: "test@example.com"})
		return c.Next()
	}

	h.RegisterRoutes(app.Group("/api/v1"), fakeAuth)
	return app
}

func jsonBody(v any) io.Reader {
	b, _ := json.Marshal(v)
	return bytes.NewReader(b)
}

func doRequest(app *fiber.App, method, path string, body io.Reader, headers ...string) *http.Response {
	req := httptest.NewRequest(method, path, body)
	req.Header.Set("Content-Type", "application/json")
	for i := 0; i+1 < len(headers); i += 2 {
		req.Header.Set(headers[i], headers[i+1])
	}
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

func TestCreateSuccess(t *testing.T) {
	app := setupApp(newMockRepo())

	resp := doRequest(app, http.MethodPost, "/api/v1/senders", jsonBody(map[string]string{
		"provider_name": "M-Pesa", "email_provider": "gmail", "email_pattern": "receipts@shop.com",
	}))

	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("status = %d, want %d", resp.StatusCode, http.StatusCreated)
	}

	body := parseJSON(t, resp)
	if body["provider_name"] != "M-Pesa" {
		t.Errorf("provider_name = %v, want %q", body["provider_name"], "M-Pesa")
	}
	if body["email_provider"] != "gmail" {
		t.Errorf("email_provider = %v, want %q", body["email_provider"], "gmail")
	}
	if body["email_pattern"] != "receipts@shop.com" {
		t.Errorf("email_pattern = %v, want %q", body["email_pattern"], "receipts@shop.com")
	}
	if body["is_active"] != true {
		t.Errorf("is_active = %v, want true", body["is_active"])
	}
}

func TestCreateValidation(t *testing.T) {
	app := setupApp(newMockRepo())

	tests := []struct {
		name string
		body map[string]string
	}{
		{"missing provider_name", map[string]string{"email_provider": "gmail", "email_pattern": "a@b.com"}},
		{"missing email_provider", map[string]string{"provider_name": "M-Pesa", "email_pattern": "a@b.com"}},
		{"missing email_pattern", map[string]string{"provider_name": "M-Pesa", "email_provider": "gmail"}},
		{"empty body", map[string]string{}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			resp := doRequest(app, http.MethodPost, "/api/v1/senders", jsonBody(tt.body))
			if resp.StatusCode != http.StatusBadRequest {
				t.Errorf("status = %d, want %d", resp.StatusCode, http.StatusBadRequest)
			}
			if err := resp.Body.Close(); err != nil {
				t.Errorf("failed to close response body: %v", err)
			}
		})
	}
}

func TestCreateIdempotency(t *testing.T) {
	app := setupApp(newMockRepo())

	body := map[string]string{"provider_name": "M-Pesa", "email_provider": "gmail", "email_pattern": "a@b.com"}

	// First create.
	resp1 := doRequest(app, http.MethodPost, "/api/v1/senders", jsonBody(body))
	if resp1.StatusCode != http.StatusCreated {
		t.Fatalf("first create status = %d, want %d", resp1.StatusCode, http.StatusCreated)
	}
	body1 := parseJSON(t, resp1)

	// Second create with same email_pattern returns the existing record.
	resp2 := doRequest(app, http.MethodPost, "/api/v1/senders", jsonBody(body))
	if resp2.StatusCode != http.StatusCreated {
		t.Fatalf("second create status = %d, want %d", resp2.StatusCode, http.StatusCreated)
	}
	body2 := parseJSON(t, resp2)

	if body1["id"] != body2["id"] {
		t.Errorf("idempotent create returned different IDs: %v vs %v", body1["id"], body2["id"])
	}
}

func TestGetSuccess(t *testing.T) {
	repo := newMockRepo()
	app := setupApp(repo)

	// Seed a config.
	sc, _ := repo.Create(context.Background(), "user-1", "M-Pesa", "gmail", "a@b.com")

	resp := doRequest(app, http.MethodGet, "/api/v1/senders/"+sc.ID, nil)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status = %d, want %d", resp.StatusCode, http.StatusOK)
	}

	body := parseJSON(t, resp)
	if body["id"] != sc.ID {
		t.Errorf("id = %v, want %q", body["id"], sc.ID)
	}
}

func TestGetNotFound(t *testing.T) {
	app := setupApp(newMockRepo())

	resp := doRequest(app, http.MethodGet, "/api/v1/senders/nonexistent", nil)
	if resp.StatusCode != http.StatusNotFound {
		t.Fatalf("status = %d, want %d", resp.StatusCode, http.StatusNotFound)
	}
	if err := resp.Body.Close(); err != nil {
		t.Errorf("failed to close response body: %v", err)
	}
}

func TestGetWrongUser(t *testing.T) {
	repo := newMockRepo()
	app := setupApp(repo)

	// Create config owned by a different user.
	sc, _ := repo.Create(context.Background(), "user-other", "M-Pesa", "gmail", "a@b.com")

	resp := doRequest(app, http.MethodGet, "/api/v1/senders/"+sc.ID, nil)
	if resp.StatusCode != http.StatusNotFound {
		t.Fatalf("status = %d, want %d (ownership check)", resp.StatusCode, http.StatusNotFound)
	}
	if err := resp.Body.Close(); err != nil {
		t.Errorf("failed to close response body: %v", err)
	}
}

func TestListSuccess(t *testing.T) {
	repo := newMockRepo()
	app := setupApp(repo)

	_, _ = repo.Create(context.Background(), "user-1", "M-Pesa", "gmail", "a@b.com")
	_, _ = repo.Create(context.Background(), "user-1", "M-Pesa", "gmail", "c@d.com")

	resp := doRequest(app, http.MethodGet, "/api/v1/senders", nil)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status = %d, want %d", resp.StatusCode, http.StatusOK)
	}

	body := parseJSON(t, resp)
	senders, ok := body["senders"].([]any)
	if !ok {
		t.Fatal("response missing 'senders' array")
		return
	}
	if len(senders) != 2 {
		t.Errorf("len(senders) = %d, want 2", len(senders))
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

func TestListPagination(t *testing.T) {
	repo := newMockRepo()
	app := setupApp(repo)

	// Create 3 configs.
	for i := range 3 {
		_, _ = repo.Create(context.Background(), "user-1", "M-Pesa", "gmail", fmt.Sprintf("sender%d@test.com", i))
	}

	// Request with limit=2.
	resp := doRequest(app, http.MethodGet, "/api/v1/senders?limit=2", nil)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status = %d, want %d", resp.StatusCode, http.StatusOK)
	}

	body := parseJSON(t, resp)
	senders := body["senders"].([]any)
	if len(senders) != 2 {
		t.Errorf("len(senders) = %d, want 2", len(senders))
	}

	pagination := body["pagination"].(map[string]any)
	if pagination["has_more"] != true {
		t.Errorf("has_more = %v, want true", pagination["has_more"])
	}
	if pagination["limit"] != float64(2) {
		t.Errorf("limit = %v, want 2", pagination["limit"])
	}
}

func TestUpdateSuccess(t *testing.T) {
	repo := newMockRepo()
	app := setupApp(repo)

	sc, _ := repo.Create(context.Background(), "user-1", "M-Pesa", "gmail", "a@b.com")

	newName := "Venmo"
	resp := doRequest(app, http.MethodPatch, "/api/v1/senders/"+sc.ID, jsonBody(map[string]any{
		"provider_name": newName,
	}))

	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status = %d, want %d", resp.StatusCode, http.StatusOK)
	}

	body := parseJSON(t, resp)
	if body["provider_name"] != "Venmo" {
		t.Errorf("provider_name = %v, want %q", body["provider_name"], "Venmo")
	}
}

func TestDeleteSuccess(t *testing.T) {
	repo := newMockRepo()
	app := setupApp(repo)

	sc, _ := repo.Create(context.Background(), "user-1", "M-Pesa", "gmail", "a@b.com")

	resp := doRequest(app, http.MethodDelete, "/api/v1/senders/"+sc.ID, nil)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status = %d, want %d", resp.StatusCode, http.StatusOK)
	}

	body := parseJSON(t, resp)
	if body["message"] != "sender configuration deleted" {
		t.Errorf("message = %v", body["message"])
	}
}

func TestDeleteNotFound(t *testing.T) {
	app := setupApp(newMockRepo())

	resp := doRequest(app, http.MethodDelete, "/api/v1/senders/nonexistent", nil)
	if resp.StatusCode != http.StatusNotFound {
		t.Fatalf("status = %d, want %d", resp.StatusCode, http.StatusNotFound)
	}
	if err := resp.Body.Close(); err != nil {
		t.Errorf("failed to close response body: %v", err)
	}
}

func TestBulkCreateSuccess(t *testing.T) {
	app := setupApp(newMockRepo())

	resp := doRequest(app, http.MethodPost, "/api/v1/senders/bulk", jsonBody(map[string]any{
		"senders": []map[string]string{
			{"provider_name": "M-Pesa", "email_provider": "gmail", "email_pattern": "a@b.com"},
			{"provider_name": "M-Pesa", "email_provider": "gmail", "email_pattern": "c@d.com"},
		},
	}))

	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("status = %d, want %d", resp.StatusCode, http.StatusCreated)
	}

	body := parseJSON(t, resp)
	senders, ok := body["senders"].([]any)
	if !ok {
		t.Fatal("response missing 'senders' array")
		return
	}
	if len(senders) != 2 {
		t.Errorf("len(senders) = %d, want 2", len(senders))
	}
}

func TestCreate_RejectsOverCap(t *testing.T) {
	repo := newMockRepo()
	app := setupApp(repo)

	for i := range testSenderMaxActive {
		_, _ = repo.Create(context.Background(), "user-1", "M-Pesa", "gmail", fmt.Sprintf("sender%d@test.com", i))
	}

	resp := doRequest(app, http.MethodPost, "/api/v1/senders", jsonBody(map[string]string{
		"provider_name": "M-Pesa", "email_provider": "gmail", "email_pattern": "one-too-many@test.com",
	}))
	if resp.StatusCode != http.StatusBadRequest {
		t.Errorf("status = %d, want %d", resp.StatusCode, http.StatusBadRequest)
	}
}

func TestCreate_InactiveSenderDoesNotCountTowardCap(t *testing.T) {
	repo := newMockRepo()
	app := setupApp(repo)

	inactive := false
	for i := range testSenderMaxActive {
		sc, _ := repo.Create(context.Background(), "user-1", "M-Pesa", "gmail", fmt.Sprintf("sender%d@test.com", i))
		if i == 0 {
			_, _ = repo.Update(context.Background(), sc.ID, nil, nil, nil, &inactive)
		}
	}

	resp := doRequest(app, http.MethodPost, "/api/v1/senders", jsonBody(map[string]string{
		"provider_name": "M-Pesa", "email_provider": "gmail", "email_pattern": "room-for-one@test.com",
	}))
	if resp.StatusCode != http.StatusCreated {
		t.Errorf("status = %d, want %d", resp.StatusCode, http.StatusCreated)
	}
}

func TestBulkCreate_RejectsOverCap(t *testing.T) {
	app := setupApp(newMockRepo())

	senders := make([]map[string]string, testSenderMaxActive+1)
	for i := range senders {
		senders[i] = map[string]string{"provider_name": "M-Pesa", "email_provider": "gmail", "email_pattern": fmt.Sprintf("sender%d@test.com", i)}
	}

	resp := doRequest(app, http.MethodPost, "/api/v1/senders/bulk", jsonBody(map[string]any{"senders": senders}))
	if resp.StatusCode != http.StatusBadRequest {
		t.Errorf("status = %d, want %d", resp.StatusCode, http.StatusBadRequest)
	}
}

func TestBulkCreate_ResubmitAtCapSucceeds(t *testing.T) {
	repo := newMockRepo()
	app := setupApp(repo)

	senders := make([]map[string]string, testSenderMaxActive)
	for i := range senders {
		senders[i] = map[string]string{"provider_name": "M-Pesa", "email_provider": "gmail", "email_pattern": fmt.Sprintf("sender%d@test.com", i)}
		_, _ = repo.Create(context.Background(), "user-1", "M-Pesa", "gmail", senders[i]["email_pattern"])
	}

	// Re-submitting the same senders should upsert, not add new active rows.
	resp := doRequest(app, http.MethodPost, "/api/v1/senders/bulk", jsonBody(map[string]any{"senders": senders}))
	if resp.StatusCode != http.StatusCreated {
		t.Errorf("status = %d, want %d", resp.StatusCode, http.StatusCreated)
	}
}

// --- Import Tests ---

func makeTemplate(id, providerName, senderEmail string, version int) domain.ParsingTemplate {
	rules, _ := json.Marshal(domain.ParsingRules{
		Variants: []domain.TypeVariant{{
			Type:               "debit",
			AmountPattern:      ptr(`KES[\d,]+\.\d{2}`),
			MerchantExtraction: &domain.MerchantExtraction{Type: "regex", Pattern: `from (.+)`},
			DateFormats:        []string{"02/01/2006"},
		}},
	})
	return domain.ParsingTemplate{
		ID:           id,
		ProviderName: providerName,
		BankEmail:    senderEmail,
		Version:      version,
		IsCurrent:    true,
		ParsingRules: rules,
		Regions:      []string{"east_africa"},
		CreatedAt:    time.Now(),
	}
}

func TestImportFromTemplates_Success(t *testing.T) {
	tplRepo := newMockTemplateRepo()
	tplRepo.seed(
		makeTemplate("tpl-1", "M-Pesa", "mpesa@safaricom.co.ke", 1),
		makeTemplate("tpl-2", "Airtel Money", "money@airtel.com", 1),
	)

	app := setupApp(newMockRepo(), tplRepo)

	resp := doRequest(app, http.MethodPost, "/api/v1/senders/import", jsonBody(map[string]any{
		"template_ids":   []string{"tpl-1", "tpl-2"},
		"email_provider": "gmail",
	}))

	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("status = %d, want %d", resp.StatusCode, http.StatusCreated)
	}

	body := parseJSON(t, resp)
	senders, ok := body["senders"].([]any)
	if !ok {
		t.Fatal("response missing 'senders' array")
		return
	}
	if len(senders) != 2 {
		t.Errorf("len(senders) = %d, want 2", len(senders))
	}

	// Verify template linkage on first sender.
	first := senders[0].(map[string]any)
	if first["template_id"] != "tpl-1" {
		t.Errorf("template_id = %v, want %q", first["template_id"], "tpl-1")
	}
	if first["template_version"] != float64(1) {
		t.Errorf("template_version = %v, want 1", first["template_version"])
	}
	if first["email_pattern"] != "mpesa@safaricom.co.ke" {
		t.Errorf("email_pattern = %v, want %q", first["email_pattern"], "mpesa@safaricom.co.ke")
	}
	if first["email_provider"] != "gmail" {
		t.Errorf("email_provider = %v, want %q", first["email_provider"], "gmail")
	}
}

func TestImportFromTemplates_Overwrite(t *testing.T) {
	senderRepo := newMockRepo()
	tplRepo := newMockTemplateRepo()
	tplRepo.seed(makeTemplate("tpl-1", "M-Pesa", "mpesa@safaricom.co.ke", 2))

	// Pre-create a sender config without template linkage.
	_, _ = senderRepo.Create(context.Background(), "user-1", "OldProvider", "gmail", "mpesa@safaricom.co.ke")

	app := setupApp(senderRepo, tplRepo)

	resp := doRequest(app, http.MethodPost, "/api/v1/senders/import", jsonBody(map[string]any{
		"template_ids":   []string{"tpl-1"},
		"email_provider": "gmail",
	}))

	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("status = %d, want %d", resp.StatusCode, http.StatusCreated)
	}

	body := parseJSON(t, resp)
	senders := body["senders"].([]any)
	first := senders[0].(map[string]any)

	// Should be overwritten with template data.
	if first["provider_name"] != "M-Pesa" {
		t.Errorf("provider_name = %v, want %q (overwritten by template)", first["provider_name"], "M-Pesa")
	}
	if first["template_id"] != "tpl-1" {
		t.Errorf("template_id = %v, want %q", first["template_id"], "tpl-1")
	}
	if first["template_version"] != float64(2) {
		t.Errorf("template_version = %v, want 2", first["template_version"])
	}
}

func TestImportFromTemplates_ResubmitAtCapSucceeds(t *testing.T) {
	senderRepo := newMockRepo()
	tplRepo := newMockTemplateRepo()

	templateIDs := make([]string, testSenderMaxActive)
	for i := range testSenderMaxActive {
		email := fmt.Sprintf("bank%d@test.com", i)
		id := fmt.Sprintf("tpl-%d", i)
		templateIDs[i] = id
		tplRepo.seed(makeTemplate(id, "Bank", email, 1))
		_, _ = senderRepo.Create(context.Background(), "user-1", "Bank", "gmail", email)
	}

	app := setupApp(senderRepo, tplRepo)

	// Re-importing templates the user already has should upsert, not add
	// new active rows, so this must not trip the cap.
	resp := doRequest(app, http.MethodPost, "/api/v1/senders/import", jsonBody(map[string]any{
		"template_ids":   templateIDs,
		"email_provider": "gmail",
	}))
	if resp.StatusCode != http.StatusCreated {
		t.Errorf("status = %d, want %d", resp.StatusCode, http.StatusCreated)
	}
}

func TestImportFromTemplates_PartialOverlapChargesOnlyNew(t *testing.T) {
	senderRepo := newMockRepo()
	tplRepo := newMockTemplateRepo()

	for i := range testSenderMaxActive - 1 {
		_, _ = senderRepo.Create(context.Background(), "user-1", "Bank", "gmail", fmt.Sprintf("bank%d@test.com", i))
	}
	tplRepo.seed(
		makeTemplate("tpl-existing", "Bank", "bank0@test.com", 1),
		makeTemplate("tpl-new", "NewBank", "newbank@test.com", 1),
	)

	app := setupApp(senderRepo, tplRepo)

	// 9 active + 1 existing (re-import, charges 0) + 1 new (charges 1) = 10, at cap.
	resp := doRequest(app, http.MethodPost, "/api/v1/senders/import", jsonBody(map[string]any{
		"template_ids":   []string{"tpl-existing", "tpl-new"},
		"email_provider": "gmail",
	}))
	if resp.StatusCode != http.StatusCreated {
		t.Errorf("status = %d, want %d", resp.StatusCode, http.StatusCreated)
	}

	// One more new sender should now be rejected: 10 active + 1 new > 10.
	tplRepo.seed(makeTemplate("tpl-over", "OverBank", "overbank@test.com", 1))
	resp = doRequest(app, http.MethodPost, "/api/v1/senders/import", jsonBody(map[string]any{
		"template_ids":   []string{"tpl-over"},
		"email_provider": "gmail",
	}))
	if resp.StatusCode != http.StatusBadRequest {
		t.Errorf("status = %d, want %d", resp.StatusCode, http.StatusBadRequest)
	}
}

func TestImportFromTemplates_DuplicateTemplateIDChargedOnce(t *testing.T) {
	senderRepo := newMockRepo()
	tplRepo := newMockTemplateRepo()

	for i := range testSenderMaxActive - 1 {
		_, _ = senderRepo.Create(context.Background(), "user-1", "Bank", "gmail", fmt.Sprintf("bank%d@test.com", i))
	}
	tplRepo.seed(makeTemplate("tpl-new", "NewBank", "newbank@test.com", 1))

	app := setupApp(senderRepo, tplRepo)

	// Same fresh template ID twice should charge the cap once, not twice.
	resp := doRequest(app, http.MethodPost, "/api/v1/senders/import", jsonBody(map[string]any{
		"template_ids":   []string{"tpl-new", "tpl-new"},
		"email_provider": "gmail",
	}))
	if resp.StatusCode != http.StatusCreated {
		t.Errorf("status = %d, want %d", resp.StatusCode, http.StatusCreated)
	}
}

func TestImportFromTemplates_InvalidTemplateID(t *testing.T) {
	tplRepo := newMockTemplateRepo()
	app := setupApp(newMockRepo(), tplRepo)

	resp := doRequest(app, http.MethodPost, "/api/v1/senders/import", jsonBody(map[string]any{
		"template_ids":   []string{"nonexistent"},
		"email_provider": "gmail",
	}))

	if resp.StatusCode != http.StatusNotFound {
		t.Fatalf("status = %d, want %d", resp.StatusCode, http.StatusNotFound)
	}
	if err := resp.Body.Close(); err != nil {
		t.Errorf("failed to close response body: %v", err)
	}
}

func TestImportFromTemplates_ValidationError(t *testing.T) {
	app := setupApp(newMockRepo(), newMockTemplateRepo())

	tests := []struct {
		name string
		body map[string]any
	}{
		{"empty template_ids", map[string]any{"template_ids": []string{}, "email_provider": "gmail"}},
		{"missing template_ids", map[string]any{"email_provider": "gmail"}},
		{"missing email_provider", map[string]any{"template_ids": []string{"tpl-1"}}},
		{"empty body", map[string]any{}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			resp := doRequest(app, http.MethodPost, "/api/v1/senders/import", jsonBody(tt.body))
			if resp.StatusCode != http.StatusBadRequest {
				t.Errorf("status = %d, want %d", resp.StatusCode, http.StatusBadRequest)
			}
			if err := resp.Body.Close(); err != nil {
				t.Errorf("failed to close response body: %v", err)
			}
		})
	}
}

func ptr[T any](v T) *T { return &v }
