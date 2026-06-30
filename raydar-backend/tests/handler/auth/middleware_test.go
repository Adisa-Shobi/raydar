package auth_test

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gofiber/fiber/v2"

	"github.com/shobi/raydar-backend/internal/domain"
	authhandler "github.com/shobi/raydar-backend/internal/handler/auth"
	"github.com/shobi/raydar-backend/internal/service"
)

func setupMiddlewareApp(mock *mockAuthProvider) *fiber.App {
	svc := service.NewAuthService(mock, nilMail(), discardLogger())
	h := authhandler.NewHandler(svc, discardLogger(), "test-user-id-secret", nil, 0)
	app := fiber.New()

	// Register a protected route for testing
	app.Post("/protected", h.RequireAuth(), func(c *fiber.Ctx) error {
		user := c.Locals("user").(*domain.AuthUser)
		token := c.Locals("token").(string)
		return c.JSON(fiber.Map{"user_id": user.ID, "token": token})
	})

	return app
}

func TestRequireAuthMissingHeader(t *testing.T) {
	app := setupMiddlewareApp(&mockAuthProvider{})

	req := httptest.NewRequest(http.MethodPost, "/protected", nil)
	resp, err := app.Test(req, -1)
	if err != nil {
		t.Fatalf("request failed: %v", err)
	}
	defer func() {
		if err := resp.Body.Close(); err != nil {
			t.Errorf("failed to close response body: %v", err)
		}
	}()

	if resp.StatusCode != http.StatusUnauthorized {
		t.Fatalf("status = %d, want %d", resp.StatusCode, http.StatusUnauthorized)
	}

	var body map[string]any
	if err := json.NewDecoder(resp.Body).Decode(&body); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}
	errObj, _ := body["error"].(map[string]any)
	if errObj["message"] != "missing authorization header" {
		t.Errorf("message = %v, want %q", errObj["message"], "missing authorization header")
	}
}

func TestRequireAuthInvalidFormat(t *testing.T) {
	app := setupMiddlewareApp(&mockAuthProvider{})

	tests := []struct {
		name   string
		header string
	}{
		{"no Bearer prefix", "Token abc123"},
		{"Bearer with no token", "Bearer "},
		{"just Bearer", "Bearer"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodPost, "/protected", nil)
			req.Header.Set("Authorization", tt.header)
			resp, err := app.Test(req, -1)
			if err != nil {
				t.Fatalf("request failed: %v", err)
			}
			defer func() {
				if err := resp.Body.Close(); err != nil {
					t.Errorf("failed to close response body: %v", err)
				}
			}()

			if resp.StatusCode != http.StatusUnauthorized {
				t.Errorf("status = %d, want %d", resp.StatusCode, http.StatusUnauthorized)
			}
		})
	}
}

func TestRequireAuthExpiredToken(t *testing.T) {
	mock := &mockAuthProvider{
		validateErr: domain.NewAuthenticationError("custom", "ValidateToken", nil),
	}
	app := setupMiddlewareApp(mock)

	req := httptest.NewRequest(http.MethodPost, "/protected", nil)
	req.Header.Set("Authorization", "Bearer expired-token")
	resp, err := app.Test(req, -1)
	if err != nil {
		t.Fatalf("request failed: %v", err)
	}
	defer func() {
		if err := resp.Body.Close(); err != nil {
			t.Errorf("failed to close response body: %v", err)
		}
	}()

	if resp.StatusCode != http.StatusUnauthorized {
		t.Fatalf("status = %d, want %d", resp.StatusCode, http.StatusUnauthorized)
	}
}

func setupAuthOrScopeApp(mock *mockAuthProvider) *fiber.App {
	svc := service.NewAuthService(mock, nilMail(), discardLogger())
	h := authhandler.NewHandler(svc, discardLogger(), "test-user-id-secret", nil, 0)
	app := fiber.New()
	app.Get("/shared", h.RequireAuthOrScope("admin_templates"), func(c *fiber.Ctx) error {
		user := c.Locals("user").(*domain.AuthUser)
		return c.JSON(fiber.Map{"user_id": user.ID})
	})
	return app
}

func TestRequireAuthOrScope_RegularToken(t *testing.T) {
	mock := &mockAuthProvider{
		validateUser: &domain.AuthUser{ID: "u1", Email: "user@example.com", Provider: "custom"},
	}
	app := setupAuthOrScopeApp(mock)

	req := httptest.NewRequest(http.MethodGet, "/shared", nil)
	req.Header.Set("Authorization", "Bearer valid-user-token")
	resp, err := app.Test(req, -1)
	if err != nil {
		t.Fatalf("request failed: %v", err)
	}
	defer func() {
		if err := resp.Body.Close(); err != nil {
			t.Errorf("failed to close response body: %v", err)
		}
	}()

	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status = %d, want %d", resp.StatusCode, http.StatusOK)
	}
	var body map[string]any
	if err := json.NewDecoder(resp.Body).Decode(&body); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if body["user_id"] != "u1" {
		t.Errorf("user_id = %v, want %q", body["user_id"], "u1")
	}
}

func TestRequireAuthOrScope_ScopedAdminToken(t *testing.T) {
	adminUser := &domain.AuthUser{ID: "admin@example.com", Email: "admin@example.com", Provider: "custom"}
	mock := &mockAuthProvider{
		// ValidateToken rejects scoped tokens with ErrAuthorization
		validateErr:        domain.NewAuthorizationError("custom", "ValidateToken", fmt.Errorf("token has restricted scope")),
		validateScopedUser: adminUser,
	}
	app := setupAuthOrScopeApp(mock)

	req := httptest.NewRequest(http.MethodGet, "/shared", nil)
	req.Header.Set("Authorization", "Bearer admin-token")
	resp, err := app.Test(req, -1)
	if err != nil {
		t.Fatalf("request failed: %v", err)
	}
	defer func() {
		if err := resp.Body.Close(); err != nil {
			t.Errorf("failed to close response body: %v", err)
		}
	}()

	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status = %d, want %d", resp.StatusCode, http.StatusOK)
	}
	var body map[string]any
	if err := json.NewDecoder(resp.Body).Decode(&body); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if body["user_id"] != "admin@example.com" {
		t.Errorf("user_id = %v, want %q", body["user_id"], "admin@example.com")
	}
}

// Expired or revoked token must return 401 immediately — must NOT fall through to
// scoped validation even if scoped validation would succeed.
func TestRequireAuthOrScope_InvalidTokenNoFallthrough(t *testing.T) {
	adminUser := &domain.AuthUser{ID: "admin@example.com", Email: "admin@example.com", Provider: "custom"}
	mock := &mockAuthProvider{
		validateErr:        domain.NewAuthenticationError("custom", "ValidateToken", fmt.Errorf("token expired")),
		validateScopedUser: adminUser, // would succeed — but must never be reached
	}
	app := setupAuthOrScopeApp(mock)

	req := httptest.NewRequest(http.MethodGet, "/shared", nil)
	req.Header.Set("Authorization", "Bearer expired-token")
	resp, err := app.Test(req, -1)
	if err != nil {
		t.Fatalf("request failed: %v", err)
	}
	defer func() {
		if err := resp.Body.Close(); err != nil {
			t.Errorf("failed to close response body: %v", err)
		}
	}()

	if resp.StatusCode != http.StatusUnauthorized {
		t.Fatalf("status = %d, want %d (expired token must not fall through to scoped check)", resp.StatusCode, http.StatusUnauthorized)
	}
}

func TestRequireAuthOrScope_WrongScope(t *testing.T) {
	mock := &mockAuthProvider{
		validateErr:       domain.NewAuthorizationError("custom", "ValidateToken", fmt.Errorf("token has restricted scope")),
		validateScopedErr: domain.NewAuthenticationError("custom", "ValidateScopedToken", fmt.Errorf("token scope mismatch")),
	}
	app := setupAuthOrScopeApp(mock)

	req := httptest.NewRequest(http.MethodGet, "/shared", nil)
	req.Header.Set("Authorization", "Bearer wrong-scope-token")
	resp, err := app.Test(req, -1)
	if err != nil {
		t.Fatalf("request failed: %v", err)
	}
	defer func() {
		if err := resp.Body.Close(); err != nil {
			t.Errorf("failed to close response body: %v", err)
		}
	}()

	if resp.StatusCode != http.StatusUnauthorized {
		t.Fatalf("status = %d, want %d", resp.StatusCode, http.StatusUnauthorized)
	}
}

func TestRequireAuthSuccess(t *testing.T) {
	mock := &mockAuthProvider{
		validateUser: &domain.AuthUser{ID: "u1", Email: "a@b.com", Provider: "custom"},
	}
	app := setupMiddlewareApp(mock)

	req := httptest.NewRequest(http.MethodPost, "/protected", nil)
	req.Header.Set("Authorization", "Bearer valid-token")
	resp, err := app.Test(req, -1)
	if err != nil {
		t.Fatalf("request failed: %v", err)
	}
	defer func() {
		if err := resp.Body.Close(); err != nil {
			t.Errorf("failed to close response body: %v", err)
		}
	}()

	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status = %d, want %d", resp.StatusCode, http.StatusOK)
	}

	var body map[string]any
	if err := json.NewDecoder(resp.Body).Decode(&body); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}
	if body["user_id"] != "u1" {
		t.Errorf("user_id = %v, want %q", body["user_id"], "u1")
	}
	if body["token"] != "valid-token" {
		t.Errorf("token = %v, want %q", body["token"], "valid-token")
	}
}
