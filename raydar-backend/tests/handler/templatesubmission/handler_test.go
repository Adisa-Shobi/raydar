package templatesubmission_test

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gofiber/fiber/v2"

	"github.com/shobi/raydar-backend/internal/domain"
	templatesubmissionHandler "github.com/shobi/raydar-backend/internal/handler/templatesubmission"
	"github.com/shobi/raydar-backend/internal/repository/templatesubmission"
	"github.com/shobi/raydar-backend/internal/service"
	"github.com/shobi/raydar-backend/tests/testhelpers/tsubrepo"
)

// --- App setup ---

func discardLogger() *slog.Logger { return slog.New(slog.DiscardHandler) }

func setupApp(repo *tsubrepo.Mock, userID string) *fiber.App {
	svc := service.NewTemplateSubmissionService(repo, service.NewRegexPIIRedactor(), discardLogger())
	h := templatesubmissionHandler.NewHandler(svc)

	app := fiber.New()
	fakeAuth := func(c *fiber.Ctx) error {
		c.Locals("user", &domain.AuthUser{ID: userID, Email: userID + "@example.com"})
		return c.Next()
	}
	passthrough := func(c *fiber.Ctx) error { return c.Next() }
	// gate + intentRL both pass through; the flag-off path is covered separately.
	h.RegisterRoutes(app.Group("/api/v1"), fakeAuth, passthrough, passthrough)
	return app
}

// --- HTTP helpers ---

func doPost(app *fiber.App, path string, body any) *http.Response {
	b, _ := json.Marshal(body)
	req := httptest.NewRequest(http.MethodPost, path, bytes.NewReader(b))
	req.Header.Set("Content-Type", "application/json")
	resp, _ := app.Test(req, -1)
	return resp
}

func doGet(app *fiber.App, path string) *http.Response {
	req := httptest.NewRequest(http.MethodGet, path, nil)
	resp, _ := app.Test(req, -1)
	return resp
}

func doDelete(app *fiber.App, path string) *http.Response {
	req := httptest.NewRequest(http.MethodDelete, path, nil)
	resp, _ := app.Test(req, -1)
	return resp
}

func readBody(resp *http.Response) map[string]any {
	body, _ := io.ReadAll(resp.Body)
	var m map[string]any
	_ = json.Unmarshal(body, &m)
	return m
}

func validIntentRequest() map[string]any {
	return map[string]any{"bank_name": "Equity Bank", "transaction_type": "debit"}
}

// --- Tests ---

// When the feature gate blocks the group, every route 404s regardless of auth.
func TestSubmissions_FeatureFlagOff(t *testing.T) {
	repo := tsubrepo.New()
	svc := service.NewTemplateSubmissionService(repo, service.NewRegexPIIRedactor(), discardLogger())
	h := templatesubmissionHandler.NewHandler(svc)

	app := fiber.New()
	fakeAuth := func(c *fiber.Ctx) error {
		c.Locals("user", &domain.AuthUser{ID: "user-1"})
		return c.Next()
	}
	gateOff := func(c *fiber.Ctx) error { return fiber.NewError(http.StatusNotFound) }
	passthrough := func(c *fiber.Ctx) error { return c.Next() }
	h.RegisterRoutes(app.Group("/api/v1"), fakeAuth, gateOff, passthrough)

	if resp := doPost(app, "/api/v1/templates/submissions/intents", validIntentRequest()); resp.StatusCode != http.StatusNotFound {
		t.Fatalf("POST intents with flag off: expected 404, got %d", resp.StatusCode)
	}
	if resp := doGet(app, "/api/v1/templates/submissions/mine"); resp.StatusCode != http.StatusNotFound {
		t.Fatalf("GET mine with flag off: expected 404, got %d", resp.StatusCode)
	}
}

func TestCreateIntent_HappyPath(t *testing.T) {
	repo := tsubrepo.New()
	app := setupApp(repo, "user-1")

	resp := doPost(app, "/api/v1/templates/submissions/intents", validIntentRequest())
	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("status: %d", resp.StatusCode)
	}
	body := readBody(resp)
	tok, _ := body["submission_token"].(string)
	if service.ExtractSubmissionToken(tok) != tok {
		t.Fatalf("malformed token in response: %q", tok)
	}
	if body["status"] != domain.SubmissionStatusAwaitingForward {
		t.Fatalf("expected awaiting_forward, got %v", body["status"])
	}
}

func TestCreateIntent_BlockedWhenApproved(t *testing.T) {
	repo := tsubrepo.New()
	repo.ApprovedByKey[tsubrepo.Key("user-1", "Equity Bank", "debit")] = true
	app := setupApp(repo, "user-1")

	resp := doPost(app, "/api/v1/templates/submissions/intents", validIntentRequest())
	if resp.StatusCode != http.StatusConflict {
		t.Fatalf("expected 409, got %d", resp.StatusCode)
	}
	errBody := readBody(resp)["error"].(map[string]any)
	if errBody["code"] != service.CodeBankAlreadyApproved {
		t.Fatalf("expected %q, got %v", service.CodeBankAlreadyApproved, errBody["code"])
	}
}

func TestCreateIntent_ValidationErrors(t *testing.T) {
	repo := tsubrepo.New()
	app := setupApp(repo, "user-1")

	cases := []struct {
		name string
		body map[string]any
	}{
		{"missing bank", map[string]any{"transaction_type": "debit"}},
		{"missing tx type", map[string]any{"bank_name": "Equity"}},
		{"invalid tx type", map[string]any{"bank_name": "Equity", "transaction_type": "wire"}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			resp := doPost(app, "/api/v1/templates/submissions/intents", tc.body)
			if resp.StatusCode != http.StatusBadRequest {
				t.Fatalf("expected 400, got %d", resp.StatusCode)
			}
		})
	}
}

func TestGet_AwaitingForwardThenAfterAttach(t *testing.T) {
	repo := tsubrepo.New()
	app := setupApp(repo, "user-1")

	createResp := doPost(app, "/api/v1/templates/submissions/intents", validIntentRequest())
	created := readBody(createResp)
	intentID, _ := created["id"].(string)

	// Get returns awaiting_forward before any attach.
	getResp := doGet(app, "/api/v1/templates/submissions/"+intentID)
	if getResp.StatusCode != http.StatusOK {
		t.Fatalf("Get status: %d", getResp.StatusCode)
	}
	if readBody(getResp)["status"] != domain.SubmissionStatusAwaitingForward {
		t.Fatalf("expected awaiting_forward")
	}

	// Simulate the worker having attached a redacted forward by seeding
	// the repo directly (the redaction itself is covered by the service-level
	// tests in tests/service/pii_redact_test.go).
	repo.SeedRedactedPreview(intentID, "Hi [NAME], you sent KES 1,200.00 from account XXXXXXXXXX.")

	getResp = doGet(app, "/api/v1/templates/submissions/"+intentID)
	body := readBody(getResp)
	if body["status"] != domain.SubmissionStatusRedactedPreview {
		t.Fatalf("status not flipped: %v", body["status"])
	}
	emails := body["sample_emails"].([]any)
	if len(emails) != 1 {
		t.Fatalf("expected 1 redacted email, got %d", len(emails))
	}
}

func TestConfirm_FlipsPreviewToPending(t *testing.T) {
	repo := tsubrepo.New()
	app := setupApp(repo, "user-1")

	created := readBody(doPost(app, "/api/v1/templates/submissions/intents", validIntentRequest()))
	intentID := created["id"].(string)
	repo.SeedRedactedPreview(intentID, "redacted body")

	resp := doPost(app, "/api/v1/templates/submissions/"+intentID+"/confirm", nil)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("Confirm status: %d", resp.StatusCode)
	}
	if readBody(resp)["status"] != domain.SubmissionStatusPending {
		t.Fatalf("status not pending")
	}
}

func TestConfirm_WrongState(t *testing.T) {
	repo := tsubrepo.New()
	app := setupApp(repo, "user-1")

	created := readBody(doPost(app, "/api/v1/templates/submissions/intents", validIntentRequest()))
	intentID := created["id"].(string)

	// No forward yet — Confirm should refuse.
	resp := doPost(app, "/api/v1/templates/submissions/"+intentID+"/confirm", nil)
	if resp.StatusCode != http.StatusConflict {
		t.Fatalf("expected 409, got %d", resp.StatusCode)
	}
	errBody := readBody(resp)["error"].(map[string]any)
	if errBody["code"] != service.CodeWrongState {
		t.Fatalf("expected WRONG_STATE, got %v", errBody["code"])
	}
}

// TestCrossUser_GetConfirmDiscard_ReturnsNotFound pins the cross-user
// authorization contract for the three id-scoped endpoints. A regression
// that drops the user_id filter at the repo or service layer would silently
// expose / mutate other users' data; this test catches it at the HTTP edge.
func TestCrossUser_GetConfirmDiscard_ReturnsNotFound(t *testing.T) {
	repo := tsubrepo.New()
	// Seed an intent owned by user-2 directly.
	_, _ = repo.CreateIntent(context.Background(), templatesubmission.CreateIntentParams{
		UserID: "user-2", BankName: "GTBank", TransactionType: "credit",
		Token: "RDR-VVVV-WWWW-XXXX", TokenExpiresAt: time.Now().Add(time.Hour),
	})
	var victimID string
	for id := range repo.Intents {
		victimID = id
	}

	app := setupApp(repo, "user-1")

	if resp := doGet(app, "/api/v1/templates/submissions/"+victimID); resp.StatusCode != http.StatusNotFound {
		t.Fatalf("GET other user's intent: expected 404, got %d", resp.StatusCode)
	}
	if resp := doPost(app, "/api/v1/templates/submissions/"+victimID+"/confirm", nil); resp.StatusCode != http.StatusNotFound {
		t.Fatalf("POST confirm other user's intent: expected 404, got %d", resp.StatusCode)
	}
	if resp := doDelete(app, "/api/v1/templates/submissions/"+victimID); resp.StatusCode != http.StatusNotFound {
		t.Fatalf("DELETE other user's intent: expected 404, got %d", resp.StatusCode)
	}
	// Victim row must still exist.
	if _, ok := repo.Intents[victimID]; !ok {
		t.Fatal("cross-user DELETE removed victim's intent")
	}
}

// TestRegisterRoutes_RateLimitOnlyOnCreateIntent verifies the rate-limit
// middleware applies to POST /intents only (not the read or transition
// endpoints). A regression that pushes intentRL to the group level would
// throttle reads.
func TestRegisterRoutes_RateLimitOnlyOnCreateIntent(t *testing.T) {
	repo := tsubrepo.New()
	svc := service.NewTemplateSubmissionService(repo, service.NewRegexPIIRedactor(), discardLogger())
	h := templatesubmissionHandler.NewHandler(svc)

	var rlCalls int
	rl := func(c *fiber.Ctx) error { rlCalls++; return c.Next() }
	auth := func(c *fiber.Ctx) error {
		c.Locals("user", &domain.AuthUser{ID: "user-1"})
		return c.Next()
	}
	passthrough := func(c *fiber.Ctx) error { return c.Next() }
	app := fiber.New()
	h.RegisterRoutes(app.Group("/api/v1"), auth, passthrough, rl)

	_ = doPost(app, "/api/v1/templates/submissions/intents", validIntentRequest())
	_ = doGet(app, "/api/v1/templates/submissions/mine")
	_ = doGet(app, "/api/v1/templates/submissions/nonexistent")
	_ = doPost(app, "/api/v1/templates/submissions/nonexistent/confirm", nil)
	_ = doDelete(app, "/api/v1/templates/submissions/nonexistent")

	if rlCalls != 1 {
		t.Fatalf("intent rate-limit middleware should run exactly once (POST /intents), got %d", rlCalls)
	}
}

func TestDiscard_OnAwaitingForward(t *testing.T) {
	repo := tsubrepo.New()
	app := setupApp(repo, "user-1")

	created := readBody(doPost(app, "/api/v1/templates/submissions/intents", validIntentRequest()))
	intentID := created["id"].(string)

	resp := doDelete(app, "/api/v1/templates/submissions/"+intentID)
	if resp.StatusCode != http.StatusNoContent {
		t.Fatalf("expected 204, got %d", resp.StatusCode)
	}
	// Verify it's gone.
	get := doGet(app, "/api/v1/templates/submissions/"+intentID)
	if get.StatusCode != http.StatusNotFound {
		t.Fatalf("expected 404 after discard, got %d", get.StatusCode)
	}
}

func TestListMine_IsolatesUsers(t *testing.T) {
	repo := tsubrepo.New()
	// Seed both users with intents directly through the repo.
	_, _ = repo.CreateIntent(context.Background(), templatesubmission.CreateIntentParams{
		UserID: "user-1", BankName: "Equity", TransactionType: "debit",
		Token: "RDR-AAAA-AAAA-AAAA", TokenExpiresAt: time.Now().Add(time.Hour),
	})
	_, _ = repo.CreateIntent(context.Background(), templatesubmission.CreateIntentParams{
		UserID: "user-2", BankName: "GTBank", TransactionType: "credit",
		Token: "RDR-BBBB-BBBB-BBBB", TokenExpiresAt: time.Now().Add(time.Hour),
	})

	app := setupApp(repo, "user-1")
	resp := doGet(app, "/api/v1/templates/submissions/mine")
	subs := readBody(resp)["submissions"].([]any)
	if len(subs) != 1 {
		t.Fatalf("expected 1 submission for user-1, got %d", len(subs))
	}
	first := subs[0].(map[string]any)
	if first["bank_name"] != "Equity" {
		t.Fatalf("got someone else's submission: %v", first)
	}
}

func TestCoverage_ReturnsBanks(t *testing.T) {
	repo := tsubrepo.New()
	email := "alerts@equitybank.co.ke"
	repo.InReviewResult = []templatesubmission.InReviewBank{
		{BankName: "Equity Bank", BankEmail: &email, TransactionType: "credit"},
	}
	app := setupApp(repo, "user-1")

	resp := doGet(app, "/api/v1/templates/submissions/coverage")
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status = %d, want 200 (route must precede /:id)", resp.StatusCode)
	}
	banks := readBody(resp)["banks"].([]any)
	if len(banks) != 1 {
		t.Fatalf("expected 1 bank, got %d", len(banks))
	}
	bank := banks[0].(map[string]any)
	if bank["bank_name"] != "Equity Bank" {
		t.Errorf("bank_name = %v", bank["bank_name"])
	}
	taken := bank["taken"].([]any)[0].(map[string]any)
	if taken["type"] != "credit" || taken["status"] != "in_review" {
		t.Errorf("taken = %v, want credit/in_review", taken)
	}
}
