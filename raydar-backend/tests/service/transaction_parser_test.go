package service_test

import (
	"context"
	"fmt"
	"io"
	"log/slog"
	"testing"
	"time"

	"github.com/shobi/raydar-backend/internal/domain"
	"github.com/shobi/raydar-backend/internal/service"
	"github.com/shobi/raydar-backend/tests/testhelpers/extractorprov"
	"github.com/shopspring/decimal"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// recentTxnTime is a fixed point in the past that stays within
// parseStructuredResult's sanity window regardless of when the tests run.
var recentTxnTime = time.Now().Add(-time.Hour)
var recentTxnDate = recentTxnTime.Format(time.RFC3339)

func TestTransactionParser_Success(t *testing.T) {
	fakeExt := &extractorprov.Fake{
		ExtractStructuredFn: func(ctx context.Context, text string, schema map[string]interface{}, classifications map[string][]string) (*domain.StructuredExtraction, *domain.ProviderError) {
			return &domain.StructuredExtraction{
				Fields: map[string]interface{}{
					"merchant_name":    "Amazon",
					"amount":           25.50,
					"currency":         "USD",
					"transaction_date": recentTxnDate,
				},
				Classifications: map[string]domain.ClassificationResult{
					"transaction_type": {Label: "debit", Confidence: 0.99},
					"category":         {Label: "Other", Confidence: 0.8},
				},
				Confidences: map[string]float64{
					"amount": 0.9,
				},
			}, nil
		},
	}

	parser := service.NewTransactionParser(fakeExt, nil, nil, slog.New(slog.NewTextHandler(io.Discard, nil)), nil)
	tx, err := parser.ParseTransaction(context.Background(), "msg1", "You spent $25.50 at Amazon", recentTxnTime)

	require.NoError(t, err)
	assert.NotNil(t, tx)
	assert.Equal(t, "Amazon", tx.MerchantName)
	assert.True(t, tx.Amount.Equal(decimal.NewFromFloat(25.50)), "Amount = %v, want 25.50", tx.Amount)
	assert.Equal(t, "USD", tx.Currency)
	assert.Equal(t, "debit", tx.TransactionType)
	// avg(0.9, 0.99, 0.8) * 0.7
	assert.InDelta(t, 0.6277, tx.Confidence, 0.001)
}

func TestTransactionParser_AmountWithCurrencySymbols(t *testing.T) {
	cases := []struct {
		name string
		raw  any
		want float64
	}{
		{"plain float", 25.50, 25.50},
		{"dollar sign", "$25.50", 25.50},
		{"letter currency code with space", "Ksh 500.00", 500.00},
		{"letter currency code no space", "KES500", 500},
		{"US thousands comma", "$1,234.56", 1234.56},
		{"European thousands dot", "1.234.567", 1234567},
		{"European decimal comma", "12,34", 12.34},
		{"European thousands dot and decimal comma", "1.234.567,89", 1234567.89},
		{"ambiguous lone dot with 3 trailing digits is thousands", "1.234", 1234},
		{"ambiguous lone comma with 3 trailing digits is thousands", "1,234", 1234},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			fakeExt := &extractorprov.Fake{
				ExtractStructuredFn: func(ctx context.Context, text string, schema map[string]interface{}, classifications map[string][]string) (*domain.StructuredExtraction, *domain.ProviderError) {
					return &domain.StructuredExtraction{
						Fields: map[string]interface{}{
							"merchant_name":    "Amazon",
							"amount":           tc.raw,
							"currency":         "USD",
							"transaction_date": recentTxnDate,
						},
						Classifications: map[string]domain.ClassificationResult{
							"transaction_type": {Label: "debit", Confidence: 0.99},
						},
					}, nil
				},
			}

			parser := service.NewTransactionParser(fakeExt, nil, nil, slog.New(slog.NewTextHandler(io.Discard, nil)), nil)
			tx, err := parser.ParseTransaction(context.Background(), "msg1", "You spent 1 USD", recentTxnTime)

			require.NoError(t, err)
			assert.True(t, tx.Amount.Equal(decimal.NewFromFloat(tc.want)), "Amount = %v, want %v", tx.Amount, tc.want)
		})
	}
}

func TestTransactionParser_UnparseableAmountErrorIncludesRawValue(t *testing.T) {
	fakeExt := &extractorprov.Fake{
		ExtractStructuredFn: func(ctx context.Context, text string, schema map[string]interface{}, classifications map[string][]string) (*domain.StructuredExtraction, *domain.ProviderError) {
			return &domain.StructuredExtraction{
				Fields: map[string]interface{}{
					"merchant_name":    "Amazon",
					"amount":           "-", // no digits at all; genuinely unparseable
					"currency":         "USD",
					"transaction_date": recentTxnDate,
				},
				Classifications: map[string]domain.ClassificationResult{
					"transaction_type": {Label: "debit", Confidence: 0.99},
				},
			}, nil
		},
	}

	parser := service.NewTransactionParser(fakeExt, nil, nil, slog.New(slog.NewTextHandler(io.Discard, nil)), nil)
	tx, err := parser.ParseTransaction(context.Background(), "msg1", "1 USD", recentTxnTime)

	require.Error(t, err)
	assert.Nil(t, tx)
	assert.Contains(t, err.Error(), "raw=-", "the raw offending value should be visible for debugging, not swallowed")
}

type fakeCurrencyRepo struct{ currencies []domain.Currency }

func (r *fakeCurrencyRepo) List(ctx context.Context) ([]domain.Currency, error) {
	return r.currencies, nil
}

func (r *fakeCurrencyRepo) FindByCode(ctx context.Context, code string) (*domain.Currency, error) {
	for _, c := range r.currencies {
		if c.Code == code {
			return &c, nil
		}
	}
	return nil, nil
}

func TestTransactionParser_AmountDecimalPlacesPerCurrency(t *testing.T) {
	curService := service.NewCurrencyService(
		&fakeCurrencyRepo{currencies: []domain.Currency{
			{Code: "USD", Symbol: "$", DecimalPlaces: 2},
			{Code: "JPY", Symbol: "¥", DecimalPlaces: 0},
			{Code: "KWD", Symbol: "KD", DecimalPlaces: 3},
		}},
		slog.New(slog.NewTextHandler(io.Discard, nil)),
	)

	cases := []struct {
		name     string
		currency string
		rawAmt   string
		want     float64
	}{
		{"KWD 3-decimal amount is not mistaken for thousands", "KWD", "12.500", 12.5},
		{"KWD trailing count matching neither decimals nor a 3-digit group defaults to decimal", "KWD", "1.2345", 1.2345},
		{"JPY whole-yen thousands grouping", "JPY", "1.234", 1234},
		{"JPY 2-decimal formatted amount is not mistaken for thousands", "JPY", "1500.00", 1500},
		{"USD 2-decimal amount unaffected", "USD", "12.50", 12.5},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			fakeExt := &extractorprov.Fake{
				ExtractStructuredFn: func(ctx context.Context, text string, schema map[string]interface{}, classifications map[string][]string) (*domain.StructuredExtraction, *domain.ProviderError) {
					return &domain.StructuredExtraction{
						Fields: map[string]interface{}{
							"merchant_name":    "Amazon",
							"amount":           tc.rawAmt,
							"currency":         tc.currency,
							"transaction_date": recentTxnDate,
						},
						Classifications: map[string]domain.ClassificationResult{
							"transaction_type": {Label: "debit", Confidence: 0.99},
						},
					}, nil
				},
			}
			parser := service.NewTransactionParser(fakeExt, nil, curService, slog.New(slog.NewTextHandler(io.Discard, nil)), nil)
			tx, err := parser.ParseTransaction(context.Background(), "msg1", "1 USD", recentTxnTime)

			require.NoError(t, err)
			assert.True(t, tx.Amount.Equal(decimal.NewFromFloat(tc.want)), "Amount = %v, want %v", tx.Amount, tc.want)
		})
	}
}

func TestTransactionParser_CurrencyValidation(t *testing.T) {
	curService := service.NewCurrencyService(
		&fakeCurrencyRepo{currencies: []domain.Currency{
			{Code: "USD", Symbol: "$"},
			{Code: "KES", Symbol: "KSh"},
			{Code: "JPY", Symbol: "¥"},
			{Code: "CNY", Symbol: "¥"},
		}},
		slog.New(slog.NewTextHandler(io.Discard, nil)),
	)

	newParser := func(currency string) *service.TransactionParser {
		fakeExt := &extractorprov.Fake{
			ExtractStructuredFn: func(ctx context.Context, text string, schema map[string]interface{}, classifications map[string][]string) (*domain.StructuredExtraction, *domain.ProviderError) {
				return &domain.StructuredExtraction{
					Fields: map[string]interface{}{
						"merchant_name":    "Amazon",
						"amount":           25.50,
						"currency":         currency,
						"transaction_date": recentTxnDate,
					},
					Classifications: map[string]domain.ClassificationResult{
						"transaction_type": {Label: "debit", Confidence: 0.99},
					},
				}, nil
			},
		}
		return service.NewTransactionParser(fakeExt, nil, curService, slog.New(slog.NewTextHandler(io.Discard, nil)), nil)
	}

	t.Run("known code passes through", func(t *testing.T) {
		tx, err := newParser("usd").ParseTransaction(context.Background(), "msg1", "1 USD", recentTxnTime)
		require.NoError(t, err)
		assert.Equal(t, "USD", tx.Currency)
	})

	t.Run("unsupported code is rejected", func(t *testing.T) {
		_, err := newParser("XYZ").ParseTransaction(context.Background(), "msg1", "1 USD", recentTxnTime)
		require.Error(t, err)
		assert.Contains(t, err.Error(), "currency")
	})

	t.Run("symbol resolves to its code", func(t *testing.T) {
		tx, err := newParser("$").ParseTransaction(context.Background(), "msg1", "1 USD", recentTxnTime)
		require.NoError(t, err)
		assert.Equal(t, "USD", tx.Currency)
	})

	t.Run("symbol matching is case-insensitive", func(t *testing.T) {
		tx, err := newParser("ksh").ParseTransaction(context.Background(), "msg1", "1 USD", recentTxnTime)
		require.NoError(t, err)
		assert.Equal(t, "KES", tx.Currency)
	})

	t.Run("symbol shared by multiple currencies is rejected", func(t *testing.T) {
		_, err := newParser("¥").ParseTransaction(context.Background(), "msg1", "1 USD", recentTxnTime)
		require.Error(t, err)
		assert.Contains(t, err.Error(), "currency")
	})
}

type countingCategoryRepo struct{ calls int }

func (r *countingCategoryRepo) List(ctx context.Context) ([]domain.TransactionCategory, error) {
	r.calls++
	return []domain.TransactionCategory{{ID: "1", Name: "Food & Drink"}, {ID: "2", Name: "Transport"}, {ID: "3", Name: "Other"}}, nil
}

func TestTransactionParser_CategoryCache(t *testing.T) {
	repo := &countingCategoryRepo{}
	catService := service.NewCategoryService(repo, slog.New(slog.NewTextHandler(io.Discard, nil)))

	var gotClassifications map[string][]string
	fakeExt := &extractorprov.Fake{
		ExtractStructuredFn: func(ctx context.Context, text string, schema map[string]interface{}, classifications map[string][]string) (*domain.StructuredExtraction, *domain.ProviderError) {
			gotClassifications = classifications
			return &domain.StructuredExtraction{
				Fields: map[string]interface{}{
					"merchant_name":    "Amazon",
					"amount":           25.50,
					"currency":         "USD",
					"transaction_date": recentTxnDate,
				},
				Classifications: map[string]domain.ClassificationResult{
					"transaction_type": {Label: "debit", Confidence: 0.99},
				},
			}, nil
		},
	}

	parser := service.NewTransactionParser(fakeExt, catService, nil, slog.New(slog.NewTextHandler(io.Discard, nil)), nil)
	for i := 0; i < 3; i++ {
		_, err := parser.ParseTransaction(context.Background(), "msg1", "You spent $25.50 at Amazon", recentTxnTime)
		require.NoError(t, err)
	}

	assert.Equal(t, 1, repo.calls, "categories should be fetched once and cached")
	assert.Equal(t, []string{"Food & Drink", "Transport"}, gotClassifications["category"])
}

type describedCategoryRepo struct{}

func (r *describedCategoryRepo) List(ctx context.Context) ([]domain.TransactionCategory, error) {
	return []domain.TransactionCategory{
		{ID: "1", Name: "Food & Drink", Description: ptr("restaurants, cafes, dining, takeaway")},
		{ID: "2", Name: "Transport", Description: ptr("uber, taxi, flights, transit, fuel")},
		{ID: "3", Name: "Other"},
	}, nil
}

// Enrichment/truncation rules are covered by TestCategoryLabel; this proves
// the enriched label resolves back to the right category end-to-end.
func TestTransactionParser_CategoryLabels_EnrichedWithDescription(t *testing.T) {
	repo := &describedCategoryRepo{}
	catService := service.NewCategoryService(repo, slog.New(slog.NewTextHandler(io.Discard, nil)))

	var gotClassifications map[string][]string
	fakeExt := &extractorprov.Fake{
		ExtractStructuredFn: func(ctx context.Context, text string, schema map[string]interface{}, classifications map[string][]string) (*domain.StructuredExtraction, *domain.ProviderError) {
			gotClassifications = classifications
			return &domain.StructuredExtraction{
				Fields: map[string]interface{}{
					"merchant_name":    "Amazon",
					"amount":           25.50,
					"currency":         "USD",
					"transaction_date": recentTxnDate,
				},
				Classifications: map[string]domain.ClassificationResult{
					"transaction_type": {Label: "debit", Confidence: 0.99},
					// Worker echoes the enriched label back verbatim.
					"category": {Label: "Food & Drink (restaurants, cafes, dining, takeaway)", Confidence: 0.9},
				},
			}, nil
		},
	}

	parser := service.NewTransactionParser(fakeExt, catService, nil, slog.New(slog.NewTextHandler(io.Discard, nil)), nil)
	tx, err := parser.ParseTransaction(context.Background(), "msg1", "You spent $25.50 at Amazon", recentTxnTime)
	require.NoError(t, err)

	assert.Contains(t, gotClassifications["category"], "Food & Drink (restaurants, cafes, dining, takeaway)")
	assert.NotContains(t, gotClassifications["category"], "Other", "Other is the fallback, never an offered choice")
	assert.Equal(t, "Food & Drink", tx.Category, "enriched label must resolve back to the canonical DB name")
}

// Other stays in the lookup even though it is never offered, so a stale or
// unexpected echo still resolves instead of falling through to empty.
func TestTransactionParser_OtherStillResolvesWhenEchoed(t *testing.T) {
	catService := service.NewCategoryService(&describedCategoryRepo{}, slog.New(slog.NewTextHandler(io.Discard, nil)))

	fakeExt := &extractorprov.Fake{
		ExtractStructuredFn: func(ctx context.Context, text string, schema map[string]interface{}, classifications map[string][]string) (*domain.StructuredExtraction, *domain.ProviderError) {
			return &domain.StructuredExtraction{
				Fields: map[string]interface{}{
					"merchant_name":    "Amazon",
					"amount":           25.50,
					"currency":         "USD",
					"transaction_date": recentTxnDate,
				},
				Classifications: map[string]domain.ClassificationResult{
					"transaction_type": {Label: "debit", Confidence: 0.99},
					"category":         {Label: "Other", Confidence: 0.9},
				},
			}, nil
		},
	}

	parser := service.NewTransactionParser(fakeExt, catService, nil, slog.New(slog.NewTextHandler(io.Discard, nil)), nil)
	tx, err := parser.ParseTransaction(context.Background(), "msg1", "You spent $25.50 at Amazon", recentTxnTime)
	require.NoError(t, err)
	assert.Equal(t, "Other", tx.Category)
}

type failingCategoryRepo struct{ calls int }

func (r *failingCategoryRepo) List(ctx context.Context) ([]domain.TransactionCategory, error) {
	r.calls++
	return nil, fmt.Errorf("db unavailable")
}

func TestTransactionParser_CategoryCache_BacksOffOnFetchError(t *testing.T) {
	repo := &failingCategoryRepo{}
	catService := service.NewCategoryService(repo, slog.New(slog.NewTextHandler(io.Discard, nil)))

	fakeExt := &extractorprov.Fake{
		ExtractStructuredFn: func(ctx context.Context, text string, schema map[string]interface{}, classifications map[string][]string) (*domain.StructuredExtraction, *domain.ProviderError) {
			return &domain.StructuredExtraction{
				Fields: map[string]interface{}{
					"merchant_name":    "Amazon",
					"amount":           25.50,
					"currency":         "USD",
					"transaction_date": recentTxnDate,
				},
				Classifications: map[string]domain.ClassificationResult{
					"transaction_type": {Label: "debit", Confidence: 0.99},
				},
			}, nil
		},
	}

	parser := service.NewTransactionParser(fakeExt, catService, nil, slog.New(slog.NewTextHandler(io.Discard, nil)), nil)
	for i := 0; i < 3; i++ {
		_, err := parser.ParseTransaction(context.Background(), "msg1", "You spent $25.50 at Amazon", recentTxnTime)
		require.NoError(t, err)
	}

	assert.Equal(t, 1, repo.calls, "a failed fetch should still back off for the cache TTL instead of retrying every call")
}

func TestTransactionParser_TransactionDateFallback(t *testing.T) {
	newParser := func(dateField any) *service.TransactionParser {
		fields := map[string]interface{}{
			"merchant_name": "Amazon",
			"amount":        25.50,
			"currency":      "USD",
		}
		if dateField != nil {
			fields["transaction_date"] = dateField
		}
		fakeExt := &extractorprov.Fake{
			ExtractStructuredFn: func(ctx context.Context, text string, schema map[string]interface{}, classifications map[string][]string) (*domain.StructuredExtraction, *domain.ProviderError) {
				return &domain.StructuredExtraction{
					Fields: fields,
					Classifications: map[string]domain.ClassificationResult{
						"transaction_type": {Label: "debit", Confidence: 0.99},
					},
				}, nil
			},
		}
		return service.NewTransactionParser(fakeExt, nil, nil, slog.New(slog.NewTextHandler(io.Discard, nil)), nil)
	}

	t.Run("missing date falls back to email received time", func(t *testing.T) {
		tx, err := newParser(nil).ParseTransaction(context.Background(), "msg1", "1 USD", recentTxnTime)
		require.NoError(t, err)
		assert.WithinDuration(t, recentTxnTime, tx.TransactionDate, time.Second)
	})

	t.Run("empty date falls back to email received time", func(t *testing.T) {
		tx, err := newParser("").ParseTransaction(context.Background(), "msg1", "1 USD", recentTxnTime)
		require.NoError(t, err)
		assert.WithinDuration(t, recentTxnTime, tx.TransactionDate, time.Second)
	})

	t.Run("unparseable date falls back to email received time", func(t *testing.T) {
		tx, err := newParser("not a date").ParseTransaction(context.Background(), "msg1", "1 USD", recentTxnTime)
		require.NoError(t, err)
		assert.WithinDuration(t, recentTxnTime, tx.TransactionDate, time.Second)
	})

	t.Run("valid model date takes precedence over email received time", func(t *testing.T) {
		modelDate := recentTxnTime.Add(-48 * time.Hour)
		tx, err := newParser(modelDate.Format(time.RFC3339)).ParseTransaction(context.Background(), "msg1", "1 USD", recentTxnTime)
		require.NoError(t, err)
		assert.WithinDuration(t, modelDate, tx.TransactionDate, time.Second)
	})

	t.Run("missing date and zero email time is rejected", func(t *testing.T) {
		_, err := newParser(nil).ParseTransaction(context.Background(), "msg1", "1 USD", time.Time{})
		require.Error(t, err)
		assert.Contains(t, err.Error(), "transaction_date")
	})
}

func TestTransactionParser_NilProvider(t *testing.T) {
	parser := service.NewTransactionParser(nil, nil, nil, slog.New(slog.NewTextHandler(io.Discard, nil)), nil)
	tx, err := parser.ParseTransaction(context.Background(), "msg1", "You spent $25.50 at Amazon", recentTxnTime)

	require.Error(t, err)
	assert.Nil(t, tx)
	assert.Contains(t, err.Error(), "extractor provider is not configured")
}
