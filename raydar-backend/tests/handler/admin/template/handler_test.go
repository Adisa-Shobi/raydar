package template_test

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/shopspring/decimal"

	"github.com/shobi/raydar-backend/internal/domain"
	adminTemplateHandler "github.com/shobi/raydar-backend/internal/handler/admin/template"
	"github.com/shobi/raydar-backend/internal/repository/parsingfailure"
	"github.com/shobi/raydar-backend/internal/service"
)

// --- Mock TemplateService ---

type mockTemplateService struct {
	getTemplate   *domain.ParsingTemplate
	getErr        *domain.ProviderError
	listItems     []domain.ParsingTemplate
	listHasMore   bool
	listErr       *domain.ProviderError
	regions       []domain.Region
	regionsErr    *domain.ProviderError
	created       *domain.ParsingTemplate
	createErr     *domain.ProviderError
	updated       *domain.ParsingTemplate
	updateErr     *domain.ProviderError
	deleteErr     *domain.ProviderError
	publishResult *domain.ParsingTemplate
	publishJust   bool
	publishErr    *domain.ProviderError
	testResult    *domain.ExtractedTransaction
	testErr       *domain.ProviderError
}

func (m *mockTemplateService) Get(_ context.Context, _ string) (*domain.ParsingTemplate, *domain.ProviderError) {
	return m.getTemplate, m.getErr
}

func (m *mockTemplateService) FindByBankEmail(_ context.Context, _ string) (*domain.ParsingTemplate, *domain.ProviderError) {
	return m.getTemplate, m.getErr
}

func (m *mockTemplateService) List(_ context.Context, _, _ string, _ int, _ bool) ([]domain.ParsingTemplate, bool, *domain.ProviderError) {
	return m.listItems, m.listHasMore, m.listErr
}

func (m *mockTemplateService) ListRegions(_ context.Context) ([]domain.Region, *domain.ProviderError) {
	return m.regions, m.regionsErr
}

func (m *mockTemplateService) Create(_ context.Context, _ service.CreateTemplateInput) (*domain.ParsingTemplate, *domain.ProviderError) {
	return m.created, m.createErr
}

func (m *mockTemplateService) Update(_ context.Context, _ string, _ service.UpdateTemplateInput) (*domain.ParsingTemplate, *domain.ProviderError) {
	return m.updated, m.updateErr
}

func (m *mockTemplateService) Delete(_ context.Context, _ string) *domain.ProviderError {
	return m.deleteErr
}

func (m *mockTemplateService) Publish(_ context.Context, _ string) (*domain.ParsingTemplate, bool, *domain.ProviderError) {
	return m.publishResult, m.publishJust, m.publishErr
}

func (m *mockTemplateService) Test(_ context.Context, _ string, _ *domain.EmailMessage) (*domain.ExtractedTransaction, *domain.ProviderError) {
	return m.testResult, m.testErr
}

// --- Mock ParseFailureService ---

type mockParseFailureSvc struct {
	stats    parsingfailure.Stats
	statsErr error
}

func (m *mockParseFailureSvc) StatsForTemplate(_ context.Context, _ string) (parsingfailure.Stats, error) {
	return m.stats, m.statsErr
}

// --- Helpers ---

func setupApp(tplSvc *mockTemplateService, failureSvc *mockParseFailureSvc) *fiber.App {
	app := fiber.New()
	h := adminTemplateHandler.NewHandler(tplSvc, failureSvc, nil)
	h.RegisterRoutes(app.Group(""))
	return app
}

func doRequest(app *fiber.App, method, path string, body any) *http.Response {
	var b []byte
	if body != nil {
		b, _ = json.Marshal(body)
	}
	req := httptest.NewRequest(method, path, bytes.NewReader(b))
	req.Header.Set("Content-Type", "application/json")
	resp, _ := app.Test(req, -1)
	return resp
}

func readJSON(resp *http.Response) map[string]any {
	defer func() { _ = resp.Body.Close() }()
	var m map[string]any
	_ = json.NewDecoder(resp.Body).Decode(&m)
	return m
}

func makeTemplate(id, provider, senderEmail string) *domain.ParsingTemplate {
	rules, _ := json.Marshal(domain.ParsingRules{
		Variants: []domain.TypeVariant{{
			Type:               "debit",
			AmountPattern:      ptr(`KES([\d,]+\.\d{2})`),
			MerchantExtraction: &domain.MerchantExtraction{Type: "regex", Pattern: `to (.+)`},
		}},
	})
	return &domain.ParsingTemplate{
		ID:           id,
		ProviderName: provider,
		BankEmail:    senderEmail,
		Version:      1,
		IsCurrent:    true,
		Regions:      []string{"KE"},
		ParsingRules: rules,
		CreatedAt:    time.Now(),
	}
}

func validCreateBody() map[string]any {
	return map[string]any{
		"provider_name": "M-Pesa",
		"bank_email":    "mpesa@safaricom.co.ke",
		"regions":       []string{"KE"},
		"rules": map[string]any{
			"amount_pattern": `KES([\d,]+\.\d{2})`,
			"merchant_extraction": map[string]any{
				"type":    "regex",
				"pattern": `to (.+)`,
			},
			"variants": []map[string]any{{
				"type": "debit",
			}},
		},
	}
}

func validUpdateBody() map[string]any {
	return map[string]any{
		"provider_name": "M-Pesa Updated",
		"regions":       []string{"KE", "TZ"},
		"rules": map[string]any{
			"amount_pattern": `KES([\d,]+\.\d{2})`,
			"merchant_extraction": map[string]any{
				"type":    "regex",
				"pattern": `to (.+)`,
			},
			"variants": []map[string]any{{
				"type": "debit",
			}},
		},
	}
}

// --- List ---

func TestList_Success_Returns200WithTemplates(t *testing.T) {
	tpl := makeTemplate("tpl-1", "M-Pesa", "mpesa@safaricom.co.ke")
	svc := &mockTemplateService{listItems: []domain.ParsingTemplate{*tpl}}
	app := setupApp(svc, &mockParseFailureSvc{})

	resp := doRequest(app, http.MethodGet, "/templates/", nil)

	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status = %d, want %d", resp.StatusCode, http.StatusOK)
	}
	body := readJSON(resp)
	templates, ok := body["templates"].([]any)
	if !ok {
		t.Fatalf("expected templates array, got: %v", body["templates"])
	}
	if len(templates) != 1 {
		t.Errorf("len(templates) = %d, want 1", len(templates))
	}
}

func TestList_Empty_Returns200WithEmptyArray(t *testing.T) {
	svc := &mockTemplateService{listItems: []domain.ParsingTemplate{}}
	app := setupApp(svc, &mockParseFailureSvc{})

	resp := doRequest(app, http.MethodGet, "/templates/", nil)

	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status = %d, want %d", resp.StatusCode, http.StatusOK)
	}
	body := readJSON(resp)
	templates, _ := body["templates"].([]any)
	if len(templates) != 0 {
		t.Errorf("expected empty templates, got %d", len(templates))
	}
}

func TestList_ServiceError_Returns500(t *testing.T) {
	svc := &mockTemplateService{listErr: domain.NewInternalError("tpl", "List", nil)}
	app := setupApp(svc, &mockParseFailureSvc{})

	resp := doRequest(app, http.MethodGet, "/templates/", nil)

	if resp.StatusCode != http.StatusInternalServerError {
		t.Fatalf("status = %d, want %d", resp.StatusCode, http.StatusInternalServerError)
	}
}

func TestList_WithMalformedCursor_Returns400(t *testing.T) {
	svc := &mockTemplateService{}
	app := setupApp(svc, &mockParseFailureSvc{})

	resp := doRequest(app, http.MethodGet, "/templates/?cursor=!!not-base64!!", nil)

	if resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("status = %d, want %d", resp.StatusCode, http.StatusBadRequest)
	}
}

func TestList_HasMore_ReturnsPaginationCursor(t *testing.T) {
	tpl := makeTemplate("tpl-1", "M-Pesa", "mpesa@safaricom.co.ke")
	svc := &mockTemplateService{listItems: []domain.ParsingTemplate{*tpl}, listHasMore: true}
	app := setupApp(svc, &mockParseFailureSvc{})

	resp := doRequest(app, http.MethodGet, "/templates/", nil)
	body := readJSON(resp)

	pagination, ok := body["pagination"].(map[string]any)
	if !ok {
		t.Fatalf("expected pagination object")
	}
	if pagination["has_more"] != true {
		t.Errorf("has_more = %v, want true", pagination["has_more"])
	}
	if pagination["cursor"] == "" || pagination["cursor"] == nil {
		t.Error("cursor should be set when has_more=true")
	}
}

// --- ListRegions ---

func TestListRegions_Success_Returns200(t *testing.T) {
	svc := &mockTemplateService{
		regions: []domain.Region{{Code: "KE", Name: "Kenya"}, {Code: "NG", Name: "Nigeria"}},
	}
	app := setupApp(svc, &mockParseFailureSvc{})

	resp := doRequest(app, http.MethodGet, "/templates/regions", nil)

	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status = %d, want %d", resp.StatusCode, http.StatusOK)
	}
	body := readJSON(resp)
	regions, _ := body["regions"].([]any)
	if len(regions) != 2 {
		t.Errorf("len(regions) = %d, want 2", len(regions))
	}
}

func TestListRegions_ServiceError_Returns500(t *testing.T) {
	svc := &mockTemplateService{regionsErr: domain.NewInternalError("tpl", "ListRegions", nil)}
	app := setupApp(svc, &mockParseFailureSvc{})

	resp := doRequest(app, http.MethodGet, "/templates/regions", nil)

	if resp.StatusCode != http.StatusInternalServerError {
		t.Fatalf("status = %d, want %d", resp.StatusCode, http.StatusInternalServerError)
	}
}

// --- Get ---

func TestGet_Found_Returns200(t *testing.T) {
	tpl := makeTemplate("tpl-1", "M-Pesa", "mpesa@safaricom.co.ke")
	svc := &mockTemplateService{getTemplate: tpl}
	app := setupApp(svc, &mockParseFailureSvc{})

	resp := doRequest(app, http.MethodGet, "/templates/tpl-1", nil)

	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status = %d, want %d", resp.StatusCode, http.StatusOK)
	}
	body := readJSON(resp)
	if body["id"] != "tpl-1" {
		t.Errorf("id = %q, want %q", body["id"], "tpl-1")
	}
}

func TestGet_NotFound_Returns404(t *testing.T) {
	svc := &mockTemplateService{getErr: domain.NewNotFoundError("tpl", "Get", nil)}
	app := setupApp(svc, &mockParseFailureSvc{})

	resp := doRequest(app, http.MethodGet, "/templates/nonexistent", nil)

	if resp.StatusCode != http.StatusNotFound {
		t.Fatalf("status = %d, want %d", resp.StatusCode, http.StatusNotFound)
	}
}

// --- GetByBank ---

func TestGetByBank_Found_Returns200(t *testing.T) {
	tpl := makeTemplate("tpl-1", "M-Pesa", "mpesa@safaricom.co.ke")
	svc := &mockTemplateService{getTemplate: tpl}
	app := setupApp(svc, &mockParseFailureSvc{})

	resp := doRequest(app, http.MethodGet, "/templates/by-bank?email=mpesa@safaricom.co.ke", nil)

	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status = %d, want %d", resp.StatusCode, http.StatusOK)
	}
	body := readJSON(resp)
	if body["id"] != "tpl-1" {
		t.Errorf("id = %q, want %q", body["id"], "tpl-1")
	}
}

func TestGetByBank_NotFound_Returns404(t *testing.T) {
	svc := &mockTemplateService{getErr: domain.NewNotFoundError("tpl", "FindByBankEmail", nil)}
	app := setupApp(svc, &mockParseFailureSvc{})

	resp := doRequest(app, http.MethodGet, "/templates/by-bank?email=unknown@bank.com", nil)

	if resp.StatusCode != http.StatusNotFound {
		t.Fatalf("status = %d, want %d", resp.StatusCode, http.StatusNotFound)
	}
}

// --- Create ---

func TestCreate_Success_Returns201(t *testing.T) {
	tpl := makeTemplate("tpl-new", "M-Pesa", "mpesa@safaricom.co.ke")
	svc := &mockTemplateService{created: tpl}
	app := setupApp(svc, &mockParseFailureSvc{})

	resp := doRequest(app, http.MethodPost, "/templates/", validCreateBody())

	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("status = %d, want %d", resp.StatusCode, http.StatusCreated)
	}
	body := readJSON(resp)
	if body["id"] != "tpl-new" {
		t.Errorf("id = %q, want %q", body["id"], "tpl-new")
	}
}

func TestCreate_MissingProviderName_Returns400(t *testing.T) {
	svc := &mockTemplateService{}
	app := setupApp(svc, &mockParseFailureSvc{})

	body := validCreateBody()
	delete(body, "provider_name")
	resp := doRequest(app, http.MethodPost, "/templates/", body)

	if resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("status = %d, want %d", resp.StatusCode, http.StatusBadRequest)
	}
}

func TestCreate_InvalidBankEmail_Returns400(t *testing.T) {
	svc := &mockTemplateService{}
	app := setupApp(svc, &mockParseFailureSvc{})

	body := validCreateBody()
	body["bank_email"] = "not-an-email"
	resp := doRequest(app, http.MethodPost, "/templates/", body)

	if resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("status = %d, want %d", resp.StatusCode, http.StatusBadRequest)
	}
}

func TestCreate_InvalidBankEmail_ErrorMessageDescribesFormat(t *testing.T) {
	svc := &mockTemplateService{}
	app := setupApp(svc, &mockParseFailureSvc{})

	body := validCreateBody()
	body["bank_email"] = "not-an-email"
	resp := doRequest(app, http.MethodPost, "/templates/", body)

	if resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("status = %d, want %d", resp.StatusCode, http.StatusBadRequest)
	}
	b := readJSON(resp)
	errMap, ok := b["error"].(map[string]any)
	if !ok {
		t.Fatalf("expected error object, got: %v", b)
	}
	msg, _ := errMap["message"].(string)
	if !strings.Contains(msg, "valid email") {
		t.Errorf("expected message to mention 'valid email', got: %q", msg)
	}
}

func TestCreate_MissingRules_Returns400(t *testing.T) {
	svc := &mockTemplateService{}
	app := setupApp(svc, &mockParseFailureSvc{})

	body := validCreateBody()
	delete(body, "rules")
	resp := doRequest(app, http.MethodPost, "/templates/", body)

	if resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("status = %d, want %d", resp.StatusCode, http.StatusBadRequest)
	}
}

func TestCreate_DuplicateTemplateVersion_Returns409(t *testing.T) {
	svc := &mockTemplateService{
		createErr: domain.NewConflictError("template", "Create",
			"a template version already exists for this sender email and transaction type", nil),
	}
	app := setupApp(svc, &mockParseFailureSvc{})

	resp := doRequest(app, http.MethodPost, "/templates/", validCreateBody())

	if resp.StatusCode != http.StatusConflict {
		t.Fatalf("status = %d, want %d", resp.StatusCode, http.StatusConflict)
	}
	body := readJSON(resp)
	errMap, _ := body["error"].(map[string]any)
	if errMap["code"] != "CONFLICT" {
		t.Errorf("error.code = %q, want CONFLICT", errMap["code"])
	}
}

func TestCreate_ServiceError_Returns500(t *testing.T) {
	svc := &mockTemplateService{createErr: domain.NewInternalError("tpl", "Create", nil)}
	app := setupApp(svc, &mockParseFailureSvc{})

	resp := doRequest(app, http.MethodPost, "/templates/", validCreateBody())

	if resp.StatusCode != http.StatusInternalServerError {
		t.Fatalf("status = %d, want %d", resp.StatusCode, http.StatusInternalServerError)
	}
}

// --- Update ---

func TestUpdate_Success_Returns200(t *testing.T) {
	tpl := makeTemplate("tpl-1", "M-Pesa Updated", "mpesa@safaricom.co.ke")
	tpl.Version = 2
	svc := &mockTemplateService{updated: tpl}
	app := setupApp(svc, &mockParseFailureSvc{})

	resp := doRequest(app, http.MethodPatch, "/templates/tpl-1", validUpdateBody())

	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status = %d, want %d", resp.StatusCode, http.StatusOK)
	}
	body := readJSON(resp)
	if body["version"] != float64(2) {
		t.Errorf("version = %v, want 2", body["version"])
	}
}

func TestUpdate_NotFound_Returns404(t *testing.T) {
	svc := &mockTemplateService{updateErr: domain.NewNotFoundError("tpl", "Update", nil)}
	app := setupApp(svc, &mockParseFailureSvc{})

	resp := doRequest(app, http.MethodPatch, "/templates/nonexistent", validUpdateBody())

	if resp.StatusCode != http.StatusNotFound {
		t.Fatalf("status = %d, want %d", resp.StatusCode, http.StatusNotFound)
	}
}

func TestUpdate_MissingRules_Returns400(t *testing.T) {
	svc := &mockTemplateService{}
	app := setupApp(svc, &mockParseFailureSvc{})

	body := validUpdateBody()
	delete(body, "rules")
	resp := doRequest(app, http.MethodPatch, "/templates/tpl-1", body)

	if resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("status = %d, want %d", resp.StatusCode, http.StatusBadRequest)
	}
}

func TestUpdate_MissingProviderName_Returns400(t *testing.T) {
	svc := &mockTemplateService{}
	app := setupApp(svc, &mockParseFailureSvc{})

	body := validUpdateBody()
	delete(body, "provider_name")
	resp := doRequest(app, http.MethodPatch, "/templates/tpl-1", body)

	if resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("status = %d, want %d", resp.StatusCode, http.StatusBadRequest)
	}
}

// --- Delete ---

func TestDelete_Success_Returns204(t *testing.T) {
	svc := &mockTemplateService{}
	app := setupApp(svc, &mockParseFailureSvc{})

	resp := doRequest(app, http.MethodDelete, "/templates/tpl-1", nil)

	if resp.StatusCode != http.StatusNoContent {
		t.Fatalf("status = %d, want %d", resp.StatusCode, http.StatusNoContent)
	}
}

func TestDelete_InUse_Returns409(t *testing.T) {
	svc := &mockTemplateService{deleteErr: domain.NewConflictError("tpl", "Delete", "template is in use and cannot be deleted", nil)}
	app := setupApp(svc, &mockParseFailureSvc{})

	resp := doRequest(app, http.MethodDelete, "/templates/tpl-1", nil)

	if resp.StatusCode != http.StatusConflict {
		t.Fatalf("status = %d, want %d", resp.StatusCode, http.StatusConflict)
	}
	body := readJSON(resp)
	errMap, ok := body["error"].(map[string]any)
	if !ok {
		t.Fatalf("expected error object in body, got: %v", body)
	}
	if errMap["code"] != "CONFLICT" {
		t.Errorf("error.code = %q, want CONFLICT", errMap["code"])
	}
}

func TestDelete_NotFound_Returns404(t *testing.T) {
	svc := &mockTemplateService{deleteErr: domain.NewNotFoundError("tpl", "Delete", nil)}
	app := setupApp(svc, &mockParseFailureSvc{})

	resp := doRequest(app, http.MethodDelete, "/templates/nonexistent", nil)

	if resp.StatusCode != http.StatusNotFound {
		t.Fatalf("status = %d, want %d", resp.StatusCode, http.StatusNotFound)
	}
}

// --- Test (email parsing) ---

func TestTestEndpoint_Success_Returns200WithExtractedFields(t *testing.T) {
	extracted := &domain.ExtractedTransaction{
		Amount:          decimal.NewFromFloat(1234.56),
		Currency:        "KES",
		MerchantName:    "JOHN DOE",
		RawMerchantName: "John Doe",
		TransactionType: "debit",
		Category:        "transfer",
		PaymentMethod:   "mobile_money",
		IsRecurring:     true,
		Confidence:      0.95,
		TransactionDate: time.Now(),
	}
	svc := &mockTemplateService{testResult: extracted}
	app := setupApp(svc, &mockParseFailureSvc{})

	body := map[string]any{
		"from":    "mpesa@safaricom.co.ke",
		"subject": "M-PESA Transaction",
		"body":    "Ksh1,234.56 sent to John Doe",
	}
	resp := doRequest(app, http.MethodPost, "/templates/tpl-1/test", body)

	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status = %d, want %d", resp.StatusCode, http.StatusOK)
	}
	respBody := readJSON(resp)
	if respBody["amount"] != "1234.56" {
		t.Errorf("amount = %v, want 1234.56", respBody["amount"])
	}
	if respBody["currency"] != "KES" {
		t.Errorf("currency = %q, want KES", respBody["currency"])
	}
	if respBody["merchant_name"] != "JOHN DOE" {
		t.Errorf("merchant_name = %q, want JOHN DOE", respBody["merchant_name"])
	}
	if respBody["category"] != "transfer" {
		t.Errorf("category = %q, want transfer", respBody["category"])
	}
	if respBody["payment_method"] != "mobile_money" {
		t.Errorf("payment_method = %q, want mobile_money", respBody["payment_method"])
	}
	if respBody["is_recurring"] != true {
		t.Errorf("is_recurring = %v, want true", respBody["is_recurring"])
	}
}

func TestTestEndpoint_ParseFailure_Returns400(t *testing.T) {
	svc := &mockTemplateService{testErr: domain.NewValidationError("tpl", "Test", "no amount match found", nil)}
	app := setupApp(svc, &mockParseFailureSvc{})

	body := map[string]any{
		"from": "mpesa@safaricom.co.ke",
		"body": "hello world",
	}
	resp := doRequest(app, http.MethodPost, "/templates/tpl-1/test", body)

	if resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("status = %d, want %d", resp.StatusCode, http.StatusBadRequest)
	}
}

func TestTestEndpoint_MissingFrom_Returns400(t *testing.T) {
	svc := &mockTemplateService{}
	app := setupApp(svc, &mockParseFailureSvc{})

	body := map[string]any{"body": "some email body"}
	resp := doRequest(app, http.MethodPost, "/templates/tpl-1/test", body)

	if resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("status = %d, want %d", resp.StatusCode, http.StatusBadRequest)
	}
}

func TestTestEndpoint_MissingBody_Returns400(t *testing.T) {
	svc := &mockTemplateService{}
	app := setupApp(svc, &mockParseFailureSvc{})

	body := map[string]any{"from": "mpesa@safaricom.co.ke"}
	resp := doRequest(app, http.MethodPost, "/templates/tpl-1/test", body)

	if resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("status = %d, want %d", resp.StatusCode, http.StatusBadRequest)
	}
}

func TestTestEndpoint_TemplateNotFound_Returns404(t *testing.T) {
	svc := &mockTemplateService{testErr: domain.NewNotFoundError("tpl", "Get", nil)}
	app := setupApp(svc, &mockParseFailureSvc{})

	body := map[string]any{
		"from": "mpesa@safaricom.co.ke",
		"body": "Ksh100.00 sent to JOHN DOE",
	}
	resp := doRequest(app, http.MethodPost, "/templates/nonexistent/test", body)

	if resp.StatusCode != http.StatusNotFound {
		t.Fatalf("status = %d, want %d", resp.StatusCode, http.StatusNotFound)
	}
}

// --- Stats ---

func TestStats_Success_Returns200WithCounts(t *testing.T) {
	now := time.Now()
	stats := parsingfailure.Stats{
		TotalParsed: 200,
		Corrected:   20,
		Rejected:    10,
		Failures7d:  4,
		Failures30d: 12,
		RecentFailures: []parsingfailure.Failure{
			{ID: "f-1", EmailMessageID: "msg-1", ErrorType: "amount", ErrorMessage: "no match", CreatedAt: now},
		},
	}
	app := setupApp(&mockTemplateService{}, &mockParseFailureSvc{stats: stats})

	resp := doRequest(app, http.MethodGet, "/templates/tpl-1/stats", nil)

	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status = %d, want %d", resp.StatusCode, http.StatusOK)
	}
	body := readJSON(resp)
	if body["total_parsed"] != float64(200) {
		t.Errorf("total_parsed = %v, want 200", body["total_parsed"])
	}
	if body["failures_7d"] != float64(4) {
		t.Errorf("failures_7d = %v, want 4", body["failures_7d"])
	}
	failures, _ := body["recent_failures"].([]any)
	if len(failures) != 1 {
		t.Errorf("len(recent_failures) = %d, want 1", len(failures))
	}
}

func TestStats_CorrectRatesCalculated(t *testing.T) {
	stats := parsingfailure.Stats{TotalParsed: 100, Corrected: 15, Rejected: 5}
	app := setupApp(&mockTemplateService{}, &mockParseFailureSvc{stats: stats})

	resp := doRequest(app, http.MethodGet, "/templates/tpl-1/stats", nil)
	body := readJSON(resp)

	if body["correction_rate"] != float64(0.15) {
		t.Errorf("correction_rate = %v, want 0.15", body["correction_rate"])
	}
	if body["rejection_rate"] != float64(0.05) {
		t.Errorf("rejection_rate = %v, want 0.05", body["rejection_rate"])
	}
}

func TestStats_ZeroTotalParsed_RatesAreZero(t *testing.T) {
	app := setupApp(&mockTemplateService{}, &mockParseFailureSvc{})

	resp := doRequest(app, http.MethodGet, "/templates/tpl-1/stats", nil)
	body := readJSON(resp)

	if body["correction_rate"] != float64(0) {
		t.Errorf("correction_rate = %v, want 0 when total_parsed=0", body["correction_rate"])
	}
	if body["rejection_rate"] != float64(0) {
		t.Errorf("rejection_rate = %v, want 0 when total_parsed=0", body["rejection_rate"])
	}
}

func TestStats_ServiceError_Returns500(t *testing.T) {
	import_err := func() error {
		return &stubErr{"db down"}
	}
	app := setupApp(&mockTemplateService{}, &mockParseFailureSvc{statsErr: import_err()})

	resp := doRequest(app, http.MethodGet, "/templates/tpl-1/stats", nil)

	if resp.StatusCode != http.StatusInternalServerError {
		t.Fatalf("status = %d, want %d", resp.StatusCode, http.StatusInternalServerError)
	}
}

type stubErr struct{ msg string }

func (e *stubErr) Error() string { return e.msg }

// --- Mock Notifier ---

type mockNotifier struct {
	called       bool
	submissionID string
	bankName     string
}

func (m *mockNotifier) NotifyContributorPublished(_ context.Context, submissionID, bankName string) {
	m.called = true
	m.submissionID = submissionID
	m.bankName = bankName
}

func (m *mockNotifier) NotifyContributorsForPublishedTemplate(_ context.Context, templateID, bankName string) {
	m.called = true
	m.submissionID = templateID // reuse for test assertion
	m.bankName = bankName
}

// --- Publish helpers ---

func setupPublishApp(svc *mockTemplateService, n *mockNotifier) *fiber.App {
	app := fiber.New()
	h := adminTemplateHandler.NewHandler(svc, &mockParseFailureSvc{}, n)
	h.RegisterRoutes(app.Group(""))
	return app
}

func submissionID(s string) *string { return &s }

// --- Publish tests ---

func TestPublish_FirstPublish_WithSubmission_CallsNotifier(t *testing.T) {
	tpl := makeTemplate("tpl-1", "M-Pesa", "mpesa@safaricom.co.ke")
	tpl.SourceSubmissionID = submissionID("sub-1")
	n := &mockNotifier{}
	svc := &mockTemplateService{publishResult: tpl, publishJust: true}
	app := setupPublishApp(svc, n)

	resp := doRequest(app, http.MethodPost, "/templates/tpl-1/publish", nil)

	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status = %d, want %d", resp.StatusCode, http.StatusOK)
	}
	if !n.called {
		t.Error("notifier should have been called on first publish with submission")
	}
	if n.submissionID != "tpl-1" {
		t.Errorf("templateID = %q, want %q", n.submissionID, "tpl-1")
	}
}

func TestPublish_FirstPublish_NoSubmission_CallsNotifier(t *testing.T) {
	tpl := makeTemplate("tpl-1", "M-Pesa", "mpesa@safaricom.co.ke")
	n := &mockNotifier{}
	svc := &mockTemplateService{publishResult: tpl, publishJust: true}
	app := setupPublishApp(svc, n)

	resp := doRequest(app, http.MethodPost, "/templates/tpl-1/publish", nil)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status = %d, want 200", resp.StatusCode)
	}

	if !n.called {
		t.Error("notifier should be called even when SourceSubmissionID is nil")
	}
}

func TestPublish_Republish_SkipsNotifier(t *testing.T) {
	tpl := makeTemplate("tpl-1", "M-Pesa", "mpesa@safaricom.co.ke")
	tpl.SourceSubmissionID = submissionID("sub-1")
	n := &mockNotifier{}
	svc := &mockTemplateService{publishResult: tpl, publishJust: false}
	app := setupPublishApp(svc, n)

	resp := doRequest(app, http.MethodPost, "/templates/tpl-1/publish", nil)

	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status = %d, want %d", resp.StatusCode, http.StatusOK)
	}
	if n.called {
		t.Error("notifier should not be called on idempotent re-publish")
	}
}

func TestPublish_NotFound_Returns404(t *testing.T) {
	n := &mockNotifier{}
	svc := &mockTemplateService{publishErr: domain.NewNotFoundError("template", "Publish", nil)}
	app := setupPublishApp(svc, n)

	resp := doRequest(app, http.MethodPost, "/templates/nonexistent/publish", nil)

	if resp.StatusCode != http.StatusNotFound {
		t.Fatalf("status = %d, want %d", resp.StatusCode, http.StatusNotFound)
	}
	if n.called {
		t.Error("notifier should not be called on 404")
	}
	_ = resp.Body.Close()
}

func TestPublish_ServiceError_Returns500(t *testing.T) {
	n := &mockNotifier{}
	svc := &mockTemplateService{publishErr: domain.NewInternalError("template", "Publish", nil)}
	app := setupPublishApp(svc, n)

	resp := doRequest(app, http.MethodPost, "/templates/tpl-1/publish", nil)

	if resp.StatusCode != http.StatusInternalServerError {
		t.Fatalf("status = %d, want %d", resp.StatusCode, http.StatusInternalServerError)
	}
	if n.called {
		t.Error("notifier should not be called on 500")
	}
	_ = resp.Body.Close()
}

func ptr[T any](v T) *T { return &v }
