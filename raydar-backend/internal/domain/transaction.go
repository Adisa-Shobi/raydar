package domain

import (
	"time"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"
)

type Transaction struct {
	ID                     string
	UserID                 string
	SenderConfigurationID  string
	TemplateID             *string
	EmailMessageID         string
	Amount                 decimal.Decimal
	OriginalCurrency       string
	ConvertedAmount        decimal.NullDecimal
	ConvertedCurrency      *string
	ConvertedSymbol        string
	ConvertedDecimalPlaces int
	ExchangeRate           *float64
	ExchangeRateSource     *string
	RateTimestamp          *time.Time
	CurrencySymbol         string
	DecimalPlaces          int
	RawMerchantName        *string
	MerchantName           *string
	Description            *string
	TransactionDate        time.Time
	Category               string
	Subcategory            *string
	PaymentMethod          string
	IsRecurring            bool
	TransactionType        string
	ConfidenceScore        float64
	ParsingMethod          string
	ReviewStatus           string
	ReviewedAt             *time.Time
	CreatedAt              time.Time
	UpdatedAt              time.Time
}

type TransactionFilters struct {
	Query                 string
	SenderConfigurationID string
	Category              string
	DateFrom              *time.Time
	DateTo                *time.Time
	MinAmount             decimal.NullDecimal
	MaxAmount             decimal.NullDecimal
}

type CreateTransactionParams struct {
	UserID                string
	SenderConfigurationID string
	TemplateID            *string
	EmailMessageID        string
	Amount                decimal.Decimal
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
	Category              string
}

// CreateManualTransactionParams is a hand-entered transaction: no source
// email, no sender configuration (iOS Shortcut, in-app quick-add sheet).
type CreateManualTransactionParams struct {
	UserID        string
	ClientEntryID uuid.UUID
	Amount        decimal.Decimal
	Currency      string
	Category      *string
	MerchantName  *string
	OccurredAt    time.Time
	// Empty means the column default, 'debit'.
	TransactionType string
}

type ReviewStatus string

const (
	ReviewStatusPending   ReviewStatus = "pending"
	ReviewStatusApproved  ReviewStatus = "approved"
	ReviewStatusCorrected ReviewStatus = "corrected"
	ReviewStatusRejected  ReviewStatus = "rejected"
)

type ReviewAction string

const (
	ReviewActionApprove ReviewAction = "approve"
	ReviewActionCorrect ReviewAction = "correct"
	ReviewActionReject  ReviewAction = "reject"
)

var actionToStatus = map[ReviewAction]ReviewStatus{
	ReviewActionApprove: ReviewStatusApproved,
	ReviewActionCorrect: ReviewStatusCorrected,
	ReviewActionReject:  ReviewStatusRejected,
}

func (a ReviewAction) IsValid() bool {
	_, ok := actionToStatus[a]
	return ok
}

func (a ReviewAction) ReviewStatus() ReviewStatus {
	return actionToStatus[a]
}

type ReviewTransactionParams struct {
	Action            ReviewAction
	CorrectedCategory *string
	CorrectedAmount   decimal.NullDecimal
	CorrectedMerchant *string
}

type MerchantCategoryLookup struct {
	ID                     string
	MerchantNameNormalized string
	Category               string
	Subcategory            *string
	Source                 string
	CorrectionCount        int
	Confidence             float64
	CreatedAt              time.Time
	UpdatedAt              time.Time
}
