package money

import (
	"testing"

	"github.com/shopspring/decimal"
	"github.com/stretchr/testify/assert"
)

func TestFormatDisplay(t *testing.T) {
	cases := []struct {
		name         string
		amount       decimal.Decimal
		currencyCode string
		want         string
	}{
		{"grouping", decimal.NewFromFloat(1234567.5), "USD", "$1,234,567.50"},
		{"under a thousand, no grouping", decimal.NewFromFloat(42.5), "USD", "$42.50"},
		{"exactly a thousand", decimal.NewFromInt(1000), "USD", "$1,000.00"},
		{"zero decimal places (JPY)", decimal.NewFromInt(1234), "JPY", "¥1,234"},
		{"three decimal places (BHD)", decimal.NewFromFloat(1234.5), "BHD", "BHD 1,234.500"},
		{"negative amount", decimal.NewFromFloat(-1234.5), "USD", "-$1,234.50"},
		{"rounds extra precision to the currency's digits", decimal.NewFromFloat(1234.567), "USD", "$1,234.57"},
		{"unrecognized currency code falls back", decimal.NewFromFloat(1234.5), "XXX", "1234.50 XXX"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			assert.Equal(t, tc.want, FormatDisplay(tc.amount, tc.currencyCode))
		})
	}
}
