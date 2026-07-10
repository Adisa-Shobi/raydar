package dto

import (
	"time"

	"github.com/shobi/raydar-backend/internal/domain"
	"github.com/shobi/raydar-backend/internal/money"
)

// TransactionResponse is the shared transaction DTO used by all handler packages.
// Amounts are transmitted as strings, not JSON numbers — a JSON number is an
// IEEE-754 double on the client and would silently reintroduce float imprecision.
type TransactionResponse struct {
	ID                     string   `json:"id"`
	UserID                 string   `json:"user_id"`
	SenderConfigurationID  string   `json:"sender_configuration_id"`
	EmailMessageID         string   `json:"email_message_id"`
	Amount                 string   `json:"amount"`
	OriginalCurrency       string   `json:"original_currency"`
	ConvertedAmount        *string  `json:"converted_amount,omitempty"`
	ConvertedCurrency      *string  `json:"converted_currency,omitempty"`
	ConvertedSymbol        *string  `json:"converted_symbol,omitempty"`
	ConvertedDecimalPlaces *int     `json:"converted_decimal_places,omitempty"`
	ExchangeRate           *float64 `json:"exchange_rate,omitempty"`
	ExchangeRateSource     *string  `json:"exchange_rate_source,omitempty"`
	RateTimestamp          *string  `json:"rate_timestamp,omitempty"`
	CurrencySymbol         string   `json:"currency_symbol"`
	DecimalPlaces          int      `json:"decimal_places"`
	RawMerchantName        *string  `json:"raw_merchant_name,omitempty"`
	MerchantName           *string  `json:"merchant_name,omitempty"`
	Description            *string  `json:"description,omitempty"`
	TransactionDate        string   `json:"transaction_date"`
	Category               string   `json:"category"`
	Subcategory            *string  `json:"subcategory,omitempty"`
	PaymentMethod          string   `json:"payment_method"`
	IsRecurring            bool     `json:"is_recurring"`
	TransactionType        string   `json:"transaction_type"`
	ConfidenceScore        float64  `json:"confidence_score"`
	ParsingMethod          string   `json:"parsing_method"`
	ReviewStatus           string   `json:"review_status"`
	ReviewedAt             *string  `json:"reviewed_at,omitempty"`
	CreatedAt              string   `json:"created_at"`
	UpdatedAt              string   `json:"updated_at"`
}

func FormatTimePtr(t *time.Time) *string {
	if t == nil {
		return nil
	}
	s := t.Format(time.RFC3339)
	return &s
}

func ToTransactionResponse(txn *domain.Transaction) TransactionResponse {
	dp := int32(txn.DecimalPlaces)
	var convertedAmount *string
	var convertedSymbol *string
	var convertedDecimalPlaces *int
	if txn.ConvertedAmount.Valid {
		s := money.Format(txn.ConvertedAmount.Decimal, int32(txn.ConvertedDecimalPlaces))
		convertedAmount = &s
		convertedSymbol = &txn.ConvertedSymbol
		convertedDecimalPlaces = &txn.ConvertedDecimalPlaces
	}
	return TransactionResponse{
		ID:                     txn.ID,
		UserID:                 txn.UserID,
		SenderConfigurationID:  txn.SenderConfigurationID,
		EmailMessageID:         txn.EmailMessageID,
		Amount:                 money.Format(txn.Amount, dp),
		OriginalCurrency:       txn.OriginalCurrency,
		ConvertedAmount:        convertedAmount,
		ConvertedCurrency:      txn.ConvertedCurrency,
		ConvertedSymbol:        convertedSymbol,
		ConvertedDecimalPlaces: convertedDecimalPlaces,
		ExchangeRate:           txn.ExchangeRate,
		ExchangeRateSource:     txn.ExchangeRateSource,
		RateTimestamp:          FormatTimePtr(txn.RateTimestamp),
		CurrencySymbol:         txn.CurrencySymbol,
		DecimalPlaces:          txn.DecimalPlaces,
		RawMerchantName:        txn.RawMerchantName,
		MerchantName:           txn.MerchantName,
		Description:            txn.Description,
		TransactionDate:        txn.TransactionDate.Format(time.RFC3339),
		Category:               txn.Category,
		Subcategory:            txn.Subcategory,
		PaymentMethod:          txn.PaymentMethod,
		IsRecurring:            txn.IsRecurring,
		TransactionType:        txn.TransactionType,
		ConfidenceScore:        txn.ConfidenceScore,
		ParsingMethod:          txn.ParsingMethod,
		ReviewStatus:           txn.ReviewStatus,
		ReviewedAt:             FormatTimePtr(txn.ReviewedAt),
		CreatedAt:              txn.CreatedAt.Format(time.RFC3339),
		UpdatedAt:              txn.UpdatedAt.Format(time.RFC3339),
	}
}
