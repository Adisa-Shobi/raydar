package service

import (
	"regexp"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestIsLikelyTransaction(t *testing.T) {
	mockHeuristic := &CurrencyHeuristic{
		allSymbols: []string{"USD", "$", "KES", "KSH", "EUR", "€"},
	}

	mockRobustHeuristic := &CurrencyHeuristic{
		allSymbols:     append(mockHeuristic.allSymbols, "R"),
		heuristicRegex: regexp.MustCompile(`(?i)(?:^|\P{L})(USD|\$|KES|KSH|EUR|€|R)(?:\P{L}|$)`),
	}

	emptyHeuristic := &CurrencyHeuristic{}

	cases := []struct {
		name           string
		text           string
		heuristic      *CurrencyHeuristic
		useRobustRegex bool
		want           bool
	}{
		{
			name:      "valid transaction with digits and supported symbol",
			text:      "Your receipt for $25.00",
			heuristic: mockHeuristic,
			want:      true,
		},
		{
			name:      "valid transaction with digits and supported currency code",
			text:      "You paid 500 KSH to merchant",
			heuristic: mockHeuristic,
			want:      true,
		},
		{
			name:      "valid transaction with digits and supported currency code (case-insensitive check)",
			text:      "You paid 500 ksh to merchant",
			heuristic: mockHeuristic,
			want:      true,
		},
		{
			name:      "missing digits, has currency",
			text:      "Your receipt for USD amounts",
			heuristic: mockHeuristic,
			want:      false, // Needs digits
		},
		{
			name:      "missing currency, has digits",
			text:      "Your receipt for 25.00",
			heuristic: mockHeuristic,
			want:      false, // Needs currency
		},
		{
			name:      "digits and unsupported currency should fail DB check",
			text:      "Your receipt for 100 XYZ",
			heuristic: mockHeuristic,
			want:      false, // XYZ is not in mockCurLookup
		},
		{
			name:      "digits and supported EUR symbol should pass DB check",
			text:      "Your receipt for 100 €",
			heuristic: mockHeuristic,
			want:      true, // € is explicitly in mockCurLookup
		},
		{
			name:      "digits and unsupported GBP symbol should fail DB check (no regex fallback)",
			text:      "Your receipt for 100 £",
			heuristic: mockHeuristic,
			want:      false, // £ is NOT in mockCurLookup
		},
		{
			name:      "empty DB lookup allows any email with digits",
			text:      "Your receipt for 100 €",
			heuristic: emptyHeuristic,
			want:      true,
		},
		{
			name:      "empty DB lookup allows any email with digits (no currency at all)",
			text:      "Your receipt for 100",
			heuristic: emptyHeuristic,
			want:      true,
		},
		{
			name:      "completely irrelevant spam",
			text:      "Hey do you want to buy our new product?",
			heuristic: mockHeuristic,
			want:      false,
		},
		{
			name:      "spam with digits but no currency",
			text:      "Top 10 reasons to buy our product",
			heuristic: mockHeuristic,
			want:      false,
		},
		{
			name:           "robust regex: valid standalone R",
			text:           "Total: R 50",
			heuristic:      mockRobustHeuristic,
			useRobustRegex: true,
			want:           true,
		},
		{
			name:           "robust regex: valid adjacent R",
			text:           "Total: R50",
			heuristic:      mockRobustHeuristic,
			useRobustRegex: true,
			want:           true,
		},
		{
			name:           "robust regex: invalid R inside receipt",
			text:           "Order receipt 50",
			heuristic:      mockRobustHeuristic,
			useRobustRegex: true,
			want:           false,
		},
		{
			name:           "robust regex: valid EUR",
			text:           "<td>EUR</td><td>50</td>",
			heuristic:      mockRobustHeuristic,
			useRobustRegex: true,
			want:           true,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := tc.heuristic.IsLikelyTransaction(tc.text, tc.useRobustRegex)
			assert.Equal(t, tc.want, got)
		})
	}
}
