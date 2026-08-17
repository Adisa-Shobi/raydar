package domain

import (
	"encoding/json"
	"strings"
	"time"
)

// NormalizeBankEmail lowercases and trims whitespace from a bank email
// to ensure consistent matching in the database.
func NormalizeBankEmail(s string) string {
	return strings.ToLower(strings.TrimSpace(s))
}

const (
	TxTypeCredit   = "credit"
	TxTypeDebit    = "debit"
	TxTypeReversal = "reversal"
	TxTypeFailed   = "failed"
)

var ValidTransactionTypes = []string{TxTypeCredit, TxTypeDebit, TxTypeReversal, TxTypeFailed}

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
	SourceSubmissionID *string
	CreatedAt          time.Time
}

type ParsingRules struct {
	// Shared extraction base — a variant inherits any field it omits.
	AmountPattern      string             `json:"amount_pattern"`
	MerchantExtraction MerchantExtraction `json:"merchant_extraction"`
	DateFormats        []string           `json:"date_formats"`
	Currency           *string            `json:"currency,omitempty"`
	CurrencyPattern    *string            `json:"currency_pattern,omitempty"`
	Variants           []TypeVariant      `json:"variants"`
}

// One extractor per transaction type. Discriminator decides whether an email
// IS this type; the rest extract it. A nil Discriminator = the catch-all
// fallback (lowest priority), for banks that don't distinguish types.
type TypeVariant struct {
	Type               string              `json:"type"`          // credit|debit|reversal — the label
	Discriminator      *string             `json:"discriminator"` // nil = fallback
	AmountPattern      *string             `json:"amount_pattern,omitempty"`
	MerchantExtraction *MerchantExtraction `json:"merchant_extraction,omitempty"`
	DateFormats        []string            `json:"date_formats,omitempty"`
	Currency           *string             `json:"currency,omitempty"`
	CurrencyPattern    *string             `json:"currency_pattern,omitempty"`
}

type MerchantExtraction struct {
	Type    string `json:"type"`
	Pattern string `json:"pattern"`
}
