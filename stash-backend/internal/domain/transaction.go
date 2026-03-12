package domain

import "time"

type Transaction struct {
	ID                    string
	UserID                string
	SenderConfigurationID string
	EmailMessageID        string
	Amount                float64
	OriginalCurrency      string
	ConvertedAmount       *float64
	ConvertedCurrency     *string
	ExchangeRate          *float64
	ExchangeRateSource    *string
	RateTimestamp         *time.Time
	RawMerchantName       *string
	MerchantName          *string
	Description           *string
	TransactionDate       time.Time
	Category              *string
	Subcategory           *string
	PaymentMethod         string
	IsRecurring           bool
	TransactionType       string
	ConfidenceScore       float64
	ParsingMethod         string
	ReviewStatus          string
	CorrectedCategory     *string
	CorrectedAmount       *float64
	ReviewedAt            *time.Time
	CreatedAt             time.Time
	UpdatedAt             time.Time
}

type TransactionFilters struct {
	SenderConfigurationID string
	Category              string
	DateFrom              *time.Time
	DateTo                *time.Time
	MinAmount             *float64
	MaxAmount             *float64
}

type CreateTransactionParams struct {
	UserID                string
	SenderConfigurationID string
	EmailMessageID        string
	Amount                float64
	OriginalCurrency      string
	RawMerchantName       string
	MerchantName          string
	Description           string
	TransactionDate       time.Time
	PaymentMethod         string
	IsRecurring           bool
	TransactionType       string
	ConfidenceScore       float64
	ParsingMethod         string
	Category              *string
}
