package extractor

import (
	"context"

	"github.com/shobi/raydar-backend/internal/domain"
)

// Provider defines the interface for interacting with ML-based text extraction services.
// It abstracts the transport details (e.g., HTTP, timeouts, zero-trust headers) from the business layer.
type Provider interface {
	Name() string

	// ExtractEntities runs NER over the given text to find matches for the provided labels.
	// labels is a map of label name to its descriptive prompt.
	ExtractEntities(ctx context.Context, text string, labels map[string]string) ([]domain.ExtractedEntity, *domain.ProviderError)

	// ExtractStructured parses unstructured text into a clean JSON dictionary matching the requested schema.
	// schema is a map describing the expected fields (e.g., {"Sender": {"name": {"type": "str", "description": "..."}}}).
	// classifications is a map of task name to candidate labels.
	ExtractStructured(ctx context.Context, text string, schema map[string]any, classifications map[string][]string) (*domain.StructuredExtraction, *domain.ProviderError)
}
