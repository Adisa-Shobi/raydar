package service

import (
	"context"
	"fmt"
	"log/slog"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/shobi/raydar-backend/internal/domain"
	"github.com/shobi/raydar-backend/internal/provider/extractor"
)

// Damps averaged model confidences to account for zero-shot overconfidence.
const confidenceDamping = 0.7

// Categories are a small, rarely-changing reference table; cache them so
// backlog processing doesn't issue a DB read per parsed email.
const categoryCacheTTL = 5 * time.Minute

var transactionExtractionSchema = map[string]any{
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
}

// TransactionParser encapsulates the ML-based transaction data extraction logic.
type TransactionParser struct {
	extractor       extractor.Provider
	categoryService *CategoryService
	logger          *slog.Logger

	catMu        sync.Mutex
	catNames     []string
	catFetchedAt time.Time
}

// NewTransactionParser creates a new ML-driven transaction parser.
func NewTransactionParser(ext extractor.Provider, catService *CategoryService, logger *slog.Logger) *TransactionParser {
	return &TransactionParser{
		extractor:       ext,
		categoryService: catService,
		logger:          logger,
	}
}

// ParseTransaction extracts transaction data from an email body using the ML worker
// and applies Go-side post-processing (e.g. converting currency symbols, coercing types).
// messageID is used only to correlate the raw ML response with the email in logs.
func (p *TransactionParser) ParseTransaction(ctx context.Context, messageID, emailBody string) (*domain.ExtractedTransaction, error) {
	if p.extractor == nil {
		return nil, fmt.Errorf("extractor provider is not configured")
	}

	categoryNames := p.getValidCategoryNames(ctx)
	classifications := map[string][]string{
		"transaction_type": {"debit", "credit", "reversal"},
	}
	// Worker rejects classification tasks with fewer than 2 labels.
	if len(categoryNames) >= 2 {
		classifications["category"] = categoryNames
	}

	_, cleanText, _ := CleanForNLP(emailBody)

	res, err := p.extractor.ExtractStructured(ctx, cleanText, transactionExtractionSchema, classifications)
	if err != nil {
		return nil, fmt.Errorf("failed to extract structured data: %w", err)
	}

	p.logger.DebugContext(ctx, "ml extraction response",
		"message_id", messageID, "fields", res.Fields, "classifications", res.Classifications)

	return parseStructuredResult(res, categoryNames)
}

func (p *TransactionParser) getValidCategoryNames(ctx context.Context) []string {
	if p.categoryService == nil {
		return nil
	}
	// Holding the lock through the fetch also collapses concurrent refreshes
	// into a single DB read.
	p.catMu.Lock()
	defer p.catMu.Unlock()
	if !p.catFetchedAt.IsZero() && time.Since(p.catFetchedAt) < categoryCacheTTL {
		return p.catNames
	}
	cats, err := p.categoryService.ListCategories(ctx)
	// Stamp the attempt whether or not it succeeded, so a DB outage gets the
	// same TTL backoff as a healthy cache instead of retrying on every call.
	p.catFetchedAt = time.Now()
	if err != nil {
		return p.catNames // serve stale (possibly nil) rather than dropping the category task
	}
	seen := make(map[string]bool)
	names := make([]string, 0, len(cats))
	for _, c := range cats {
		key := strings.ToLower(strings.TrimSpace(c.Name))
		if key == "" || seen[key] {
			continue
		}
		seen[key] = true
		names = append(names, c.Name)
	}
	p.catNames = names
	p.catFetchedAt = time.Now()
	return names
}

func parseStructuredResult(res *domain.StructuredExtraction, validCategories []string) (*domain.ExtractedTransaction, error) {
	tx := &domain.ExtractedTransaction{}

	if v, ok := res.Fields["amount"]; ok {
		tx.Amount = parseAmount(v)
	}
	if v, ok := res.Fields["currency"].(string); ok {
		tx.Currency = v
	}
	if v, ok := res.Fields["merchant_name"].(string); ok {
		tx.MerchantName = v
		tx.RawMerchantName = v
	}
	if v, ok := res.Fields["description"].(string); ok {
		tx.Description = v
	}

	if tt, ok := res.Classifications["transaction_type"]; ok {
		tx.TransactionType = resolveTransactionType(tt.Label)
	}

	if cat, ok := res.Classifications["category"]; ok {
		tx.Category = resolveCategory(cat.Label, validCategories)
	}

	if v, ok := res.Fields["transaction_date"].(string); ok && v != "" {
		tx.TransactionDate = parseDate(v)
	}

	tx.Confidence = calculateDampedConfidence(res)

	if err := validateExtractedTransaction(tx); err != nil {
		return nil, err
	}

	return tx, nil
}

func parseAmount(val any) float64 {
	switch v := val.(type) {
	case float64:
		return v
	case string:
		cleanStr := strings.ReplaceAll(strings.TrimSpace(v), ",", "")
		if parsed, err := strconv.ParseFloat(cleanStr, 64); err == nil {
			return parsed
		}
	}
	return 0
}

func resolveTransactionType(label string) string {
	t := strings.ToLower(strings.TrimSpace(label))
	if t == "debit" || t == "credit" || t == "reversal" {
		return t
	}
	return ""
}

func resolveCategory(label string, validCategories []string) string {
	catLower := strings.ToLower(strings.TrimSpace(label))
	for _, validCat := range validCategories {
		if strings.ToLower(validCat) == catLower {
			return validCat
		}
	}
	return ""
}

func parseDate(val string) time.Time {
	if t, err := time.Parse(time.RFC3339, val); err == nil {
		return t
	} else if t, err := time.Parse(time.DateOnly, val); err == nil {
		return t
	}
	return time.Time{}
}

func calculateDampedConfidence(res *domain.StructuredExtraction) float64 {
	var totalConf float64
	var count int
	for _, conf := range res.Confidences {
		totalConf += conf
		count++
	}
	for _, cls := range res.Classifications {
		totalConf += cls.Confidence
		count++
	}
	if count > 0 {
		return (totalConf / float64(count)) * confidenceDamping
	}
	return 0
}

func validateExtractedTransaction(tx *domain.ExtractedTransaction) error {
	if tx.Amount <= 0 {
		return fmt.Errorf("AI extraction missing required field: amount")
	}
	if tx.Currency == "" {
		return fmt.Errorf("AI extraction missing required field: currency")
	}
	if tx.TransactionDate.IsZero() {
		return fmt.Errorf("AI extraction missing required field: transaction_date")
	}
	if tx.TransactionType == "" {
		return fmt.Errorf("AI extraction missing required field: transaction_type")
	}
	return nil
}
