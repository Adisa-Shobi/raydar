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

	"github.com/shobi/raydar-backend/internal/core/featureflags"
	"github.com/shobi/raydar-backend/internal/domain"
	authhandler "github.com/shobi/raydar-backend/internal/handler/auth"
	mailerPkg "github.com/shobi/raydar-backend/internal/mailer"
	"github.com/shobi/raydar-backend/internal/provider/auth/custom"
	"github.com/shobi/raydar-backend/internal/service"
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

	validateScopedUser *domain.AuthUser
	validateScopedErr  *domain.ProviderError

	refreshToken *domain.AuthToken
	refreshErr   *domain.ProviderError

	logoutErr *domain.ProviderError

	forgotErr *domain.ProviderError

	resetErr *domain.ProviderError

	requestVerificationCode string
	requestVerificationErr  *domain.ProviderError

	verifyEmailErr *domain.ProviderError

	resendVerificationCode string
	resendVerificationErr  *domain.ProviderError
}

func (m *mockAuthProvider) Name() string { return "mock" }

func (m *mockAuthProvider) Signup(_ context.Context, _, _, _ string) (*domain.AuthUser, *domain.AuthToken, *domain.ProviderError) {
	return m.signupUser, m.signupToken, m.signupErr
}

func (m *mockAuthProvider) Login(_ context.Context, _, _ string) (*domain.AuthUser, *domain.AuthToken, *domain.ProviderError) {
	return m.loginUser, m.loginToken, m.loginErr
}

func (m *mockAuthProvider) SocialLogin(_ context.Context, _ domain.SocialProvider, _ string, _ string, _ string, _ bool) (*domain.AuthUser, *domain.AuthToken, *domain.ProviderError) {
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

func (m *mockAuthProvider) ValidateScopedToken(_ context.Context, _ string, _ string) (*domain.AuthUser, *domain.ProviderError) {
	if m.validateScopedUser != nil || m.validateScopedErr != nil {
		return m.validateScopedUser, m.validateScopedErr
	}
	return m.validateUser, m.validateErr
}

func (m *mockAuthProvider) ForgotPassword(_ context.Context, _ string) (string, *domain.ProviderError) {
	return "", m.forgotErr
}

func (m *mockAuthProvider) VerifyResetPIN(_ context.Context, _, _ string) (string, *domain.ProviderError) {
	return "", nil
}

func (m *mockAuthProvider) ResetPassword(_ context.Context, _, _, _ string) (string, *domain.ProviderError) {
	return "", m.resetErr
}

func (m *mockAuthProvider) RequestEmailVerification(_ context.Context, _ string) (string, *domain.ProviderError) {
	return m.requestVerificationCode, m.requestVerificationErr
}

func (m *mockAuthProvider) VerifyEmail(_ context.Context, _, _ string) *domain.ProviderError {
	return m.verifyEmailErr
}

func (m *mockAuthProvider) ResendEmailVerification(_ context.Context, _ string) (string, *domain.ProviderError) {
	return m.resendVerificationCode, m.resendVerificationErr
}

func (m *mockAuthProvider) IssueScoped(_ context.Context, _, _ string, _ time.Duration) (string, time.Time, *domain.ProviderError) {
	return "", time.Time{}, nil
}

func (m *mockAuthProvider) RevokeAllUserSessions(_ context.Context, _ string) *domain.ProviderError {
	return nil
}

func (m *mockAuthProvider) RevokeSocialGrants(_ context.Context, _ string) *domain.ProviderError {
	return nil
}

func (m *mockAuthProvider) Reactivate(_ context.Context, _, _ string) (*domain.AuthUser, *domain.AuthToken, *domain.ProviderError) {
	return nil, nil, nil
}

// --- Helpers ---

func discardLogger() *slog.Logger {
	return slog.New(slog.DiscardHandler)
}

// nilMail returns a no-op mail service for tests that don't exercise email dispatch.
func nilMail() *mailerPkg.Service {
	return mailerPkg.NewService(nil, nil, discardLogger(), mailerPkg.Senders{
		Accounts: "test@raydarhq.com",
		Team:     "test@raydarhq.com",
		Updates:  "test@raydarhq.com",
	})
}

func passthroughRL() fiber.Handler { return func(c *fiber.Ctx) error { return c.Next() } }

func setupApp(mock *mockAuthProvider) *fiber.App {
	svc := service.NewAuthService(mock, nilMail(), discardLogger())
	h := authhandler.NewHandler(svc, discardLogger(), "test-user-id-secret", nil, 0)
	app := fiber.New()
	h.RegisterRoutes(app.Group("/api/v1"), passthroughRL())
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
		signupUser:              &domain.AuthUser{ID: "u1", Email: "a@b.com", Provider: "custom"},
		requestVerificationCode: "123456",
	}
	app := setupApp(mock)

	resp := doRequest(app, http.MethodPost, "/api/v1/auth/signup", jsonBody(map[string]string{
		"name": "Test User", "email": "a@b.com", "password": "strongpass123",
	}))

	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("status = %d, want %d", resp.StatusCode, http.StatusCreated)
	}

	body := parseJSON(t, resp)

	// Enumeration safety: response must NOT contain user details.
	if _, ok := body["user"]; ok {
		t.Error("response should not contain 'user' object (enumeration protection)")
	}
	if _, ok := body["token"]; ok {
		t.Error("response should not contain 'token' object")
	}

	msg, _ := body["message"].(string)
	if msg != domain.MsgVerificationSent {
		t.Errorf("message = %q, want %q", msg, domain.MsgVerificationSent)
	}
}

func TestSignupDuplicateEmailReturns201(t *testing.T) {
	mock := &mockAuthProvider{
		signupErr: custom.ErrSignupFailed(nil),
	}
	app := setupApp(mock)

	resp := doRequest(app, http.MethodPost, "/api/v1/auth/signup", jsonBody(map[string]string{
		"name": "Test User", "email": "a@b.com", "password": "strongpass123",
	}))

	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("status = %d, want %d (enumeration protection)", resp.StatusCode, http.StatusCreated)
	}

	body := parseJSON(t, resp)
	msg, _ := body["message"].(string)
	if msg != domain.MsgVerificationSent {
		t.Errorf("message = %q, want %q", msg, domain.MsgVerificationSent)
	}
}

func TestSignupVerificationFailReturns201(t *testing.T) {
	mock := &mockAuthProvider{
		signupUser:             &domain.AuthUser{ID: "u1", Email: "a@b.com", Provider: "custom"},
		requestVerificationErr: domain.NewInternalError("custom", "RequestEmailVerification", nil),
	}
	app := setupApp(mock)

	resp := doRequest(app, http.MethodPost, "/api/v1/auth/signup", jsonBody(map[string]string{
		"name": "Test User", "email": "a@b.com", "password": "strongpass123",
	}))

	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("status = %d, want %d", resp.StatusCode, http.StatusCreated)
	}

	body := parseJSON(t, resp)
	msg, _ := body["message"].(string)
	if msg != domain.MsgVerificationSent {
		t.Errorf("message = %q, want %q", msg, domain.MsgVerificationSent)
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
	accountCreatedAt := time.Date(2024, 1, 15, 10, 30, 0, 0, time.UTC)
	mock := &mockAuthProvider{
		loginUser:  &domain.AuthUser{ID: "u1", Email: "a@b.com", Provider: "custom", CreatedAt: accountCreatedAt},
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
		return
	}
	if user["email"] != "a@b.com" {
		t.Errorf("user.email = %v, want %q", user["email"], "a@b.com")
	}
	if user["notification_topic"] != "user-u1-alerts" {
		t.Errorf("user.notification_topic = %v, want %q", user["notification_topic"], "user-u1-alerts")
	}

	uh, ok := user["user_hash"].(string)
	if !ok || uh == "" {
		t.Errorf("user.user_hash = %v, want a non-empty string", user["user_hash"])
	}
	if uh == "u1" {
		t.Error("user.user_hash equals raw user id — hashing not applied")
	}
	if want := featureflags.HashUserID("u1", "test-user-id-secret"); uh != want {
		t.Errorf("user.user_hash = %q, want %q (HMAC of u1)", uh, want)
	}

	ca, ok := user["created_at"].(string)
	if !ok || ca == "" {
		t.Errorf("user.created_at = %v, want a non-empty RFC3339 string", user["created_at"])
	}
	if want := accountCreatedAt.UTC().Format(time.RFC3339); ca != want {
		t.Errorf("user.created_at = %q, want %q", ca, want)
	}
}

func TestSocialLoginCreatedAt(t *testing.T) {
	accountCreatedAt := time.Date(2024, 3, 20, 8, 0, 0, 0, time.UTC)
	mock := &mockAuthProvider{
		socialLoginUser:  &domain.AuthUser{ID: "u2", Email: "b@c.com", Provider: "google", CreatedAt: accountCreatedAt},
		socialLoginToken: &domain.AuthToken{AccessToken: "sat", RefreshToken: "srt", ExpiresAt: time.Now().Add(15 * time.Minute), TokenType: "Bearer"},
	}
	app := setupApp(mock)

	resp := doRequest(app, http.MethodPost, "/api/v1/auth/login/social", jsonBody(map[string]string{
		"provider": "google", "code": "auth-code",
	}))

	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status = %d, want %d", resp.StatusCode, http.StatusOK)
	}

	body := parseJSON(t, resp)
	user, ok := body["user"].(map[string]any)
	if !ok {
		t.Fatal("response missing 'user' object")
		return
	}

	ca, ok := user["created_at"].(string)
	if !ok || ca == "" {
		t.Errorf("user.created_at = %v, want a non-empty RFC3339 string", user["created_at"])
	}
	if want := accountCreatedAt.UTC().Format(time.RFC3339); ca != want {
		t.Errorf("user.created_at = %q, want %q", ca, want)
	}
}

func TestLoginCreatedAtOmittedWhenZero(t *testing.T) {
	mock := &mockAuthProvider{
		loginUser:  &domain.AuthUser{ID: "u1", Email: "a@b.com", Provider: "custom"}, // zero CreatedAt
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
	user := body["user"].(map[string]any)
	if _, present := user["created_at"]; present {
		t.Errorf("created_at should be omitted (omitempty) when zero, got %v", user["created_at"])
	}
}

func TestLoginEmitsEmptyUserHashWhenSecretEmpty(t *testing.T) {
	mock := &mockAuthProvider{
		loginUser:  &domain.AuthUser{ID: "u1", Email: "a@b.com", Provider: "custom"},
		loginToken: &domain.AuthToken{AccessToken: "at", RefreshToken: "rt", ExpiresAt: time.Now().Add(15 * time.Minute), TokenType: "Bearer"},
	}
	svc := service.NewAuthService(mock, nilMail(), discardLogger())
	h := authhandler.NewHandler(svc, discardLogger(), "", nil, 0)
	app := fiber.New()
	h.RegisterRoutes(app.Group("/api/v1"), passthroughRL())

	resp := doRequest(app, http.MethodPost, "/api/v1/auth/login", jsonBody(map[string]string{
		"email": "a@b.com", "password": "strongpass123",
	}))
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status = %d, want %d", resp.StatusCode, http.StatusOK)
	}
	body := parseJSON(t, resp)
	user := body["user"].(map[string]any)
	if _, present := user["user_hash"]; present {
		t.Errorf("user_hash should be omitted (omitempty) when secret is empty, got %v", user["user_hash"])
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

func TestLoginEmailNotVerified(t *testing.T) {
	mock := &mockAuthProvider{
		loginErr: custom.ErrEmailNotVerified(nil),
	}
	app := setupApp(mock)

	resp := doRequest(app, http.MethodPost, "/api/v1/auth/login", jsonBody(map[string]string{
		"email": "a@b.com", "password": "strongpass123",
	}))

	if resp.StatusCode != http.StatusForbidden {
		t.Fatalf("status = %d, want %d", resp.StatusCode, http.StatusForbidden)
	}

	body := parseJSON(t, resp)
	errObj, ok := body["error"].(map[string]any)
	if !ok {
		t.Fatal("response missing 'error' object")
		return
	}
	if errObj["message"] != domain.MsgEmailNotVerified {
		t.Errorf("error.message = %v, want %q", errObj["message"], domain.MsgEmailNotVerified)
	}
}

func TestVerifyEmailSuccess(t *testing.T) {
	mock := &mockAuthProvider{}
	app := setupApp(mock)

	resp := doRequest(app, http.MethodPost, "/api/v1/auth/verify-email", jsonBody(map[string]string{
		"email": "a@b.com", "code": "123456",
	}))

	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status = %d, want %d", resp.StatusCode, http.StatusOK)
	}
	if err := resp.Body.Close(); err != nil {
		t.Errorf("failed to close response body: %v", err)
	}
}

func TestVerifyEmailInvalidCode(t *testing.T) {
	mock := &mockAuthProvider{
		verifyEmailErr: domain.NewAuthenticationError("custom", "VerifyEmail", nil),
	}
	app := setupApp(mock)

	resp := doRequest(app, http.MethodPost, "/api/v1/auth/verify-email", jsonBody(map[string]string{
		"email": "a@b.com", "code": "000000",
	}))

	if resp.StatusCode != http.StatusUnauthorized {
		t.Fatalf("status = %d, want %d", resp.StatusCode, http.StatusUnauthorized)
	}
	if err := resp.Body.Close(); err != nil {
		t.Errorf("failed to close response body: %v", err)
	}
}

func TestResendVerificationAlways200(t *testing.T) {
	mock := &mockAuthProvider{}
	app := setupApp(mock)

	resp := doRequest(app, http.MethodPost, "/api/v1/auth/resend-verification", jsonBody(map[string]string{
		"email": "a@b.com",
	}))

	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status = %d, want %d", resp.StatusCode, http.StatusOK)
	}

	body := parseJSON(t, resp)
	msg, _ := body["message"].(string)
	if msg != domain.MsgVerificationSent {
		t.Errorf("message = %q, want %q", msg, domain.MsgVerificationSent)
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
	mock := &mockAuthProvider{
		validateUser: &domain.AuthUser{ID: "u1", Email: "a@b.com", Provider: "custom"},
	}
	app := setupApp(mock)

	req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/reset-password", jsonBody(map[string]string{
		"new_password": "newstrongpass",
	}))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer scoped-reset-token")
	resp, err := app.Test(req, -1)
	if err != nil {
		t.Fatalf("request failed: %v", err)
	}

	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status = %d, want %d", resp.StatusCode, http.StatusOK)
	}
	if err := resp.Body.Close(); err != nil {
		t.Errorf("failed to close response body: %v", err)
	}
}

func TestVerifyResetPINExpiresInReflectsConfig(t *testing.T) {
	const resetExpiry = 10 * time.Minute
	mock := &mockAuthProvider{}
	svc := service.NewAuthService(mock, nilMail(), discardLogger())
	h := authhandler.NewHandler(svc, discardLogger(), "test-user-id-secret", nil, resetExpiry)
	app := fiber.New()
	h.RegisterRoutes(app.Group("/api/v1"), passthroughRL())

	resp := doRequest(app, http.MethodPost, "/api/v1/auth/verify-reset-pin", jsonBody(map[string]string{
		"email": "a@b.com",
		"code":  "123456",
	}))
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status = %d, want %d", resp.StatusCode, http.StatusOK)
	}

	body := parseJSON(t, resp)
	expiresIn, _ := body["expires_in"].(float64)
	if expiresIn != float64(int(resetExpiry/time.Second)) {
		t.Errorf("expires_in = %v, want %v", expiresIn, int(resetExpiry/time.Second))
	}
}

func TestCacheControlHeader(t *testing.T) {
	mock := &mockAuthProvider{
		signupUser:              &domain.AuthUser{ID: "u1", Email: "a@b.com", Provider: "custom"},
		requestVerificationCode: "123456",
		loginErr:                custom.ErrInvalidCredentials(nil),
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
		return
	}
	if _, ok := errObj["code"].(string); !ok {
		t.Error("error.code should be a string")
	}
	if _, ok := errObj["message"].(string); !ok {
		t.Error("error.message should be a string")
	}
}
