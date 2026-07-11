package service_test

import (
	"context"
	"testing"

	"github.com/shobi/raydar-backend/internal/domain"
	"github.com/shobi/raydar-backend/internal/service"
	"github.com/shobi/raydar-backend/tests/testhelpers/extractorprov"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestMLRedactor_ExactSlicing(t *testing.T) {
	fakeExt := &extractorprov.Fake{
		ExtractEntitiesFn: func(ctx context.Context, text string, labels map[string]string) ([]domain.ExtractedEntity, *domain.ProviderError) {
			// Simulate finding "John Doe" and "Jane" in the text
			// Text: "Hello John Doe and Jane."
			//        012345678901234567890123
			// "John Doe" -> Start: 6, End: 14
			// "Jane" -> Start: 19, End: 23
			return []domain.ExtractedEntity{
				{Text: "John Doe", Start: 6, End: 14},
				{Text: "Jane", Start: 19, End: 23},
			}, nil
		},
	}

	mlRedactor := service.NewMLPIIRedactor(fakeExt)

	text := "Hello John Doe and Jane."
	redacted, meta, err := mlRedactor.Redact(context.Background(), text)

	require.NoError(t, err)
	assert.Equal(t, "Hello [NAME] and [NAME].", redacted)
	assert.Equal(t, map[string]int{"NAME": 2}, meta.Counts)
}

func TestMLRedactor_SubstringOverlap(t *testing.T) {
	fakeExt := &extractorprov.Fake{
		ExtractEntitiesFn: func(ctx context.Context, text string, labels map[string]string) ([]domain.ExtractedEntity, *domain.ProviderError) {
			// Real-world overlap case:
			// Text: "John is visiting Johnathon"
			//        01234567890123456789012345
			// "John" -> Start: 0, End: 4
			// "Johnathon" -> Start: 17, End: 26
			return []domain.ExtractedEntity{
				{Text: "John", Start: 0, End: 4},
				{Text: "Johnathon", Start: 17, End: 26},
			}, nil
		},
	}

	mlRedactor := service.NewMLPIIRedactor(fakeExt)

	text := "John is visiting Johnathon"
	redacted, meta, err := mlRedactor.Redact(context.Background(), text)

	require.NoError(t, err)
	// Because of descending index sorting, it replaces Johnathon first (so Johnathon -> [NAME]),
	// then it replaces John -> [NAME].
	// This prevents the bug where replacing "John" first would turn "Johnathon" into "[NAME]athon".
	assert.Equal(t, "[NAME] is visiting [NAME]", redacted)
	assert.Equal(t, map[string]int{"NAME": 2}, meta.Counts)
}

func TestMLRedactor_NilProvider(t *testing.T) {
	mlRedactor := service.NewMLPIIRedactor(nil)

	text := "John is visiting Johnathon"
	redacted, meta, err := mlRedactor.Redact(context.Background(), text)

	require.NoError(t, err)
	assert.Equal(t, "John is visiting Johnathon", redacted)
	assert.Empty(t, meta.Counts)
}

func TestMLRedactor_ASTMapping_CrossNode(t *testing.T) {
	// A name split across multiple tags
	htmlBody := `<td><span>Tim</span> <span>Cook</span></td>`
	
	// The NLP extraction returns the index of "Tim Cook" in the normalized buffer.
	// Buffer: "Tim Cook" (T is 0, k is 8)
	fakeExt := &extractorprov.Fake{
		ExtractEntitiesFn: func(ctx context.Context, text string, labels map[string]string) ([]domain.ExtractedEntity, *domain.ProviderError) {
			return []domain.ExtractedEntity{
				{Text: "Tim Cook", Start: 0, End: 8},
			}, nil
		},
	}
	r := service.NewMLPIIRedactor(fakeExt)
	
	res, meta, err := r.Redact(context.Background(), htmlBody)
	assert.NoError(t, err)
	// We expect the text nodes to be individually redacted, perfectly preserving the span tags!
	assert.Equal(t, `<span>[NAME]</span> <span>[NAME]</span>`, res)
	assert.Equal(t, 2, meta.Counts["NAME"]) // Matched twice (once for Tim, once for Cook)
}

func TestMLRedactor_ASTMapping_Whitespace(t *testing.T) {
	// Complex whitespace and stylized fonts.
	htmlBody := `<span>𝒯𝒾𝓂</span> <span>   Cook sent you $2</span>`
	
	// Buffer will be: "Tim Cook sent you $2"
	// "Tim Cook" spans 0 to 8.
	fakeExt := &extractorprov.Fake{
		ExtractEntitiesFn: func(ctx context.Context, text string, labels map[string]string) ([]domain.ExtractedEntity, *domain.ProviderError) {
			return []domain.ExtractedEntity{
				{Text: "Tim Cook", Start: 0, End: 8},
			}, nil
		},
	}
	r := service.NewMLPIIRedactor(fakeExt)
	
	res, _, err := r.Redact(context.Background(), htmlBody)
	assert.NoError(t, err)
	// The leading spaces are stripped and font normalized by the replacement logic.
	// But the non-PII text "sent you $2" is perfectly preserved!
	assert.Equal(t, `<span>[NAME]</span> <span>[NAME] sent you $2</span>`, res)
}

func TestMLRedactor_HTMLPreservation(t *testing.T) {
	fakeExt := &extractorprov.Fake{
		ExtractEntitiesFn: func(ctx context.Context, text string, labels map[string]string) ([]domain.ExtractedEntity, *domain.ProviderError) {
			// Simulate finding "body" and "John Doe"
			// Normalized buffer: "Hello John Doe, your body looks great."
			return []domain.ExtractedEntity{
				{Text: "body", Start: 21, End: 25},
				{Text: "John Doe", Start: 6, End: 14},
			}, nil
		},
	}

	mlRedactor := service.NewMLPIIRedactor(fakeExt)

	// We purposely use "body" as a name to ensure the <body> tag itself doesn't get corrupted
	htmlStr := `<html><body class="body"><p>Hello John Doe, your body looks great.</p></body></html>`
	redacted, meta, err := mlRedactor.Redact(context.Background(), htmlStr)

	require.NoError(t, err)
	
	// The <body> tag and its attributes should NOT be touched.
	// Only the visible text should be redacted.
	expected := `<html><head></head><body class="body"><p>Hello [NAME], your [NAME] looks great.</p></body></html>`
	assert.Equal(t, expected, redacted)
	assert.Equal(t, map[string]int{"NAME": 2}, meta.Counts)
}

func TestMLRedactor_WhitespaceAgnostic(t *testing.T) {
	fakeExt := &extractorprov.Fake{
		ExtractEntitiesFn: func(ctx context.Context, text string, labels map[string]string) ([]domain.ExtractedEntity, *domain.ProviderError) {
			// Simulate the ML model returning normalized whitespace
			// Normalized buffer: "Hello John Doe. Meet John Doe and John Doe."
			return []domain.ExtractedEntity{
				{Text: "John Doe", Start: 6, End: 14},
				{Text: "John Doe", Start: 21, End: 29},
				{Text: "John Doe", Start: 34, End: 42},
			}, nil
		},
	}

	mlRedactor := service.NewMLPIIRedactor(fakeExt)

	// Original text has double spaces, tabs, and newlines between John and Doe
	text := "Hello John  Doe. Meet John\tDoe and John\nDoe."
	redacted, meta, err := mlRedactor.Redact(context.Background(), text)

	require.NoError(t, err)
	assert.Equal(t, "Hello [NAME]. Meet [NAME] and [NAME].", redacted)
	assert.Equal(t, map[string]int{"NAME": 3}, meta.Counts)
}

func TestMLRedactor_EmojiOffset(t *testing.T) {
	fakeExt := &extractorprov.Fake{
		ExtractEntitiesFn: func(ctx context.Context, text string, labels map[string]string) ([]domain.ExtractedEntity, *domain.ProviderError) {
			// Buffer: "👋 John Doe"
			// The waving hand emoji "👋" requires 4 bytes in UTF-8, but 1 rune in Go.
			// Text slicing by the ML model operates on characters, not bytes.
			// '👋' is at index 0. ' ' is at index 1. "John Doe" is at index 2 to 10.
			return []domain.ExtractedEntity{
				{Text: "John Doe", Start: 2, End: 10},
			}, nil
		},
	}

	mlRedactor := service.NewMLPIIRedactor(fakeExt)

	text := "👋 John Doe"
	redacted, meta, err := mlRedactor.Redact(context.Background(), text)

	require.NoError(t, err)
	// Ensures offset slicing matches character length rather than byte length.
	assert.Equal(t, "👋 [NAME]", redacted)
	assert.Equal(t, map[string]int{"NAME": 1}, meta.Counts)
}
