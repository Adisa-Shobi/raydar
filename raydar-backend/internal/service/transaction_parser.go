package service

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/shobi/raydar-backend/internal/domain"
	"github.com/shobi/raydar-backend/internal/provider/extractor"
)

// TransactionParser encapsulates the ML-based transaction data extraction logic.
type TransactionParser struct {
	extractor extractor.Provider
}

// NewTransactionParser creates a new ML-driven transaction parser.
func NewTransactionParser(ext extractor.Provider) *TransactionParser {
	return &TransactionParser{
		extractor: ext,
	}
}

// ParseTransaction extracts transaction data from an email body using the ML worker
// and applies Go-side post-processing (e.g. converting currency symbols, coercing types).
func (p *TransactionParser) ParseTransaction(ctx context.Context, emailBody string) (*domain.ExtractedTransaction, error) {
	// Define the schema representing the fields we want to extract
	schema := map[string]any{
		"amount": map[string]any{
			"type":        "float",
			"description": "The transaction amount, e.g. 15.99. Ignore commas.",
		},
		"currency": map[string]any{
			"type":        "str",
			"description": "The currency of the transaction, e.g. USD, EUR, GBP. Convert symbols to 3-letter codes.",
		},
		"merchant_name": map[string]any{
			"type":        "str",
			"description": "The name of the merchant or sender.",
		},
		"transaction_date": map[string]any{
			"type":        "str",
			"description": "The date of the transaction in ISO8601 format (YYYY-MM-DDTHH:MM:SSZ).",
		},
		"description": map[string]any{
			"type":        "str",
			"description": "Any description, reference, or note attached to the transaction.",
		},
		"transaction_type": map[string]any{
			"type":        "str",
			"description": "Must be exactly 'debit' or 'credit'.",
		},
	}

	if p.extractor == nil {
		return nil, fmt.Errorf("extractor provider is not configured")
	}

	_, cleanText, _ := CleanForNLP(emailBody)

	res, err := p.extractor.ExtractStructured(ctx, cleanText, schema)
	if err != nil {
		return nil, fmt.Errorf("failed to extract structured data: %w", err)
	}

	tx := &domain.ExtractedTransaction{}

	if v, ok := res["amount"].(float64); ok {
		tx.Amount = v
	}
	if v, ok := res["currency"].(string); ok {
		tx.Currency = v
	}
	if v, ok := res["merchant_name"].(string); ok {
		tx.MerchantName = v
		tx.RawMerchantName = v // Default raw to the same as parsed
	}
	if v, ok := res["description"].(string); ok {
		tx.Description = v
	}
	if v, ok := res["transaction_type"].(string); ok {
		switch strings.ToLower(strings.TrimSpace(v)) {
		case "debit":
			tx.TransactionType = "debit"
		case "credit":
			tx.TransactionType = "credit"
		}
	}
	if v, ok := res["transaction_date"].(string); ok && v != "" {
		if t, err := time.Parse(time.RFC3339, v); err == nil {
			tx.TransactionDate = t
		} else if t, err := time.Parse(time.DateOnly, v); err == nil {
			tx.TransactionDate = t
		}
	}

	if tx.Amount <= 0 {
		return nil, fmt.Errorf("AI extraction missing required field: amount")
	}
	if tx.Currency == "" {
		return nil, fmt.Errorf("AI extraction missing required field: currency")
	}
	if tx.TransactionDate.IsZero() {
		return nil, fmt.Errorf("AI extraction missing required field: transaction_date")
	}
	if tx.TransactionType == "" {
		return nil, fmt.Errorf("AI extraction missing required field: transaction_type")
	}

	return tx, nil
}
