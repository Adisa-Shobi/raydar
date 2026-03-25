package domain

import "time"

type ExchangeRate struct {
	From       string
	To         string
	Rate       float64
	Source     string
	FetchedAt  time.Time
	ValidUntil time.Time
}

// Currency represents a supported currency from the supported_currencies table.
type Currency struct {
	Code          string
	Name          string
	Symbol        string
	DecimalPlaces int
}
