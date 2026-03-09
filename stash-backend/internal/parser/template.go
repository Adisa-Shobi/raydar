package parser

import (
	"encoding/json"
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/shobi/stash-backend/internal/domain"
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

	currency := "USD"
	if rules.Currency != nil {
		currency = *rules.Currency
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
	}, nil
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
	r := regexp.QuoteMeta(format)
	replacements := []struct{ old, new string }{
		{regexp.QuoteMeta("2006"), `\d{4}`},
		{regexp.QuoteMeta("06"), `\d{2}`},
		{regexp.QuoteMeta("01"), `\d{1,2}`},
		{regexp.QuoteMeta("1"), `\d{1,2}`},
		{regexp.QuoteMeta("02"), `\d{1,2}`},
		{regexp.QuoteMeta("2"), `\d{1,2}`},
		{regexp.QuoteMeta("15"), `\d{1,2}`},
		{regexp.QuoteMeta("04"), `\d{2}`},
		{regexp.QuoteMeta("05"), `\d{2}`},
	}
	for _, rep := range replacements {
		r = strings.Replace(r, rep.old, rep.new, 1)
	}
	re, err := regexp.Compile(r)
	if err != nil {
		return nil
	}
	return re
}
