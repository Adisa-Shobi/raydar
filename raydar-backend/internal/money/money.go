// Package money centralizes exact decimal handling so no monetary value
// round-trips through float64 anywhere in the backend.
package money

import (
	"strings"

	"github.com/bojanz/currency"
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

// displayLocale fixes symbol placement, grouping, and decimal separator for
// FormatDisplay. The app has no per-user locale setting today, so this
// matches the US-style formatting already used elsewhere (e.g. dashboard tiles).
var displayLocale = currency.NewLocale("en-US")

// FormatDisplay renders amount as human-readable copy for notification/UI
// text — e.g. FormatDisplay(1234.5, "USD") -> "$1,234.50",
// FormatDisplay(1234, "JPY") -> "¥1,234". Delegates symbol placement,
// digit grouping, and per-currency decimal places (JPY=0, BHD=3, ...) to
// bojanz/currency's CLDR data instead of hand-rolled formatting, and stays
// off float64 the whole way: the decimal.Decimal's exact string goes
// straight into an apd-backed currency.Amount.
// Falls back to a plain "<amount> <code>" string for an unrecognized
// currency code, so a formatting edge case never blocks a notification.
func FormatDisplay(d decimal.Decimal, currencyCode string) string {
	amt, err := currency.NewAmount(d.String(), currencyCode)
	if err != nil {
		return d.StringFixed(2) + " " + currencyCode
	}
	amt = amt.Round()
	return currency.NewFormatter(displayLocale).Format(amt)
}

// Amount is the standard money DTO for API responses: the exact machine value,
// its ISO currency, and a pre-formatted display string. Every client renders
// Display as-is instead of re-formatting Amount with its own (possibly
// disagreeing) engine; Amount is still there for any client-side math.
type Amount struct {
	Amount   string `json:"amount"`
	Currency string `json:"currency"`
	Display  string `json:"display"`
}

// NewAmount builds the Amount DTO for d in currencyCode, fixed to decimalPlaces
// (the currency's own decimal places — callers get this from currency meta,
// never hardcode 2).
func NewAmount(d decimal.Decimal, currencyCode string, decimalPlaces int32) Amount {
	return Amount{
		Amount:   Format(d, decimalPlaces),
		Currency: currencyCode,
		Display:  FormatDisplay(d, currencyCode),
	}
}
