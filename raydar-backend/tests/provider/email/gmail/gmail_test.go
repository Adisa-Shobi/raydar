package gmail_test

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/shobi/raydar-backend/internal/core/config"
	"github.com/shobi/raydar-backend/internal/domain"
	"github.com/shobi/raydar-backend/internal/provider/email/gmail"
)

func newProvider() *gmail.Provider {
	return gmail.New(config.GmailConfig{
		PubSubTopic: "projects/test/topics/gmail",
	})
}

// --- BuildSenderQuery ---

func TestBuildSenderQuery(t *testing.T) {
	p := newProvider()

	tests := []struct {
		name      string
		addresses []string
		want      string
	}{
		{"empty", nil, ""},
		{"single", []string{"a@b.com"}, "from:a@b.com"},
		{"multiple", []string{"a@b.com", "c@d.com"}, "from:(a@b.com OR c@d.com)"},
		{"three", []string{"a@b.com", "c@d.com", "e@f.com"}, "from:(a@b.com OR c@d.com OR e@f.com)"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := p.BuildSenderQuery(tt.addresses)
			if got != tt.want {
				t.Errorf("BuildSenderQuery(%v) = %q, want %q", tt.addresses, got, tt.want)
			}
		})
	}
}

// --- BuildSubjectQuery ---

func TestBuildSubjectQuery(t *testing.T) {
	p := newProvider()

	tests := []struct {
		name   string
		prefix string
		want   string
	}{
		{"empty", "", ""},
		{"plain word", "RDR", "subject:RDR"},
		{"trailing hyphen trimmed", "RDR-", "subject:RDR"},
		{"only hyphens", "---", ""},
		{"internal hyphen kept", "RDR-X", "subject:RDR-X"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := p.BuildSubjectQuery(tt.prefix)
			if got != tt.want {
				t.Errorf("BuildSubjectQuery(%q) = %q, want %q", tt.prefix, got, tt.want)
			}
		})
	}
}

// --- ParseNotification ---

func encodePubSub(emailAddr string, historyID uint64) []byte {
	inner, _ := json.Marshal(map[string]any{
		"emailAddress": emailAddr,
		"historyId":    historyID,
	})
	envelope, _ := json.Marshal(map[string]any{
		"message": map[string]any{
			"data": base64.StdEncoding.EncodeToString(inner),
		},
	})
	return envelope
}

func TestParseNotificationValid(t *testing.T) {
	p := newProvider()
	data := encodePubSub("user@gmail.com", 12345)

	notif, provErr := p.ParseNotification(data)
	if provErr != nil {
		t.Fatalf("unexpected error: %v", provErr)
	}
	if notif.EmailAddress != "user@gmail.com" {
		t.Errorf("EmailAddress = %q, want %q", notif.EmailAddress, "user@gmail.com")
	}
	if notif.HistoryID != 12345 {
		t.Errorf("HistoryID = %d, want %d", notif.HistoryID, 12345)
	}
}

func TestParseNotificationErrors(t *testing.T) {
	p := newProvider()

	tests := []struct {
		name string
		data []byte
	}{
		{"invalid JSON", []byte(`not json`)},
		{"invalid base64", []byte(`{"message":{"data":"!!!bad"}}`)},
		{"missing email", encodePubSub("", 123)},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, provErr := p.ParseNotification(tt.data)
			if provErr == nil {
				t.Fatal("expected error, got nil")
				return
			}
			if provErr.Kind != domain.ErrValidation {
				t.Errorf("Kind = %v, want ErrValidation", provErr.Kind)
			}
		})
	}
}

// --- classifyAPIError (tested via doAPI with a mock server) ---

func TestAPIErrorClassification(t *testing.T) {
	tests := []struct {
		status   int
		wantKind domain.ProviderErrorKind
	}{
		{http.StatusUnauthorized, domain.ErrAuthentication},
		{http.StatusForbidden, domain.ErrAuthorization},
		{http.StatusNotFound, domain.ErrNotFound},
		{http.StatusTooManyRequests, domain.ErrRateLimited},
		{http.StatusInternalServerError, domain.ErrUnavailable},
		{http.StatusBadGateway, domain.ErrUnavailable},
		{http.StatusBadRequest, domain.ErrInternal},
	}

	for _, tt := range tests {
		t.Run(fmt.Sprintf("HTTP_%d", tt.status), func(t *testing.T) {
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				w.WriteHeader(tt.status)
			}))
			defer srv.Close()

			p := gmail.NewWithBaseURL(config.GmailConfig{}, srv.URL)

			_, provErr := p.ListMessages(t.Context(), "token", "q", 10)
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

// --- Name ---

func TestName(t *testing.T) {
	p := newProvider()
	if p.Name() != "gmail" {
		t.Errorf("Name() = %q, want %q", p.Name(), "gmail")
	}
}

func TestOAuthProvider(t *testing.T) {
	p := newProvider()
	if p.OAuthProvider() != "google" {
		t.Errorf("OAuthProvider() = %q, want %q", p.OAuthProvider(), "google")
	}
}
