package transaction_test

import (
	"context"
	"encoding/json"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"sort"
	"sync"
	"testing"
	"time"

	"github.com/gofiber/fiber/v2"

	"github.com/shobi/stash-backend/internal/domain"
	transactionHandler "github.com/shobi/stash-backend/internal/handler/transaction"
	"github.com/shobi/stash-backend/internal/httputil"
	"github.com/shobi/stash-backend/internal/service"
)

// --- Mock Repository ---

type mockTransactionRepo struct {
	mu           sync.Mutex
	transactions []domain.Transaction
}

func newMockRepo() *mockTransactionRepo {
	return &mockTransactionRepo{}
}

func (m *mockTransactionRepo) ExistsByMessageID(_ context.Context, userID, emailMessageID string) (bool, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	for _, txn := range m.transactions {
		if txn.UserID == userID && txn.EmailMessageID == emailMessageID {
			return true, nil
		}
	}
	return false, nil
}

func (m *mockTransactionRepo) Create(_ context.Context, params domain.CreateTransactionParams) (*domain.Transaction, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	txn := domain.Transaction{
		ID:                    "txn-new",
		UserID:                params.UserID,
		SenderConfigurationID: params.SenderConfigurationID,
		EmailMessageID:        params.EmailMessageID,
		Amount:                params.Amount,
		OriginalCurrency:      params.OriginalCurrency,
		TransactionDate:       params.TransactionDate,
		PaymentMethod:         params.PaymentMethod,
		IsRecurring:           params.IsRecurring,
		TransactionType:       params.TransactionType,
		ConfidenceScore:       params.ConfidenceScore,
		ParsingMethod:         params.ParsingMethod,
		ReviewStatus:          "pending",
		CreatedAt:             time.Now(),
		UpdatedAt:             time.Now(),
	}
	m.transactions = append(m.transactions, txn)
	return &txn, nil
}

func (m *mockTransactionRepo) FindByID(_ context.Context, id string) (*domain.Transaction, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	for i := range m.transactions {
		if m.transactions[i].ID == id {
			txn := m.transactions[i]
			return &txn, nil
		}
	}
	return nil, nil
}

func (m *mockTransactionRepo) List(_ context.Context, userID, cursor string, limit int, filters domain.TransactionFilters) ([]domain.Transaction, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	var results []domain.Transaction
	for _, txn := range m.transactions {
		if txn.UserID != userID {
			continue
		}
		if filters.SenderConfigurationID != "" && txn.SenderConfigurationID != filters.SenderConfigurationID {
			continue
		}
		if filters.Category != "" && (txn.Category == nil || *txn.Category != filters.Category) {
			continue
		}
		if filters.DateFrom != nil && txn.TransactionDate.Before(*filters.DateFrom) {
			continue
		}
		if filters.DateTo != nil && txn.TransactionDate.After(*filters.DateTo) {
			continue
		}
		if filters.MinAmount != nil && txn.Amount < *filters.MinAmount {
			continue
		}
		if filters.MaxAmount != nil && txn.Amount > *filters.MaxAmount {
			continue
		}
		results = append(results, txn)
	}

	sort.Slice(results, func(i, j int) bool {
		if results[i].TransactionDate.Equal(results[j].TransactionDate) {
			return results[i].ID > results[j].ID
		}
		return results[i].TransactionDate.After(results[j].TransactionDate)
	})

	// Apply cursor: filter out items at or after the cursor position
	if cursor != "" {
		cursorTime, cursorID, err := httputil.DecodeCursorFields(cursor)
		if err != nil {
			return nil, err
		}
		var filtered []domain.Transaction
		for _, txn := range results {
			// (transaction_date, id) < (cursorTime, cursorID)
			if txn.TransactionDate.Before(cursorTime) ||
				(txn.TransactionDate.Equal(cursorTime) && txn.ID < cursorID) {
				filtered = append(filtered, txn)
			}
		}
		results = filtered
	}

	if len(results) > limit+1 {
		results = results[:limit+1]
	}
	return results, nil
}

func (m *mockTransactionRepo) seed(txns ...domain.Transaction) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.transactions = append(m.transactions, txns...)
}

// --- Helpers ---

func discardLogger() *slog.Logger {
	return slog.New(slog.DiscardHandler)
}

func setupApp(repo *mockTransactionRepo) *fiber.App {
	svc := service.NewTransactionService(repo, discardLogger())
	h := transactionHandler.NewHandler(svc, discardLogger())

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

func makeTransaction(id, userID, senderID string, amount float64, category string, txnDate time.Time) domain.Transaction {
	cat := category
	desc := "Test transaction"
	return domain.Transaction{
		ID:                    id,
		UserID:                userID,
		SenderConfigurationID: senderID,
		EmailMessageID:        "msg-" + id,
		Amount:                amount,
		OriginalCurrency:      "KES",
		TransactionDate:       txnDate,
		Category:              &cat,
		Description:           &desc,
		PaymentMethod:         "mobile_money",
		IsRecurring:           false,
		TransactionType:       "debit",
		ConfidenceScore:       0.95,
		ParsingMethod:         "template",
		ReviewStatus:          "pending",
		CreatedAt:             time.Now(),
		UpdatedAt:             time.Now(),
	}
}

// --- Tests ---

func TestListTransactions(t *testing.T) {
	repo := newMockRepo()
	now := time.Now()
	repo.seed(
		makeTransaction("txn-1", "user-1", "sc-1", 100, "food", now.Add(-3*time.Hour)),
		makeTransaction("txn-2", "user-1", "sc-1", 200, "transport", now.Add(-2*time.Hour)),
		makeTransaction("txn-3", "user-1", "sc-2", 300, "food", now.Add(-1*time.Hour)),
	)
	app := setupApp(repo)

	resp := doRequest(app, http.MethodGet, "/api/v1/transactions/")
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status = %d, want %d", resp.StatusCode, http.StatusOK)
	}

	body := parseJSON(t, resp)
	txns, ok := body["transactions"].([]any)
	if !ok {
		t.Fatal("response missing 'transactions' array")
	}
	if len(txns) != 3 {
		t.Errorf("len(transactions) = %d, want 3", len(txns))
	}

	pagination := body["pagination"].(map[string]any)
	if pagination["has_more"] != false {
		t.Errorf("has_more = %v, want false", pagination["has_more"])
	}
}

func TestListTransactions_Pagination(t *testing.T) {
	repo := newMockRepo()
	now := time.Now()
	repo.seed(
		makeTransaction("txn-1", "user-1", "sc-1", 100, "food", now.Add(-3*time.Hour)),
		makeTransaction("txn-2", "user-1", "sc-1", 200, "transport", now.Add(-2*time.Hour)),
		makeTransaction("txn-3", "user-1", "sc-2", 300, "food", now.Add(-1*time.Hour)),
	)
	app := setupApp(repo)

	resp := doRequest(app, http.MethodGet, "/api/v1/transactions/?limit=2")
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status = %d, want %d", resp.StatusCode, http.StatusOK)
	}

	body := parseJSON(t, resp)
	txns := body["transactions"].([]any)
	if len(txns) != 2 {
		t.Errorf("len(transactions) = %d, want 2", len(txns))
	}

	pagination := body["pagination"].(map[string]any)
	if pagination["has_more"] != true {
		t.Errorf("has_more = %v, want true", pagination["has_more"])
	}
	if pagination["cursor"] == "" {
		t.Error("cursor should be non-empty when has_more=true")
	}
}

func TestListTransactions_CursorPage2(t *testing.T) {
	repo := newMockRepo()
	now := time.Now()
	repo.seed(
		makeTransaction("txn-1", "user-1", "sc-1", 100, "food", now.Add(-3*time.Hour)),
		makeTransaction("txn-2", "user-1", "sc-1", 200, "transport", now.Add(-2*time.Hour)),
		makeTransaction("txn-3", "user-1", "sc-2", 300, "food", now.Add(-1*time.Hour)),
	)
	app := setupApp(repo)

	// Page 1
	resp1 := doRequest(app, http.MethodGet, "/api/v1/transactions/?limit=2")
	body1 := parseJSON(t, resp1)
	pagination1 := body1["pagination"].(map[string]any)
	cursor := pagination1["cursor"].(string)

	// Page 2
	resp2 := doRequest(app, http.MethodGet, "/api/v1/transactions/?limit=2&cursor="+cursor)
	if resp2.StatusCode != http.StatusOK {
		t.Fatalf("status = %d, want %d", resp2.StatusCode, http.StatusOK)
	}

	body2 := parseJSON(t, resp2)
	txns := body2["transactions"].([]any)
	if len(txns) != 1 {
		t.Errorf("page 2 len(transactions) = %d, want 1", len(txns))
	}

	pagination2 := body2["pagination"].(map[string]any)
	if pagination2["has_more"] != false {
		t.Errorf("page 2 has_more = %v, want false", pagination2["has_more"])
	}
}

func TestListTransactions_FilterBySender(t *testing.T) {
	repo := newMockRepo()
	now := time.Now()
	repo.seed(
		makeTransaction("txn-1", "user-1", "sc-1", 100, "food", now.Add(-3*time.Hour)),
		makeTransaction("txn-2", "user-1", "sc-2", 200, "food", now.Add(-2*time.Hour)),
		makeTransaction("txn-3", "user-1", "sc-1", 300, "food", now.Add(-1*time.Hour)),
	)
	app := setupApp(repo)

	resp := doRequest(app, http.MethodGet, "/api/v1/transactions/?sender_id=sc-1")
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status = %d, want %d", resp.StatusCode, http.StatusOK)
	}

	body := parseJSON(t, resp)
	txns := body["transactions"].([]any)
	if len(txns) != 2 {
		t.Errorf("len(transactions) = %d, want 2 (only sc-1)", len(txns))
	}
}

func TestListTransactions_FilterByCategory(t *testing.T) {
	repo := newMockRepo()
	now := time.Now()
	repo.seed(
		makeTransaction("txn-1", "user-1", "sc-1", 100, "food", now.Add(-3*time.Hour)),
		makeTransaction("txn-2", "user-1", "sc-1", 200, "transport", now.Add(-2*time.Hour)),
		makeTransaction("txn-3", "user-1", "sc-1", 300, "food", now.Add(-1*time.Hour)),
	)
	app := setupApp(repo)

	resp := doRequest(app, http.MethodGet, "/api/v1/transactions/?category=food")
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status = %d, want %d", resp.StatusCode, http.StatusOK)
	}

	body := parseJSON(t, resp)
	txns := body["transactions"].([]any)
	if len(txns) != 2 {
		t.Errorf("len(transactions) = %d, want 2 (only food)", len(txns))
	}
}

func TestListTransactions_FilterByDateRange(t *testing.T) {
	repo := newMockRepo()
	baseDate := time.Date(2026, 3, 10, 12, 0, 0, 0, time.UTC)
	repo.seed(
		makeTransaction("txn-1", "user-1", "sc-1", 100, "food", baseDate.Add(-48*time.Hour)),
		makeTransaction("txn-2", "user-1", "sc-1", 200, "food", baseDate),
		makeTransaction("txn-3", "user-1", "sc-1", 300, "food", baseDate.Add(48*time.Hour)),
	)
	app := setupApp(repo)

	dateFrom := baseDate.Add(-1 * time.Hour).Format(time.RFC3339)
	dateTo := baseDate.Add(1 * time.Hour).Format(time.RFC3339)
	resp := doRequest(app, http.MethodGet, "/api/v1/transactions/?date_from="+dateFrom+"&date_to="+dateTo)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status = %d, want %d", resp.StatusCode, http.StatusOK)
	}

	body := parseJSON(t, resp)
	txns := body["transactions"].([]any)
	if len(txns) != 1 {
		t.Errorf("len(transactions) = %d, want 1 (only within range)", len(txns))
	}
}

func TestListTransactions_FilterByAmount(t *testing.T) {
	repo := newMockRepo()
	now := time.Now()
	repo.seed(
		makeTransaction("txn-1", "user-1", "sc-1", 50, "food", now.Add(-3*time.Hour)),
		makeTransaction("txn-2", "user-1", "sc-1", 150, "food", now.Add(-2*time.Hour)),
		makeTransaction("txn-3", "user-1", "sc-1", 500, "food", now.Add(-1*time.Hour)),
	)
	app := setupApp(repo)

	resp := doRequest(app, http.MethodGet, "/api/v1/transactions/?min_amount=100&max_amount=200")
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status = %d, want %d", resp.StatusCode, http.StatusOK)
	}

	body := parseJSON(t, resp)
	txns := body["transactions"].([]any)
	if len(txns) != 1 {
		t.Errorf("len(transactions) = %d, want 1 (only 150)", len(txns))
	}
}

func TestGetTransaction(t *testing.T) {
	repo := newMockRepo()
	txnDate := time.Date(2026, 3, 10, 14, 30, 0, 0, time.UTC)
	repo.seed(makeTransaction("txn-1", "user-1", "sc-1", 1234.56, "food", txnDate))
	app := setupApp(repo)

	resp := doRequest(app, http.MethodGet, "/api/v1/transactions/txn-1")
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status = %d, want %d", resp.StatusCode, http.StatusOK)
	}

	body := parseJSON(t, resp)
	if body["id"] != "txn-1" {
		t.Errorf("id = %v, want %q", body["id"], "txn-1")
	}
	if body["amount"] != 1234.56 {
		t.Errorf("amount = %v, want 1234.56", body["amount"])
	}
	if body["original_currency"] != "KES" {
		t.Errorf("original_currency = %v, want %q", body["original_currency"], "KES")
	}
	if body["category"] != "food" {
		t.Errorf("category = %v, want %q", body["category"], "food")
	}
	if body["review_status"] != "pending" {
		t.Errorf("review_status = %v, want %q", body["review_status"], "pending")
	}
}

func TestGetTransaction_NotFound(t *testing.T) {
	app := setupApp(newMockRepo())

	resp := doRequest(app, http.MethodGet, "/api/v1/transactions/nonexistent")
	if resp.StatusCode != http.StatusNotFound {
		t.Fatalf("status = %d, want %d", resp.StatusCode, http.StatusNotFound)
	}
	if err := resp.Body.Close(); err != nil {
		t.Errorf("failed to close response body: %v", err)
	}
}

func TestGetTransaction_WrongUser(t *testing.T) {
	repo := newMockRepo()
	repo.seed(makeTransaction("txn-1", "user-2", "sc-1", 100, "food", time.Now()))
	app := setupApp(repo)

	// Auth middleware sets user to "user-1", but txn belongs to "user-2"
	resp := doRequest(app, http.MethodGet, "/api/v1/transactions/txn-1")
	if resp.StatusCode != http.StatusNotFound {
		t.Fatalf("status = %d, want %d", resp.StatusCode, http.StatusNotFound)
	}
	if err := resp.Body.Close(); err != nil {
		t.Errorf("failed to close response body: %v", err)
	}
}
