package auth_test

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gofiber/fiber/v2"

	"github.com/shobi/raydar-backend/internal/domain"
	adminauthhandler "github.com/shobi/raydar-backend/internal/handler/admin/auth"
)

// --- Mock ---

type mockAdminAuthService struct {
	tok       string
	expiresAt time.Time
	err       *domain.ProviderError
}

func (m *mockAdminAuthService) AuthenticateAdmin(_ context.Context, _ string) (string, time.Time, *domain.ProviderError) {
	return m.tok, m.expiresAt, m.err
}

// --- Helpers ---

func setupApp(svc *mockAdminAuthService) *fiber.App {
	app := fiber.New()
	adminauthhandler.NewHandler(svc).RegisterRoutes(app.Group(""))
	return app
}

func doPost(app *fiber.App, path string, body any) *http.Response {
	b, _ := json.Marshal(body)
	req := httptest.NewRequest(http.MethodPost, path, bytes.NewReader(b))
	req.Header.Set("Content-Type", "application/json")
	resp, _ := app.Test(req, -1)
	return resp
}

func readBody(resp *http.Response) map[string]any {
	defer func() { _ = resp.Body.Close() }()
	var m map[string]any
	_ = json.NewDecoder(resp.Body).Decode(&m)
	return m
}

// --- Tests ---

func TestGoogleAuth_Success_Returns200WithToken(t *testing.T) {
	expiry := time.Now().Add(8 * time.Hour).Truncate(time.Second)
	svc := &mockAdminAuthService{tok: "admin-jwt", expiresAt: expiry}
	app := setupApp(svc)

	resp := doPost(app, "/auth/google", map[string]string{"id_token": "valid-google-token"})

	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status = %d, want %d", resp.StatusCode, http.StatusOK)
	}
	body := readBody(resp)
	if body["token"] != "admin-jwt" {
		t.Errorf("token = %q, want %q", body["token"], "admin-jwt")
	}
	if body["expires_at"] == nil {
		t.Error("expires_at missing from response")
	}
}

func TestGoogleAuth_InvalidIDToken_Returns401(t *testing.T) {
	svc := &mockAdminAuthService{
		err: domain.NewAuthenticationError("adminAuth", "AuthenticateAdmin", nil),
	}
	app := setupApp(svc)

	resp := doPost(app, "/auth/google", map[string]string{"id_token": "expired-token"})

	if resp.StatusCode != http.StatusUnauthorized {
		t.Fatalf("status = %d, want %d", resp.StatusCode, http.StatusUnauthorized)
	}
}

func TestGoogleAuth_EmailNotOnAllowlist_Returns403(t *testing.T) {
	svc := &mockAdminAuthService{
		err: domain.NewAuthorizationError("adminAuth", "AuthenticateAdmin", nil),
	}
	app := setupApp(svc)

	resp := doPost(app, "/auth/google", map[string]string{"id_token": "valid-but-not-admin"})

	if resp.StatusCode != http.StatusForbidden {
		t.Fatalf("status = %d, want %d", resp.StatusCode, http.StatusForbidden)
	}
}

func TestGoogleAuth_IssuerError_Returns500(t *testing.T) {
	svc := &mockAdminAuthService{
		err: domain.NewInternalError("adminAuth", "AuthenticateAdmin", nil),
	}
	app := setupApp(svc)

	resp := doPost(app, "/auth/google", map[string]string{"id_token": "valid-token"})

	if resp.StatusCode != http.StatusInternalServerError {
		t.Fatalf("status = %d, want %d", resp.StatusCode, http.StatusInternalServerError)
	}
}

func TestGoogleAuth_MissingIDToken_Returns400(t *testing.T) {
	svc := &mockAdminAuthService{}
	app := setupApp(svc)

	resp := doPost(app, "/auth/google", map[string]string{})

	if resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("status = %d, want %d", resp.StatusCode, http.StatusBadRequest)
	}
}

func TestGoogleAuth_EmptyBody_Returns400(t *testing.T) {
	svc := &mockAdminAuthService{}
	app := setupApp(svc)

	req := httptest.NewRequest(http.MethodPost, "/auth/google", bytes.NewReader(nil))
	req.Header.Set("Content-Type", "application/json")
	resp, _ := app.Test(req, -1)

	if resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("status = %d, want %d", resp.StatusCode, http.StatusBadRequest)
	}
}

func TestGoogleAuth_ResponseBodyContainsErrorCode_On401(t *testing.T) {
	svc := &mockAdminAuthService{
		err: domain.NewAuthenticationError("adminAuth", "AuthenticateAdmin", nil),
	}
	app := setupApp(svc)

	resp := doPost(app, "/auth/google", map[string]string{"id_token": "bad-token"})
	body := readBody(resp)

	errMap, ok := body["error"].(map[string]any)
	if !ok {
		t.Fatalf("expected error object in body, got: %v", body)
	}
	if errMap["code"] == "" || errMap["code"] == nil {
		t.Error("error.code should be non-empty")
	}
}
