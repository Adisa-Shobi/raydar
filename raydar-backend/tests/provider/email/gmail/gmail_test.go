package gmail_test

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"slices"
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

// --- BuildSenderQueries ---

func TestBuildSenderQueries(t *testing.T) {
	p := newProvider()

	tests := []struct {
		name         string
		addresses    []string
		bulkFiltered []string
		want         []string
	}{
		{"empty", nil, nil, nil},
		{"single plain", []string{"a@b.com"}, nil, []string{"from:a@b.com"}},
		{"multiple plain", []string{"a@b.com", "c@d.com"}, nil, []string{"from:(a@b.com OR c@d.com)"}},
		{"three plain", []string{"a@b.com", "c@d.com", "e@f.com"}, nil, []string{"from:(a@b.com OR c@d.com OR e@f.com)"}},
		{"single bulk-filtered", nil, []string{"a@b.com"}, []string{"from:a@b.com -category:promotions"}},
		{"multiple bulk-filtered", nil, []string{"a@b.com", "c@d.com"}, []string{"from:(a@b.com OR c@d.com) -category:promotions"}},
		{"plain and bulk-filtered", []string{"a@b.com"}, []string{"c@d.com"}, []string{"from:a@b.com", "from:c@d.com -category:promotions"}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := p.BuildSenderQueries(tt.addresses, tt.bulkFiltered)
			if !slices.Equal(got, tt.want) {
				t.Errorf("BuildSenderQueries(%v, %v) = %q, want %q", tt.addresses, tt.bulkFiltered, got, tt.want)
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

// --- GetMessage: BulkReason ---

func gmailMessageServer(t *testing.T, headers map[string]string) *httptest.Server {
	t.Helper()
	return gmailMessageServerWithLabels(t, headers, nil)
}

func gmailMessageServerWithLabels(t *testing.T, headers map[string]string, labelIds []string) *httptest.Server {
	t.Helper()
	hdrs := make([]map[string]string, 0, len(headers))
	for name, value := range headers {
		hdrs = append(hdrs, map[string]string{"name": name, "value": value})
	}
	body := map[string]any{
		"id":           "msg1",
		"internalDate": "1700000000000",
		"labelIds":     labelIds,
		"payload": map[string]any{
			"mimeType": "text/plain",
			"headers":  hdrs,
			"body":     map[string]any{"data": base64.URLEncoding.EncodeToString([]byte("hello"))},
		},
	}
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_ = json.NewEncoder(w).Encode(body)
	}))
}

func TestGetMessageBulkReason(t *testing.T) {
	tests := []struct {
		name    string
		headers map[string]string
		want    string
	}{
		{"list-id", map[string]string{"List-Id": "<promo.example.com>"}, "list-id"},
		{"list-id lowercase header name", map[string]string{"list-id": "<promo.example.com>"}, "list-id"},
		{"list-unsubscribe alone is not a bulk signal", map[string]string{"List-Unsubscribe": "<mailto:x@y.com>"}, ""},
		{"precedence bulk is not a bulk signal", map[string]string{"Precedence": "bulk"}, ""},
		{"clean receipt", map[string]string{"From": "bank@example.com", "Subject": "Receipt"}, ""},
		{"transactional alert with list-unsubscribe stays clean", map[string]string{"From": "bank@example.com", "Subject": "Receipt", "List-Unsubscribe": "<mailto:x@y.com>"}, ""},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			srv := gmailMessageServer(t, tt.headers)
			defer srv.Close()

			p := gmail.NewWithBaseURL(config.GmailConfig{}, srv.URL)
			msg, provErr := p.GetMessage(t.Context(), "token", "msg1")
			if provErr != nil {
				t.Fatalf("unexpected error: %v", provErr)
			}
			if msg.BulkReason != tt.want {
				t.Errorf("BulkReason = %q, want %q", msg.BulkReason, tt.want)
			}
		})
	}
}

func TestGetMessageBulkReasonFromLabels(t *testing.T) {
	tests := []struct {
		name     string
		labelIds []string
		want     string
	}{
		{"promotions label", []string{"CATEGORY_PROMOTIONS"}, "category:promotions"},
		{"updates label only", []string{"CATEGORY_UPDATES"}, ""},
		{"no labels", nil, ""},
		{"promotions among other labels", []string{"INBOX", "CATEGORY_PROMOTIONS", "UNREAD"}, "category:promotions"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			srv := gmailMessageServerWithLabels(t, nil, tt.labelIds)
			defer srv.Close()

			p := gmail.NewWithBaseURL(config.GmailConfig{}, srv.URL)
			msg, provErr := p.GetMessage(t.Context(), "token", "msg1")
			if provErr != nil {
				t.Fatalf("unexpected error: %v", provErr)
			}
			if msg.BulkReason != tt.want {
				t.Errorf("BulkReason = %q, want %q", msg.BulkReason, tt.want)
			}
		})
	}
}

// --- GetMessageMetadata ---

func TestGetMessageMetadataFromHeaderCasing(t *testing.T) {
	tests := []struct {
		name       string
		headerName string
	}{
		{"canonical case", "From"},
		{"lowercase", "from"},
		{"uppercase", "FROM"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			srv := gmailMessageServer(t, map[string]string{tt.headerName: "bank@example.com"})
			defer srv.Close()

			p := gmail.NewWithBaseURL(config.GmailConfig{}, srv.URL)
			meta, provErr := p.GetMessageMetadata(t.Context(), "token", "msg1")
			if provErr != nil {
				t.Fatalf("unexpected error: %v", provErr)
			}
			if meta.From != "bank@example.com" {
				t.Errorf("From = %q, want %q", meta.From, "bank@example.com")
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
