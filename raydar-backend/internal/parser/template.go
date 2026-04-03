package parser

import (
	"encoding/json"
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/shobi/raydar-backend/internal/domain"
)

func Parse(msg *domain.EmailMessage, tmpl *domain.ParsingTemplate) (*domain.ExtractedTransaction, error) {
	var rules domain.ParsingRules
	if err := json.Unmarshal(tmpl.ParsingRules, &rules); err != nil {
		return nil, fmt.Errorf("unmarshal parsing rules: %w", err)
	}

	amount, err := extractAmount(msg.Body, rules.AmountPattern)
	if err != nil {
		return nil, fmt.Errorf("extract amount: %w", err)
	}

	merchant := extractMerchant(msg.Body, rules.MerchantExtraction)
	txnDate := extractDate(msg.Body, rules.DateFormats, msg.ReceivedAt)

	currency, err := resolveCurrency(msg.Body, rules)
	if err != nil {
		return nil, fmt.Errorf("resolve currency: %w", err)
	}

	txnType := resolveTransactionType(msg.Body, rules)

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
		TransactionType: txnType,
	}, nil
}

func resolveTransactionType(body string, rules domain.ParsingRules) string {
	if rules.TypePattern != nil {
		re, err := regexp.Compile(*rules.TypePattern)
		if err == nil {
			matches := re.FindStringSubmatch(body)
			if len(matches) >= 2 {
				if v := normalizeTransactionType(matches[1]); v != "" {
					return v
				}
			}
		}
	}
	if rules.TypeDefault != nil {
		if v := normalizeTransactionType(*rules.TypeDefault); v != "" {
			return v
		}
	}
	return "debit"
}

func normalizeTransactionType(raw string) string {
	v := strings.ToLower(strings.TrimSpace(raw))
	if v == "debit" || v == "credit" || v == "reversal" {
		return v
	}
	return ""
}

func resolveCurrency(body string, rules domain.ParsingRules) (string, error) {
	if rules.CurrencyPattern != nil {
		if extracted := extractCurrency(body, *rules.CurrencyPattern); extracted != "" {
			return extracted, nil
		}
	}
	if rules.Currency != nil {
		return *rules.Currency, nil
	}
	return "", fmt.Errorf("no currency resolved: template must specify currency or currency_pattern")
}

func extractCurrency(body, pattern string) string {
	re, err := regexp.Compile(pattern)
	if err != nil {
		return ""
	}
	matches := re.FindStringSubmatch(body)
	if len(matches) < 2 {
		return ""
	}
	return strings.TrimSpace(matches[1])
}

func extractAmount(body, pattern string) (float64, error) {
	re, err := regexp.Compile(pattern)
	if err != nil {
		return 0, fmt.Errorf("compile amount pattern: %w", err)
	}

	matches := re.FindStringSubmatch(body)
	if len(matches) < 2 {
		return 0, fmt.Errorf("no amount match found")
	}

	raw := strings.ReplaceAll(matches[1], ",", "")
	amount, err := strconv.ParseFloat(raw, 64)
	if err != nil {
		return 0, fmt.Errorf("parse amount %q: %w", raw, err)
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
