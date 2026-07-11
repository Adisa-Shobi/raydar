package service

import (
	"bytes"
	"strings"
	"unicode"
	"unicode/utf8"

	"golang.org/x/net/html"
	"golang.org/x/text/unicode/norm"
)

// nlpBuffer wraps bytes.Buffer to track the length in Unicode code points (runes)
// instead of bytes. This ensures that the generated NodeMappings align perfectly
// with the character-based offsets returned by ML tokenizers (fixing the PII emoji bug).
type nlpBuffer struct {
	buf       bytes.Buffer
	runeCount int
}

func (b *nlpBuffer) WriteString(s string) {
	b.buf.WriteString(s)
	b.runeCount += utf8.RuneCountInString(s)
}

func (b *nlpBuffer) String() string {
	return b.buf.String()
}

func (b *nlpBuffer) Len() int {
	return b.runeCount
}

const maxDepth = 1000

// MaxForwardBodyBytes caps the ML input to bound worker CPU/heap on
// malicious payloads. Bank emails are typically <50KB.
const MaxForwardBodyBytes = 256 * 1024

var invisibleGraphicMarks = &unicode.RangeTable{
	R16: []unicode.Range16{
		{0x034F, 0x034F, 1}, // Combining grapheme joiner
		{0x115F, 0x1160, 1}, // Hangul fillers
		{0x3164, 0x3164, 1}, // Hangul filler
		{0xFFA0, 0xFFA0, 1}, // Halfwidth Hangul filler
	},
}

// truncateUTF8 trims s to at most maxBytes while never splitting a rune.
func truncateUTF8(s string, maxBytes int) string {
	if len(s) <= maxBytes {
		return s
	}
	// Walk back to the start of the rune that straddles the cut point.
	for maxBytes > 0 && !utf8.RuneStart(s[maxBytes]) {
		maxBytes--
	}
	return s[:maxBytes]
}

// NodeMapping correlates a span of text in the clean NLP buffer back to
// the specific AST node that produced it.
type NodeMapping struct {
	Node  *html.Node
	Start int
	End   int
}

// NormalizeForNLP normalizes text for NLP extraction.
// It applies NFKC normalization to fold stylized fonts, strips invisible control characters,
// sanitizes pipes to dashes, and collapses excess whitespace.
func NormalizeForNLP(text string) string {
	if text == "" {
		return ""
	}

	// Apply NFKC normalization
	text = norm.NFKC.String(text)

	// Strip invisible control characters (keep Graphic characters and whitespace)
	text = strings.Map(func(r rune) rune {
		// Explicitly drop known invisible marks that Unicode considers "Graphic"
		if unicode.Is(invisibleGraphicMarks, r) || unicode.Is(unicode.Variation_Selector, r) {
			return -1
		}
		if unicode.IsGraphic(r) || unicode.IsSpace(r) {
			return r
		}
		return -1
	}, text)

	// Sanitize pipes
	text = strings.ReplaceAll(text, "|", "-")

	// Collapse whitespace
	return strings.Join(strings.Fields(text), " ")
}

// CleanForNLP parses an HTML string, linearizes leaf tables to natural language,
// and returns the AST, the NLP-ready text, and an index mapping of the AST text nodes.
func CleanForNLP(htmlStr string) (*html.Node, string, []NodeMapping) {
	htmlStr = truncateUTF8(htmlStr, MaxForwardBodyBytes)

	doc, err := html.Parse(strings.NewReader(htmlStr))
	if err != nil {
		// Fallback to basic string processing if parsing fails
		return nil, NormalizeForNLP(htmlStr), nil
	}

	sanitizeAST(doc)

	var buf nlpBuffer
	var mappings []NodeMapping
	walkDOM(doc, &buf, &mappings, false, 0)

	return doc, strings.TrimSpace(buf.String()), mappings
}

// sanitizeAST removes dangerous HTML elements and attributes from the tree.
func sanitizeAST(n *html.Node) {
	var next *html.Node
	for c := n.FirstChild; c != nil; c = next {
		next = c.NextSibling
		sanitizeAST(c)
	}

	if n.Type == html.ElementNode {
		tag := strings.ToLower(n.Data)
		if isDangerousTag(tag) {
			if n.Parent != nil {
				n.Parent.RemoveChild(n)
			}
			return
		}

		var safeAttrs []html.Attribute
		for _, attr := range n.Attr {
			key := strings.ToLower(attr.Key)
			if !isDangerousAttr(key, attr.Val) {
				safeAttrs = append(safeAttrs, attr)
			}
		}
		n.Attr = safeAttrs
	}
}

// walkDOM recursively traverses the AST, building the text buffer and node mappings.
func walkDOM(n *html.Node, buf *nlpBuffer, mappings *[]NodeMapping, skip bool, depth int) {
	if skip || depth > maxDepth {
		return
	}

	if n.Type == html.ElementNode {
		if n.Data == "table" {
			// Check if it's a leaf table (no nested tables)
			if !hasNestedTable(n, depth) {
				linearizeTable(n, buf, mappings, depth)
				return // Skip children, we already handled them
			}
		}
	}

	if n.Type == html.TextNode {
		text := strings.TrimSpace(n.Data)
		if text != "" {
			normText := NormalizeForNLP(text)
			if normText != "" {
				start := buf.Len()
				buf.WriteString(normText)
				end := buf.Len()
				
				*mappings = append(*mappings, NodeMapping{
					Node:  n,
					Start: start,
					End:   end,
				})
				
				buf.WriteString(" ")
			}
		}
	}

	for c := n.FirstChild; c != nil; c = c.NextSibling {
		walkDOM(c, buf, mappings, false, depth+1)
	}
}

// hasNestedTable checks if a node contains any nested <table> elements.
func hasNestedTable(n *html.Node, depth int) bool {
	if depth > maxDepth {
		return false
	}
	for c := n.FirstChild; c != nil; c = c.NextSibling {
		if c.Type == html.ElementNode && c.Data == "table" {
			return true
		}
		if hasNestedTable(c, depth+1) {
			return true
		}
	}
	return false
}

// linearizeTable handles leaf tables, delegating to specific formatters.
func linearizeTable(n *html.Node, buf *nlpBuffer, mappings *[]NodeMapping, depth int) {
	if depth > maxDepth {
		return
	}

	rows := collectTableRows(n, depth)
	if len(rows) == 0 {
		return
	}

	if isColumnarTable(rows) {
		formatColumnarTable(rows, buf, mappings, depth)
		return
	}

	if isKVTable(rows) {
		formatKVTable(rows, buf, mappings, depth)
		return
	}

	formatSequentialTable(rows, buf, mappings, depth)
}

// collectTableRows recursively collects all <tr> elements containing <th> or <td> elements.
func collectTableRows(n *html.Node, depth int) [][]*html.Node {
	var rows [][]*html.Node
	var collect func(*html.Node, int)
	
	collect = func(node *html.Node, curDepth int) {
		if curDepth > maxDepth {
			return
		}
		if node.Type == html.ElementNode && strings.ToLower(node.Data) == "tr" {
			var cells []*html.Node
			for c := node.FirstChild; c != nil; c = c.NextSibling {
				if c.Type == html.ElementNode {
					tag := strings.ToLower(c.Data)
					if tag == "th" || tag == "td" {
						cells = append(cells, c)
					}
				}
			}
			if len(cells) > 0 {
				rows = append(rows, cells)
			}
			return
		}
		for c := node.FirstChild; c != nil; c = c.NextSibling {
			collect(c, curDepth+1)
		}
	}
	
	collect(n, depth)
	return rows
}

// extractCellTextAndMappings traverses a cell to extract its text and text-node mappings.
func extractCellTextAndMappings(cell *html.Node, depth int) (string, []NodeMapping) {
	var cellBuf nlpBuffer
	var cellMappings []NodeMapping
	walkDOM(cell, &cellBuf, &cellMappings, false, depth)
	return strings.TrimSpace(cellBuf.String()), cellMappings
}

// appendMappingText appends text to the buffer and shifts the corresponding mappings.
// It returns the new length of the buffer.
func appendMappingText(buf *nlpBuffer, destMappings *[]NodeMapping, text string, srcMappings []NodeMapping) {
	startOffset := buf.Len()
	buf.WriteString(text)
	
	for _, m := range srcMappings {
		mLen := m.End - m.Start
		*destMappings = append(*destMappings, NodeMapping{
			Node:  m.Node,
			Start: startOffset,
			End:   startOffset + mLen,
		})
		startOffset += mLen + 1 // Add 1 for the space that walkDOM automatically appends
	}
}

// isColumnarTable checks if the first row is entirely <th> headers.
func isColumnarTable(rows [][]*html.Node) bool {
	if len(rows) <= 1 {
		return false
	}
	for _, cell := range rows[0] {
		if strings.ToLower(cell.Data) != "th" {
			return false
		}
	}
	return true
}

// isKVTable checks if every row in the table has exactly two cells.
func isKVTable(rows [][]*html.Node) bool {
	if len(rows) == 0 {
		return false
	}
	for _, row := range rows {
		if len(row) != 2 {
			return false
		}
	}
	return true
}

// formatColumnarTable emits natural language sentences for a columnar table.
// Format: "The [Header] is [Value]. "
func formatColumnarTable(rows [][]*html.Node, buf *nlpBuffer, mappings *[]NodeMapping, depth int) {
	type Header struct {
		text string
		maps []NodeMapping
	}
	
	headers := make([]Header, len(rows[0]))
	for i, cell := range rows[0] {
		text, maps := extractCellTextAndMappings(cell, depth)
		headers[i] = Header{text: text, maps: maps}
	}

	for r := 1; r < len(rows); r++ {
		for c, cell := range rows[r] {
			if c < len(headers) {
				header := headers[c]
				val, valMaps := extractCellTextAndMappings(cell, depth)
				if header.text != "" && val != "" {
					buf.WriteString("The ")
					appendMappingText(buf, mappings, header.text, header.maps)
					buf.WriteString(" is ")
					appendMappingText(buf, mappings, val, valMaps)
					buf.WriteString(". ")
				}
			}
		}
	}
}

// formatKVTable emits a structured key-value pair for each row.
// Format: "[Key]: [Value] "
func formatKVTable(rows [][]*html.Node, buf *nlpBuffer, mappings *[]NodeMapping, depth int) {
	for _, row := range rows {
		key, keyMaps := extractCellTextAndMappings(row[0], depth)
		val, valMaps := extractCellTextAndMappings(row[1], depth)
		
		if key != "" && val != "" {
			buf.WriteString("The ")
			appendMappingText(buf, mappings, key, keyMaps)
			buf.WriteString(" is ")
			appendMappingText(buf, mappings, val, valMaps)
			buf.WriteString(". ")
		}
	}
}

// formatSequentialTable dumps the table cells sequentially.
func formatSequentialTable(rows [][]*html.Node, buf *nlpBuffer, mappings *[]NodeMapping, depth int) {
	for _, row := range rows {
		for _, cell := range row {
			walkDOM(cell, buf, mappings, false, depth)
		}
	}
}
