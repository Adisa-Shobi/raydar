package auth_test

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

	"github.com/shobi/stash-backend/internal/domain"
	authhandler "github.com/shobi/stash-backend/internal/handler/auth"
	"github.com/shobi/stash-backend/internal/provider/auth/custom"
	"github.com/shobi/stash-backend/internal/service"
)

// --- Mock AuthProvider ---

type mockAuthProvider struct {
	signupUser  *domain.AuthUser
	signupToken *domain.AuthToken
	signupErr   *domain.ProviderError

	loginUser  *domain.AuthUser
	loginToken *domain.AuthToken
	loginErr   *domain.ProviderError

	socialLoginUser  *domain.AuthUser
	socialLoginToken *domain.AuthToken
	socialLoginErr   *domain.ProviderError

	validateUser *domain.AuthUser
	validateErr  *domain.ProviderError

	refreshToken *domain.AuthToken
	refreshErr   *domain.ProviderError

	logoutErr *domain.ProviderError

	forgotErr *domain.ProviderError

	resetErr *domain.ProviderError
}

func (m *mockAuthProvider) Name() string { return "mock" }

func (m *mockAuthProvider) Signup(_ context.Context, _, _ string) (*domain.AuthUser, *domain.AuthToken, *domain.ProviderError) {
	return m.signupUser, m.signupToken, m.signupErr
}

func (m *mockAuthProvider) Login(_ context.Context, _, _ string) (*domain.AuthUser, *domain.AuthToken, *domain.ProviderError) {
	return m.loginUser, m.loginToken, m.loginErr
}

func (m *mockAuthProvider) SocialLogin(_ context.Context, _ domain.SocialProvider, _ string) (*domain.AuthUser, *domain.AuthToken, *domain.ProviderError) {
	return m.socialLoginUser, m.socialLoginToken, m.socialLoginErr
}

func (m *mockAuthProvider) ValidateToken(_ context.Context, _ string) (*domain.AuthUser, *domain.ProviderError) {
	return m.validateUser, m.validateErr
}

func (m *mockAuthProvider) RefreshToken(_ context.Context, _ string) (*domain.AuthToken, *domain.ProviderError) {
	return m.refreshToken, m.refreshErr
}

func (m *mockAuthProvider) Logout(_ context.Context, _ string) *domain.ProviderError {
	return m.logoutErr
}

func (m *mockAuthProvider) ForgotPassword(_ context.Context, _ string) (string, *domain.ProviderError) {
	return "", m.forgotErr
}

func (m *mockAuthProvider) ResetPassword(_ context.Context, _, _ string) *domain.ProviderError {
	return m.resetErr
}

// --- Helpers ---

func discardLogger() *slog.Logger {
	return slog.New(slog.DiscardHandler)
}

func setupApp(mock *mockAuthProvider) *fiber.App {
	svc := service.NewAuthService(mock, nil, nil, discardLogger())
	h := authhandler.NewHandler(svc, discardLogger())
	app := fiber.New()
	h.RegisterRoutes(app.Group("/api/v1"))
	return app
}

func jsonBody(v any) io.Reader {
	b, _ := json.Marshal(v)
	return bytes.NewReader(b)
}

func doRequest(app *fiber.App, method, path string, body io.Reader) *http.Response {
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

// --- Tests ---

func TestSignupSuccess(t *testing.T) {
	mock := &mockAuthProvider{
		signupUser:  &domain.AuthUser{ID: "u1", Email: "a@b.com", Provider: "custom"},
		signupToken: &domain.AuthToken{AccessToken: "at", RefreshToken: "rt", ExpiresAt: time.Now().Add(15 * time.Minute), TokenType: "Bearer"},
	}
	app := setupApp(mock)

	resp := doRequest(app, http.MethodPost, "/api/v1/auth/signup", jsonBody(map[string]string{
		"email": "a@b.com", "password": "strongpass123",
	}))

	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("status = %d, want %d", resp.StatusCode, http.StatusCreated)
	}

	body := parseJSON(t, resp)
	user, ok := body["user"].(map[string]any)
	if !ok {
		t.Fatal("response missing 'user' object")
	}
	if user["id"] != "u1" {
		t.Errorf("user.id = %v, want %q", user["id"], "u1")
	}
	if user["notification_topic"] != "user-u1-alerts" {
		t.Errorf("user.notification_topic = %v, want %q", user["notification_topic"], "user-u1-alerts")
	}

	token, ok := body["token"].(map[string]any)
	if !ok {
		t.Fatal("response missing 'token' object")
	}
	if token["access_token"] != "at" {
		t.Errorf("token.access_token = %v, want %q", token["access_token"], "at")
	}
}

func TestSignupDuplicateEmailReturns201(t *testing.T) {
	// ErrSignupFailed returns ErrInternal with Message == MsgSignupSuccess
	mock := &mockAuthProvider{
		signupErr: custom.ErrSignupFailed(nil),
	}
	app := setupApp(mock)

	resp := doRequest(app, http.MethodPost, "/api/v1/auth/signup", jsonBody(map[string]string{
		"email": "a@b.com", "password": "strongpass123",
	}))

	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("status = %d, want %d (enumeration protection)", resp.StatusCode, http.StatusCreated)
	}

	body := parseJSON(t, resp)
	msg, _ := body["message"].(string)
	if msg != domain.MsgSignupSuccess {
		t.Errorf("message = %q, want %q", msg, domain.MsgSignupSuccess)
	}
}

func TestSignupMissingFields(t *testing.T) {
	app := setupApp(&mockAuthProvider{})

	tests := []struct {
		name string
		body map[string]string
	}{
		{"missing email", map[string]string{"password": "strongpass123"}},
		{"missing password", map[string]string{"email": "a@b.com"}},
		{"empty body", map[string]string{}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			resp := doRequest(app, http.MethodPost, "/api/v1/auth/signup", jsonBody(tt.body))
			if resp.StatusCode != http.StatusBadRequest {
				t.Errorf("status = %d, want %d", resp.StatusCode, http.StatusBadRequest)
			}
			if err := resp.Body.Close(); err != nil {
				t.Errorf("failed to close response body: %v", err)
			}
		})
	}
}

func TestLoginSuccess(t *testing.T) {
	mock := &mockAuthProvider{
		loginUser:  &domain.AuthUser{ID: "u1", Email: "a@b.com", Provider: "custom"},
		loginToken: &domain.AuthToken{AccessToken: "at", RefreshToken: "rt", ExpiresAt: time.Now().Add(15 * time.Minute), TokenType: "Bearer"},
	}
	app := setupApp(mock)

	resp := doRequest(app, http.MethodPost, "/api/v1/auth/login", jsonBody(map[string]string{
		"email": "a@b.com", "password": "strongpass123",
	}))

	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status = %d, want %d", resp.StatusCode, http.StatusOK)
	}

	body := parseJSON(t, resp)
	user, ok := body["user"].(map[string]any)
	if !ok {
		t.Fatal("response missing 'user' object")
	}
	if user["email"] != "a@b.com" {
		t.Errorf("user.email = %v, want %q", user["email"], "a@b.com")
	}
	if user["notification_topic"] != "user-u1-alerts" {
		t.Errorf("user.notification_topic = %v, want %q", user["notification_topic"], "user-u1-alerts")
	}
}

func TestLoginInvalidCredentials(t *testing.T) {
	mock := &mockAuthProvider{
		loginErr: custom.ErrInvalidCredentials(nil),
	}
	app := setupApp(mock)

	resp := doRequest(app, http.MethodPost, "/api/v1/auth/login", jsonBody(map[string]string{
		"email": "a@b.com", "password": "wrongpass",
	}))

	if resp.StatusCode != http.StatusUnauthorized {
		t.Fatalf("status = %d, want %d", resp.StatusCode, http.StatusUnauthorized)
	}
	if err := resp.Body.Close(); err != nil {
		t.Errorf("failed to close response body: %v", err)
	}
}

func TestRefreshTokenSuccess(t *testing.T) {
	mock := &mockAuthProvider{
		refreshToken: &domain.AuthToken{AccessToken: "new-at", RefreshToken: "new-rt", ExpiresAt: time.Now().Add(15 * time.Minute), TokenType: "Bearer"},
	}
	app := setupApp(mock)

	resp := doRequest(app, http.MethodPost, "/api/v1/auth/refresh", jsonBody(map[string]string{
		"refresh_token": "old-rt",
	}))

	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status = %d, want %d", resp.StatusCode, http.StatusOK)
	}

	body := parseJSON(t, resp)
	if body["access_token"] != "new-at" {
		t.Errorf("access_token = %v, want %q", body["access_token"], "new-at")
	}
}

func TestForgotPasswordAlwaysReturns200(t *testing.T) {
	tests := []struct {
		name string
		err  *domain.ProviderError
	}{
		{"no error (user exists)", nil},
		{"internal error", domain.NewInternalError("custom", "ForgotPassword", nil)},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mock := &mockAuthProvider{forgotErr: tt.err}
			app := setupApp(mock)

			resp := doRequest(app, http.MethodPost, "/api/v1/auth/forgot-password", jsonBody(map[string]string{
				"email": "a@b.com",
			}))

			if resp.StatusCode != http.StatusOK {
				t.Errorf("status = %d, want %d", resp.StatusCode, http.StatusOK)
			}

			body := parseJSON(t, resp)
			msg, _ := body["message"].(string)
			if msg != domain.MsgPasswordResetSent {
				t.Errorf("message = %q, want %q", msg, domain.MsgPasswordResetSent)
			}
		})
	}
}

func TestResetPasswordSuccess(t *testing.T) {
	app := setupApp(&mockAuthProvider{})

	resp := doRequest(app, http.MethodPost, "/api/v1/auth/reset-password", jsonBody(map[string]string{
		"token": "reset-tok", "new_password": "newstrongpass",
	}))

	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status = %d, want %d", resp.StatusCode, http.StatusOK)
	}
	if err := resp.Body.Close(); err != nil {
		t.Errorf("failed to close response body: %v", err)
	}
}

func TestCacheControlHeader(t *testing.T) {
	mock := &mockAuthProvider{
		signupUser:  &domain.AuthUser{ID: "u1", Email: "a@b.com", Provider: "custom"},
		signupToken: &domain.AuthToken{AccessToken: "at", RefreshToken: "rt", ExpiresAt: time.Now(), TokenType: "Bearer"},
		loginErr:    custom.ErrInvalidCredentials(nil),
	}
	app := setupApp(mock)

	tests := []struct {
		name string
		path string
		body map[string]string
	}{
		{"signup success", "/api/v1/auth/signup", map[string]string{"email": "a@b.com", "password": "strongpass123"}},
		{"login error", "/api/v1/auth/login", map[string]string{"email": "a@b.com", "password": "wrong"}},
		{"forgot password", "/api/v1/auth/forgot-password", map[string]string{"email": "a@b.com"}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			resp := doRequest(app, http.MethodPost, tt.path, jsonBody(tt.body))
			cc := resp.Header.Get("Cache-Control")
			if cc != "no-store" {
				t.Errorf("Cache-Control = %q, want %q", cc, "no-store")
			}
			if err := resp.Body.Close(); err != nil {
				t.Errorf("failed to close response body: %v", err)
			}
		})
	}
}

func TestErrorResponseFormat(t *testing.T) {
	mock := &mockAuthProvider{
		loginErr: custom.ErrInvalidCredentials(nil),
	}
	app := setupApp(mock)

	resp := doRequest(app, http.MethodPost, "/api/v1/auth/login", jsonBody(map[string]string{
		"email": "a@b.com", "password": "wrong",
	}))

	body := parseJSON(t, resp)

	errObj, ok := body["error"].(map[string]any)
	if !ok {
		t.Fatal("response missing 'error' object")
	}
	if _, ok := errObj["code"].(string); !ok {
		t.Error("error.code should be a string")
	}
	if _, ok := errObj["message"].(string); !ok {
		t.Error("error.message should be a string")
	}
}
