package openexchangerates_test

import (
	"encoding/json"
	"fmt"
	"math"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"

	"github.com/shobi/raydar-backend/internal/core/config"
	"github.com/shobi/raydar-backend/internal/domain"
	"github.com/shobi/raydar-backend/internal/provider/exchangerate/openexchangerates"
)

func oxrResponse() map[string]any {
	return map[string]any{
		"base":      "USD",
		"timestamp": 1700000000,
		"rates": map[string]float64{
			"USD": 1.0,
			"EUR": 0.85,
			"GBP": 0.73,
			"KES": 153.50,
			"NGN": 780.0,
		},
	}
}

func writeJSON(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(v)
}

func newTestServer(handler http.HandlerFunc) (*httptest.Server, *openexchangerates.Provider) {
	srv := httptest.NewServer(handler)
	p := openexchangerates.NewWithBaseURL(config.OpenExchangeRatesConfig{
		AppID: "test-app-id",
	}, srv.URL)
	return srv, p
}

// --- Name ---

func TestName(t *testing.T) {
	p := openexchangerates.New(config.OpenExchangeRatesConfig{})
	if p.Name() != "openexchangerates" {
		t.Errorf("Name() = %q, want %q", p.Name(), "openexchangerates")
	}
}

// --- classifyAPIError ---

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
			srv, p := newTestServer(func(w http.ResponseWriter, _ *http.Request) {
				w.WriteHeader(tt.status)
			})
			defer srv.Close()

			_, provErr := p.GetCurrentRate(t.Context(), "USD", "EUR")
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

// --- GetCurrentRate ---

func TestGetCurrentRate(t *testing.T) {
	srv, p := newTestServer(func(w http.ResponseWriter, r *http.Request) {
		// Verify app_id is sent as query param
		if got := r.URL.Query().Get("app_id"); got != "test-app-id" {
			t.Errorf("app_id query param = %q, want %q", got, "test-app-id")
		}
		writeJSON(w, oxrResponse())
	})
	defer srv.Close()

	rate, provErr := p.GetCurrentRate(t.Context(), "USD", "EUR")
	if provErr != nil {
		t.Fatalf("unexpected error: %v", provErr)
	}
	if rate.From != "USD" {
		t.Errorf("From = %q, want %q", rate.From, "USD")
	}
	if rate.To != "EUR" {
		t.Errorf("To = %q, want %q", rate.To, "EUR")
	}
	if rate.Rate != 0.85 {
		t.Errorf("Rate = %v, want %v", rate.Rate, 0.85)
	}
	if rate.Source != "openexchangerates" {
		t.Errorf("Source = %q, want %q", rate.Source, "openexchangerates")
	}
	if rate.FetchedAt.IsZero() {
		t.Error("FetchedAt should not be zero")
	}
	if rate.ValidUntil.IsZero() {
		t.Error("ValidUntil should not be zero")
	}
	if !rate.ValidUntil.After(rate.FetchedAt) {
		t.Error("ValidUntil should be after FetchedAt")
	}
}

// --- GetCurrentRate cross-rate ---

func TestGetCurrentRateCrossRate(t *testing.T) {
	srv, p := newTestServer(func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, oxrResponse())
	})
	defer srv.Close()

	// KES→EUR: EUR_rate / KES_rate = 0.85 / 153.50
	rate, provErr := p.GetCurrentRate(t.Context(), "KES", "EUR")
	if provErr != nil {
		t.Fatalf("unexpected error: %v", provErr)
	}

	expected := 0.85 / 153.50
	if math.Abs(rate.Rate-expected) > 1e-10 {
		t.Errorf("Rate = %v, want %v (tolerance 1e-10)", rate.Rate, expected)
	}
}

// --- GetCurrentRate unsupported currency ---

func TestGetCurrentRateUnsupportedCurrency(t *testing.T) {
	srv, p := newTestServer(func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, oxrResponse())
	})
	defer srv.Close()

	_, provErr := p.GetCurrentRate(t.Context(), "USD", "XYZ")
	if provErr == nil {
		t.Fatal("expected error, got nil")
		return
	}
	if provErr.Kind != domain.ErrValidation {
		t.Errorf("Kind = %v, want ErrValidation", provErr.Kind)
	}
}

// --- GetCurrentRate same currency ---

func TestGetCurrentRateSameCurrency(t *testing.T) {
	srv, p := newTestServer(func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, oxrResponse())
	})
	defer srv.Close()

	rate, provErr := p.GetCurrentRate(t.Context(), "USD", "USD")
	if provErr != nil {
		t.Fatalf("unexpected error: %v", provErr)
	}
	if rate.Rate != 1.0 {
		t.Errorf("Rate = %v, want 1.0", rate.Rate)
	}
}

// --- FetchAllRates ---

func TestFetchAllRates(t *testing.T) {
	var callCount atomic.Int32
	srv, p := newTestServer(func(w http.ResponseWriter, _ *http.Request) {
		callCount.Add(1)
		writeJSON(w, oxrResponse())
	})
	defer srv.Close()

	rates, provErr := p.FetchAllRates(t.Context())
	if provErr != nil {
		t.Fatalf("unexpected error: %v", provErr)
	}

	// oxrResponse has 5 currencies
	if len(rates) != 5 {
		t.Fatalf("got %d rates, want 5", len(rates))
	}

	// Verify single HTTP call
	if got := callCount.Load(); got != 1 {
		t.Errorf("HTTP calls = %d, want 1", got)
	}

	// All rates should have From = "USD"
	for _, r := range rates {
		if r.From != "USD" {
			t.Errorf("From = %q, want %q", r.From, "USD")
		}
		if r.Source != "openexchangerates" {
			t.Errorf("Source = %q, want %q", r.Source, "openexchangerates")
		}
		if r.FetchedAt.IsZero() {
			t.Error("FetchedAt should not be zero")
		}
	}

	// Spot-check: find EUR rate
	found := false
	for _, r := range rates {
		if r.To == "EUR" {
			found = true
			if r.Rate != 0.85 {
				t.Errorf("USD→EUR rate = %v, want 0.85", r.Rate)
			}
		}
	}
	if !found {
		t.Error("EUR rate not found in results")
	}
}

func TestFetchAllRatesAPIError(t *testing.T) {
	srv, p := newTestServer(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusUnauthorized)
	})
	defer srv.Close()

	_, provErr := p.FetchAllRates(t.Context())
	if provErr == nil {
		t.Fatal("expected error, got nil")
		return
	}
	if provErr.Kind != domain.ErrAuthentication {
		t.Errorf("Kind = %v, want ErrAuthentication", provErr.Kind)
	}
}

// --- GetBatchRates ---

func TestGetBatchRates(t *testing.T) {
	var callCount atomic.Int32
	srv, p := newTestServer(func(w http.ResponseWriter, _ *http.Request) {
		callCount.Add(1)
		writeJSON(w, oxrResponse())
	})
	defer srv.Close()

	pairs := [][2]string{
		{"USD", "EUR"},
		{"USD", "GBP"},
		{"KES", "NGN"},
	}

	rates, provErr := p.GetBatchRates(t.Context(), pairs)
	if provErr != nil {
		t.Fatalf("unexpected error: %v", provErr)
	}
	if len(rates) != 3 {
		t.Fatalf("got %d rates, want 3", len(rates))
	}

	// Verify only 1 HTTP call was made
	if got := callCount.Load(); got != 1 {
		t.Errorf("HTTP calls = %d, want 1", got)
	}

	// Spot-check individual rates
	if rates[0].Rate != 0.85 {
		t.Errorf("USD→EUR rate = %v, want 0.85", rates[0].Rate)
	}
	if rates[1].Rate != 0.73 {
		t.Errorf("USD→GBP rate = %v, want 0.73", rates[1].Rate)
	}

	// KES→NGN: NGN_rate / KES_rate = 780.0 / 153.50
	expected := 780.0 / 153.50
	if math.Abs(rates[2].Rate-expected) > 1e-10 {
		t.Errorf("KES→NGN rate = %v, want %v", rates[2].Rate, expected)
	}
}

// --- GetBatchRates empty ---

func TestGetBatchRatesEmpty(t *testing.T) {
	var callCount atomic.Int32
	srv, p := newTestServer(func(w http.ResponseWriter, _ *http.Request) {
		callCount.Add(1)
		writeJSON(w, oxrResponse())
	})
	defer srv.Close()

	rates, provErr := p.GetBatchRates(t.Context(), nil)
	if provErr != nil {
		t.Fatalf("unexpected error: %v", provErr)
	}
	if rates != nil {
		t.Errorf("got %v, want nil", rates)
	}
	if got := callCount.Load(); got != 0 {
		t.Errorf("HTTP calls = %d, want 0", got)
	}
}

// --- GetBatchRates unsupported currency ---

func TestGetBatchRatesUnsupportedCurrency(t *testing.T) {
	srv, p := newTestServer(func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, oxrResponse())
	})
	defer srv.Close()

	pairs := [][2]string{
		{"USD", "EUR"},
		{"USD", "XYZ"}, // unsupported
	}

	_, provErr := p.GetBatchRates(t.Context(), pairs)
	if provErr == nil {
		t.Fatal("expected error, got nil")
		return
	}
	if provErr.Kind != domain.ErrValidation {
		t.Errorf("Kind = %v, want ErrValidation", provErr.Kind)
	}
}
