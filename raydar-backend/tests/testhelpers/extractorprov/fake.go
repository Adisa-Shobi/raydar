// Package extractorprov is a test-only fake of extractor.Provider.
package extractorprov

import (
	"context"

	"github.com/shobi/raydar-backend/internal/domain"
	"github.com/shobi/raydar-backend/internal/provider/extractor"
)

type Fake struct {
	NameValue           string // default "fake_extractor"
	ExtractEntitiesFn   func(ctx context.Context, text string, labels map[string]string) ([]domain.ExtractedEntity, *domain.ProviderError)
	ExtractStructuredFn func(ctx context.Context, text string, schema map[string]interface{}, classifications map[string][]string) (*domain.StructuredExtraction, *domain.ProviderError)
}

func (f *Fake) Name() string {
	if f.NameValue == "" {
		return "fake_extractor"
	}
	return f.NameValue
}

func (f *Fake) ExtractEntities(ctx context.Context, text string, labels map[string]string) ([]domain.ExtractedEntity, *domain.ProviderError) {
	if f.ExtractEntitiesFn != nil {
		return f.ExtractEntitiesFn(ctx, text, labels)
	}
	return nil, nil
}

func (f *Fake) ExtractStructured(ctx context.Context, text string, schema map[string]interface{}, classifications map[string][]string) (*domain.StructuredExtraction, *domain.ProviderError) {
	if f.ExtractStructuredFn != nil {
		return f.ExtractStructuredFn(ctx, text, schema, classifications)
	}
	return nil, nil
}

var _ extractor.Provider = (*Fake)(nil)
