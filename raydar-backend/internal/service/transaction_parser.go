package service

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"regexp"
	"slices"
	"strings"
	"sync"
	"time"
	"unicode/utf8"

	"github.com/shopspring/decimal"

	"github.com/shobi/raydar-backend/internal/core/featureflags"
	"github.com/shobi/raydar-backend/internal/domain"
	"github.com/shobi/raydar-backend/internal/provider/extractor"
)

// Damps averaged model confidences to account for zero-shot overconfidence.
const confidenceDamping = 0.7

// Categories and currencies are small, rarely-changing reference tables;
// cache them so backlog processing doesn't issue a DB read per parsed email.
const referenceDataCacheTTL = 5 * time.Minute

// referenceDataFailureBackoff is the shorter TTL applied when a refresh
// fails. A failed fetch still leaves a stale (possibly zero-value) lookup in
// place, and for currency a zero-value lookup means validation is skipped
// entirely (see resolveCurrency) — backing that off for the full 5-minute
// TTL would silently disable currency validation for 5 minutes on a single
// transient DB blip. A short backoff still collapses retries during a real
// outage without extending the unvalidated window past what's necessary.
const referenceDataFailureBackoff = 30 * time.Second

// Mirrors ml-worker's validate_classifications (app/models/schemas.py).
const (
	maxClassificationLabels   = 64
	maxClassificationLabelLen = 128
)

var transactionExtractionSchema = map[string]any{
	"amount": map[string]any{
		"type":        "str",
		"description": "The transaction amount exactly as written, with its currency symbol/code if adjacent (e.g. $4.00, KES 5,500.00). NOT balance, fee, or VAT.",
	},
	"currency": map[string]any{
		"type":        "str",
		"description": "Currency symbol or code exactly as written ($, £, ₦, €, KES, RWF, CAD). Do not convert.",
	},
	"merchant_name": map[string]any{
		"type":        "str",
		"description": "The specific external business, website, commercial platform, or person who is the counterparty receiving or sending the transaction funds.",
	},
	"transaction_date": map[string]any{
		"type":        "str",
		"description": "Transaction date as written (e.g. 1 Jul 2026, 2026-07-01, 14/11/22 02:18). NOT reference/transfer IDs even if they contain digits (T-20260701-884422 is a ref, not a date).",
	},
	"description": map[string]any{
		"type":        "str",
		"description": "The specific item, service paid for, or exact reason for the transaction.",
	},
}

// TransactionParser encapsulates the ML-based transaction data extraction logic.
type TransactionParser struct {
	extractor       extractor.Provider
	categoryService *CategoryService
	currencyService *CurrencyService
	logger          *slog.Logger
	ff              featureflags.FeatureFlags

	catMu           sync.Mutex
	catLookup       categoryLookup
	catFetchedAt    time.Time
	catLastFetchErr bool

	curMu           sync.Mutex
	curLookup       currencyLookup
	heuristicCache  *CurrencyHeuristic
	curFetchedAt    time.Time
	curLastFetchErr bool
}

// categoryLookup is the cached view of transaction categories: names (in DB
// order, for the classifier's label list) plus an O(1) case-insensitive
// index back to the canonical name for resolving the model's answer.
type categoryLookup struct {
	names   []string
	byLower map[string]string // lowercased name -> canonical name
}

// currencyLookup is the cached, validated view of supported_currencies used to
// resolve a model-reported currency field that may come back as either a
// 3-letter code or a raw symbol (since the parser is extracting from
// freeform email text, not a structured source). Both codes and symbols are
// merged into one map so resolution is a single O(1) lookup.
type currencyLookup struct {
	byLabel       map[string]string // uppercased code or symbol -> canonical code; ambiguous symbols shared by >1 currency are omitted
	decimalPlaces map[string]int    // canonical code -> minor-unit decimal places (USD=2, JPY=0, KWD=3, ...)
}

// NewTransactionParser creates a new ML-driven transaction parser.
func NewTransactionParser(ext extractor.Provider, catService *CategoryService, curService *CurrencyService, logger *slog.Logger, ff featureflags.FeatureFlags) *TransactionParser {
	return &TransactionParser{
		extractor:       ext,
		categoryService: catService,
		currencyService: curService,
		logger:          logger,
		ff:              ff,
	}
}

// ParseTransaction extracts transaction data from an email body using the ML worker
// and applies Go-side post-processing (e.g. converting currency symbols, coercing types).
// messageID is used only to correlate the raw ML response with the email in logs.
// emailReceivedAt backstops transaction_date when the model leaves it out or
// returns something unparseable.
func (p *TransactionParser) ParseTransaction(ctx context.Context, messageID, emailBody string, emailReceivedAt time.Time) (*domain.ExtractedTransaction, error) {
	if p.extractor == nil {
		return nil, fmt.Errorf("extractor provider is not configured")
	}

	catLookup := p.getValidCategories(ctx)
	curLookup, heuristic := p.getValidCurrencies(ctx)
	classifications := map[string][]string{
		"transaction_type": domain.ValidTransactionTypes,
	}
	// Worker rejects classification tasks with fewer than 2 or more than
	// maxClassificationLabels labels.
	if n := len(catLookup.names); n >= 2 && n <= maxClassificationLabels {
		classifications["category"] = catLookup.names
	}

	_, cleanText, _ := CleanForNLP(emailBody)

	useRobustRegex := false
	if p.ff != nil {
		useRobustRegex = p.ff.IsEnabled(ctx, featureflags.FlagRobustCurrencyHeuristic, featureflags.EvalContext{})
	}

	// Ultra-conservative heuristic: if it lacks either digits or a currency symbol/code,
	// it's mathematically impossible for it to be a valid transaction per our schema.
	if heuristic != nil && !heuristic.IsLikelyTransaction(cleanText, useRobustRegex) {
		p.logger.DebugContext(ctx, "skipping ml extraction: email failed transaction heuristics", "message_id", messageID)
		return nil, fmt.Errorf("email failed fast heuristics: likely marketing or spam")
	}

	p.logger.DebugContext(ctx, "ml extraction request", "message_id", messageID, "text", cleanText)

	res, err := p.extractor.ExtractStructured(ctx, cleanText, transactionExtractionSchema, classifications)
	if err != nil {
		return nil, fmt.Errorf("failed to extract structured data: %w", err)
	}

	p.logger.DebugContext(ctx, "ml extraction response",
		"message_id", messageID, "fields", res.Fields, "classifications", res.Classifications)

	return parseStructuredResult(res, catLookup, curLookup, emailReceivedAt)
}

func (p *TransactionParser) getValidCategories(ctx context.Context) categoryLookup {
	if p.categoryService == nil {
		return categoryLookup{}
	}
	// Holding the lock through the fetch also collapses concurrent refreshes
	// into a single DB read.
	p.catMu.Lock()
	defer p.catMu.Unlock()
	ttl := referenceDataCacheTTL
	if p.catLastFetchErr {
		ttl = referenceDataFailureBackoff
	}
	if !p.catFetchedAt.IsZero() && time.Since(p.catFetchedAt) < ttl {
		return p.catLookup
	}
	cats, err := p.categoryService.ListCategories(ctx)
	// Stamp the attempt whether or not it succeeded, so a DB outage gets a
	// backoff instead of retrying on every call.
	p.catFetchedAt = time.Now()
	p.catLastFetchErr = err != nil
	if err != nil {
		p.logger.WarnContext(ctx, "failed to refresh category list; serving stale lookup", "error", err)
		return p.catLookup // serve stale (possibly zero-value) rather than dropping the category task
	}
	// Dedupe by real category name first, independent of iteration order, so
	// the labeling pass below can tell an enriched form apart from a name
	// that belongs to a different category regardless of which is processed
	// first.
	seen := make(map[string]bool, len(cats))
	bareKeys := make(map[string]bool, len(cats))
	deduped := make([]domain.TransactionCategory, 0, len(cats))
	for _, c := range cats {
		key := normalizeLabel(c.Name)
		if key == "" || seen[key] {
			continue
		}
		seen[key] = true
		bareKeys[key] = true
		deduped = append(deduped, c)
	}

	byLower := make(map[string]string, len(deduped))
	usedLabels := make(map[string]bool, len(deduped))
	names := make([]string, 0, len(deduped))
	for _, c := range deduped {
		key := normalizeLabel(c.Name)
		byLower[key] = c.Name

		// Worker echoes labels back verbatim, so index the enriched form too
		// unless it collides with another category's name or label already
		// offered — bare names are unique among deduped categories, so
		// falling back to one is always safe.
		label := categoryLabel(c)
		labelKey := normalizeLabel(label)
		if labelKey != key && (bareKeys[labelKey] || usedLabels[labelKey]) {
			label, labelKey = c.Name, key
		}
		usedLabels[labelKey] = true
		if labelKey != key {
			byLower[labelKey] = c.Name
		}

		// Indexed but not offered: argmax escapes into it on weak signal.
		if c.Name == domain.CategoryOther {
			continue
		}
		names = append(names, label)
	}
	p.catLookup = categoryLookup{names: names, byLower: byLower}
	return p.catLookup
}

// getValidCurrencies returns the cached code/symbol/decimal-places lookup for
// supported currencies, refreshing from currencyService at most once per
// referenceDataCacheTTL (or referenceDataFailureBackoff after a failed
// refresh). When currencyService is nil (not wired, or the deployment
// doesn't restrict currencies), resolveCurrency treats an empty codes list as
// "no allow-list" and passes the model's raw value through.
func (p *TransactionParser) getValidCurrencies(ctx context.Context) (currencyLookup, *CurrencyHeuristic) {
	if p.currencyService == nil {
		return currencyLookup{}, &CurrencyHeuristic{}
	}
	p.curMu.Lock()
	defer p.curMu.Unlock()
	ttl := referenceDataCacheTTL
	if p.curLastFetchErr {
		ttl = referenceDataFailureBackoff
	}
	if !p.curFetchedAt.IsZero() && time.Since(p.curFetchedAt) < ttl {
		return p.curLookup, p.heuristicCache
	}
	currencies, err := p.currencyService.List(ctx)
	p.curFetchedAt = time.Now()
	p.curLastFetchErr = err != nil
	if err != nil {
		p.logger.WarnContext(ctx, "failed to refresh currency list; serving stale lookup", "error", err)
		return p.curLookup, p.heuristicCache // serve stale (possibly zero-value) rather than dropping currency validation
	}
	byLabel := make(map[string]string, len(currencies)*2)
	decimalPlaces := make(map[string]int, len(currencies))
	ambiguous := make(map[string]bool)
	uniqueSymbols := make(map[string]bool)

	for _, c := range currencies {
		code := strings.ToUpper(strings.TrimSpace(c.Code))
		if code == "" {
			continue
		}
		byLabel[code] = code
		decimalPlaces[code] = c.DecimalPlaces
		uniqueSymbols[code] = true

		sym := strings.ToUpper(strings.TrimSpace(c.Symbol))
		if sym == "" || sym == code {
			continue // symbol equal to the code adds nothing beyond the code entry
		}
		uniqueSymbols[sym] = true

		if existing, ok := byLabel[sym]; ok && existing != code {
			ambiguous[sym] = true // e.g. "¥" is shared by JPY and CNY — can't tell which one was meant
			continue
		}
		byLabel[sym] = code
	}
	for sym := range ambiguous {
		delete(byLabel, sym)
	}

	p.curLookup = currencyLookup{
		byLabel:       byLabel,
		decimalPlaces: decimalPlaces,
	}
	p.heuristicCache = NewCurrencyHeuristic(uniqueSymbols)

	return p.curLookup, p.heuristicCache
}

// ErrMissingCurrency and ErrMissingAmount mark the two required-field
// failures the ingestion worker classifies separately (see recordFailure in
// internal/worker/ingestion/processjob.go) — matched with errors.Is rather
// than the message text, which is free to change.
var (
	ErrMissingCurrency = errors.New("AI extraction missing required field: currency")
	ErrMissingAmount   = errors.New("AI extraction missing or unparseable required field: amount")
)

// parseStructuredResult resolves each required field and validates it
// immediately, before doing any work on the next one. This is a hot path
// (one call per parsed email), so a bad required field bails out before
// touching classification resolution or confidence damping — work that
// would otherwise be thrown away on the eventual validation error.
func parseStructuredResult(res *domain.StructuredExtraction, catLookup categoryLookup, curLookup currencyLookup, emailReceivedAt time.Time) (*domain.ExtractedTransaction, error) {
	tx := &domain.ExtractedTransaction{}

	if v, ok := res.Fields["currency"].(string); ok {
		tx.Currency = resolveCurrency(v, curLookup)
	}
	if tx.Currency == "" {
		return nil, ErrMissingCurrency
	}

	// Resolved before parsing amount so ambiguous "1.234"-style separators
	// can be disambiguated against this currency's actual minor-unit
	// precision instead of assuming every currency uses 2 decimal places
	// (KWD/OMR use 3, JPY/RWF use 0).
	rawAmount, hasAmount := res.Fields["amount"]
	if hasAmount {
		tx.Amount = parseAmount(rawAmount, decimalPlacesFor(tx.Currency, curLookup))
	}
	if !tx.Amount.IsPositive() {
		return nil, fmt.Errorf("%w (raw=%v)", ErrMissingAmount, rawAmount)
	}

	if v, ok := res.Fields["merchant_name"].(string); ok {
		tx.MerchantName = v
		tx.RawMerchantName = v
	}

	fallbackTriggered := false
	if strings.TrimSpace(tx.MerchantName) == "" {
		fallbackTriggered = true
		if desc, ok := res.Fields["description"].(string); ok && strings.TrimSpace(desc) != "" {
			tx.MerchantName = desc
			tx.RawMerchantName = desc
		} else {
			tx.MerchantName = "Unknown Merchant"
			tx.RawMerchantName = "Unknown Merchant"
		}
	}

	tx.TransactionDate = resolveTransactionDate(res.Fields["transaction_date"], emailReceivedAt)
	if tx.TransactionDate.IsZero() {
		return nil, fmt.Errorf("AI extraction missing required field: transaction_date")
	}
	now := time.Now()
	if tx.TransactionDate.After(now.Add(maxFutureDrift)) {
		return nil, fmt.Errorf("AI extraction returned an implausible transaction_date: %s is in the future", tx.TransactionDate)
	}
	if tx.TransactionDate.Before(now.Add(-maxPastLookback)) {
		return nil, fmt.Errorf("AI extraction returned an implausible transaction_date: %s is too far in the past", tx.TransactionDate)
	}

	if tt, ok := res.Classifications["transaction_type"]; ok {
		tx.TransactionType = resolveTransactionType(tt.Label)
	}
	if tx.TransactionType == "" {
		return nil, fmt.Errorf("AI extraction missing required field: transaction_type")
	}

	// Nothing below this line gates validity, so it only runs once the
	// transaction is already going to be accepted.
	if cat, ok := res.Classifications["category"]; ok {
		tx.Category = resolveCategory(cat.Label, catLookup)
	}
	if v, ok := res.Fields["description"].(string); ok {
		tx.Description = v
	}
	// Not part of the extraction schema — the model isn't asked to classify
	// payment method — so this mirrors the template parser's same "unknown"
	// catch-all (internal/parser/template.go) rather than leaving the zero
	// value "", which isn't a valid payment_methods code.
	tx.PaymentMethod = "unknown"
	tx.Confidence = calculateDampedConfidence(res)

	if fallbackTriggered {
		tx.Confidence = 0.01
	}

	return tx, nil
}

// defaultDecimalPlaces is used when a currency's precision isn't known
// (currencyService not wired, or the code wasn't found) — 2 covers the
// overwhelming majority of real-world currencies.
const defaultDecimalPlaces = 2

// decimalPlacesFor returns how many minor-unit digits the given resolved
// currency code uses, so ambiguous amount separators can be disambiguated
// against the currency's actual precision instead of assuming every
// currency uses 2 decimal places.
func decimalPlacesFor(code string, curLookup currencyLookup) int {
	if dp, ok := curLookup.decimalPlaces[code]; ok {
		return dp
	}
	return defaultDecimalPlaces
}

// nonAmountChars strips anything that isn't a digit, '.', ',', or '-' so
// amounts like "$25.50" or "Ksh500.00" parse despite the model ignoring the
// plain-number instruction in the amount field's schema description. '.' and
// ',' are both kept since either can be the decimal point depending on the
// email's locale (resolved by normalizeDecimalSeparator below).
var nonAmountChars = regexp.MustCompile(`[^0-9.,\-]`)

func parseAmount(val any, decimals int) decimal.Decimal {
	switch v := val.(type) {
	case float64:
		// The LLM's JSON response is already decoded into float64 by
		// encoding/json before it reaches here, so this boundary can't
		// recover more precision than the stdlib gave it.
		return decimal.NewFromFloat(v)
	case string:
		cleanStr := normalizeDecimalSeparator(nonAmountChars.ReplaceAllString(v, ""), decimals)
		if parsed, err := decimal.NewFromString(cleanStr); err == nil {
			return parsed
		}
	}
	return decimal.Zero
}

// normalizeDecimalSeparator resolves '.' vs ',' into a single Go-parseable
// decimal point, since the model may report a US-grouped ("1,234.56") or
// European-grouped ("1.234,56", or "1.234.567" with no decimal at all)
// amount without saying which. decimals is the resolved currency's actual
// minor-unit precision (2 for USD/KES, 0 for JPY/RWF, 3 for KWD/OMR, ...):
//   - a separator repeated 2+ times can't be the decimal point (there's only
//     ever one of those), so every occurrence is a thousands grouping and
//     gets stripped
//   - with one of each, whichever occurs last in the string is the decimal
//     point; the other is a thousands grouping
//   - with a single separator of one kind, it's the decimal point if its
//     trailing-digit count matches the currency's decimals exactly ("12.500"
//     with decimals=3 -> 12.5), or — same rule real-world price parsers use
//     for locale-ambiguous amounts — if that count isn't exactly 3, since a
//     thousands group is always 3 digits ("1.234" -> 1234, but "1500.00" ->
//     1500.00, not 150000, even though JPY's decimals=0 doesn't match the 2
//     trailing digits)
func normalizeDecimalSeparator(s string, decimals int) string {
	dotCount := strings.Count(s, ".")
	commaCount := strings.Count(s, ",")

	switch {
	case dotCount == 0 && commaCount == 0:
		return s
	case dotCount > 1 && commaCount == 0:
		return strings.ReplaceAll(s, ".", "")
	case commaCount > 1 && dotCount == 0:
		return strings.ReplaceAll(s, ",", "")
	case dotCount > 0 && commaCount > 0:
		if strings.LastIndex(s, ".") > strings.LastIndex(s, ",") {
			return strings.ReplaceAll(s, ",", "")
		}
		return strings.ReplaceAll(strings.ReplaceAll(s, ".", ""), ",", ".")
	case commaCount == 1:
		trail := len(s) - strings.LastIndex(s, ",") - 1
		if trail != 3 || trail == decimals {
			return strings.ReplaceAll(s, ",", ".")
		}
		return strings.ReplaceAll(s, ",", "")
	default: // dotCount == 1
		trail := len(s) - strings.LastIndex(s, ".") - 1
		if trail != 3 || trail == decimals {
			return s
		}
		return strings.ReplaceAll(s, ".", "")
	}
}

func resolveTransactionType(label string) string {
	t := strings.ToLower(strings.TrimSpace(label))
	if slices.Contains(domain.ValidTransactionTypes, t) {
		return t
	}
	return ""
}

func resolveCategory(label string, catLookup categoryLookup) string {
	return catLookup.byLower[normalizeLabel(label)]
}

// normalizeLabel is shared by indexing and resolution so the two can't drift apart.
func normalizeLabel(s string) string {
	return strings.ToLower(strings.TrimSpace(s))
}

// categoryLabel returns "Name (description)" if a description fits within
// maxClassificationLabelLen, otherwise the bare name.
func categoryLabel(c domain.TransactionCategory) string {
	if c.Description == nil {
		return c.Name
	}
	desc := strings.TrimSpace(*c.Description)
	if desc == "" {
		return c.Name
	}
	enriched := fmt.Sprintf("%s (%s)", c.Name, desc)
	if utf8.RuneCountInString(enriched) > maxClassificationLabelLen {
		return c.Name
	}
	return enriched
}

// resolveCurrency validates the model's raw currency string against the
// cached supported_currencies lookup, case-insensitively, accepting either a
// 3-letter code (the schema's ask) or a raw symbol (what the email actually
// contains when the model ignores that instruction) via a single map lookup.
// An empty lookup means no allow-list was loaded (currencyService is nil, or
// the DB fetch is still cold/failing) — pass the raw value through rather
// than reject every transaction.
func resolveCurrency(label string, curLookup currencyLookup) string {
	raw := strings.ToUpper(strings.TrimSpace(label))
	if len(curLookup.byLabel) == 0 {
		return raw
	}
	return curLookup.byLabel[raw]
}

func parseDate(val string) time.Time {
	if t, err := time.Parse(time.RFC3339, val); err == nil {
		return t
	} else if t, err := time.Parse(time.DateOnly, val); err == nil {
		return t
	}
	return time.Time{}
}

// resolveTransactionDate prefers the model's transaction_date, falling back
// to when the email itself arrived if the field is missing, empty, or not a
// date the extractor understands.
func resolveTransactionDate(raw any, emailReceivedAt time.Time) time.Time {
	if v, ok := raw.(string); ok && v != "" {
		if parsed := parseDate(v); !parsed.IsZero() {
			return parsed
		}
	}
	return emailReceivedAt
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

// maxFutureDrift tolerates clock/timezone skew in a model-reported date;
// transactions can't genuinely be dated after the email arrived.
const maxFutureDrift = 24 * time.Hour

// maxPastLookback bounds how old a transaction_date can plausibly be. Mirrors
// the scan handler's 90-day max lookback (internal/handler/scan/handler.go),
// the oldest window this pipeline ever asks Gmail for, plus a 1-day buffer.
const maxPastLookback = 91 * 24 * time.Hour
