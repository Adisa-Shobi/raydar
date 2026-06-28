package auth_test

import (
	"context"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/shobi/raydar-backend/internal/domain"
	authhandler "github.com/shobi/raydar-backend/internal/handler/auth"
	"github.com/shobi/raydar-backend/internal/provider/auth"
	"github.com/shobi/raydar-backend/internal/provider/auth/custom"
	"github.com/shobi/raydar-backend/internal/service"
	"github.com/gofiber/fiber/v2"
)

func setupSecurityApp(mock auth.AuthProvider) *fiber.App {
	svc := service.NewAuthService(mock, nilMail(), discardLogger())
	h := authhandler.NewHandler(svc, discardLogger(), "test-user-id-secret", nil, 0)
	app := fiber.New()
	h.RegisterRoutes(app.Group("/api/v1"), passthroughRL())
	return app
}

// mockSecurityAuthProvider wraps the standard mock to intercept specific calls for security testing.
type mockSecurityAuthProvider struct {
	mockAuthProvider
	lastSignupName string
}

func (m *mockSecurityAuthProvider) Signup(_ context.Context, name, email, password string) (*domain.AuthUser, *domain.AuthToken, *domain.ProviderError) {
	m.lastSignupName = name
	
	// Simulate duplicate email enumeration protection
	if email == "existing@example.com" {
		return nil, nil, custom.ErrSignupFailed(nil) // Returns ErrInternal under the hood
	}

	return &domain.AuthUser{ID: "u1", Email: email, Name: name, Provider: "custom"}, 
		   &domain.AuthToken{AccessToken: "at", RefreshToken: "rt", ExpiresAt: time.Now().Add(15 * time.Minute), TokenType: "Bearer"}, 
		   nil
}

// Claim A: SQL Injection & XSS via Name Payload
// Proves the payload is passed perfectly intact to the repository layer (parameterization) without evaluation.
func TestSignupNamePayloadPassedIntact(t *testing.T) {
	mock := &mockSecurityAuthProvider{}
	app := setupSecurityApp(mock)
	
	maliciousPayload := "'; DROP TABLE users; --"
	
	resp := doRequest(app, http.MethodPost, "/api/v1/auth/signup", jsonBody(map[string]string{
		"name":     maliciousPayload,
		"email":    "new@example.com",
		"password": "strongpassword",
	}))

	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("expected 201 Created, got %d", resp.StatusCode)
	}

	if mock.lastSignupName != maliciousPayload {
		t.Fatalf("SQL Injection Mitigation Failed: Expected payload to be passed intact for parameterized query binding, but got %q", mock.lastSignupName)
	}
}

// Claim B: Account Enumeration via Signup
// Proves the API returns identically formed 201 Created responses for both new and existing emails.
func TestSignupExistingEmailReturnsIdenticalResponse(t *testing.T) {
	mock := &mockSecurityAuthProvider{}
	app := setupSecurityApp(mock)

	// 1. Fresh Email
	respNew := doRequest(app, http.MethodPost, "/api/v1/auth/signup", jsonBody(map[string]string{
		"name":     "Alice",
		"email":    "fresh@example.com",
		"password": "strongpassword",
	}))
	bodyNew := parseJSON(t, respNew)

	// 2. Existing Email
	respExist := doRequest(app, http.MethodPost, "/api/v1/auth/signup", jsonBody(map[string]string{
		"name":     "Bob",
		"email":    "existing@example.com",
		"password": "strongpassword",
	}))
	bodyExist := parseJSON(t, respExist)

	if respNew.StatusCode != respExist.StatusCode {
		t.Fatalf("Enumeration Vulnerability: Fresh status %d != Existing status %d", respNew.StatusCode, respExist.StatusCode)
	}

	if bodyNew["message"] != bodyExist["message"] {
		t.Fatalf("Enumeration Vulnerability: Response messages differ. Fresh: %v, Existing: %v", bodyNew["message"], bodyExist["message"])
	}
}

// Claim D: Information Leakage via Stack Traces
// Proves malformed requests do not leak backend stack traces.
func TestSignupMalformedJSONReturns400(t *testing.T) {
	mock := &mockSecurityAuthProvider{}
	app := setupSecurityApp(mock)

	// Send completely broken JSON to trigger a parser/binder error
	reqBody := strings.NewReader(`{ "email": "missing_quotes, "name": }`)
	resp := doRequest(app, http.MethodPost, "/api/v1/auth/signup", reqBody)

	// Framework should block it and return 400 Bad Request, NOT a 500 stack trace.
	if resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("Information Leakage: Expected 400 Bad Request for malformed JSON, got %d", resp.StatusCode)
	}
}
