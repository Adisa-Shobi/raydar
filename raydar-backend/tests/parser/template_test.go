package parser_test

import (
	"encoding/json"
	"testing"
	"time"

	"github.com/shobi/raydar-backend/internal/domain"
	"github.com/shobi/raydar-backend/internal/parser"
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
		AmountPattern:      `Ksh([\d,]+\.\d{2})`,
		MerchantExtraction: domain.MerchantExtraction{Type: "regex", Pattern: `sent to ([A-Z ]+) on`},
		DateFormats:        []string{"2/1/06"},
		Currency:           &currency,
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

	if result.Amount != 1234.56 {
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
		AmountPattern: `Ksh([\d,]+\.\d{2})`,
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
		AmountPattern:      `Ksh([\d,]+\.\d{2})`,
		MerchantExtraction: domain.MerchantExtraction{Type: "regex", Pattern: `sent to ([A-Z ]+) on`},
		Currency:           &currency,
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
		AmountPattern: `\$([\d,]+\.\d{2})`,
		DateFormats:   []string{"2006-01-02"},
		Currency:      &currency,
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
		AmountPattern: `\$([\d,]+\.\d{2})`,
		DateFormats:   []string{"01/02/2006"},
		Currency:      &currency,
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
		AmountPattern: `\$([\d,]+\.\d{2})`,
		DateFormats:   []string{"2006-01-02 15:04:05"},
		Currency:      &currency,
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
		AmountPattern: `\$([\d,]+\.\d{2})`,
		Currency:      nil,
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
		AmountPattern:      `Transaction Amount</td>\s*<td[^>]*>([\d,]+\.\d{2})</td>`,
		MerchantExtraction: domain.MerchantExtraction{Type: "regex", Pattern: `Transaction Narration</td>\s*<td[^>]*>(.+?)</td>`},
		DateFormats:        []string{"02-Jan-2006 15:04"},
		CurrencyPattern:    &currencyPattern,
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

	if result.Amount != 300000.00 {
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
		AmountPattern:      `Transaction Amount</td>\s*<td[^>]*>([\d,]+\.\d{2})</td>`,
		MerchantExtraction: domain.MerchantExtraction{Type: "regex", Pattern: `Transaction Narration</td>\s*<td[^>]*>(.+?)</td>`},
		DateFormats:        []string{"02-Jan-2006 15:04"},
		CurrencyPattern:    &currencyPattern,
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
		AmountPattern:   `\$([\d,]+\.\d{2})`,
		CurrencyPattern: &currencyPattern,
		Currency:        &staticCurrency,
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
	typePattern := "(?i)(credit|debit)"
	tmpl := makeTemplate(t, domain.ParsingRules{
		AmountPattern:      `Amount</td>\s*<td[^>]*>([\d,]+\.\d{2})</td>`,
		MerchantExtraction: domain.MerchantExtraction{Type: "regex", Pattern: `Narration</td>\s*<td[^>]*>(.+?)</td>`},
		DateFormats:        []string{"02-Jan-2006 15:04"},
		Currency:           &currency,
		TypePattern:        &typePattern,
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

func TestParse_TransactionType_PatternExtractsDebit(t *testing.T) {
	currency := "NGN"
	typePattern := "(?i)(credit|debit)"
	tmpl := makeTemplate(t, domain.ParsingRules{
		AmountPattern: `Amount</td>\s*<td[^>]*>([\d,]+\.\d{2})</td>`,
		DateFormats:   []string{"02-Jan-2006 15:04"},
		Currency:      &currency,
		TypePattern:   &typePattern,
	})

	msg := &domain.EmailMessage{
		MessageID: "msg-type-debit",
		Body: `<table>
<tr><td>Transaction Type</td><td>Debit</td></tr>
<tr><td>Amount</td><td style="font-weight:bold">15,000.00</td></tr>
<tr><td>Date</td><td style="font-weight:bold">10-Mar-2026 14:30</td></tr>
</table>`,
		ReceivedAt: time.Date(2026, 3, 10, 14, 35, 0, 0, time.UTC),
	}

	result, err := parser.Parse(msg, tmpl)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result.TransactionType != "debit" {
		t.Errorf("transaction_type = %q, want debit", result.TransactionType)
	}
}

func TestParse_TransactionType_StaticDefault(t *testing.T) {
	currency := "USD"
	typeDefault := "credit"
	tmpl := makeTemplate(t, domain.ParsingRules{
		AmountPattern: `\$([\d,]+\.\d{2})`,
		Currency:      &currency,
		TypeDefault:   &typeDefault,
	})

	msg := &domain.EmailMessage{
		MessageID: "msg-type-static",
		Body:      "$100.00 refund processed.",
	}

	result, err := parser.Parse(msg, tmpl)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result.TransactionType != "credit" {
		t.Errorf("transaction_type = %q, want credit", result.TransactionType)
	}
}

func TestParse_TransactionType_FallbackToDebit(t *testing.T) {
	currency := "KES"
	tmpl := makeTemplate(t, domain.ParsingRules{
		AmountPattern: `Ksh([\d,]+\.\d{2})`,
		Currency:      &currency,
	})

	msg := &domain.EmailMessage{
		MessageID: "msg-type-fallback",
		Body:      "Ksh500.00 sent to SHOP on 5/3/26.",
	}

	result, err := parser.Parse(msg, tmpl)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result.TransactionType != "debit" {
		t.Errorf("transaction_type = %q, want debit (fallback)", result.TransactionType)
	}
}

func TestParse_TransactionType_PatternNoMatch_FallsBackToDefault(t *testing.T) {
	currency := "USD"
	typePattern := "(?i)(credit|debit)"
	typeDefault := "credit"
	tmpl := makeTemplate(t, domain.ParsingRules{
		AmountPattern: `\$([\d,]+\.\d{2})`,
		Currency:      &currency,
		TypePattern:   &typePattern,
		TypeDefault:   &typeDefault,
	})

	msg := &domain.EmailMessage{
		MessageID: "msg-type-pattern-miss",
		Body:      "$200.00 payment received.",
	}

	result, err := parser.Parse(msg, tmpl)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result.TransactionType != "credit" {
		t.Errorf("transaction_type = %q, want credit (pattern missed, fell back to type_default)", result.TransactionType)
	}
}

func TestParse_TransactionType_InvalidPattern_FallsBackToDebit(t *testing.T) {
	currency := "USD"
	typePattern := "(?i)(refund|withdrawal)"
	tmpl := makeTemplate(t, domain.ParsingRules{
		AmountPattern: `\$([\d,]+\.\d{2})`,
		Currency:      &currency,
		TypePattern:   &typePattern,
	})

	msg := &domain.EmailMessage{
		MessageID: "msg-type-invalid-pattern",
		Body:      "$100.00 withdrawal processed.",
	}

	result, err := parser.Parse(msg, tmpl)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result.TransactionType != "debit" {
		t.Errorf("transaction_type = %q, want debit (invalid captured value should fall back)", result.TransactionType)
	}
}

func TestParse_TransactionType_PatternExtractsReversal(t *testing.T) {
	currency := "USD"
	typePattern := "(?i)(credit|debit|reversal)"
	tmpl := makeTemplate(t, domain.ParsingRules{
		AmountPattern: `\$([\d,]+\.\d{2})`,
		Currency:      &currency,
		TypePattern:   &typePattern,
	})

	msg := &domain.EmailMessage{
		MessageID: "msg-type-reversal",
		Body:      "$50.00 reversal processed.",
	}

	result, err := parser.Parse(msg, tmpl)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result.TransactionType != "reversal" {
		t.Errorf("transaction_type = %q, want reversal", result.TransactionType)
	}
}

func TestParse_TransactionType_InvalidDefault_FallsBackToDebit(t *testing.T) {
	currency := "USD"
	typeDefault := "withdrawal"
	tmpl := makeTemplate(t, domain.ParsingRules{
		AmountPattern: `\$([\d,]+\.\d{2})`,
		Currency:      &currency,
		TypeDefault:   &typeDefault,
	})

	msg := &domain.EmailMessage{
		MessageID: "msg-type-invalid-default",
		Body:      "$100.00 payment sent.",
	}

	result, err := parser.Parse(msg, tmpl)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result.TransactionType != "debit" {
		t.Errorf("transaction_type = %q, want debit (invalid type_default should fall back)", result.TransactionType)
	}
}
