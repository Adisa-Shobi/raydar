package domain

import (
	"encoding/json"
	"time"
)

type ParsingTemplate struct {
	ID                 string
	ProviderName       string
	BankEmail          string
	Version            int
	IsCurrent          bool
	IsPublished        bool
	CategoryDefault    *string
	LogoURL            *string
	ParsingRules       json.RawMessage
	Regions            []string // populated by JOIN, not stored on template
	TransactionType    string   // "credit" | "debit" | "reversal"
	SourceSubmissionID *string
	CreatedAt          time.Time
}

type ParsingRules struct {
	AmountPattern      string             `json:"amount_pattern"`
	MerchantExtraction MerchantExtraction `json:"merchant_extraction"`
	DateFormats        []string           `json:"date_formats"`
	Currency           *string            `json:"currency"`
	CurrencyPattern    *string            `json:"currency_pattern,omitempty"`
	TypePattern        *string            `json:"type_pattern,omitempty"`
	TypeDefault        *string            `json:"type_default,omitempty"`
}

type MerchantExtraction struct {
	Type    string `json:"type"`
	Pattern string `json:"pattern"`
}
