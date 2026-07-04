package domain

import "time"

type ExtractionRequest struct {
	EmailBody   string
	BankEmail   string
	SenderName  string
	Subject     string
}

type ExtractedTransaction struct {
	Amount          float64
	Currency        string
	MerchantName    string
	RawMerchantName string
	TransactionDate time.Time
	Description     string
	PaymentMethod   string
	IsRecurring     bool
	Confidence      float64
	TransactionType string
	Category        string
}

type ClassificationResult struct {
	Label      string  `json:"label"`
	Confidence float64 `json:"confidence"`
}

type StructuredExtraction struct {
	Fields          map[string]any                  `json:"fields"`
	Confidences     map[string]float64              `json:"confidences"`
	Classifications map[string]ClassificationResult `json:"classifications"`
}

type CategorizationRequest struct {
	MerchantName  string
	Amount        float64
	Currency      string
	Description   string
	PaymentMethod string
}

type CategorizedTransaction struct {
	Category    string
	Subcategory string
	Confidence  float64
}
