// Package money centralizes exact decimal handling so no monetary value
// round-trips through float64 anywhere in the backend.
package money

import (
	"strings"

	"github.com/shopspring/decimal"
)

// Parse converts a raw amount string (as extracted from an email, e.g.
// "1,234.56") into an exact decimal. Grouping separators are stripped
// before parsing; the caller is responsible for locale-specific decimal
// separator normalization upstream if needed.
func Parse(s string) (decimal.Decimal, error) {
	cleaned := strings.ReplaceAll(strings.TrimSpace(s), ",", "")
	return decimal.NewFromString(cleaned)
}

// ToMinor scales a decimal amount to an integer count of its currency's
// minor unit (e.g. cents), per the currency's decimal places.
func ToMinor(d decimal.Decimal, decimalPlaces int32) int64 {
	return d.Shift(decimalPlaces).IntPart()
}

// FromMinor reconstructs a decimal amount from an integer minor-unit count.
func FromMinor(minor int64, decimalPlaces int32) decimal.Decimal {
	return decimal.New(minor, -decimalPlaces)
}

// Format renders a decimal amount fixed to its currency's decimal places,
// for JSON transport (money is always transmitted as a string — a JSON
// number is an IEEE-754 double on the client and would silently reintroduce
// float imprecision).
func Format(d decimal.Decimal, decimalPlaces int32) string {
	return d.StringFixed(decimalPlaces)
}

// Convert applies an exchange rate to an amount and rounds to the target
// currency's decimal places, half-up (matches what users see on receipts).
// Rate is a ratio, not money, so it stays float64.
func Convert(amount decimal.Decimal, rate float64, decimalPlaces int32) decimal.Decimal {
	return amount.Mul(decimal.NewFromFloat(rate)).Round(decimalPlaces)
}
