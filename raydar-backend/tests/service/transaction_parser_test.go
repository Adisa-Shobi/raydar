package service_test

import (
	"context"
	"testing"

	"github.com/shobi/raydar-backend/internal/domain"
	"github.com/shobi/raydar-backend/internal/service"
	"github.com/shobi/raydar-backend/tests/testhelpers/extractorprov"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestTransactionParser_Success(t *testing.T) {
	fakeExt := &extractorprov.Fake{
		ExtractStructuredFn: func(ctx context.Context, text string, schema map[string]interface{}) (map[string]interface{}, *domain.ProviderError) {
			return map[string]interface{}{
				"merchant_name":    "Amazon",
				"amount":           25.50,
				"currency":         "USD",
				"transaction_type": "debit",
				"transaction_date": "2023-10-27T10:00:00Z",
			}, nil
		},
	}

	parser := service.NewTransactionParser(fakeExt)
	tx, err := parser.ParseTransaction(context.Background(), "You spent $25.50 at Amazon")

	require.NoError(t, err)
	assert.NotNil(t, tx)
	assert.Equal(t, "Amazon", tx.MerchantName)
	assert.Equal(t, 25.50, tx.Amount)
	assert.Equal(t, "USD", tx.Currency)
	assert.Equal(t, "debit", tx.TransactionType)
}

func TestTransactionParser_NilProvider(t *testing.T) {
	parser := service.NewTransactionParser(nil)
	tx, err := parser.ParseTransaction(context.Background(), "You spent $25.50 at Amazon")

	require.Error(t, err)
	assert.Nil(t, tx)
	assert.Contains(t, err.Error(), "extractor provider is not configured")
}
