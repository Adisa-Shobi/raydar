package template

import (
	"encoding/json"
	"time"

	"github.com/shobi/raydar-backend/internal/domain"
	"github.com/shobi/raydar-backend/internal/handler/admin/dto"
	"github.com/shobi/raydar-backend/internal/repository/parsingfailure"
)

// --- Request DTOs ---

type createRequest struct {
	ProviderName    string           `json:"provider_name"    validate:"required"`
	BankEmail       string           `json:"bank_email"       validate:"required,email"`
	CategoryDefault *string          `json:"category_default"`
	LogoURL         *string          `json:"logo_url"`
	Regions         []string         `json:"regions"`
	Rules           dto.RulesRequest `json:"rules"            validate:"required"`
}

type updateRequest struct {
	ProviderName    string           `json:"provider_name"    validate:"required"`
	CategoryDefault *string          `json:"category_default"`
	LogoURL         *string          `json:"logo_url"`
	Regions         []string         `json:"regions"`
	Rules           dto.RulesRequest `json:"rules"            validate:"required"`
}

// testRequest mirrors domain.EmailMessage so the test endpoint runs under
// identical conditions to the real ingestion pipeline.
type testRequest struct {
	From       string    `json:"from"        validate:"required"`
	Subject    string    `json:"subject"`
	Body       string    `json:"body"        validate:"required"`
	ReceivedAt time.Time `json:"received_at"`
}

// --- Response DTOs ---

type templateResponse struct {
	ID              string          `json:"id"`
	ProviderName    string          `json:"provider_name"`
	BankEmail       string          `json:"bank_email"`
	Version         int             `json:"version"`
	IsCurrent       bool            `json:"is_current"`
	IsPublished     bool            `json:"is_published"`
	CategoryDefault *string         `json:"category_default,omitempty"`
	LogoURL         *string         `json:"logo_url,omitempty"`
	Regions         []string        `json:"regions"`
	Rules           json.RawMessage `json:"rules"`
	CreatedAt       string          `json:"created_at"`
}

type testResponse struct {
	Amount          string    `json:"amount"`
	Currency        string    `json:"currency"`
	MerchantName    string    `json:"merchant_name"`
	RawMerchantName string    `json:"raw_merchant_name"`
	TransactionDate time.Time `json:"transaction_date"`
	TransactionType string    `json:"transaction_type"`
	Description     string    `json:"description"`
	Category        string    `json:"category"`
	PaymentMethod   string    `json:"payment_method"`
	IsRecurring     bool      `json:"is_recurring"`
	Confidence      float64   `json:"confidence"`
}

type failureResponse struct {
	ID             string    `json:"id"`
	EmailMessageID string    `json:"email_message_id"`
	ErrorType      string    `json:"error_type"`
	ErrorMessage   string    `json:"error_message"`
	CreatedAt      time.Time `json:"created_at"`
}

type statsResponse struct {
	TotalParsed    int               `json:"total_parsed"`
	Corrected      int               `json:"corrected"`
	Rejected       int               `json:"rejected"`
	CorrectionRate float64           `json:"correction_rate"`
	RejectionRate  float64           `json:"rejection_rate"`
	Failures7d     int               `json:"failures_7d"`
	Failures30d    int               `json:"failures_30d"`
	RecentFailures []failureResponse `json:"recent_failures"`
}

func toTemplateResponse(t *domain.ParsingTemplate) templateResponse {
	regions := t.Regions
	if regions == nil {
		regions = []string{}
	}
	return templateResponse{
		ID:              t.ID,
		ProviderName:    t.ProviderName,
		BankEmail:       t.BankEmail,
		Version:         t.Version,
		IsCurrent:       t.IsCurrent,
		IsPublished:     t.IsPublished,
		CategoryDefault: t.CategoryDefault,
		LogoURL:         t.LogoURL,
		Regions:         regions,
		Rules:           t.ParsingRules,
		CreatedAt:       t.CreatedAt.Format(time.RFC3339),
	}
}

func toFailureResponse(f parsingfailure.Failure) failureResponse {
	return failureResponse{
		ID:             f.ID,
		EmailMessageID: f.EmailMessageID,
		ErrorType:      f.ErrorType,
		ErrorMessage:   f.ErrorMessage,
		CreatedAt:      f.CreatedAt,
	}
}
