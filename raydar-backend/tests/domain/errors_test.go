package domain_test

import (
	"errors"
	"strings"
	"testing"

	"github.com/shobi/raydar-backend/internal/domain"
)

func TestProviderErrorKindString(t *testing.T) {
	tests := []struct {
		kind domain.ProviderErrorKind
		want string
	}{
		{domain.ErrAuthentication, "authentication"},
		{domain.ErrAuthorization, "authorization"},
		{domain.ErrNotFound, "not_found"},
		{domain.ErrRateLimited, "rate_limited"},
		{domain.ErrConflict, "conflict"},
		{domain.ErrValidation, "validation"},
		{domain.ErrUnavailable, "unavailable"},
		{domain.ErrInternal, "internal"},
		{domain.ProviderErrorKind(99), "unknown(99)"},
	}
	for _, tt := range tests {
		if got := tt.kind.String(); got != tt.want {
			t.Errorf("ProviderErrorKind(%d).String() = %q, want %q", tt.kind, got, tt.want)
		}
	}
}

func TestProviderErrorWithoutCause(t *testing.T) {
	e := &domain.ProviderError{
		Kind:      domain.ErrNotFound,
		Provider:  "gmail",
		Operation: "GetMessage",
		Message:   "resource not found",
	}
	want := "gmail.GetMessage: resource not found"
	if got := e.Error(); got != want {
		t.Errorf("Error() = %q, want %q", got, want)
	}
	if e.Unwrap() != nil {
		t.Error("Unwrap() should be nil when Cause is nil")
	}
}

func TestProviderErrorWithCause(t *testing.T) {
	cause := errors.New("connection refused")
	e := &domain.ProviderError{
		Kind:      domain.ErrUnavailable,
		Provider:  "gmail",
		Operation: "ListMessages",
		Message:   "service unavailable",
		Cause:     cause,
	}

	// Error() must NOT include the Cause — prevents leaking internal details
	// when errors are logged or returned in HTTP responses.
	want := "gmail.ListMessages: service unavailable"
	if got := e.Error(); got != want {
		t.Errorf("Error() = %q, want %q", got, want)
	}
	if e.Unwrap() != cause {
		t.Error("Unwrap() should return the cause")
	}
}

func TestErrorNeverLeaksCause(t *testing.T) {
	secrets := []string{"user not found", "wrong password", "social-only account", "duplicate email"}
	for _, secret := range secrets {
		cause := errors.New(secret)
		e := domain.NewAuthenticationError("custom", "Login", cause)
		if strings.Contains(e.Error(), secret) {
			t.Errorf("Error() leaks cause %q: %s", secret, e.Error())
		}
	}
}

func TestLogValueIncludesCause(t *testing.T) {
	cause := errors.New("connection refused")
	e := &domain.ProviderError{
		Kind:      domain.ErrUnavailable,
		Provider:  "gmail",
		Operation: "ListMessages",
		Message:   "service unavailable",
		Cause:     cause,
	}

	logVal := e.LogValue()
	// LogValue should produce a group with cause attribute.
	got := logVal.String()
	if !strings.Contains(got, "connection refused") {
		t.Errorf("LogValue() should include cause for structured logging, got: %s", got)
	}
	if !strings.Contains(got, "unavailable") {
		t.Errorf("LogValue() should include kind, got: %s", got)
	}
}

func TestLogValueWithoutCause(t *testing.T) {
	e := &domain.ProviderError{
		Kind:      domain.ErrNotFound,
		Provider:  "gmail",
		Operation: "GetMessage",
		Message:   "resource not found",
	}

	logVal := e.LogValue()
	got := logVal.String()
	if strings.Contains(got, "cause") {
		t.Errorf("LogValue() should omit cause when nil, got: %s", got)
	}
}

func TestHelperConstructors(t *testing.T) {
	cause := errors.New("test")

	tests := []struct {
		name      string
		err       *domain.ProviderError
		wantKind  domain.ProviderErrorKind
		wantRetry bool
	}{
		{"Authentication", domain.NewAuthenticationError("p", "op", cause), domain.ErrAuthentication, false},
		{"Authorization", domain.NewAuthorizationError("p", "op", cause), domain.ErrAuthorization, false},
		{"NotFound", domain.NewNotFoundError("p", "op", cause), domain.ErrNotFound, false},
		{"RateLimited", domain.NewRateLimitedError("p", "op", cause), domain.ErrRateLimited, true},
		{"Conflict", domain.NewConflictError("p", "op", "resource conflict", cause), domain.ErrConflict, false},
		{"Validation", domain.NewValidationError("p", "op", "bad input", cause), domain.ErrValidation, false},
		{"Unavailable", domain.NewUnavailableError("p", "op", cause), domain.ErrUnavailable, true},
		{"Internal", domain.NewInternalError("p", "op", cause), domain.ErrInternal, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.err.Kind != tt.wantKind {
				t.Errorf("Kind = %v, want %v", tt.err.Kind, tt.wantKind)
			}
			if tt.err.Retryable != tt.wantRetry {
				t.Errorf("Retryable = %v, want %v", tt.err.Retryable, tt.wantRetry)
			}
			if tt.err.Provider != "p" || tt.err.Operation != "op" {
				t.Error("Provider/Operation not set correctly")
			}
			if tt.err.Cause != cause {
				t.Error("Cause not set correctly")
			}
		})
	}
}
