package pubsubauth_test

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gofiber/fiber/v2"
	"google.golang.org/api/idtoken"

	"github.com/shobi/raydar-backend/internal/middleware/pubsubauth"
)

// mockTokenValidator implements pubsubauth.TokenValidator
type mockTokenValidator struct {
	payload *idtoken.Payload
	err     error
}

func (m *mockTokenValidator) Validate(ctx context.Context, idToken, audience string) (*idtoken.Payload, error) {
	return m.payload, m.err
}

func discardLogger() *slog.Logger {
	return slog.New(slog.DiscardHandler)
}

func TestPubSubAuth(t *testing.T) {
	const expectedSA = "pubsub-webhook-invoker@my-project.iam.gserviceaccount.com"

	tests := []struct {
		name          string
		expectedEmail string
		authHeader    string
		validator     *mockTokenValidator
		wantStatus    int
	}{
		{
			name:          "valid token without expected email",
			expectedEmail: "",
			authHeader:    "Bearer valid.jwt.token",
			validator: &mockTokenValidator{
				payload: &idtoken.Payload{Audience: "test-audience"},
				err:     nil,
			},
			wantStatus: http.StatusOK,
		},
		{
			name:          "valid token case insensitive",
			expectedEmail: "",
			authHeader:    "bearer valid.jwt.token",
			validator: &mockTokenValidator{
				payload: &idtoken.Payload{Audience: "test-audience"},
				err:     nil,
			},
			wantStatus: http.StatusOK,
		},
		{
			name:          "valid token with matching verified service account",
			expectedEmail: expectedSA,
			authHeader:    "Bearer valid.jwt.token",
			validator: &mockTokenValidator{
				payload: &idtoken.Payload{
					Audience: "test-audience",
					Claims: map[string]any{
						"email":          "PUBSUB-WEBHOOK-INVOKER@my-project.iam.gserviceaccount.com",
						"email_verified": true,
					},
				},
			},
			wantStatus: http.StatusOK,
		},
		{
			name:          "valid token with wrong service account email",
			expectedEmail: expectedSA,
			authHeader:    "Bearer valid.jwt.token",
			validator: &mockTokenValidator{
				payload: &idtoken.Payload{
					Audience: "test-audience",
					Claims: map[string]any{
						"email":          "attacker@other-project.iam.gserviceaccount.com",
						"email_verified": true,
					},
				},
			},
			wantStatus: http.StatusUnauthorized,
		},
		{
			name:          "valid token with unverified email",
			expectedEmail: expectedSA,
			authHeader:    "Bearer valid.jwt.token",
			validator: &mockTokenValidator{
				payload: &idtoken.Payload{
					Audience: "test-audience",
					Claims: map[string]any{
						"email":          expectedSA,
						"email_verified": false,
					},
				},
			},
			wantStatus: http.StatusUnauthorized,
		},
		{
			name:          "valid token missing email claim",
			expectedEmail: expectedSA,
			authHeader:    "Bearer valid.jwt.token",
			validator: &mockTokenValidator{
				payload: &idtoken.Payload{
					Audience: "test-audience",
					Claims:   map[string]any{},
				},
			},
			wantStatus: http.StatusUnauthorized,
		},
		{
			name:          "missing auth header",
			expectedEmail: expectedSA,
			authHeader:    "",
			validator:     &mockTokenValidator{},
			wantStatus:    http.StatusUnauthorized,
		},
		{
			name:          "invalid prefix",
			expectedEmail: expectedSA,
			authHeader:    "Basic something",
			validator:     &mockTokenValidator{},
			wantStatus:    http.StatusUnauthorized,
		},
		{
			name:          "invalid token",
			expectedEmail: expectedSA,
			authHeader:    "Bearer invalid.jwt.token",
			validator: &mockTokenValidator{
				payload: nil,
				err:     errors.New("signature is invalid"),
			},
			wantStatus: http.StatusUnauthorized,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			app := fiber.New()
			mw := pubsubauth.NewWithValidator("test-audience", tc.expectedEmail, tc.validator, discardLogger())

			app.Post("/test", mw, func(c *fiber.Ctx) error {
				return c.SendStatus(http.StatusOK)
			})

			req := httptest.NewRequest(http.MethodPost, "/test", nil)
			if tc.authHeader != "" {
				req.Header.Set("Authorization", tc.authHeader)
			}

			resp, err := app.Test(req, -1)
			if err != nil {
				t.Fatalf("request failed: %v", err)
			}
			defer func() { _ = resp.Body.Close() }()

			if resp.StatusCode != tc.wantStatus {
				t.Errorf("status = %d, want %d", resp.StatusCode, tc.wantStatus)
			}
		})
	}
}
