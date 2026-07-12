package service

import (
	"regexp"
	"slices"
	"strings"
)

// digitRegex matches any text containing at least one digit (0-9).
var digitRegex = regexp.MustCompile(`\d`)

// CurrencyHeuristic caches the regex and symbol lists needed for fast transaction checks
type CurrencyHeuristic struct {
	allSymbols     []string
	heuristicRegex *regexp.Regexp
}

// NewCurrencyHeuristic builds a fast heuristic checker from the known currency symbols
func NewCurrencyHeuristic(uniqueSymbols map[string]bool) *CurrencyHeuristic {
	allSymbols := make([]string, 0, len(uniqueSymbols))
	for sym := range uniqueSymbols {
		allSymbols = append(allSymbols, sym)
	}

	var heuristicRegex *regexp.Regexp
	if len(allSymbols) > 0 {
		symbolsCopy := make([]string, len(allSymbols))
		copy(symbolsCopy, allSymbols)
		// Sort by length descending to greedily match longest symbols first (e.g. KSH before K)
		slices.SortFunc(symbolsCopy, func(a, b string) int {
			return len(b) - len(a)
		})
		var escaped []string
		for _, sym := range symbolsCopy {
			escaped = append(escaped, regexp.QuoteMeta(sym))
		}
		pattern := `(?i)(?:^|\P{L})(` + strings.Join(escaped, `|`) + `)(?:\P{L}|$)`
		heuristicRegex = regexp.MustCompile(pattern)
	}

	return &CurrencyHeuristic{
		allSymbols:     allSymbols,
		heuristicRegex: heuristicRegex,
	}
}

// IsLikelyTransaction determines if a block of text could be a transactional email.
// A valid transaction must contain both an amount (digits) and a currency (symbol or code).
// If either is missing, it skips ML extraction.
func (h *CurrencyHeuristic) IsLikelyTransaction(text string, useRobustRegex bool) bool {
	if !digitRegex.MatchString(text) {
		return false
	}

	if len(h.allSymbols) == 0 {
		return true
	}

	if useRobustRegex && h.heuristicRegex != nil {
		if h.heuristicRegex.MatchString(text) {
			return true
		}
	} else {
		upperText := strings.ToUpper(text)
		for _, label := range h.allSymbols {
			if strings.Contains(upperText, label) {
				return true
			}
		}
	}

	return false
}
