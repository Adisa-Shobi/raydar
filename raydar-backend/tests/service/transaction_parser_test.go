package service_test

import (
	"context"
	"fmt"
	"io"
	"log/slog"
	"testing"

	"github.com/shobi/raydar-backend/internal/domain"
	"github.com/shobi/raydar-backend/internal/service"
	"github.com/shobi/raydar-backend/tests/testhelpers/extractorprov"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestTransactionParser_Success(t *testing.T) {
	fakeExt := &extractorprov.Fake{
		ExtractStructuredFn: func(ctx context.Context, text string, schema map[string]interface{}, classifications map[string][]string) (*domain.StructuredExtraction, *domain.ProviderError) {
			return &domain.StructuredExtraction{
				Fields: map[string]interface{}{
					"merchant_name":    "Amazon",
					"amount":           25.50,
					"currency":         "USD",
					"transaction_date": "2023-10-27T10:00:00Z",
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

	parser := service.NewTransactionParser(fakeExt, nil, slog.New(slog.NewTextHandler(io.Discard, nil)))
	tx, err := parser.ParseTransaction(context.Background(), "msg1", "You spent $25.50 at Amazon")

	require.NoError(t, err)
	assert.NotNil(t, tx)
	assert.Equal(t, "Amazon", tx.MerchantName)
	assert.Equal(t, 25.50, tx.Amount)
	assert.Equal(t, "USD", tx.Currency)
	assert.Equal(t, "debit", tx.TransactionType)
	// avg(0.9, 0.99, 0.8) * 0.7
	assert.InDelta(t, 0.6277, tx.Confidence, 0.001)
}

type countingCategoryRepo struct{ calls int }

func (r *countingCategoryRepo) List(ctx context.Context) ([]domain.TransactionCategory, error) {
	r.calls++
	return []domain.TransactionCategory{{ID: "1", Name: "Food & Drink"}, {ID: "2", Name: "Other"}}, nil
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
					"amount":           25.50,
					"currency":         "USD",
					"transaction_date": "2023-10-27T10:00:00Z",
				},
				Classifications: map[string]domain.ClassificationResult{
					"transaction_type": {Label: "debit", Confidence: 0.99},
				},
			}, nil
		},
	}

	parser := service.NewTransactionParser(fakeExt, catService, slog.New(slog.NewTextHandler(io.Discard, nil)))
	for i := 0; i < 3; i++ {
		_, err := parser.ParseTransaction(context.Background(), "msg1", "You spent $25.50 at Amazon")
		require.NoError(t, err)
	}

	assert.Equal(t, 1, repo.calls, "categories should be fetched once and cached")
	assert.Equal(t, []string{"Food & Drink", "Other"}, gotClassifications["category"])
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
					"amount":           25.50,
					"currency":         "USD",
					"transaction_date": "2023-10-27T10:00:00Z",
				},
				Classifications: map[string]domain.ClassificationResult{
					"transaction_type": {Label: "debit", Confidence: 0.99},
				},
			}, nil
		},
	}

	parser := service.NewTransactionParser(fakeExt, catService, slog.New(slog.NewTextHandler(io.Discard, nil)))
	for i := 0; i < 3; i++ {
		_, err := parser.ParseTransaction(context.Background(), "msg1", "You spent $25.50 at Amazon")
		require.NoError(t, err)
	}

	assert.Equal(t, 1, repo.calls, "a failed fetch should still back off for the cache TTL instead of retrying every call")
}

func TestTransactionParser_NilProvider(t *testing.T) {
	parser := service.NewTransactionParser(nil, nil, slog.New(slog.NewTextHandler(io.Discard, nil)))
	tx, err := parser.ParseTransaction(context.Background(), "msg1", "You spent $25.50 at Amazon")

	require.Error(t, err)
	assert.Nil(t, tx)
	assert.Contains(t, err.Error(), "extractor provider is not configured")
}
