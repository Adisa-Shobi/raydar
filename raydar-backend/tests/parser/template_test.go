package parser_test

import (
	"encoding/json"
	"testing"
	"time"

	"github.com/shobi/raydar-backend/internal/domain"
	"github.com/shobi/raydar-backend/internal/parser"
	"github.com/shopspring/decimal"
)

func makeTemplate(t *testing.T, rules domain.ParsingRules) *domain.ParsingTemplate {
	t.Helper()
	b, err := json.Marshal(rules)
	if err != nil {
		t.Fatal(err)
		return nil
	}
	return &domain.ParsingTemplate{
		ID:           "tpl-1",
		ParsingRules: b,
	}
}

func TestParse_MPesa_BasicTransaction(t *testing.T) {
	currency := "KES"
	tmpl := makeTemplate(t, domain.ParsingRules{
		Variants: []domain.TypeVariant{{
			Type:               "debit",
			AmountPattern:      ptr(`Ksh([\d,]+\.\d{2})`),
			MerchantExtraction: &domain.MerchantExtraction{Type: "regex", Pattern: `sent to ([A-Z ]+) on`},
			DateFormats:        []string{"2/1/06"},
			Currency:           &currency,
		}},
	})

	msg := &domain.EmailMessage{
		MessageID:  "msg-1",
		From:       "mpesa@safaricom.co.ke",
		Subject:    "M-PESA Transaction",
		Body:       "Ksh1,234.56 sent to JOHN DOE on 5/3/26 at 10:00 AM.",
		ReceivedAt: time.Date(2026, 3, 5, 10, 0, 0, 0, time.UTC),
	}

	result, err := parser.Parse(msg, tmpl)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if !result.Amount.Equal(decimal.NewFromFloat(1234.56)) {
		t.Errorf("amount = %v, want 1234.56", result.Amount)
	}
	if result.Currency != "KES" {
		t.Errorf("currency = %q, want KES", result.Currency)
	}
	if result.MerchantName != "JOHN DOE" {
		t.Errorf("merchant = %q, want JOHN DOE", result.MerchantName)
	}
	if result.Confidence != 0.85 {
		t.Errorf("confidence = %v, want 0.85", result.Confidence)
	}
	if result.Description != "M-PESA Transaction" {
		t.Errorf("description = %q, want %q", result.Description, "M-PESA Transaction")
	}
	if result.TransactionType != "debit" {
		t.Errorf("transaction_type = %q, want debit (default)", result.TransactionType)
	}
}

func TestParse_NoAmountMatch_ReturnsError(t *testing.T) {
	tmpl := makeTemplate(t, domain.ParsingRules{
		Variants: []domain.TypeVariant{{
			Type:          "debit",
			AmountPattern: ptr(`Ksh([\d,]+\.\d{2})`),
		}},
	})

	msg := &domain.EmailMessage{
		MessageID: "msg-1",
		Body:      "Your account balance is low.",
	}

	_, err := parser.Parse(msg, tmpl)
	if err == nil {
		t.Fatal("expected error for missing amount, got nil")
		return
	}
}

func TestParse_NoMerchantMatch_EmptyMerchant(t *testing.T) {
	currency := "KES"
	tmpl := makeTemplate(t, domain.ParsingRules{
		Variants: []domain.TypeVariant{{
			Type:               "debit",
			AmountPattern:      ptr(`Ksh([\d,]+\.\d{2})`),
			MerchantExtraction: &domain.MerchantExtraction{Type: "regex", Pattern: `sent to ([A-Z ]+) on`},
			Currency:           &currency,
		}},
	})

	msg := &domain.EmailMessage{
		MessageID: "msg-1",
		Body:      "Ksh500.00 was deducted from your account.",
	}

	result, err := parser.Parse(msg, tmpl)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result.MerchantName != "" {
		t.Errorf("merchant = %q, want empty", result.MerchantName)
	}
}

func TestParse_NoDateMatch_FallsBackToReceivedAt(t *testing.T) {
	currency := "USD"
	tmpl := makeTemplate(t, domain.ParsingRules{
		Variants: []domain.TypeVariant{{
			Type:          "debit",
			AmountPattern: ptr(`\$([\d,]+\.\d{2})`),
			DateFormats:   []string{"2006-01-02"},
			Currency:      &currency,
		}},
	})

	receivedAt := time.Date(2026, 3, 5, 10, 0, 0, 0, time.UTC)
	msg := &domain.EmailMessage{
		MessageID:  "msg-1",
		Body:       "$100.00 charged to your card.",
		ReceivedAt: receivedAt,
	}

	result, err := parser.Parse(msg, tmpl)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !result.TransactionDate.Equal(receivedAt) {
		t.Errorf("date = %v, want %v", result.TransactionDate, receivedAt)
	}
}

func TestParse_DateFormat_WithOverlappingTokens(t *testing.T) {
	currency := "USD"
	tmpl := makeTemplate(t, domain.ParsingRules{
		Variants: []domain.TypeVariant{{
			Type:          "debit",
			AmountPattern: ptr(`\$([\d,]+\.\d{2})`),
			DateFormats:   []string{"01/02/2006"},
			Currency:      &currency,
		}},
	})

	msg := &domain.EmailMessage{
		MessageID:  "msg-1",
		Body:       "$75.00 charged on 03/05/2026.",
		ReceivedAt: time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC),
	}

	result, err := parser.Parse(msg, tmpl)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	expected := time.Date(2026, 3, 5, 0, 0, 0, 0, time.UTC)
	if !result.TransactionDate.Equal(expected) {
		t.Errorf("date = %v, want %v", result.TransactionDate, expected)
	}
}

func TestParse_DateFormat_With24HourTime(t *testing.T) {
	currency := "USD"
	tmpl := makeTemplate(t, domain.ParsingRules{
		Variants: []domain.TypeVariant{{
			Type:          "debit",
			AmountPattern: ptr(`\$([\d,]+\.\d{2})`),
			DateFormats:   []string{"2006-01-02 15:04:05"},
			Currency:      &currency,
		}},
	})

	msg := &domain.EmailMessage{
		MessageID:  "msg-1",
		Body:       "$200.00 charged on 2026-03-05 14:30:00.",
		ReceivedAt: time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC),
	}

	result, err := parser.Parse(msg, tmpl)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	expected := time.Date(2026, 3, 5, 14, 30, 0, 0, time.UTC)
	if !result.TransactionDate.Equal(expected) {
		t.Errorf("date = %v, want %v", result.TransactionDate, expected)
	}
}

func TestParse_NoCurrency_ReturnsError(t *testing.T) {
	tmpl := makeTemplate(t, domain.ParsingRules{
		Variants: []domain.TypeVariant{{
			Type:          "debit",
			AmountPattern: ptr(`\$([\d,]+\.\d{2})`),
			Currency:      nil,
		}},
	})

	msg := &domain.EmailMessage{
		MessageID: "msg-1",
		Body:      "$50.00 payment received.",
	}

	_, err := parser.Parse(msg, tmpl)
	if err == nil {
		t.Fatal("expected error when no currency or currency_pattern is set, got nil")
		return
	}
}

func TestParse_UBA_CreditAlert(t *testing.T) {
	currencyPattern := `Transaction Currency</td>\s*<td[^>]*>([A-Z]{3})</td>`
	tmpl := makeTemplate(t, domain.ParsingRules{
		Variants: []domain.TypeVariant{{
			Type:               "debit",
			AmountPattern:      ptr(`Transaction Amount</td>\s*<td[^>]*>([\d,]+\.\d{2})</td>`),
			MerchantExtraction: &domain.MerchantExtraction{Type: "regex", Pattern: `Transaction Narration</td>\s*<td[^>]*>(.+?)</td>`},
			DateFormats:        []string{"02-Jan-2006 15:04"},
			CurrencyPattern:    &currencyPattern,
		}},
	})

	msg := &domain.EmailMessage{
		MessageID: "msg-uba-1",
		From:      "UBA.Alert@ubagroup.com",
		Subject:   "UBA Transaction Alert",
		Body: `<table>
<tr><td>Transaction Amount</td><td style="font-weight:bold">300,000.00</td></tr>
<tr><td>Transaction Currency</td><td style="font-weight:bold">NGN</td></tr>
<tr><td>Transaction Narration</td><td style="font-weight:bold">TRANSFER FROM ADISA SHOBI</td></tr>
<tr><td>Transaction Date</td><td style="font-weight:bold">02-Mar-2026 17:46</td></tr>
</table>`,
		ReceivedAt: time.Date(2026, 3, 2, 17, 50, 0, 0, time.UTC),
	}

	result, err := parser.Parse(msg, tmpl)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if !result.Amount.Equal(decimal.NewFromFloat(300000.00)) {
		t.Errorf("amount = %v, want 300000.00", result.Amount)
	}
	if result.Currency != "NGN" {
		t.Errorf("currency = %q, want NGN", result.Currency)
	}
	if result.MerchantName != "TRANSFER FROM ADISA SHOBI" {
		t.Errorf("merchant = %q, want TRANSFER FROM ADISA SHOBI", result.MerchantName)
	}
	expected := time.Date(2026, 3, 2, 17, 46, 0, 0, time.UTC)
	if !result.TransactionDate.Equal(expected) {
		t.Errorf("date = %v, want %v", result.TransactionDate, expected)
	}
}

func TestParse_UBA_USDTransaction(t *testing.T) {
	currencyPattern := `Transaction Currency</td>\s*<td[^>]*>([A-Z]{3})</td>`
	tmpl := makeTemplate(t, domain.ParsingRules{
		Variants: []domain.TypeVariant{{
			Type:               "debit",
			AmountPattern:      ptr(`Transaction Amount</td>\s*<td[^>]*>([\d,]+\.\d{2})</td>`),
			MerchantExtraction: &domain.MerchantExtraction{Type: "regex", Pattern: `Transaction Narration</td>\s*<td[^>]*>(.+?)</td>`},
			DateFormats:        []string{"02-Jan-2006 15:04"},
			CurrencyPattern:    &currencyPattern,
		}},
	})

	msg := &domain.EmailMessage{
		MessageID: "msg-uba-2",
		From:      "UBA.Alert@ubagroup.com",
		Subject:   "UBA Transaction Alert",
		Body: `<table>
<tr><td>Transaction Amount</td><td style="font-weight:bold">1,500.00</td></tr>
<tr><td>Transaction Currency</td><td style="font-weight:bold">USD</td></tr>
<tr><td>Transaction Narration</td><td style="font-weight:bold">POS PURCHASE</td></tr>
<tr><td>Transaction Date</td><td style="font-weight:bold">05-Mar-2026 09:15</td></tr>
</table>`,
		ReceivedAt: time.Date(2026, 3, 5, 9, 20, 0, 0, time.UTC),
	}

	result, err := parser.Parse(msg, tmpl)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if result.Currency != "USD" {
		t.Errorf("currency = %q, want USD", result.Currency)
	}
}

func TestParse_CurrencyPattern_FallbackToStatic(t *testing.T) {
	currencyPattern := `WONT_MATCH_ANYTHING_([A-Z]{3})`
	staticCurrency := "GBP"
	tmpl := makeTemplate(t, domain.ParsingRules{
		Variants: []domain.TypeVariant{{
			Type:            "debit",
			AmountPattern:   ptr(`\$([\d,]+\.\d{2})`),
			CurrencyPattern: &currencyPattern,
			Currency:        &staticCurrency,
		}},
	})

	msg := &domain.EmailMessage{
		MessageID: "msg-fallback",
		Body:      "$250.00 payment received.",
	}

	result, err := parser.Parse(msg, tmpl)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result.Currency != "GBP" {
		t.Errorf("currency = %q, want GBP", result.Currency)
	}
}

func TestParse_TransactionType_PatternExtractsCredit(t *testing.T) {
	currency := "NGN"
	discriminator := "(?i)credit"
	tmpl := makeTemplate(t, domain.ParsingRules{
		Variants: []domain.TypeVariant{{
			Type:               "credit",
			Discriminator:      &discriminator,
			AmountPattern:      ptr(`Amount</td>\s*<td[^>]*>([\d,]+\.\d{2})</td>`),
			MerchantExtraction: &domain.MerchantExtraction{Type: "regex", Pattern: `Narration</td>\s*<td[^>]*>(.+?)</td>`},
			DateFormats:        []string{"02-Jan-2006 15:04"},
			Currency:           &currency,
		}},
	})

	msg := &domain.EmailMessage{
		MessageID: "msg-type-credit",
		From:      "UBA.Alert@ubagroup.com",
		Subject:   "UBA Credit Alert",
		Body: `<table>
<tr><td>Transaction Type</td><td>Credit</td></tr>
<tr><td>Amount</td><td style="font-weight:bold">50,000.00</td></tr>
<tr><td>Narration</td><td style="font-weight:bold">SALARY PAYMENT</td></tr>
<tr><td>Date</td><td style="font-weight:bold">10-Mar-2026 09:00</td></tr>
</table>`,
		ReceivedAt: time.Date(2026, 3, 10, 9, 5, 0, 0, time.UTC),
	}

	result, err := parser.Parse(msg, tmpl)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result.TransactionType != "credit" {
		t.Errorf("transaction_type = %q, want credit", result.TransactionType)
	}
}

func TestParse_VariantInheritsBaseFields(t *testing.T) {
	currency := "NGN"
	tmpl := makeTemplate(t, domain.ParsingRules{
		// Base carries the shared extraction fields; the variant is thin —
		// only a discriminator, no overrides — and must inherit all of these.
		AmountPattern:      `Amount</td>\s*<td[^>]*>([\d,]+\.\d{2})</td>`,
		MerchantExtraction: domain.MerchantExtraction{Type: "regex", Pattern: `Narration</td>\s*<td[^>]*>(.+?)</td>`},
		DateFormats:        []string{"02-Jan-2006 15:04"},
		Currency:           &currency,
		Variants: []domain.TypeVariant{{
			Type:          "debit",
			Discriminator: ptr("(?i)debit"),
		}},
	})

	msg := &domain.EmailMessage{
		MessageID: "msg-inherit",
		Body: `<table>
<tr><td>Transaction Type</td><td>Debit</td></tr>
<tr><td>Amount</td><td style="font-weight:bold">75,000.00</td></tr>
<tr><td>Narration</td><td style="font-weight:bold">RENT PAYMENT</td></tr>
<tr><td>Date</td><td style="font-weight:bold">11-Mar-2026 08:30</td></tr>
</table>`,
		ReceivedAt: time.Date(2026, 3, 11, 8, 35, 0, 0, time.UTC),
	}

	result, err := parser.Parse(msg, tmpl)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !result.Amount.Equal(decimal.NewFromFloat(75000.00)) {
		t.Errorf("amount = %v, want 75000.00 (inherited from base)", result.Amount)
	}
	if result.MerchantName != "RENT PAYMENT" {
		t.Errorf("merchant = %q, want RENT PAYMENT (inherited from base)", result.MerchantName)
	}
	if result.Currency != "NGN" {
		t.Errorf("currency = %q, want NGN (inherited from base)", result.Currency)
	}
	if result.TransactionType != "debit" {
		t.Errorf("transaction_type = %q, want debit", result.TransactionType)
	}
}

func TestParse_VariantOverridesBaseField(t *testing.T) {
	currency := "NGN"
	tmpl := makeTemplate(t, domain.ParsingRules{
		// Base pattern would match the wrong (base) label; the variant's own
		// AmountPattern must win over the base for this variant.
		AmountPattern: `Base Amount</td><td>([\d,]+\.\d{2})</td>`,
		Currency:      &currency,
		Variants: []domain.TypeVariant{{
			Type:          "reversal",
			Discriminator: ptr("(?i)reversal"),
			AmountPattern: ptr(`Reversal Amount</td><td>([\d,]+\.\d{2})</td>`),
		}},
	})

	msg := &domain.EmailMessage{
		MessageID: "msg-override",
		Body:      `Type: Reversal. <table><tr><td>Base Amount</td><td>111.11</td></tr><tr><td>Reversal Amount</td><td>222.22</td></tr></table>`,
	}

	result, err := parser.Parse(msg, tmpl)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !result.Amount.Equal(decimal.NewFromFloat(222.22)) {
		t.Errorf("amount = %v, want 222.22 (variant override, not base)", result.Amount)
	}
}

func TestParse_MultiVariant_FirstMatchWins(t *testing.T) {
	currency := "KES"
	tmpl := makeTemplate(t, domain.ParsingRules{
		AmountPattern: `Amount: ([\d,]+\.\d{2})`,
		Currency:      &currency,
		Variants: []domain.TypeVariant{
			{Type: "credit", Discriminator: ptr("(?i)\\bcredit\\b")},
			{Type: "debit", Discriminator: ptr("(?i)\\bdebit\\b")},
			{Type: "reversal", Discriminator: ptr("(?i)\\breversal\\b")},
		},
	})

	msg := &domain.EmailMessage{
		MessageID: "msg-multi-debit",
		Body:      "Your account was debit. Amount: 500.00",
	}

	result, err := parser.Parse(msg, tmpl)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result.TransactionType != "debit" {
		t.Errorf("transaction_type = %q, want debit", result.TransactionType)
	}
}

func TestParse_FallbackVariant_UsedWhenNoDiscriminatorMatches(t *testing.T) {
	currency := "KES"
	tmpl := makeTemplate(t, domain.ParsingRules{
		AmountPattern: `Ksh([\d,]+\.\d{2})`,
		Currency:      &currency,
		Variants: []domain.TypeVariant{
			{Type: "credit", Discriminator: ptr("(?i)\\bcredit\\b")},
			{Type: "debit", Discriminator: nil}, // catch-all fallback
		},
	})

	msg := &domain.EmailMessage{
		MessageID: "msg-fallback-used",
		Body:      "Ksh1,000.00 sent to JANE DOE.",
	}

	result, err := parser.Parse(msg, tmpl)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result.TransactionType != "debit" {
		t.Errorf("transaction_type = %q, want debit (fallback)", result.TransactionType)
	}
}

func TestParse_NoVariantMatched_ReturnsError(t *testing.T) {
	tmpl := makeTemplate(t, domain.ParsingRules{
		AmountPattern: `Ksh([\d,]+\.\d{2})`,
		Variants: []domain.TypeVariant{
			{Type: "credit", Discriminator: ptr("(?i)\\bcredit\\b")},
			{Type: "debit", Discriminator: ptr("(?i)\\bdebit\\b")},
			// No fallback variant — an unmatched body must error, not silently pick one.
		},
	})

	msg := &domain.EmailMessage{
		MessageID: "msg-no-match",
		Body:      "Ksh1,000.00 — account statement summary.",
	}

	_, err := parser.Parse(msg, tmpl)
	if err == nil {
		t.Fatal("expected 'no variant matched' error, got nil")
	}
}

func ptr[T any](v T) *T { return &v }
