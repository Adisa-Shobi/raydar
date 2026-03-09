package domain

import "time"

type Transaction struct {
	ID                    string
	UserID                string
	SenderConfigurationID string
	EmailMessageID        string
	Amount                float64
	OriginalCurrency      string
	RawMerchantName       *string
	MerchantName          *string
	Description           *string
	TransactionDate       time.Time
	Category              *string
	Subcategory           *string
	PaymentMethod         string
	IsRecurring           bool
	ConfidenceScore       float64
	ParsingMethod         string
	ReviewStatus          string
	CreatedAt             time.Time
	UpdatedAt             time.Time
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
	ConfidenceScore       float64
	ParsingMethod         string
	Category              *string
}
