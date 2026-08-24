package service

import (
	"context"
	"io"
	"log/slog"
	"strings"
	"testing"
	"time"

	"github.com/shopspring/decimal"

	"github.com/shobi/raydar-backend/internal/domain"
)

func TestNewTransactionsQuietHoursDeliverAt(t *testing.T) {
	utc := time.UTC
	day := func(hour, min int) time.Time {
		return time.Date(2026, 8, 11, hour, min, 0, 0, utc)
	}

	tests := []struct {
		name     string
		now      time.Time
		wantHeld bool
		wantNext time.Time // only checked when wantHeld
	}{
		{name: "just before quiet hours (9:59pm) sends immediately", now: day(21, 59), wantHeld: false},
		{name: "exactly 10pm is quiet, held until next 7am", now: day(22, 0), wantHeld: true, wantNext: time.Date(2026, 8, 12, 7, 0, 0, 0, utc)},
		{name: "11pm is quiet, held until next 7am", now: day(23, 0), wantHeld: true, wantNext: time.Date(2026, 8, 12, 7, 0, 0, 0, utc)},
		{name: "1am is quiet, held until 7am same day", now: day(1, 0), wantHeld: true, wantNext: time.Date(2026, 8, 11, 7, 0, 0, 0, utc)},
		{name: "6:59am is quiet, held until 7am same day", now: day(6, 59), wantHeld: true, wantNext: time.Date(2026, 8, 11, 7, 0, 0, 0, utc)},
		{name: "exactly 7am is not quiet, sends immediately", now: day(7, 0), wantHeld: false},
		{name: "noon sends immediately", now: day(12, 0), wantHeld: false},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := newTransactionsQuietHoursDeliverAt(tc.now, utc)
			if tc.wantHeld {
				if got == nil {
					t.Fatalf("expected delivery to be held, got nil (immediate)")
				}
				if !got.Equal(tc.wantNext) {
					t.Errorf("expected deliverAt %v, got %v", tc.wantNext, *got)
				}
			} else if got != nil {
				t.Errorf("expected immediate delivery (nil), got deliverAt %v", *got)
			}
		})
	}
}

func TestNewTransactionsQuietHoursDeliverAt_TimezoneConversion(t *testing.T) {
	loc, err := time.LoadLocation("America/Los_Angeles")
	if err != nil {
		t.Skipf("tzdata unavailable: %v", err)
	}
	now := time.Date(2026, 8, 11, 23, 0, 0, 0, loc) // 11pm local, quiet
	got := newTransactionsQuietHoursDeliverAt(now, loc)
	if got == nil {
		t.Fatal("expected delivery to be held for 11pm local time")
	}
	wantLocal := time.Date(2026, 8, 12, 7, 0, 0, 0, loc)
	if !got.Equal(wantLocal) {
		t.Errorf("expected deliverAt %v (== %v UTC), got %v", wantLocal, wantLocal.UTC(), *got)
	}
}

func TestCategoryLabel(t *testing.T) {
	ptr := func(s string) *string { return &s }

	cases := []struct {
		name string
		cat  domain.TransactionCategory
		want string
	}{
		{
			name: "no description",
			cat:  domain.TransactionCategory{Name: "Other"},
			want: "Other",
		},
		{
			name: "blank description after trim",
			cat:  domain.TransactionCategory{Name: "Other", Description: ptr("   ")},
			want: "Other",
		},
		{
			name: "description trimmed before interpolation",
			cat:  domain.TransactionCategory{Name: "Food & Drink", Description: ptr("  restaurants, cafes  ")},
			want: "Food & Drink (restaurants, cafes)",
		},
		{
			name: "description at exactly the length limit is kept",
			cat:  domain.TransactionCategory{Name: "X", Description: ptr(strings.Repeat("a", maxClassificationLabelLen-len("X ()")))},
			want: "X (" + strings.Repeat("a", maxClassificationLabelLen-len("X ()")) + ")",
		},
		{
			name: "over-limit description falls back to bare name",
			cat:  domain.TransactionCategory{Name: "Overlong", Description: ptr(strings.Repeat("x", maxClassificationLabelLen))},
			want: "Overlong",
		},
		{
			name: "multi-byte description counted in runes, not bytes",
			cat:  domain.TransactionCategory{Name: "X", Description: ptr(strings.Repeat("é", maxClassificationLabelLen-len("X ()")))},
			want: "X (" + strings.Repeat("é", maxClassificationLabelLen-len("X ()")) + ")",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := categoryLabel(tc.cat)
			if got != tc.want {
				t.Errorf("categoryLabel(%+v) = %q, want %q", tc.cat, got, tc.want)
			}
		})
	}
}

func TestNormalizeLabel_MatchesIndexingAndResolution(t *testing.T) {
	cats := []domain.TransactionCategory{
		{ID: "1", Name: " Food & Drink "},
	}
	lookup := categoryLookup{byLower: map[string]string{}}
	for _, c := range cats {
		lookup.byLower[normalizeLabel(c.Name)] = strings.TrimSpace(c.Name)
	}

	if got := resolveCategory("food & drink", lookup); got != "Food & Drink" {
		t.Errorf("resolveCategory(%q) = %q, want %q", "food & drink", got, "Food & Drink")
	}
}

// collidingCategoryRepo returns a category whose enriched label ("Food
// (cheap)") is identical to a later category's bare name, in the same
// alphabetical order the DB query would produce.
type collidingCategoryRepo struct{}

func (r *collidingCategoryRepo) List(ctx context.Context) ([]domain.TransactionCategory, error) {
	return []domain.TransactionCategory{
		{ID: "1", Name: "Food", Description: strPtr("cheap")},
		{ID: "2", Name: "Food (cheap)"},
	}, nil
}

func strPtr(s string) *string { return &s }

func TestGetValidCategories_EnrichedLabelDoesNotShadowLaterBareName(t *testing.T) {
	catService := NewCategoryService(&collidingCategoryRepo{}, slog.New(slog.NewTextHandler(io.Discard, nil)))
	parser := NewTransactionParser(nil, catService, nil, slog.New(slog.NewTextHandler(io.Discard, nil)), nil)

	lookup := parser.getValidCategories(context.Background())

	seen := make(map[string]bool, len(lookup.names))
	for _, n := range lookup.names {
		if seen[n] {
			t.Fatalf("duplicate label %q sent to worker: %v", n, lookup.names)
		}
		seen[n] = true
	}
	if !seen["Food (cheap)"] {
		t.Errorf("real category %q dropped from names: %v", "Food (cheap)", lookup.names)
	}
	if !seen["Food"] {
		t.Errorf("%q's enriched form collided with another category's name, want fallback to bare %q: %v", "Food", "Food", lookup.names)
	}

	if got := lookup.byLower[normalizeLabel("Food (cheap)")]; got != "Food (cheap)" {
		t.Errorf("byLower[%q] = %q, want %q", "food (cheap)", got, "Food (cheap)")
	}
	if got := lookup.byLower[normalizeLabel("Food")]; got != "Food" {
		t.Errorf("byLower[%q] = %q, want %q", "food", got, "Food")
	}
}

type fakeRateProvider struct {
	rates []domain.ExchangeRate
}

func (f *fakeRateProvider) Name() string { return "fake" }
func (f *fakeRateProvider) GetCurrentRate(context.Context, string, string) (*domain.ExchangeRate, *domain.ProviderError) {
	return nil, nil
}
func (f *fakeRateProvider) GetBatchRates(context.Context, [][2]string) ([]domain.ExchangeRate, *domain.ProviderError) {
	return nil, nil
}
func (f *fakeRateProvider) FetchAllRates(context.Context) ([]domain.ExchangeRate, *domain.ProviderError) {
	return f.rates, nil
}

type fakeRateCache struct{}

func (fakeRateCache) Get(context.Context, string, string) (*domain.ExchangeRate, error) { return nil, nil }
func (fakeRateCache) SetBatch(context.Context, []domain.ExchangeRate, time.Duration) error {
	return nil
}

func TestSumToBaseCurrency_NilServiceIncomplete(t *testing.T) {
	svc := &TransactionService{logger: slog.New(slog.NewTextHandler(io.Discard, nil))}
	sums := map[string]decimal.Decimal{"USD": decimal.NewFromInt(10), "EUR": decimal.NewFromInt(5)}

	total, complete := svc.sumToBaseCurrency(t.Context(), sums, "USD")
	if complete {
		t.Error("complete = true, want false when exchangeRateSvc is nil")
	}
	if !total.Equal(decimal.NewFromInt(15)) {
		t.Errorf("total = %v, want 15 (numeric sum fallback)", total)
	}
}

func TestSumToBaseCurrency_MissingRateIncomplete(t *testing.T) {
	now := time.Now()
	provider := &fakeRateProvider{rates: []domain.ExchangeRate{
		{From: "USD", To: "EUR", Rate: 0.9, FetchedAt: now, ValidUntil: now.Add(time.Hour)},
	}}
	erSvc := NewExchangeRateService(provider, fakeRateCache{}, time.Hour, slog.New(slog.NewTextHandler(io.Discard, nil)))
	svc := &TransactionService{
		exchangeRateSvc: erSvc,
		logger:          slog.New(slog.NewTextHandler(io.Discard, nil)),
	}
	sums := map[string]decimal.Decimal{"USD": decimal.NewFromInt(10), "GHS": decimal.NewFromInt(5)}

	_, complete := svc.sumToBaseCurrency(t.Context(), sums, "USD")
	if complete {
		t.Error("complete = true, want false when a currency's rate is unavailable")
	}
}
