package resend_test

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/shobi/raydar-backend/internal/core/config"
	"github.com/shobi/raydar-backend/internal/domain"
	"github.com/shobi/raydar-backend/internal/provider/mailer/resend"
)

func newTestServer(handler http.HandlerFunc) (*httptest.Server, *resend.Provider) {
	srv := httptest.NewServer(handler)
	p := resend.NewWithBaseURL(config.ResendConfig{
		APIKey:      "test-api-key",
		FromAddress: "noreply@test.com",
	}, srv.URL)
	return srv, p
}

func testMsg() domain.MailMessage {
	return domain.MailMessage{
		To:       "user@example.com",
		Subject:  "Test Subject",
		HTMLBody: "<p>Hello</p>",
		TextBody: "Hello",
	}
}

// --- Name ---

func TestName(t *testing.T) {
	p := resend.New(config.ResendConfig{})
	if p.Name() != "resend" {
		t.Errorf("Name() = %q, want %q", p.Name(), "resend")
	}
}

// --- Send Success ---

func TestSendSuccess(t *testing.T) {
	srv, p := newTestServer(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_ = json.NewEncoder(w).Encode(map[string]string{"id": "msg-123"})
	})
	defer srv.Close()

	receipt, provErr := p.Send(t.Context(), testMsg())
	if provErr != nil {
		t.Fatalf("unexpected error: %v", provErr)
	}
	if receipt.ID != "msg-123" {
		t.Errorf("ID = %q, want %q", receipt.ID, "msg-123")
	}
	if receipt.Provider != "resend" {
		t.Errorf("Provider = %q, want %q", receipt.Provider, "resend")
	}
}

// --- Send Request Body ---

func TestSendRequestBody(t *testing.T) {
	srv, p := newTestServer(func(w http.ResponseWriter, r *http.Request) {
		body, err := io.ReadAll(r.Body)
		if err != nil {
			t.Fatalf("reading body: %v", err)
		}

		var payload map[string]any
		if err := json.Unmarshal(body, &payload); err != nil {
			t.Fatalf("unmarshalling body: %v", err)
		}

		if payload["from"] != "noreply@test.com" {
			t.Errorf("from = %v, want %q", payload["from"], "noreply@test.com")
		}
		to, ok := payload["to"].([]any)
		if !ok || len(to) != 1 || to[0] != "user@example.com" {
			t.Errorf("to = %v, want [\"user@example.com\"]", payload["to"])
		}
		if payload["subject"] != "Test Subject" {
			t.Errorf("subject = %v, want %q", payload["subject"], "Test Subject")
		}
		if payload["html"] != "<p>Hello</p>" {
			t.Errorf("html = %v, want %q", payload["html"], "<p>Hello</p>")
		}
		if payload["text"] != "Hello" {
			t.Errorf("text = %v, want %q", payload["text"], "Hello")
		}

		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]string{"id": "msg-456"})
	})
	defer srv.Close()

	_, provErr := p.Send(t.Context(), testMsg())
	if provErr != nil {
		t.Fatalf("unexpected error: %v", provErr)
	}
}

// --- Send Authorization Header ---

func TestSendAuthorizationHeader(t *testing.T) {
	srv, p := newTestServer(func(w http.ResponseWriter, r *http.Request) {
		auth := r.Header.Get("Authorization")
		if auth != "Bearer test-api-key" {
			t.Errorf("Authorization = %q, want %q", auth, "Bearer test-api-key")
		}

		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]string{"id": "msg-789"})
	})
	defer srv.Close()

	_, provErr := p.Send(t.Context(), testMsg())
	if provErr != nil {
		t.Fatalf("unexpected error: %v", provErr)
	}
}

// --- API Error Classification ---

func TestAPIErrorClassification(t *testing.T) {
	tests := []struct {
		status   int
		wantKind domain.ProviderErrorKind
	}{
		{http.StatusUnauthorized, domain.ErrAuthentication},
		{http.StatusForbidden, domain.ErrAuthorization},
		{http.StatusUnprocessableEntity, domain.ErrValidation},
		{http.StatusTooManyRequests, domain.ErrRateLimited},
		{http.StatusInternalServerError, domain.ErrUnavailable},
		{http.StatusBadGateway, domain.ErrUnavailable},
	}

	for _, tt := range tests {
		t.Run(fmt.Sprintf("HTTP_%d", tt.status), func(t *testing.T) {
			srv, p := newTestServer(func(w http.ResponseWriter, _ *http.Request) {
				w.WriteHeader(tt.status)
			})
			defer srv.Close()

			_, provErr := p.Send(t.Context(), testMsg())
			if provErr == nil {
				t.Fatal("expected error, got nil")
				return
			}
			if provErr.Kind != tt.wantKind {
				t.Errorf("HTTP %d: Kind = %v, want %v", tt.status, provErr.Kind, tt.wantKind)
			}
		})
	}
}

// --- Send Network Error ---

func TestSendNetworkError(t *testing.T) {
	// Create a server and close it immediately to get an unreachable URL
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {}))
	url := srv.URL
	srv.Close()

	p := resend.NewWithBaseURL(config.ResendConfig{
		APIKey:      "test-api-key",
		FromAddress: "noreply@test.com",
	}, url)

	_, provErr := p.Send(t.Context(), testMsg())
	if provErr == nil {
		t.Fatal("expected error, got nil")
		return
	}
	if provErr.Kind != domain.ErrUnavailable {
		t.Errorf("Kind = %v, want ErrUnavailable", provErr.Kind)
	}
}
