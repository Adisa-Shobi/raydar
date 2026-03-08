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

	"github.com/shobi/stash-backend/internal/domain"
	senderHandler "github.com/shobi/stash-backend/internal/handler/sender"
	"github.com/shobi/stash-backend/internal/repository/senderconfig"
	"github.com/shobi/stash-backend/internal/service"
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

func (m *mockRepo) ListActiveAddresses(_ context.Context, userID, providerName string) ([]string, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	var addrs []string
	for _, sc := range m.configs {
		if sc.UserID == userID && sc.ProviderName == providerName && sc.IsActive {
			addrs = append(addrs, sc.EmailPattern)
		}
	}
	return addrs, nil
}

func (m *mockRepo) Create(_ context.Context, userID, providerName, emailPattern string) (*domain.SenderConfiguration, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.nextID++
	now := time.Now()
	sc := &domain.SenderConfiguration{
		ID:           fmt.Sprintf("sc-%d", m.nextID),
		UserID:       userID,
		ProviderName: providerName,
		EmailPattern: emailPattern,
		IsActive:     true,
		CreatedAt:    now,
		UpdatedAt:    now,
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

func (m *mockRepo) Update(_ context.Context, id string, providerName, emailPattern *string, isActive *bool) (*domain.SenderConfiguration, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	sc, ok := m.configs[id]
	if !ok {
		return nil, nil
	}
	if providerName != nil {
		sc.ProviderName = *providerName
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
		return fmt.Errorf("sender configuration not found")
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
			ID:           fmt.Sprintf("sc-%d", m.nextID),
			UserID:       userID,
			ProviderName: item.ProviderName,
			EmailPattern: item.EmailPattern,
			IsActive:     true,
			CreatedAt:    now,
			UpdatedAt:    now,
		}
		m.configs[sc.ID] = sc
		results = append(results, *sc)
	}
	return results, nil
}

// --- Helpers ---

func discardLogger() *slog.Logger {
	return slog.New(slog.DiscardHandler)
}

func setupApp(repo senderconfig.Repository) *fiber.App {
	svc := service.NewSenderService(repo, discardLogger())
	h := senderHandler.NewHandler(svc, discardLogger())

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
		"provider_name": "gmail", "email_pattern": "receipts@shop.com",
	}), "Idempotency-Key", "key-1")

	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("status = %d, want %d", resp.StatusCode, http.StatusCreated)
	}

	body := parseJSON(t, resp)
	if body["provider_name"] != "gmail" {
		t.Errorf("provider_name = %v, want %q", body["provider_name"], "gmail")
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
		{"missing provider_name", map[string]string{"email_pattern": "a@b.com"}},
		{"missing email_pattern", map[string]string{"provider_name": "gmail"}},
		{"empty body", map[string]string{}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			resp := doRequest(app, http.MethodPost, "/api/v1/senders", jsonBody(tt.body),
				"Idempotency-Key", "key-val")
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

	body := map[string]string{"provider_name": "gmail", "email_pattern": "a@b.com"}

	// First create.
	resp1 := doRequest(app, http.MethodPost, "/api/v1/senders", jsonBody(body),
		"Idempotency-Key", "key-1")
	if resp1.StatusCode != http.StatusCreated {
		t.Fatalf("first create status = %d, want %d", resp1.StatusCode, http.StatusCreated)
	}
	body1 := parseJSON(t, resp1)

	// Second create with same email_pattern returns the existing record.
	resp2 := doRequest(app, http.MethodPost, "/api/v1/senders", jsonBody(body),
		"Idempotency-Key", "key-2")
	if resp2.StatusCode != http.StatusCreated {
		t.Fatalf("second create status = %d, want %d", resp2.StatusCode, http.StatusCreated)
	}
	body2 := parseJSON(t, resp2)

	if body1["id"] != body2["id"] {
		t.Errorf("idempotent create returned different IDs: %v vs %v", body1["id"], body2["id"])
	}
}

func TestCreateMissingIdempotencyKey(t *testing.T) {
	app := setupApp(newMockRepo())

	resp := doRequest(app, http.MethodPost, "/api/v1/senders", jsonBody(map[string]string{
		"provider_name": "gmail", "email_pattern": "a@b.com",
	}))

	if resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("status = %d, want %d", resp.StatusCode, http.StatusBadRequest)
	}
	body := parseJSON(t, resp)
	errObj := body["error"].(map[string]any)
	if errObj["message"] != "Idempotency-Key header is required" {
		t.Errorf("message = %v", errObj["message"])
	}
}

func TestGetSuccess(t *testing.T) {
	repo := newMockRepo()
	app := setupApp(repo)

	// Seed a config.
	sc, _ := repo.Create(context.Background(), "user-1", "gmail", "a@b.com")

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
	sc, _ := repo.Create(context.Background(), "user-other", "gmail", "a@b.com")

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

	_, _ = repo.Create(context.Background(), "user-1", "gmail", "a@b.com")
	_, _ = repo.Create(context.Background(), "user-1", "gmail", "c@d.com")

	resp := doRequest(app, http.MethodGet, "/api/v1/senders", nil)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status = %d, want %d", resp.StatusCode, http.StatusOK)
	}

	body := parseJSON(t, resp)
	senders, ok := body["senders"].([]any)
	if !ok {
		t.Fatal("response missing 'senders' array")
	}
	if len(senders) != 2 {
		t.Errorf("len(senders) = %d, want 2", len(senders))
	}

	pagination, ok := body["pagination"].(map[string]any)
	if !ok {
		t.Fatal("response missing 'pagination' object")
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
		_, _ = repo.Create(context.Background(), "user-1", "gmail", fmt.Sprintf("sender%d@test.com", i))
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

	sc, _ := repo.Create(context.Background(), "user-1", "gmail", "a@b.com")

	newName := "outlook"
	resp := doRequest(app, http.MethodPut, "/api/v1/senders/"+sc.ID, jsonBody(map[string]any{
		"provider_name": newName,
	}))

	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status = %d, want %d", resp.StatusCode, http.StatusOK)
	}

	body := parseJSON(t, resp)
	if body["provider_name"] != "outlook" {
		t.Errorf("provider_name = %v, want %q", body["provider_name"], "outlook")
	}
}

func TestDeleteSuccess(t *testing.T) {
	repo := newMockRepo()
	app := setupApp(repo)

	sc, _ := repo.Create(context.Background(), "user-1", "gmail", "a@b.com")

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
			{"provider_name": "gmail", "email_pattern": "a@b.com"},
			{"provider_name": "gmail", "email_pattern": "c@d.com"},
		},
	}), "Idempotency-Key", "bulk-1")

	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("status = %d, want %d", resp.StatusCode, http.StatusCreated)
	}

	body := parseJSON(t, resp)
	senders, ok := body["senders"].([]any)
	if !ok {
		t.Fatal("response missing 'senders' array")
	}
	if len(senders) != 2 {
		t.Errorf("len(senders) = %d, want 2", len(senders))
	}
}

func TestBulkCreateMissingIdempotencyKey(t *testing.T) {
	app := setupApp(newMockRepo())

	resp := doRequest(app, http.MethodPost, "/api/v1/senders/bulk", jsonBody(map[string]any{
		"senders": []map[string]string{
			{"provider_name": "gmail", "email_pattern": "a@b.com"},
		},
	}))

	if resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("status = %d, want %d", resp.StatusCode, http.StatusBadRequest)
	}
	if err := resp.Body.Close(); err != nil {
		t.Errorf("failed to close response body: %v", err)
	}
}
