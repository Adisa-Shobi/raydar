package service

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestIsLikelyTransaction(t *testing.T) {
	// A mock currency lookup matching what getValidCurrencies() would return
	mockCurLookup := currencyLookup{
		byLabel: map[string]string{
			"USD": "USD",
			"$":   "USD",
			"KES": "KES",
			"KSH": "KES",
			"EUR": "EUR",
			"€":   "EUR",
		},
		allSymbols: []string{"USD", "$", "KES", "KSH", "EUR", "€"},
	}
	
	// An empty lookup to test fallback logic
	emptyCurLookup := currencyLookup{}

	cases := []struct {
		name      string
		text      string
		curLookup currencyLookup
		want      bool
	}{
		{
			name:      "valid transaction with digits and supported symbol",
			text:      "Your receipt for $25.00",
			curLookup: mockCurLookup,
			want:      true,
		},
		{
			name:      "valid transaction with digits and supported currency code",
			text:      "You paid 500 KSH to merchant",
			curLookup: mockCurLookup,
			want:      true,
		},
		{
			name:      "valid transaction with digits and supported currency code (case-insensitive check)",
			text:      "You paid 500 ksh to merchant",
			curLookup: mockCurLookup,
			want:      true,
		},
		{
			name:      "missing digits, has currency",
			text:      "Your receipt for USD amounts",
			curLookup: mockCurLookup,
			want:      false, // Needs digits
		},
		{
			name:      "missing currency, has digits",
			text:      "Your receipt for 25.00",
			curLookup: mockCurLookup,
			want:      false, // Needs currency
		},
		{
			name:      "digits and unsupported currency should fail DB check",
			text:      "Your receipt for 100 XYZ",
			curLookup: mockCurLookup,
			want:      false, // XYZ is not in mockCurLookup
		},
		{
			name:      "digits and supported EUR symbol should pass DB check",
			text:      "Your receipt for 100 €",
			curLookup: mockCurLookup,
			want:      true, // € is explicitly in mockCurLookup
		},
		{
			name:      "digits and unsupported GBP symbol should fail DB check (no regex fallback)",
			text:      "Your receipt for 100 £",
			curLookup: mockCurLookup,
			want:      false, // £ is NOT in mockCurLookup
		},
		{
			name:      "empty DB lookup allows any email with digits",
			text:      "Your receipt for 100 €",
			curLookup: emptyCurLookup,
			want:      true,
		},
		{
			name:      "empty DB lookup allows any email with digits (no currency at all)",
			text:      "Your receipt for 100",
			curLookup: emptyCurLookup,
			want:      true,
		},
		{
			name:      "completely irrelevant spam",
			text:      "Hey do you want to buy our new product?",
			curLookup: mockCurLookup,
			want:      false,
		},
		{
			name:      "spam with digits but no currency",
			text:      "Top 10 reasons to buy our product",
			curLookup: mockCurLookup,
			want:      false,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := IsLikelyTransaction(tc.text, tc.curLookup)
			assert.Equal(t, tc.want, got)
		})
	}
}
