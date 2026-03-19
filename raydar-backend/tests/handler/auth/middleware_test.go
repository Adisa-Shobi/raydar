package auth_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gofiber/fiber/v2"

	"github.com/shobi/raydar-backend/internal/domain"
	authhandler "github.com/shobi/raydar-backend/internal/handler/auth"
	"github.com/shobi/raydar-backend/internal/service"
)

func setupMiddlewareApp(mock *mockAuthProvider) *fiber.App {
	svc := service.NewAuthService(mock, nil, nil, discardLogger())
	h := authhandler.NewHandler(svc, discardLogger())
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
