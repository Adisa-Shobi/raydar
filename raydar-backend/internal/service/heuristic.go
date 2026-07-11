package service

import (
	"regexp"
	"strings"
)

// digitRegex matches any text containing at least one digit (0-9).
var digitRegex = regexp.MustCompile(`\d`)


// IsLikelyTransaction determines if a block of text could be a transactional email.
// A valid transaction must contain both an amount (digits) and a currency (symbol or code).
// If either is missing, it skips ML extraction.
func IsLikelyTransaction(text string, curLookup currencyLookup) bool {
	if !digitRegex.MatchString(text) {
		return false
	}
	
	// If the DB lookup is empty/failing, let the transaction through to the 
	// ML model so we don't drop legitimate emails during a database outage.
	if len(curLookup.byLabel) == 0 {
		return true
	}

	// Check if any supported currency symbol or code exists in the text.
	// We use allSymbols (which includes ambiguous symbols like $) to ensure
	// we don't accidentally drop valid transactions just because a symbol
	// is shared by multiple currencies.
	upperText := strings.ToUpper(text)
	for _, label := range curLookup.allSymbols {
		if strings.Contains(upperText, label) {
			return true
		}
	}
	
	return false
}
