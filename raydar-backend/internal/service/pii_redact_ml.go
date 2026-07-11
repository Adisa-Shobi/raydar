package service

import (
	"bytes"
	"context"
	"log/slog"
	"regexp"
	"sort"
	"strings"

	"golang.org/x/net/html"

	"github.com/shobi/raydar-backend/internal/domain"
	"github.com/shobi/raydar-backend/internal/provider/extractor"
)

// mlRedactor calls the configured ML extractor to detect person names.
// It is intentionally narrow: only NAME-class entities are masked here;
// structured patterns (PAN, IBAN, ACCOUNT) are handled by regexRedactor.
type mlRedactor struct {
	extractor extractor.Provider
	logger    *slog.Logger
}

// NewMLPIIRedactor returns a PIIRedactor that calls the ML extractor.
func NewMLPIIRedactor(ext extractor.Provider) PIIRedactor {
	return &mlRedactor{extractor: ext}
}

func (m *mlRedactor) Redact(ctx context.Context, body string) (string, domain.RedactionMetadata, error) {
	meta := domain.RedactionMetadata{Counts: map[string]int{}}

	if m.extractor == nil {
		return body, meta, nil
	}

	doc, cleanText, mappings := CleanForNLP(body)
	if cleanText == "" || len(mappings) == 0 {
		return body, meta, nil
	}

	labels := map[string]string{
		"NAME": "A person's full name, first name, or last name",
	}

	entities, err := m.extractor.ExtractEntities(ctx, cleanText, labels)
	if err != nil {
		if ctxErr := ctx.Err(); ctxErr != nil {
			return body, meta, ctxErr
		}
		if m.logger != nil {
			m.logger.WarnContext(ctx, "ml-redactor unavailable; falling back to regex-only redaction", "error", err)
		}
		return body, meta, nil
	}

	// Filter and sort entities by length descending
	var validNames []domain.ExtractedEntity
	for _, e := range entities {
		if e.Text != "" {
			validNames = append(validNames, e)
		}
	}
	sort.Slice(validNames, func(i, j int) bool {
		return len(validNames[i].Text) > len(validNames[j].Text)
	})

	if len(validNames) == 0 {
		return body, meta, nil
	}

	applyRedactionsToAST(mappings, cleanText, validNames, &meta)
	meta.Rules = sortedKeys(meta.Counts)
	
	// Render the safely mutated AST back to an HTML string
	var finalBuf bytes.Buffer
	if err := renderRedacted(&finalBuf, doc, body); err != nil {
		if m.logger != nil {
			m.logger.WarnContext(ctx, "failed to render mutated AST", "error", err)
		}
		// Fallback to original body if render fails
		return body, meta, nil
	}
	
	return finalBuf.String(), meta, nil
}

// renderRedacted renders the mutated AST. html.Parse always synthesizes
// <html>/<head>/<body> wrappers; when the original input had no document
// structure, only the body's children are rendered so fragments and
// plain-text bodies keep their original shape.
func renderRedacted(buf *bytes.Buffer, doc *html.Node, original string) error {
	lower := strings.ToLower(original)
	if strings.Contains(lower, "<html") || strings.Contains(lower, "<body") {
		return html.Render(buf, doc)
	}
	bodyNode := findBody(doc)
	if bodyNode == nil {
		return html.Render(buf, doc)
	}
	for c := bodyNode.FirstChild; c != nil; c = c.NextSibling {
		if err := html.Render(buf, c); err != nil {
			return err
		}
	}
	return nil
}

func findBody(n *html.Node) *html.Node {
	if n.Type == html.ElementNode && n.Data == "body" {
		return n
	}
	for c := n.FirstChild; c != nil; c = c.NextSibling {
		if b := findBody(c); b != nil {
			return b
		}
	}
	return nil
}

// applyRedactionsToAST iterates through extracted entities and safely mutates the overlapping AST nodes.
func applyRedactionsToAST(mappings []NodeMapping, cleanText string, entities []domain.ExtractedEntity, meta *domain.RedactionMetadata) {
	for _, entity := range entities {
		startIdx := entity.Start
		endIdx := entity.End
		
		// Use binary search to quickly find the first overlapping NodeMapping
		firstOverlap := sort.Search(len(mappings), func(i int) bool {
			return mappings[i].End > startIdx
		})

		for i := firstOverlap; i < len(mappings); i++ {
			m := mappings[i]
			// If this node starts after our entity ends, we can stop evaluating for this entity.
			if m.Start >= endIdx {
				break
			}
			
			// Calculate the exact string intersection from the clean text buffer.
			overlapStart := max(m.Start, startIdx)
			overlapEnd := min(m.End, endIdx)
			
			// Safety bounds check. Since mappings use rune offsets, slice the text as runes.
			runes := []rune(cleanText)
			if overlapStart < overlapEnd && overlapEnd <= len(runes) {
				overlappingSubStr := string(runes[overlapStart:overlapEnd])
				
				// Ensure it's not a generic whitespace boundary that got caught
				if strings.TrimSpace(overlappingSubStr) != "" {
					nodeNormText := NormalizeForNLP(m.Node.Data)
					
					// Case-insensitive regex replacement for the specific overlapping substring
					escaped := regexp.QuoteMeta(overlappingSubStr)
					pattern := strings.ReplaceAll(escaped, " ", "\\s+")
					re, err := regexp.Compile("(?i)" + pattern)
					if err == nil {
						matches := re.FindAllString(nodeNormText, -1)
						if len(matches) > 0 {
							// Mutate the AST text node directly
							m.Node.Data = re.ReplaceAllString(nodeNormText, "[NAME]")
							meta.Counts["NAME"] += len(matches)
						}
					}
				}
			}
		}
	}
}

// hybridRedactor sequences regex (structured patterns) then ML (names).
// If the ML extractor is down, it returns the regex-only output.
type hybridRedactor struct {
	regex *regexRedactor
	ml    PIIRedactor
}

// NewHybridPIIRedactor returns a PIIRedactor that runs regex rules for
// structured PII (PAN, IBAN, account numbers) and the ML extractor for
// person names. Sidecar degradation is logged at Warn.
func NewHybridPIIRedactor(ext extractor.Provider, logger *slog.Logger) PIIRedactor {
	return &hybridRedactor{
		regex: &regexRedactor{rules: defaultRules()},
		ml:    &mlRedactor{extractor: ext, logger: logger},
	}
}

func (h *hybridRedactor) Redact(ctx context.Context, text string) (string, domain.RedactionMetadata, error) {
	out, meta, err := h.regex.Redact(ctx, text)
	if err != nil {
		return text, meta, err
	}

	out2, meta2, _ := h.ml.Redact(ctx, out)

	for k, v := range meta2.Counts {
		meta.Counts[k] += v
	}
	meta.Rules = sortedKeys(meta.Counts)
	return out2, meta, nil
}
