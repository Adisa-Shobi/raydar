package dto

import "github.com/shobi/raydar-backend/internal/domain"

type RulesRequest struct {
	AmountPattern      string                    `json:"amount_pattern" validate:"required"`
	MerchantExtraction domain.MerchantExtraction `json:"merchant_extraction"`
	DateFormats        []string                  `json:"date_formats"`
	Currency           *string                   `json:"currency"`
	CurrencyPattern    *string                   `json:"currency_pattern"`
	Variants           []VariantRequest          `json:"variants" validate:"required,min=1"`
}

type VariantRequest struct {
	Type               string                     `json:"type" validate:"required,oneof=credit debit reversal"`
	Discriminator      *string                    `json:"discriminator"`
	AmountPattern      *string                    `json:"amount_pattern"`
	MerchantExtraction *domain.MerchantExtraction `json:"merchant_extraction"`
	DateFormats        []string                   `json:"date_formats"`
	Currency           *string                    `json:"currency"`
	CurrencyPattern    *string                    `json:"currency_pattern"`
}

func ToRules(r RulesRequest) domain.ParsingRules {
	variants := make([]domain.TypeVariant, len(r.Variants))
	for i, v := range r.Variants {
		variants[i] = domain.TypeVariant{
			Type:               v.Type,
			Discriminator:      v.Discriminator,
			AmountPattern:      v.AmountPattern,
			MerchantExtraction: v.MerchantExtraction,
			DateFormats:        v.DateFormats,
			Currency:           v.Currency,
			CurrencyPattern:    v.CurrencyPattern,
		}
	}
	return domain.ParsingRules{
		AmountPattern:      r.AmountPattern,
		MerchantExtraction: r.MerchantExtraction,
		DateFormats:        r.DateFormats,
		Currency:           r.Currency,
		CurrencyPattern:    r.CurrencyPattern,
		Variants:           variants,
	}
}
