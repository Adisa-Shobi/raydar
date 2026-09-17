package transaction_test

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"math"
	"net/http"
	"net/http/httptest"
	"sort"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/shopspring/decimal"

	"github.com/shobi/raydar-backend/internal/domain"
	transactionHandler "github.com/shobi/raydar-backend/internal/handler/transaction"
	"github.com/shobi/raydar-backend/internal/httputil"
	"github.com/shobi/raydar-backend/internal/repository/currency"
	"github.com/shobi/raydar-backend/internal/repository/merchant"
	txnrepo "github.com/shobi/raydar-backend/internal/repository/transaction"
	"github.com/shobi/raydar-backend/internal/repository/user"
	"github.com/shobi/raydar-backend/internal/service"
)

// --- Mock Repository ---

type mockTransactionRepo struct {
	mu             sync.Mutex
	transactions   []domain.Transaction
	manualByClient map[string]*domain.Transaction // keyed by userID+clientEntryID, mimics the partial unique index
}

func newMockRepo() *mockTransactionRepo {
	return &mockTransactionRepo{}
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

// Mirrors the INSERT's COALESCE(NULLIF($n, ”), 'debit').
func txnTypeOrDefault(t string) string {
	if t == "" {
		return "debit"
	}
	return t
}

func (m *mockTransactionRepo) CreateManual(_ context.Context, params domain.CreateManualTransactionParams) (*domain.Transaction, bool, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.manualByClient == nil {
		m.manualByClient = make(map[string]*domain.Transaction)
	}
	key := params.UserID + "|" + params.ClientEntryID.String()
	if existing, ok := m.manualByClient[key]; ok {
		return existing, false, nil
	}

	reviewStatus := "approved"
	category := "Other"
	if params.Category != nil && *params.Category != "" {
		category = *params.Category
	}

	txn := domain.Transaction{
		ID:               "txn-manual-" + strconv.Itoa(len(m.transactions)+1),
		UserID:           params.UserID,
		Amount:           params.Amount,
		OriginalCurrency: params.Currency,
		MerchantName:     params.MerchantName,
		TransactionDate:  params.OccurredAt,
		Category:         category,
		PaymentMethod:    "unknown",
		TransactionType:  txnTypeOrDefault(params.TransactionType),
		ConfidenceScore:  1.0,
		ParsingMethod:    "manual",
		ReviewStatus:     reviewStatus,
		DecimalPlaces:    2,
		CreatedAt:        time.Now(),
		UpdatedAt:        time.Now(),
	}
	m.transactions = append(m.transactions, txn)
	m.manualByClient[key] = &txn
	return &txn, true, nil
}

func (m *mockTransactionRepo) FindByID(_ context.Context, id string) (*domain.Transaction, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	for _, t := range m.transactions {
		if t.ID == id {
			return &t, nil
		}
	}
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

func (m *mockTransactionRepo) List(_ context.Context, userID, cursor string, limit int, filters domain.TransactionFilters, _ txnrepo.ConversionRates) ([]domain.Transaction, error) {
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
		if filters.Category != "" && txn.Category != filters.Category {
			continue
		}
		if filters.DateFrom != nil && txn.TransactionDate.Before(*filters.DateFrom) {
			continue
		}
		if filters.DateTo != nil && txn.TransactionDate.After(*filters.DateTo) {
			continue
		}
		if filters.MinAmount.Valid && txn.Amount.LessThan(filters.MinAmount.Decimal) {
			continue
		}
		if filters.MaxAmount.Valid && txn.Amount.GreaterThan(filters.MaxAmount.Decimal) {
			continue
		}
		if filters.Query != "" {
			q := strings.ToLower(filters.Query)
			merchantMatch := txn.MerchantName != nil && strings.Contains(strings.ToLower(*txn.MerchantName), q)
			descMatch := txn.Description != nil && strings.Contains(strings.ToLower(*txn.Description), q)
			if !merchantMatch && !descMatch {
				continue
			}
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

func (m *mockTransactionRepo) UpdateReview(_ context.Context, id, reviewStatus string, correctedCategory *string, correctedAmount decimal.NullDecimal, correctedMerchant *string) (*domain.Transaction, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	for i := range m.transactions {
		if m.transactions[i].ID == id {
			now := time.Now()
			m.transactions[i].ReviewStatus = reviewStatus
			if correctedCategory != nil {
				m.transactions[i].Category = *correctedCategory
			}
			if correctedAmount.Valid {
				m.transactions[i].Amount = correctedAmount.Decimal
			}
			if correctedMerchant != nil {
				m.transactions[i].MerchantName = correctedMerchant
			}
			m.transactions[i].ReviewedAt = &now
			m.transactions[i].UpdatedAt = now
			txn := m.transactions[i]
			return &txn, nil
		}
	}
	return nil, nil
}

func (m *mockTransactionRepo) ListTransactionReview(_ context.Context, userID, cursor string, limit int) ([]domain.Transaction, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	var results []domain.Transaction
	for _, txn := range m.transactions {
		if txn.UserID != userID {
			continue
		}
		if txn.ReviewStatus != string(domain.ReviewStatusPending) {
			continue
		}
		if txn.ConfidenceScore >= 0.70 {
			continue
		}
		results = append(results, txn)
	}

	sort.Slice(results, func(i, j int) bool {
		if results[i].ConfidenceScore == results[j].ConfidenceScore {
			return results[i].ID < results[j].ID
		}
		return results[i].ConfidenceScore < results[j].ConfidenceScore
	})

	if cursor != "" {
		cursorScore, cursorID, err := httputil.DecodeCursorScoreFields(cursor)
		if err != nil {
			return nil, err
		}
		var filtered []domain.Transaction
		for _, txn := range results {
			if txn.ConfidenceScore > cursorScore ||
				(txn.ConfidenceScore == cursorScore && txn.ID > cursorID) {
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

func (m *mockTransactionRepo) CountTransactionReview(_ context.Context, userID string) (int, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	var count int
	for _, txn := range m.transactions {
		if txn.UserID != userID {
			continue
		}
		if txn.ReviewStatus != string(domain.ReviewStatusPending) {
			continue
		}
		if txn.ConfidenceScore >= 0.70 {
			continue
		}
		count++
	}
	return count, nil
}

func (m *mockTransactionRepo) SumByCurrency(_ context.Context, _ string, _, _ time.Time) (map[string]decimal.Decimal, error) {
	return nil, nil
}

func (m *mockTransactionRepo) SumByCategoryAndCurrency(_ context.Context, _ string, _, _ time.Time) ([]domain.CategoryCurrencySum, error) {
	return nil, nil
}

func (m *mockTransactionRepo) BaselineSpendByDay(_ context.Context, _ string, _ int, _ time.Time) ([]domain.DayCurrencySum, error) {
	return nil, nil
}

func (m *mockTransactionRepo) CurrentMonthSpendByDay(_ context.Context, _ string, _ time.Time) ([]domain.DayCurrencySum, error) {
	return nil, nil
}

func (m *mockTransactionRepo) MonthsWithSpend(_ context.Context, _ string, _ int, _ time.Time) (int, error) {
	return 0, nil
}

func (m *mockTransactionRepo) seed(txns ...domain.Transaction) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.transactions = append(m.transactions, txns...)
}

// --- Mock Merchant Repository ---

type mockMerchantRepo struct {
	mu      sync.Mutex
	lookups []domain.MerchantCategoryLookup
}

func (m *mockMerchantRepo) Upsert(_ context.Context, merchantNameNormalized, category string, subcategory *string, source string) (*domain.MerchantCategoryLookup, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	for i := range m.lookups {
		if m.lookups[i].MerchantNameNormalized == merchantNameNormalized {
			m.lookups[i].Category = category
			m.lookups[i].Subcategory = subcategory
			m.lookups[i].Source = source
			m.lookups[i].CorrectionCount++
			m.lookups[i].UpdatedAt = time.Now()
			l := m.lookups[i]
			return &l, nil
		}
	}
	l := domain.MerchantCategoryLookup{
		ID:                     "ml-" + merchantNameNormalized,
		MerchantNameNormalized: merchantNameNormalized,
		Category:               category,
		Subcategory:            subcategory,
		Source:                 source,
		CorrectionCount:        1,
		Confidence:             0.60,
		CreatedAt:              time.Now(),
		UpdatedAt:              time.Now(),
	}
	m.lookups = append(m.lookups, l)
	return &l, nil
}

var _ merchant.Repository = (*mockMerchantRepo)(nil)

// --- Helpers ---

func discardLogger() *slog.Logger {
	return slog.New(slog.DiscardHandler)
}

func setupApp(repo *mockTransactionRepo) *fiber.App {
	return setupAppWithMerchantRepo(repo, &mockMerchantRepo{})
}

func setupAppWithMerchantRepo(repo *mockTransactionRepo, mRepo merchant.Repository) *fiber.App {
	svc := service.NewTransactionService(repo, mRepo, nil, nil, nil, nil, nil, nil, discardLogger())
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

func doRequestWithBody(app *fiber.App, method, path string, body io.Reader) *http.Response {
	req := httptest.NewRequest(method, path, body)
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
		Amount:                decimal.NewFromFloat(amount),
		OriginalCurrency:      "KES",
		DecimalPlaces:         2,
		TransactionDate:       txnDate,
		Category:              cat,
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
		return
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
	if body["amount"] != "1234.56" {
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

// --- Review Tests ---

func reviewBody(action string, category *string, amount *string, merchant *string) io.Reader {
	m := map[string]any{"action": action}
	if category != nil {
		m["corrected_category"] = *category
	}
	if amount != nil {
		m["corrected_amount"] = *amount
	}
	if merchant != nil {
		m["corrected_merchant"] = *merchant
	}
	b, _ := json.Marshal(m)
	return bytes.NewReader(b)
}

func strPtr(s string) *string { return &s }

func TestReviewTransaction_Approve(t *testing.T) {
	repo := newMockRepo()
	repo.seed(makeTransaction("txn-1", "user-1", "sc-1", 100, "food", time.Now()))
	app := setupApp(repo)

	resp := doRequestWithBody(app, http.MethodPost, "/api/v1/transactions/txn-1/review",
		reviewBody("approve", nil, nil, nil))
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status = %d, want %d", resp.StatusCode, http.StatusOK)
	}

	body := parseJSON(t, resp)
	if body["review_status"] != string(domain.ReviewStatusApproved) {
		t.Errorf("review_status = %v, want %q", body["review_status"], domain.ReviewStatusApproved)
	}
	if body["reviewed_at"] == nil {
		t.Error("reviewed_at should be set")
	}
}

func TestReviewTransaction_Correct(t *testing.T) {
	repo := newMockRepo()
	repo.seed(makeTransaction("txn-1", "user-1", "sc-1", 100, "food", time.Now()))
	app := setupApp(repo)

	resp := doRequestWithBody(app, http.MethodPost, "/api/v1/transactions/txn-1/review",
		reviewBody("correct", strPtr("groceries"), nil, nil))
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status = %d, want %d", resp.StatusCode, http.StatusOK)
	}

	body := parseJSON(t, resp)
	if body["review_status"] != string(domain.ReviewStatusCorrected) {
		t.Errorf("review_status = %v, want %q", body["review_status"], domain.ReviewStatusCorrected)
	}
	if body["category"] != "groceries" {
		t.Errorf("category = %v, want %q", body["category"], "groceries")
	}
}

func TestReviewTransaction_Reject(t *testing.T) {
	repo := newMockRepo()
	repo.seed(makeTransaction("txn-1", "user-1", "sc-1", 100, "food", time.Now()))
	app := setupApp(repo)

	resp := doRequestWithBody(app, http.MethodPost, "/api/v1/transactions/txn-1/review",
		reviewBody("reject", nil, nil, nil))
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status = %d, want %d", resp.StatusCode, http.StatusOK)
	}

	body := parseJSON(t, resp)
	if body["review_status"] != string(domain.ReviewStatusRejected) {
		t.Errorf("review_status = %v, want %q", body["review_status"], domain.ReviewStatusRejected)
	}
}

func TestReviewTransaction_CorrectRequiresCategoryOrAmount(t *testing.T) {
	repo := newMockRepo()
	repo.seed(makeTransaction("txn-1", "user-1", "sc-1", 100, "food", time.Now()))
	app := setupApp(repo)

	resp := doRequestWithBody(app, http.MethodPost, "/api/v1/transactions/txn-1/review",
		reviewBody("correct", nil, nil, nil))
	if resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("status = %d, want %d", resp.StatusCode, http.StatusBadRequest)
	}
	if err := resp.Body.Close(); err != nil {
		t.Errorf("failed to close response body: %v", err)
	}
}

func TestReviewTransaction_InvalidAction(t *testing.T) {
	repo := newMockRepo()
	repo.seed(makeTransaction("txn-1", "user-1", "sc-1", 100, "food", time.Now()))
	app := setupApp(repo)

	resp := doRequestWithBody(app, http.MethodPost, "/api/v1/transactions/txn-1/review",
		reviewBody("delete", nil, nil, nil))
	if resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("status = %d, want %d", resp.StatusCode, http.StatusBadRequest)
	}

	body := parseJSON(t, resp)
	errBody := body["error"].(map[string]any)
	msg := errBody["message"].(string)
	if msg != "delete is not a valid action" {
		t.Errorf("message = %q, want %q", msg, "delete is not a valid action")
	}
}

func TestReviewTransaction_NotFound(t *testing.T) {
	app := setupApp(newMockRepo())

	resp := doRequestWithBody(app, http.MethodPost, "/api/v1/transactions/nonexistent/review",
		reviewBody("approve", nil, nil, nil))
	if resp.StatusCode != http.StatusNotFound {
		t.Fatalf("status = %d, want %d", resp.StatusCode, http.StatusNotFound)
	}
	if err := resp.Body.Close(); err != nil {
		t.Errorf("failed to close response body: %v", err)
	}
}

func TestReviewTransaction_WrongUser(t *testing.T) {
	repo := newMockRepo()
	repo.seed(makeTransaction("txn-1", "user-2", "sc-1", 100, "food", time.Now()))
	app := setupApp(repo)

	resp := doRequestWithBody(app, http.MethodPost, "/api/v1/transactions/txn-1/review",
		reviewBody("approve", nil, nil, nil))
	if resp.StatusCode != http.StatusNotFound {
		t.Fatalf("status = %d, want %d", resp.StatusCode, http.StatusNotFound)
	}
	if err := resp.Body.Close(); err != nil {
		t.Errorf("failed to close response body: %v", err)
	}
}

// --- Transaction Review Tests ---

func makeTransactionReviewItem(id, userID string, score float64) domain.Transaction {
	txn := makeTransaction(id, userID, "sc-1", 100, "food", time.Now())
	txn.ConfidenceScore = score
	txn.ReviewStatus = string(domain.ReviewStatusPending)
	return txn
}

func TestListTransactionReview(t *testing.T) {
	repo := newMockRepo()
	repo.seed(
		makeTransactionReviewItem("txn-1", "user-1", 0.30),
		makeTransactionReviewItem("txn-2", "user-1", 0.50),
		makeTransactionReviewItem("txn-3", "user-1", 0.90), // above threshold — excluded
	)
	app := setupApp(repo)

	resp := doRequest(app, http.MethodGet, "/api/v1/transactions/transaction-review")
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status = %d, want %d", resp.StatusCode, http.StatusOK)
	}

	body := parseJSON(t, resp)
	txns := body["transactions"].([]any)
	if len(txns) != 2 {
		t.Fatalf("len(transactions) = %d, want 2", len(txns))
	}

	// Should be sorted by confidence ASC
	first := txns[0].(map[string]any)
	second := txns[1].(map[string]any)
	if first["id"] != "txn-1" {
		t.Errorf("first id = %v, want txn-1 (lowest score)", first["id"])
	}
	if second["id"] != "txn-2" {
		t.Errorf("second id = %v, want txn-2", second["id"])
	}
}

func TestListTransactionReview_Pagination(t *testing.T) {
	repo := newMockRepo()
	repo.seed(
		makeTransactionReviewItem("txn-1", "user-1", 0.20),
		makeTransactionReviewItem("txn-2", "user-1", 0.40),
		makeTransactionReviewItem("txn-3", "user-1", 0.60),
	)
	app := setupApp(repo)

	// Page 1
	resp1 := doRequest(app, http.MethodGet, "/api/v1/transactions/transaction-review?limit=2")
	body1 := parseJSON(t, resp1)
	txns1 := body1["transactions"].([]any)
	if len(txns1) != 2 {
		t.Fatalf("page 1 len = %d, want 2", len(txns1))
	}
	pagination1 := body1["pagination"].(map[string]any)
	if pagination1["has_more"] != true {
		t.Fatalf("page 1 has_more = %v, want true", pagination1["has_more"])
	}
	cursor := pagination1["cursor"].(string)

	// Page 2
	resp2 := doRequest(app, http.MethodGet, "/api/v1/transactions/transaction-review?limit=2&cursor="+cursor)
	if resp2.StatusCode != http.StatusOK {
		t.Fatalf("status = %d, want %d", resp2.StatusCode, http.StatusOK)
	}
	body2 := parseJSON(t, resp2)
	txns2 := body2["transactions"].([]any)
	if len(txns2) != 1 {
		t.Errorf("page 2 len = %d, want 1", len(txns2))
	}
	pagination2 := body2["pagination"].(map[string]any)
	if pagination2["has_more"] != false {
		t.Errorf("page 2 has_more = %v, want false", pagination2["has_more"])
	}
}

func TestListTransactionReview_Empty(t *testing.T) {
	app := setupApp(newMockRepo())

	resp := doRequest(app, http.MethodGet, "/api/v1/transactions/transaction-review")
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status = %d, want %d", resp.StatusCode, http.StatusOK)
	}

	body := parseJSON(t, resp)
	txns := body["transactions"].([]any)
	if len(txns) != 0 {
		t.Errorf("len(transactions) = %d, want 0", len(txns))
	}
}

func TestReviewTransaction_MerchantLookupUpsert(t *testing.T) {
	repo := newMockRepo()
	merchantName := "SPOTIFY"
	txn := makeTransaction("txn-1", "user-1", "sc-1", 100, "food", time.Now())
	txn.MerchantName = &merchantName
	repo.seed(txn)

	mRepo := &mockMerchantRepo{}
	app := setupAppWithMerchantRepo(repo, mRepo)

	// First correction
	resp := doRequestWithBody(app, http.MethodPost, "/api/v1/transactions/txn-1/review",
		reviewBody("correct", strPtr("entertainment"), nil, nil))
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status = %d, want %d", resp.StatusCode, http.StatusOK)
	}
	if err := resp.Body.Close(); err != nil {
		t.Errorf("failed to close response body: %v", err)
	}

	mRepo.mu.Lock()
	defer mRepo.mu.Unlock()
	if len(mRepo.lookups) != 1 {
		t.Fatalf("lookups = %d, want 1", len(mRepo.lookups))
	}
	if mRepo.lookups[0].MerchantNameNormalized != "spotify" {
		t.Errorf("merchant = %q, want %q", mRepo.lookups[0].MerchantNameNormalized, "spotify")
	}
	if mRepo.lookups[0].Category != "entertainment" {
		t.Errorf("category = %q, want %q", mRepo.lookups[0].Category, "entertainment")
	}
}

func TestReviewTransaction_CorrectedMerchantOverride(t *testing.T) {
	repo := newMockRepo()
	rawMerchant := "Web Pur @ -SPOTIFY/LYDIJL1750511620 LAN"
	txn := makeTransaction("txn-1", "user-1", "sc-1", 100, "food", time.Now())
	txn.MerchantName = &rawMerchant
	repo.seed(txn)

	mRepo := &mockMerchantRepo{}
	app := setupAppWithMerchantRepo(repo, mRepo)

	resp := doRequestWithBody(app, http.MethodPost, "/api/v1/transactions/txn-1/review",
		reviewBody("correct", strPtr("entertainment"), nil, strPtr("spotify")))
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status = %d, want %d", resp.StatusCode, http.StatusOK)
	}
	if err := resp.Body.Close(); err != nil {
		t.Errorf("failed to close response body: %v", err)
	}

	mRepo.mu.Lock()
	defer mRepo.mu.Unlock()
	if len(mRepo.lookups) != 1 {
		t.Fatalf("lookups = %d, want 1", len(mRepo.lookups))
	}
	// Should use corrected_merchant, not the parsed merchant_name
	if mRepo.lookups[0].MerchantNameNormalized != "spotify" {
		t.Errorf("merchant = %q, want %q", mRepo.lookups[0].MerchantNameNormalized, "spotify")
	}
}

// --- Currency Conversion Mocks ---

// mockUserRepo implements user.Repository with a configurable GetSettings return.
type mockUserRepo struct {
	settings *domain.UserSettings
}

func (m *mockUserRepo) FindByEmail(_ context.Context, _ string) (*user.User, error) {
	return nil, nil
}
func (m *mockUserRepo) FindByID(_ context.Context, _ string) (*user.User, error) {
	return nil, nil
}
func (m *mockUserRepo) Insert(_ context.Context, _, _, _ string) (string, error) {
	return "", nil
}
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

// mockExchangeRateProvider returns configurable rates from FetchAllRates.
type mockExchangeRateProvider struct {
	rates []domain.ExchangeRate
	err   *domain.ProviderError
}

func (m *mockExchangeRateProvider) Name() string { return "mock" }
func (m *mockExchangeRateProvider) GetCurrentRate(_ context.Context, _, _ string) (*domain.ExchangeRate, *domain.ProviderError) {
	return nil, nil
}
func (m *mockExchangeRateProvider) GetBatchRates(_ context.Context, _ [][2]string) ([]domain.ExchangeRate, *domain.ProviderError) {
	return nil, nil
}
func (m *mockExchangeRateProvider) FetchAllRates(_ context.Context) ([]domain.ExchangeRate, *domain.ProviderError) {
	if m.err != nil {
		return nil, m.err
	}
	return m.rates, nil
}

// mockRateCache is an in-memory RateCache.
type mockRateCache struct {
	mu    sync.Mutex
	rates map[string]*domain.ExchangeRate
}

func newMockRateCache() *mockRateCache {
	return &mockRateCache{rates: map[string]*domain.ExchangeRate{}}
}

func (m *mockRateCache) Get(_ context.Context, from, to string) (*domain.ExchangeRate, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	key := from + ":" + to
	return m.rates[key], nil
}

func (m *mockRateCache) SetBatch(_ context.Context, rates []domain.ExchangeRate, _ time.Duration) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	for _, r := range rates {
		r := r
		key := r.From + ":" + r.To
		m.rates[key] = &r
	}
	return nil
}

func (m *mockRateCache) seed(rates ...domain.ExchangeRate) {
	m.mu.Lock()
	defer m.mu.Unlock()
	for _, r := range rates {
		r := r
		key := r.From + ":" + r.To
		m.rates[key] = &r
	}
}

var _ service.RateCache = (*mockRateCache)(nil)

func setupAppWithConversion(repo *mockTransactionRepo, uRepo *mockUserRepo, cache *mockRateCache, erProv *mockExchangeRateProvider) *fiber.App {
	usSvc := service.NewUserSettingsService(uRepo, discardLogger())
	erSvc := service.NewExchangeRateService(erProv, cache, 10*time.Minute, discardLogger())
	txnSvc := service.NewTransactionService(repo, &mockMerchantRepo{}, nil, erSvc, usSvc, nil, nil, nil, discardLogger())
	h := transactionHandler.NewHandler(txnSvc, discardLogger())

	app := fiber.New()
	fakeAuth := func(c *fiber.Ctx) error {
		c.Locals("user", &domain.AuthUser{ID: "user-1", Email: "test@example.com"})
		return c.Next()
	}
	h.RegisterRoutes(app.Group("/api/v1"), fakeAuth)
	return app
}

// mockCurrencyRepo is an in-memory currency.Repository keyed by currency code.
type mockCurrencyRepo struct {
	currencies map[string]domain.Currency
}

func (m *mockCurrencyRepo) List(_ context.Context) ([]domain.Currency, error) {
	out := make([]domain.Currency, 0, len(m.currencies))
	for _, c := range m.currencies {
		out = append(out, c)
	}
	return out, nil
}

func (m *mockCurrencyRepo) FindByCode(_ context.Context, code string) (*domain.Currency, error) {
	c, ok := m.currencies[code]
	if !ok {
		return nil, nil
	}
	return &c, nil
}

var _ currency.Repository = (*mockCurrencyRepo)(nil)

// setupAppWithCurrencies is setupAppWithConversion plus a currency repo, for
// tests that need per-currency decimal places (e.g. JPY=0 vs USD=2) rather
// than the fallback 2-decimal-places default.
func setupAppWithCurrencies(repo *mockTransactionRepo, uRepo *mockUserRepo, cache *mockRateCache, erProv *mockExchangeRateProvider, curRepo *mockCurrencyRepo) *fiber.App {
	usSvc := service.NewUserSettingsService(uRepo, discardLogger())
	erSvc := service.NewExchangeRateService(erProv, cache, 10*time.Minute, discardLogger())
	txnSvc := service.NewTransactionService(repo, &mockMerchantRepo{}, curRepo, erSvc, usSvc, nil, nil, nil, discardLogger())
	h := transactionHandler.NewHandler(txnSvc, discardLogger())

	app := fiber.New()
	fakeAuth := func(c *fiber.Ctx) error {
		c.Locals("user", &domain.AuthUser{ID: "user-1", Email: "test@example.com"})
		return c.Next()
	}
	h.RegisterRoutes(app.Group("/api/v1"), fakeAuth)
	return app
}

// makeTransactionCurrency is makeTransaction with an overridable currency,
// for conversion tests that need something other than the hardcoded KES.
func makeTransactionCurrency(id, userID, senderID string, amount float64, curr, category string, txnDate time.Time) domain.Transaction {
	txn := makeTransaction(id, userID, senderID, amount, category, txnDate)
	txn.OriginalCurrency = curr
	return txn
}

func almostEqual(a, b, tolerance float64) bool {
	return math.Abs(a-b) < tolerance
}

func parseAmountStr(t *testing.T, s any) float64 {
	t.Helper()
	f, err := strconv.ParseFloat(s.(string), 64)
	if err != nil {
		t.Fatalf("failed to parse amount %v: %v", s, err)
	}
	return f
}

// --- Conversion Tests ---

func TestListTransactions_WithConversion(t *testing.T) {
	repo := newMockRepo()
	now := time.Now()
	repo.seed(
		makeTransaction("txn-1", "user-1", "sc-1", 1000, "food", now.Add(-1*time.Hour)),
		makeTransaction("txn-2", "user-1", "sc-1", 2000, "transport", now),
	)

	cache := newMockRateCache()
	cache.seed(domain.ExchangeRate{From: "USD", To: "KES", Rate: 130.0})

	uRepo := &mockUserRepo{settings: &domain.UserSettings{BaseCurrency: "USD"}}
	erProv := &mockExchangeRateProvider{}
	app := setupAppWithConversion(repo, uRepo, cache, erProv)

	resp := doRequest(app, http.MethodGet, "/api/v1/transactions/")
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status = %d, want %d", resp.StatusCode, http.StatusOK)
	}

	body := parseJSON(t, resp)
	txns := body["transactions"].([]any)
	if len(txns) != 2 {
		t.Fatalf("len(transactions) = %d, want 2", len(txns))
	}

	// KES→USD: rate = 1/130 ≈ 0.007692, so 2000 KES ≈ 15.38 USD
	first := txns[0].(map[string]any) // txn-2 (newest first)
	if first["converted_currency"] != "USD" {
		t.Errorf("converted_currency = %v, want USD", first["converted_currency"])
	}
	convertedAmt := parseAmountStr(t, first["converted_amount"])
	expectedAmt := 2000.0 / 130.0
	if !almostEqual(convertedAmt, expectedAmt, 0.01) {
		t.Errorf("converted_amount = %f, want ~%f", convertedAmt, expectedAmt)
	}
	exchangeRate := first["exchange_rate"].(float64)
	expectedRate := 1.0 / 130.0
	if !almostEqual(exchangeRate, expectedRate, 0.0001) {
		t.Errorf("exchange_rate = %f, want ~%f", exchangeRate, expectedRate)
	}
	// currencyRepo is nil in this test setup, so lookupCurrencyMeta falls back
	// to the code itself as the symbol.
	if first["converted_symbol"] != "USD" {
		t.Errorf("converted_symbol = %v, want USD", first["converted_symbol"])
	}
	if first["converted_decimal_places"] != 2.0 {
		t.Errorf("converted_decimal_places = %v, want 2", first["converted_decimal_places"])
	}
}

func TestGetTransaction_WithConversion(t *testing.T) {
	repo := newMockRepo()
	repo.seed(makeTransaction("txn-1", "user-1", "sc-1", 5000, "food", time.Now()))

	cache := newMockRateCache()
	cache.seed(domain.ExchangeRate{From: "USD", To: "KES", Rate: 130.0})

	uRepo := &mockUserRepo{settings: &domain.UserSettings{BaseCurrency: "USD"}}
	erProv := &mockExchangeRateProvider{}
	app := setupAppWithConversion(repo, uRepo, cache, erProv)

	resp := doRequest(app, http.MethodGet, "/api/v1/transactions/txn-1")
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status = %d, want %d", resp.StatusCode, http.StatusOK)
	}

	body := parseJSON(t, resp)
	if body["converted_currency"] != "USD" {
		t.Errorf("converted_currency = %v, want USD", body["converted_currency"])
	}
	convertedAmt := parseAmountStr(t, body["converted_amount"])
	expectedAmt := 5000.0 / 130.0
	if !almostEqual(convertedAmt, expectedAmt, 0.01) {
		t.Errorf("converted_amount = %f, want ~%f", convertedAmt, expectedAmt)
	}
	exchangeRate := body["exchange_rate"].(float64)
	expectedRate := 1.0 / 130.0
	if !almostEqual(exchangeRate, expectedRate, 0.0001) {
		t.Errorf("exchange_rate = %f, want ~%f", exchangeRate, expectedRate)
	}
}

func TestListTransactionReview_WithConversion(t *testing.T) {
	repo := newMockRepo()
	repo.seed(
		makeTransactionReviewItem("txn-1", "user-1", 0.30),
		makeTransactionReviewItem("txn-2", "user-1", 0.50),
	)

	cache := newMockRateCache()
	cache.seed(domain.ExchangeRate{From: "USD", To: "KES", Rate: 130.0})

	uRepo := &mockUserRepo{settings: &domain.UserSettings{BaseCurrency: "USD"}}
	erProv := &mockExchangeRateProvider{}
	app := setupAppWithConversion(repo, uRepo, cache, erProv)

	resp := doRequest(app, http.MethodGet, "/api/v1/transactions/transaction-review")
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status = %d, want %d", resp.StatusCode, http.StatusOK)
	}

	body := parseJSON(t, resp)
	txns := body["transactions"].([]any)
	if len(txns) != 2 {
		t.Fatalf("len(transactions) = %d, want 2", len(txns))
	}

	first := txns[0].(map[string]any)
	if first["converted_currency"] != "USD" {
		t.Errorf("converted_currency = %v, want USD", first["converted_currency"])
	}
	if _, ok := first["converted_amount"]; !ok {
		t.Error("converted_amount should be present")
	}
	if _, ok := first["exchange_rate"]; !ok {
		t.Error("exchange_rate should be present")
	}
}

func TestListTransactions_ConversionRateUnavailable(t *testing.T) {
	repo := newMockRepo()
	now := time.Now()
	repo.seed(makeTransaction("txn-1", "user-1", "sc-1", 1000, "food", now))

	cache := newMockRateCache() // empty — no cached rates
	uRepo := &mockUserRepo{settings: &domain.UserSettings{BaseCurrency: "USD"}}
	erProv := &mockExchangeRateProvider{
		err: &domain.ProviderError{Kind: domain.ErrInternal, Message: "unavailable"},
	}
	app := setupAppWithConversion(repo, uRepo, cache, erProv)

	resp := doRequest(app, http.MethodGet, "/api/v1/transactions/")
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status = %d, want %d", resp.StatusCode, http.StatusOK)
	}

	body := parseJSON(t, resp)
	txns := body["transactions"].([]any)
	if len(txns) != 1 {
		t.Fatalf("len(transactions) = %d, want 1", len(txns))
	}

	first := txns[0].(map[string]any)
	// Original fields must still be present
	if first["amount"] != "1000.00" {
		t.Errorf("amount = %v, want 1000.00", first["amount"])
	}
	// Conversion fields should be absent (omitempty)
	if _, ok := first["converted_amount"]; ok {
		t.Errorf("converted_amount should be absent when rate unavailable, got %v", first["converted_amount"])
	}
	if _, ok := first["converted_symbol"]; ok {
		t.Errorf("converted_symbol should be absent when rate unavailable, got %v", first["converted_symbol"])
	}
	if _, ok := first["converted_decimal_places"]; ok {
		t.Errorf("converted_decimal_places should be absent when rate unavailable, got %v", first["converted_decimal_places"])
	}
}

func TestListTransactions_SameCurrency(t *testing.T) {
	repo := newMockRepo()
	now := time.Now()
	repo.seed(makeTransaction("txn-1", "user-1", "sc-1", 500, "food", now))

	cache := newMockRateCache()
	uRepo := &mockUserRepo{settings: &domain.UserSettings{BaseCurrency: "KES"}} // same as OriginalCurrency
	erProv := &mockExchangeRateProvider{}
	app := setupAppWithConversion(repo, uRepo, cache, erProv)

	resp := doRequest(app, http.MethodGet, "/api/v1/transactions/")
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status = %d, want %d", resp.StatusCode, http.StatusOK)
	}

	body := parseJSON(t, resp)
	txns := body["transactions"].([]any)
	if len(txns) != 1 {
		t.Fatalf("len(transactions) = %d, want 1", len(txns))
	}

	first := txns[0].(map[string]any)
	if first["converted_amount"] != "500.00" {
		t.Errorf("converted_amount = %v, want 500.00 (same currency)", first["converted_amount"])
	}
	if first["converted_currency"] != "KES" {
		t.Errorf("converted_currency = %v, want KES", first["converted_currency"])
	}
	if first["exchange_rate"] != 1.0 {
		t.Errorf("exchange_rate = %v, want 1.0", first["exchange_rate"])
	}
	if first["converted_symbol"] != "KES" {
		t.Errorf("converted_symbol = %v, want KES", first["converted_symbol"])
	}
	if first["converted_decimal_places"] != 2.0 {
		t.Errorf("converted_decimal_places = %v, want 2", first["converted_decimal_places"])
	}
}

// --- Search Tests ---

func makeSearchableTransaction(id, userID, merchantName, description, category string, amount float64, txnDate time.Time) domain.Transaction {
	txn := makeTransaction(id, userID, "sc-1", amount, category, txnDate)
	txn.MerchantName = &merchantName
	txn.Description = &description
	return txn
}

func TestSearchTransactions_BasicQuery(t *testing.T) {
	repo := newMockRepo()
	now := time.Now()
	repo.seed(
		makeSearchableTransaction("txn-1", "user-1", "Starbucks", "Coffee purchase", "food", 500, now.Add(-3*time.Hour)),
		makeSearchableTransaction("txn-2", "user-1", "Uber", "Ride to airport", "transport", 1200, now.Add(-2*time.Hour)),
		makeSearchableTransaction("txn-3", "user-1", "Amazon", "Starbucks mug from store", "shopping", 800, now.Add(-1*time.Hour)),
	)
	app := setupApp(repo)

	resp := doRequest(app, http.MethodGet, "/api/v1/transactions/search?q=starbucks")
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status = %d, want %d", resp.StatusCode, http.StatusOK)
	}

	body := parseJSON(t, resp)
	txns := body["transactions"].([]any)
	if len(txns) != 2 {
		t.Errorf("len(transactions) = %d, want 2 (merchant match + description match)", len(txns))
	}
}

func TestSearchTransactions_RequiresQueryParam(t *testing.T) {
	app := setupApp(newMockRepo())

	resp := doRequest(app, http.MethodGet, "/api/v1/transactions/search")
	if resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("status = %d, want %d", resp.StatusCode, http.StatusBadRequest)
	}

	body := parseJSON(t, resp)
	errBody := body["error"].(map[string]any)
	if errBody["message"] != "q query parameter is required" {
		t.Errorf("message = %v, want %q", errBody["message"], "q query parameter is required")
	}
}

func TestSearchTransactions_EmptyQueryParam(t *testing.T) {
	app := setupApp(newMockRepo())

	resp := doRequest(app, http.MethodGet, "/api/v1/transactions/search?q=")
	if resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("status = %d, want %d", resp.StatusCode, http.StatusBadRequest)
	}

	body := parseJSON(t, resp)
	errBody := body["error"].(map[string]any)
	if errBody["message"] != "q query parameter is required" {
		t.Errorf("message = %v, want %q", errBody["message"], "q query parameter is required")
	}
}

func TestSearchTransactions_WithFilters(t *testing.T) {
	repo := newMockRepo()
	now := time.Now()
	repo.seed(
		makeSearchableTransaction("txn-1", "user-1", "Starbucks", "Coffee purchase", "food", 500, now.Add(-3*time.Hour)),
		makeSearchableTransaction("txn-2", "user-1", "Starbucks Reserve", "Premium coffee", "drinks", 1200, now.Add(-2*time.Hour)),
		makeSearchableTransaction("txn-3", "user-1", "Uber", "Ride to airport", "transport", 800, now.Add(-1*time.Hour)),
	)
	app := setupApp(repo)

	resp := doRequest(app, http.MethodGet, "/api/v1/transactions/search?q=starbucks&category=food")
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status = %d, want %d", resp.StatusCode, http.StatusOK)
	}

	body := parseJSON(t, resp)
	txns := body["transactions"].([]any)
	if len(txns) != 1 {
		t.Errorf("len(transactions) = %d, want 1 (starbucks + food only)", len(txns))
	}
	first := txns[0].(map[string]any)
	if first["id"] != "txn-1" {
		t.Errorf("id = %v, want txn-1", first["id"])
	}
}

func TestSearchTransactions_Pagination(t *testing.T) {
	repo := newMockRepo()
	now := time.Now()
	repo.seed(
		makeSearchableTransaction("txn-1", "user-1", "Starbucks Downtown", "Coffee", "food", 300, now.Add(-3*time.Hour)),
		makeSearchableTransaction("txn-2", "user-1", "Starbucks Mall", "Latte", "food", 400, now.Add(-2*time.Hour)),
		makeSearchableTransaction("txn-3", "user-1", "Starbucks Airport", "Espresso", "food", 500, now.Add(-1*time.Hour)),
	)
	app := setupApp(repo)

	// Page 1
	resp1 := doRequest(app, http.MethodGet, "/api/v1/transactions/search?q=starbucks&limit=2")
	body1 := parseJSON(t, resp1)
	txns1 := body1["transactions"].([]any)
	if len(txns1) != 2 {
		t.Fatalf("page 1 len = %d, want 2", len(txns1))
	}
	pagination1 := body1["pagination"].(map[string]any)
	if pagination1["has_more"] != true {
		t.Fatalf("page 1 has_more = %v, want true", pagination1["has_more"])
	}
	cursor := pagination1["cursor"].(string)

	// Page 2
	resp2 := doRequest(app, http.MethodGet, "/api/v1/transactions/search?q=starbucks&limit=2&cursor="+cursor)
	if resp2.StatusCode != http.StatusOK {
		t.Fatalf("status = %d, want %d", resp2.StatusCode, http.StatusOK)
	}
	body2 := parseJSON(t, resp2)
	txns2 := body2["transactions"].([]any)
	if len(txns2) != 1 {
		t.Errorf("page 2 len = %d, want 1", len(txns2))
	}
	pagination2 := body2["pagination"].(map[string]any)
	if pagination2["has_more"] != false {
		t.Errorf("page 2 has_more = %v, want false", pagination2["has_more"])
	}
}

func TestSearchTransactions_CaseInsensitive(t *testing.T) {
	repo := newMockRepo()
	now := time.Now()
	repo.seed(
		makeSearchableTransaction("txn-1", "user-1", "STARBUCKS", "COFFEE PURCHASE", "food", 500, now),
	)
	app := setupApp(repo)

	resp := doRequest(app, http.MethodGet, "/api/v1/transactions/search?q=starbucks")
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status = %d, want %d", resp.StatusCode, http.StatusOK)
	}

	body := parseJSON(t, resp)
	txns := body["transactions"].([]any)
	if len(txns) != 1 {
		t.Errorf("len(transactions) = %d, want 1 (case-insensitive match)", len(txns))
	}
}

func TestSearchTransactions_SpecialCharacters(t *testing.T) {
	repo := newMockRepo()
	now := time.Now()
	repo.seed(
		makeSearchableTransaction("txn-1", "user-1", "100% Fresh Juice", "Organic juice", "food", 500, now.Add(-4*time.Hour)),
		makeSearchableTransaction("txn-2", "user-1", "1000 Fresh Juice", "Bulk juice order", "food", 5000, now.Add(-3*time.Hour)),
		makeSearchableTransaction("txn-3", "user-1", "Juice_Bar", "Smoothie bar", "food", 300, now.Add(-2*time.Hour)),
		makeSearchableTransaction("txn-4", "user-1", "JuiceXBar", "Another bar", "food", 400, now.Add(-1*time.Hour)),
	)
	app := setupApp(repo)

	// % in query should be treated literally, matching only "100% Fresh Juice"
	resp := doRequest(app, http.MethodGet, "/api/v1/transactions/search?q=100%25")
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status = %d, want %d", resp.StatusCode, http.StatusOK)
	}
	body := parseJSON(t, resp)
	txns := body["transactions"].([]any)
	if len(txns) != 1 {
		t.Errorf("search '100%%': len(transactions) = %d, want 1", len(txns))
	}
	if len(txns) == 1 {
		first := txns[0].(map[string]any)
		if first["id"] != "txn-1" {
			t.Errorf("search '100%%': id = %v, want txn-1", first["id"])
		}
	}

	// _ in query should be treated literally, matching only "Juice_Bar"
	resp2 := doRequest(app, http.MethodGet, "/api/v1/transactions/search?q=_Bar")
	if resp2.StatusCode != http.StatusOK {
		t.Fatalf("status = %d, want %d", resp2.StatusCode, http.StatusOK)
	}
	body2 := parseJSON(t, resp2)
	txns2 := body2["transactions"].([]any)
	if len(txns2) != 1 {
		t.Errorf("search '_Bar': len(transactions) = %d, want 1", len(txns2))
	}
	if len(txns2) == 1 {
		first := txns2[0].(map[string]any)
		if first["id"] != "txn-3" {
			t.Errorf("search '_Bar': id = %v, want txn-3", first["id"])
		}
	}
}

func TestSearchTransactions_NoResults(t *testing.T) {
	repo := newMockRepo()
	now := time.Now()
	repo.seed(
		makeSearchableTransaction("txn-1", "user-1", "Starbucks", "Coffee", "food", 500, now),
	)
	app := setupApp(repo)

	resp := doRequest(app, http.MethodGet, "/api/v1/transactions/search?q=nonexistent")
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status = %d, want %d", resp.StatusCode, http.StatusOK)
	}

	body := parseJSON(t, resp)
	txns := body["transactions"].([]any)
	if len(txns) != 0 {
		t.Errorf("len(transactions) = %d, want 0", len(txns))
	}
}

// --- Decimal Places Regression Tests ---

func TestGetTransaction_NoBaseCurrency_PreservesOriginalPrecision(t *testing.T) {
	repo := newMockRepo()
	repo.seed(makeTransactionCurrency("txn-1", "user-1", "sc-1", 12.34, "KES", "food", time.Now()))

	uRepo := &mockUserRepo{settings: &domain.UserSettings{BaseCurrency: ""}}
	cache := newMockRateCache()
	erProv := &mockExchangeRateProvider{}
	curRepo := &mockCurrencyRepo{currencies: map[string]domain.Currency{
		"KES": {Code: "KES", Symbol: "KSh", DecimalPlaces: 2},
	}}
	app := setupAppWithCurrencies(repo, uRepo, cache, erProv, curRepo)

	resp := doRequest(app, http.MethodGet, "/api/v1/transactions/txn-1")
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status = %d, want %d", resp.StatusCode, http.StatusOK)
	}

	body := parseJSON(t, resp)
	if body["amount"] != "12.34" {
		t.Errorf("amount = %v, want 12.34 (no base currency configured must not zero out decimal places)", body["amount"])
	}
}

func TestGetTransaction_ConvertedAmount_UsesTargetCurrencyPrecision(t *testing.T) {
	repo := newMockRepo()
	repo.seed(makeTransactionCurrency("txn-1", "user-1", "sc-1", 15000, "JPY", "food", time.Now()))

	cache := newMockRateCache()
	cache.seed(domain.ExchangeRate{From: "USD", To: "JPY", Rate: 150.0})

	uRepo := &mockUserRepo{settings: &domain.UserSettings{BaseCurrency: "USD"}}
	erProv := &mockExchangeRateProvider{}
	curRepo := &mockCurrencyRepo{currencies: map[string]domain.Currency{
		"JPY": {Code: "JPY", Symbol: "¥", DecimalPlaces: 0},
		"USD": {Code: "USD", Symbol: "$", DecimalPlaces: 2},
	}}
	app := setupAppWithCurrencies(repo, uRepo, cache, erProv, curRepo)

	resp := doRequest(app, http.MethodGet, "/api/v1/transactions/txn-1")
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status = %d, want %d", resp.StatusCode, http.StatusOK)
	}

	body := parseJSON(t, resp)
	// Original amount is JPY (0 decimal places) and must not borrow USD's precision.
	if body["amount"] != "15000" {
		t.Errorf("amount = %v, want 15000 (JPY has 0 decimal places, must not use base currency's precision)", body["amount"])
	}
	// Converted amount is USD (2 decimal places): 15000 JPY / 150 = 100.00 USD.
	if body["converted_amount"] != "100.00" {
		t.Errorf("converted_amount = %v, want 100.00", body["converted_amount"])
	}
}

func manualTxnBody(clientEntryID, merchant string) io.Reader {
	return manualTxnBodyOfType(clientEntryID, merchant, "")
}

// txnType empty omits the field, which is what the iOS Shortcut posts.
func manualTxnBodyOfType(clientEntryID, merchant, txnType string) io.Reader {
	m := map[string]any{
		"amount":          "42.50",
		"currency":        "KES",
		"client_entry_id": clientEntryID,
		"occurred_at":     time.Now().Format(time.RFC3339),
	}
	if merchant != "" {
		m["merchant"] = merchant
	}
	if txnType != "" {
		m["transaction_type"] = txnType
	}
	b, _ := json.Marshal(m)
	return bytes.NewReader(b)
}

// Money in is logged by hand too, and must not be counted as a spend. The
// aggregates key off transaction_type, so this is the field that decides it.
func TestCreateManualTransaction_Credit(t *testing.T) {
	app := setupApp(newMockRepo())

	resp := doRequestWithBody(app, http.MethodPost, "/api/v1/transactions",
		manualTxnBodyOfType("22222222-2222-2222-2222-222222222222", "Refund", "credit"))
	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("status = %d, want %d", resp.StatusCode, http.StatusCreated)
	}
	if got := parseJSON(t, resp)["transaction_type"]; got != "credit" {
		t.Errorf("transaction_type = %v, want credit", got)
	}
}

// The iOS Shortcut posts no type at all.
func TestCreateManualTransaction_OmittedType_DefaultsToDebit(t *testing.T) {
	app := setupApp(newMockRepo())

	resp := doRequestWithBody(app, http.MethodPost, "/api/v1/transactions",
		manualTxnBody("33333333-3333-3333-3333-333333333333", ""))
	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("status = %d, want %d", resp.StatusCode, http.StatusCreated)
	}
	if got := parseJSON(t, resp)["transaction_type"]; got != "debit" {
		t.Errorf("transaction_type = %v, want debit", got)
	}
}

// 'reversal' is a real column value but a parser-derived one — accepting it
// here would let a client file a negative spend by hand.
func TestCreateManualTransaction_UnsupportedType_Rejected(t *testing.T) {
	app := setupApp(newMockRepo())

	for _, txnType := range []string{"reversal", "nonsense"} {
		resp := doRequestWithBody(app, http.MethodPost, "/api/v1/transactions",
			manualTxnBodyOfType("44444444-4444-4444-4444-444444444444", "", txnType))
		if resp.StatusCode != http.StatusBadRequest {
			t.Errorf("%s: status = %d, want %d", txnType, resp.StatusCode, http.StatusBadRequest)
		}
	}
}

// A hand-entered spend is certain by definition, merchant or not, so it is
// approved on arrival and never reaches the review queue.
func TestCreateManualTransaction_NoMerchant_ApprovedAndNotInReviewQueue(t *testing.T) {
	repo := newMockRepo()
	app := setupApp(repo)

	resp := doRequestWithBody(app, http.MethodPost, "/api/v1/transactions", manualTxnBody("11111111-1111-1111-1111-111111111111", ""))
	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("status = %d, want %d", resp.StatusCode, http.StatusCreated)
	}
	body := parseJSON(t, resp)
	if body["review_status"] != "approved" {
		t.Errorf("review_status = %v, want approved", body["review_status"])
	}
	if body["parsing_method"] != "manual" {
		t.Errorf("parsing_method = %v, want manual", body["parsing_method"])
	}
	if body["confidence_score"] != 1.0 {
		t.Errorf("confidence_score = %v, want 1.0", body["confidence_score"])
	}

	review := doRequest(app, http.MethodGet, "/api/v1/transactions/transaction-review")
	if review.StatusCode != http.StatusOK {
		t.Fatalf("review status = %d, want %d", review.StatusCode, http.StatusOK)
	}
	if txns, ok := parseJSON(t, review)["transactions"].([]any); ok && len(txns) != 0 {
		t.Errorf("review queue holds %d manual transactions, want 0", len(txns))
	}
}

func TestCreateManualTransaction_WithMerchant_ApprovedNotPendingReview(t *testing.T) {
	repo := newMockRepo()
	app := setupApp(repo)

	resp := doRequestWithBody(app, http.MethodPost, "/api/v1/transactions", manualTxnBody("22222222-2222-2222-2222-222222222222", "Coffee Shop"))
	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("status = %d, want %d", resp.StatusCode, http.StatusCreated)
	}
	body := parseJSON(t, resp)
	if body["review_status"] != "approved" {
		t.Errorf("review_status = %v, want approved", body["review_status"])
	}
}

func TestCreateManualTransaction_SameClientEntryID_ReturnsSameRow(t *testing.T) {
	repo := newMockRepo()
	app := setupApp(repo)
	clientEntryID := "33333333-3333-3333-3333-333333333333"

	first := doRequestWithBody(app, http.MethodPost, "/api/v1/transactions", manualTxnBody(clientEntryID, ""))
	firstBody := parseJSON(t, first)

	second := doRequestWithBody(app, http.MethodPost, "/api/v1/transactions", manualTxnBody(clientEntryID, ""))
	secondBody := parseJSON(t, second)

	if firstBody["id"] != secondBody["id"] {
		t.Errorf("reposting with the same client_entry_id created a new row: first id = %v, second id = %v", firstBody["id"], secondBody["id"])
	}

	repo.mu.Lock()
	count := len(repo.transactions)
	repo.mu.Unlock()
	if count != 1 {
		t.Errorf("transactions stored = %d, want 1 (repost must not duplicate)", count)
	}
}

// Swift's UUID().uuidString is uppercase, so the shortcut queue is full of ids
// the go-playground `uuid` tag rejects. uuid.Parse is the authority instead.
func TestCreateManualTransaction_UppercaseClientEntryID_Accepted(t *testing.T) {
	repo := newMockRepo()
	app := setupApp(repo)

	upper := doRequestWithBody(app, http.MethodPost, "/api/v1/transactions", manualTxnBody("1E2AF507-9E46-43DD-95E5-D76041834B0C", ""))
	if upper.StatusCode != http.StatusCreated {
		t.Fatalf("status = %d, want %d", upper.StatusCode, http.StatusCreated)
	}

	// The same id in either case is the same entry, not two spends.
	lower := doRequestWithBody(app, http.MethodPost, "/api/v1/transactions", manualTxnBody("1e2af507-9e46-43dd-95e5-d76041834b0c", ""))
	if parseJSON(t, upper)["id"] != parseJSON(t, lower)["id"] {
		t.Error("the same client_entry_id in a different case created a second row")
	}
}

func TestCreateManualTransaction_MalformedClientEntryID_Rejected(t *testing.T) {
	app := setupApp(newMockRepo())

	resp := doRequestWithBody(app, http.MethodPost, "/api/v1/transactions", manualTxnBody("not-a-uuid", ""))
	if resp.StatusCode != http.StatusBadRequest {
		t.Errorf("status = %d, want %d", resp.StatusCode, http.StatusBadRequest)
	}
}
