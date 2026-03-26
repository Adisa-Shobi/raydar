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
	CurrencySymbol        string
	DecimalPlaces         int
	RawMerchantName       *string
	MerchantName          *string
	Description           *string
	TransactionDate       time.Time
	Category              string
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
	Query                 string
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
	Category              string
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
	CorrectedAmount   *float64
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
