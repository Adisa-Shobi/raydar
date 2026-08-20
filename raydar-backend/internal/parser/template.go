package parser

import (
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"strings"
	"time"

	"github.com/shopspring/decimal"

	"github.com/shobi/raydar-backend/internal/domain"
	"github.com/shobi/raydar-backend/internal/money"
)

// ErrAmountExtraction and ErrCurrencyResolution mark the two required-field
// failures the ingestion worker classifies separately (see recordFailure in
// internal/worker/ingestion/processjob.go) — matched with errors.Is rather
// than the message text, which is free to change.
var (
	ErrAmountExtraction   = errors.New("template: amount extraction failed")
	ErrCurrencyResolution = errors.New("template: currency resolution failed")
)

func Parse(msg *domain.EmailMessage, tmpl *domain.ParsingTemplate) (*domain.ExtractedTransaction, error) {
	var rules domain.ParsingRules
	if err := json.Unmarshal(tmpl.ParsingRules, &rules); err != nil {
		return nil, fmt.Errorf("unmarshal parsing rules: %w", err)
	}

	var selectedVariant *domain.TypeVariant
	var fallbackVariant *domain.TypeVariant

	for i := range rules.Variants {
		v := &rules.Variants[i]
		if v.Discriminator == nil {
			fallbackVariant = v
			continue
		}

		re, err := regexp.Compile(*v.Discriminator)
		if err == nil && re.MatchString(msg.Body) {
			selectedVariant = v
			break
		}
	}

	if selectedVariant == nil {
		selectedVariant = fallbackVariant
	}

	if selectedVariant == nil {
		return nil, fmt.Errorf("no variant matched")
	}

	eff := effective(rules, *selectedVariant)

	amount, err := extractAmount(msg.Body, eff.AmountPattern)
	if err != nil {
		return nil, fmt.Errorf("%w: %w", ErrAmountExtraction, err)
	}

	merchant := extractMerchant(msg.Body, eff.MerchantExtraction)
	txnDate := extractDate(msg.Body, eff.DateFormats, msg.ReceivedAt)

	currency, err := resolveCurrency(msg.Body, eff)
	if err != nil {
		return nil, fmt.Errorf("%w: %w", ErrCurrencyResolution, err)
	}

	return &domain.ExtractedTransaction{
		Amount:          amount,
		Currency:        currency,
		MerchantName:    merchant,
		RawMerchantName: merchant,
		TransactionDate: txnDate,
		Description:     msg.Subject,
		PaymentMethod:   "unknown",
		IsRecurring:     false,
		Confidence:      0.85,
		TransactionType: selectedVariant.Type,
	}, nil
}

type effectiveRules struct {
	AmountPattern      string
	MerchantExtraction domain.MerchantExtraction
	DateFormats        []string
	Currency           *string
	CurrencyPattern    *string
}

func effective(base domain.ParsingRules, variant domain.TypeVariant) effectiveRules {
	eff := effectiveRules{
		AmountPattern:      base.AmountPattern,
		MerchantExtraction: base.MerchantExtraction,
		DateFormats:        base.DateFormats,
		Currency:           base.Currency,
		CurrencyPattern:    base.CurrencyPattern,
	}

	if variant.AmountPattern != nil {
		eff.AmountPattern = *variant.AmountPattern
	}
	if variant.MerchantExtraction != nil {
		eff.MerchantExtraction = *variant.MerchantExtraction
	}
	if len(variant.DateFormats) > 0 {
		eff.DateFormats = variant.DateFormats
	}
	if variant.Currency != nil {
		eff.Currency = variant.Currency
	}
	if variant.CurrencyPattern != nil {
		eff.CurrencyPattern = variant.CurrencyPattern
	}

	return eff
}

func resolveCurrency(body string, eff effectiveRules) (string, error) {
	if eff.CurrencyPattern != nil && *eff.CurrencyPattern != "" {
		re, err := regexp.Compile(*eff.CurrencyPattern)
		if err != nil {
			return "", fmt.Errorf("invalid currency regex: %w", err)
		}
		matches := re.FindStringSubmatch(body)
		if len(matches) > 1 {
			return strings.ToUpper(strings.TrimSpace(matches[1])), nil
		}
	}

	if eff.Currency != nil && *eff.Currency != "" {
		return strings.ToUpper(strings.TrimSpace(*eff.Currency)), nil
	}

	return "", fmt.Errorf("no currency resolved: template must specify currency or currency_pattern")
}

func extractAmount(body, pattern string) (decimal.Decimal, error) {
	re, err := regexp.Compile(pattern)
	if err != nil {
		return decimal.Decimal{}, fmt.Errorf("compile amount pattern: %w", err)
	}

	matches := re.FindStringSubmatch(body)
	if len(matches) < 2 {
		return decimal.Decimal{}, fmt.Errorf("no amount match found")
	}

	amount, err := money.Parse(matches[1])
	if err != nil {
		return decimal.Decimal{}, fmt.Errorf("parse amount %q: %w", matches[1], err)
	}
	return amount, nil
}

func extractMerchant(body string, extraction domain.MerchantExtraction) string {
	if extraction.Type != "regex" || extraction.Pattern == "" {
		return ""
	}

	re, err := regexp.Compile(extraction.Pattern)
	if err != nil {
		return ""
	}

	matches := re.FindStringSubmatch(body)
	if len(matches) < 2 {
		return ""
	}
	return strings.TrimSpace(matches[1])
}

func extractDate(body string, formats []string, fallback time.Time) time.Time {
	for _, format := range formats {
		re := dateFormatToRegex(format)
		if re == nil {
			continue
		}
		candidates := re.FindAllString(body, -1)
		for _, candidate := range candidates {
			if t, err := time.Parse(format, candidate); err == nil {
				if t.Year() == 0 {
					t = t.AddDate(fallback.Year(), 0, 0)
				}
				return t
			}
		}
	}
	return fallback
}

func dateFormatToRegex(format string) *regexp.Regexp {
	// Use placeholder tokens to avoid later replacements corrupting earlier ones.
	// Longer tokens must be replaced first so "2006" is matched before "20" or "06".
	type tokenRepl struct {
		goToken     string
		placeholder string
		regex       string
	}
	tokens := []tokenRepl{
		{"January", "\x00MLONG\x00", `[A-Za-z]+`},
		{"Jan", "\x00MSHORT\x00", `[A-Za-z]{3}`},
		{"2006", "\x00YYYY\x00", `\d{4}`},
		{"06", "\x00YY\x00", `\d{2}`},
		{"15", "\x00HH\x00", `\d{1,2}`},
		{"01", "\x00MM\x00", `\d{1,2}`},
		{"02", "\x00DD\x00", `\d{1,2}`},
		{"04", "\x00MI\x00", `\d{2}`},
		{"05", "\x00SS\x00", `\d{2}`},
		{"1", "\x00M\x00", `\d{1,2}`},
		{"2", "\x00D\x00", `\d{1,2}`},
	}

	r := regexp.QuoteMeta(format)
	for _, tok := range tokens {
		r = strings.Replace(r, regexp.QuoteMeta(tok.goToken), tok.placeholder, 1)
	}
	for _, tok := range tokens {
		r = strings.Replace(r, tok.placeholder, tok.regex, 1)
	}

	re, err := regexp.Compile(r)
	if err != nil {
		return nil
	}
	return re
}
