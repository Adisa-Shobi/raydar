package httputil_test

import (
	"net/http"
	"testing"

	"github.com/shobi/raydar-backend/internal/domain"
	"github.com/shobi/raydar-backend/internal/httputil"
)

func TestMapProviderError(t *testing.T) {
	cases := []struct {
		name     string
		err      *domain.ProviderError
		wantCode int
		wantBody string
	}{
		{
			name:     "authentication → 401",
			err:      domain.NewAuthenticationError("svc", "op", nil),
			wantCode: http.StatusUnauthorized,
			wantBody: "AUTHENTICATION_ERROR",
		},
		{
			name:     "authorization → 403",
			err:      domain.NewAuthorizationError("svc", "op", nil),
			wantCode: http.StatusForbidden,
			wantBody: "AUTHORIZATION_ERROR",
		},
		{
			name:     "not found → 404",
			err:      domain.NewNotFoundError("svc", "op", nil),
			wantCode: http.StatusNotFound,
			wantBody: "NOT_FOUND",
		},
		{
			name:     "rate limited → 429",
			err:      domain.NewRateLimitedError("svc", "op", nil),
			wantCode: http.StatusTooManyRequests,
			wantBody: "RATE_LIMITED",
		},
		{
			name:     "conflict → 409",
			err:      domain.NewConflictError("svc", "op", "conflict", nil),
			wantCode: http.StatusConflict,
			wantBody: "CONFLICT",
		},
		{
			name:     "validation → 400",
			err:      domain.NewValidationError("svc", "op", "bad input", nil),
			wantCode: http.StatusBadRequest,
			wantBody: "VALIDATION_ERROR",
		},
		{
			name:     "unavailable → 503",
			err:      domain.NewUnavailableError("svc", "op", nil),
			wantCode: http.StatusServiceUnavailable,
			wantBody: "SERVICE_UNAVAILABLE",
		},
		{
			name:     "internal → 500",
			err:      domain.NewInternalError("svc", "op", nil),
			wantCode: http.StatusInternalServerError,
			wantBody: "INTERNAL_ERROR",
		},
		{
			name:     "payment required → 402 PLUS_REQUIRED",
			err:      domain.NewPaymentRequiredError("svc", "op", "Raydar Plus required.", map[string]any{"feature": "insights"}),
			wantCode: http.StatusPaymentRequired,
			wantBody: "PLUS_REQUIRED",
		},
		{
			name: "Code override wins in body",
			err: &domain.ProviderError{
				Kind:    domain.ErrNotFound,
				Message: "gone",
				Code:    "CUSTOM_CODE",
			},
			wantCode: http.StatusNotFound,
			wantBody: "CUSTOM_CODE",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			status, body := httputil.MapProviderError(tc.err)
			if status != tc.wantCode {
				t.Errorf("status: got %d, want %d", status, tc.wantCode)
			}
			if body.Error.Code != tc.wantBody {
				t.Errorf("code: got %q, want %q", body.Error.Code, tc.wantBody)
			}
		})
	}
}
