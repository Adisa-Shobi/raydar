package service

import (
	"bytes"
	"io"
	"regexp"
	"sort"
	"strings"

	"golang.org/x/net/html"
	"golang.org/x/text/unicode/norm"

	"github.com/shobi/raydar-backend/internal/domain"
)

// `<` + letter + terminator — cheap "is this HTML?" detector.
var htmlTagPattern = regexp.MustCompile(`<[a-zA-Z][a-zA-Z0-9]*[\s/>]`)

// dangerousTags are HTML elements stripped (tag + content) to prevent stored
// XSS if a downstream renderer ever treats the body as HTML.
var dangerousTags = map[string]bool{
	"script": true, "style": true, "iframe": true,
	"object": true, "embed": true, "form": true,
	"input": true, "button": true, "noscript": true,
	"link": true, "meta": true,
}

const dangerousAttrPrefix = "on" // onclick, onload, …

var dangerousURLSchemes = []string{"javascript:", "data:text/html", "vbscript:"}

// Stripped during normalization so e.g. PAN<ZWSP>PAN collapses before regex.
var zeroWidthRunes = map[rune]bool{
	0x200B: true, // ZERO WIDTH SPACE
	0x200C: true, // ZERO WIDTH NON-JOINER
	0x200D: true, // ZERO WIDTH JOINER
	0x2060: true, // WORD JOINER
	0xFEFF: true, // ZERO WIDTH NO-BREAK SPACE / BOM
}

// PIIRedactor scrubs user-identifying PII while preserving transaction
// context (amounts, emails, phones, dates, references) so admins can author
// parsing templates against the sample. Masks are shape-preserving.
type PIIRedactor interface {
	Redact(text string) (string, domain.RedactionMetadata, error)
}

type redactRule struct {
	Name   string
	Re     *regexp.Regexp
	Mask   func(match string, groups []string) string
	Verify func(match string) bool // optional — return false to skip the match (e.g. Luhn for PAN)
}

type regexRedactor struct {
	rules []redactRule
}

func NewRegexPIIRedactor() PIIRedactor {
	return &regexRedactor{rules: defaultRules()}
}

func (r *regexRedactor) Redact(text string) (string, domain.RedactionMetadata, error) {
	meta := domain.RedactionMetadata{Counts: map[string]int{}}

	// NFKC folds full-width digits to ASCII and the strip collapses
	// zero-width separators so attackers can't bypass the digit regexes.
	text = norm.NFKC.String(text)
	text = strings.Map(func(r rune) rune {
		if zeroWidthRunes[r] {
			return -1
		}
		return r
	}, text)

	var redacted string
	if looksLikeHTML(text) {
		out, err := r.redactHTML(text, &meta)
		if err != nil {
			return "", meta, err
		}
		redacted = out
	} else {
		redacted = r.redactText(text, &meta)
	}

	meta.Rules = sortedKeys(meta.Counts)
	return redacted, meta, nil
}

// redactText applies each rule in declared order. PAN / IBAN / context-anchored
// IDs run before the generic ACCOUNT catch-all so they aren't shadowed.
func (r *regexRedactor) redactText(text string, meta *domain.RedactionMetadata) string {
	for _, rule := range r.rules {
		text = rule.Re.ReplaceAllStringFunc(text, func(m string) string {
			if rule.Verify != nil && !rule.Verify(m) {
				return m
			}
			groups := rule.Re.FindStringSubmatch(m)
			meta.Counts[rule.Name]++
			return rule.Mask(m, groups)
		})
	}
	return text
}

// redactHTML walks the body token-by-token, running the rule set over text
// nodes, attribute values, and comments. Dangerous tags + subtrees are
// dropped. We use html.NewTokenizer (not html.Parse) to avoid the parser
// synthesising <html>/<head>/<body>/<tbody> wrappers — the admin UI needs
// the redacted bytes to mirror real bank-email structure.
func (r *regexRedactor) redactHTML(body string, meta *domain.RedactionMetadata) (string, error) {
	z := html.NewTokenizer(strings.NewReader(body))
	var buf bytes.Buffer
	dropDepth := 0 // > 0 inside a stripped subtree — emit nothing

	for {
		tt := z.Next()
		switch tt {
		case html.ErrorToken:
			if err := z.Err(); err != nil && err != io.EOF {
				return "", err
			}
			return buf.String(), nil

		case html.TextToken:
			if dropDepth > 0 {
				continue
			}
			// Per-rule redaction + lone-digit-node catch for tabular HTML
			// where "Account" and the digits live in sibling <td>s.
			decoded := string(z.Text())
			redacted := r.redactText(decoded, meta)
			redacted = maskLoneDigitNode(redacted, meta)
			buf.WriteString(html.EscapeString(redacted))

		case html.StartTagToken:
			name, hasAttr := z.TagName()
			tag := strings.ToLower(string(name))
			if dropDepth > 0 || dangerousTags[tag] {
				if !voidElements[tag] {
					dropDepth++
				}
				continue
			}
			writeTag(&buf, tag, hasAttr, z, r, meta, false)

		case html.EndTagToken:
			name, _ := z.TagName()
			tag := strings.ToLower(string(name))
			if dropDepth > 0 {
				if !voidElements[tag] {
					dropDepth--
				}
				continue
			}
			// Orphan dangerous end-tag (no matching open) — drop, don't emit.
			if dangerousTags[tag] {
				continue
			}
			buf.WriteString("</")
			buf.WriteString(tag)
			buf.WriteString(">")

		case html.SelfClosingTagToken:
			name, hasAttr := z.TagName()
			tag := strings.ToLower(string(name))
			if dropDepth > 0 || dangerousTags[tag] {
				continue
			}
			writeTag(&buf, tag, hasAttr, z, r, meta, true)

		case html.CommentToken:
			if dropDepth > 0 {
				continue
			}
			// Outlook conditional comments can hide PII; redact the body.
			text := string(z.Text())
			redacted := r.redactText(text, meta)
			redacted = maskLoneDigitNode(redacted, meta)
			buf.WriteString("<!--")
			buf.WriteString(html.EscapeString(redacted))
			buf.WriteString("-->")

		case html.DoctypeToken:
			if dropDepth == 0 {
				buf.Write(z.Raw())
			}
		}
	}
}

// HTML5 void elements: no end token ever follows, so drop-mode mustn't push.
var voidElements = map[string]bool{
	"area": true, "base": true, "br": true, "col": true,
	"embed": true, "hr": true, "img": true, "input": true,
	"keygen": true, "link": true, "meta": true, "param": true,
	"source": true, "track": true, "wbr": true,
}

// writeTag re-emits a non-dangerous tag, redacting attribute values and
// dropping event handlers + dangerous URL schemes.
func writeTag(buf *bytes.Buffer, tag string, hasAttr bool, z *html.Tokenizer, r *regexRedactor, meta *domain.RedactionMetadata, selfClosing bool) {
	buf.WriteString("<")
	buf.WriteString(tag)
	if hasAttr {
		for {
			keyB, valB, more := z.TagAttr()
			key := strings.ToLower(string(keyB))
			val := string(valB)
			if key == "" {
				if !more {
					break
				}
				continue
			}
			if isDangerousAttr(key, val) {
				if !more {
					break
				}
				continue
			}
			redactedVal := r.redactText(val, meta)
			redactedVal = maskLoneDigitNode(redactedVal, meta)
			buf.WriteString(" ")
			buf.WriteString(key)
			buf.WriteString(`="`)
			buf.WriteString(html.EscapeString(redactedVal))
			buf.WriteString(`"`)
			if !more {
				break
			}
		}
	}
	if selfClosing {
		buf.WriteString("/>")
	} else {
		buf.WriteString(">")
	}
}

// isDangerousAttr drops event handlers (on*) and URL attributes whose value
// uses a dangerous scheme.
func isDangerousAttr(key, val string) bool {
	if strings.HasPrefix(key, dangerousAttrPrefix) {
		return true
	}
	switch key {
	case "href", "src", "action", "formaction", "xlink:href":
		trimmed := strings.ToLower(strings.TrimSpace(val))
		for _, scheme := range dangerousURLSchemes {
			if strings.HasPrefix(trimmed, scheme) {
				return true
			}
		}
	}
	return false
}

// looksLikeHTML detects a tag opener (rejects plain `value < 10`).
func looksLikeHTML(s string) bool {
	if len(s) == 0 {
		return false
	}
	return htmlTagPattern.MatchString(s)
}

// Text node containing only 8-17 digits + whitespace.
var loneDigitsPattern = regexp.MustCompile(`^(\s*)(\d{8,17})(\s*)$`)

// maskLoneDigitNode catches the tabular pattern: "Account" in one <td>, the
// digits alone in a sibling <td>. The cross-node ACCOUNT regex can't see this.
func maskLoneDigitNode(text string, meta *domain.RedactionMetadata) string {
	m := loneDigitsPattern.FindStringSubmatch(text)
	if m == nil {
		return text
	}
	meta.Counts["ACCOUNT"]++
	return m[1] + strings.Repeat("X", len(m[2])) + m[3]
}

func sortedKeys(m map[string]int) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}

func defaultRules() []redactRule {
	return []redactRule{
		// 13-19 digits with optional space/dash separators, Luhn-verified.
		// Mask keeps last 4 visible.
		{
			Name:   "PAN",
			Re:     regexp.MustCompile(`(?:\d[ -]?){12,18}\d`),
			Mask:   maskPAN,
			Verify: luhnValid,
		},
		// IBAN: country code + check digits + 10-30 alphanumerics.
		{
			Name: "IBAN",
			Re:   regexp.MustCompile(`\b[A-Z]{2}\d{2}[A-Z0-9]{10,30}\b`),
			Mask: maskIBAN,
		},
		// Kenyan tax PIN: letter + 9 digits + letter.
		{
			Name: "KRA_PIN",
			Re:   regexp.MustCompile(`\b[A-Z]\d{9}[A-Z]\b`),
			Mask: maskKRAPIN,
		},
		// BVN/NIN: 11 digits, anchored on the literal label to avoid eating
		// unrelated 11-digit numbers.
		{
			Name: "BVN",
			Re:   regexp.MustCompile(`(?i)(BVN[:\s]+)(\d{11})\b`),
			Mask: maskContextID,
		},
		{
			Name: "NIN",
			Re:   regexp.MustCompile(`(?i)(NIN[:\s]+)(\d{11})\b`),
			Mask: maskContextID,
		},
		// Account number: 8-17 digits preceded by an account label (up to
		// 40 non-digit chars between, to span HTML cell boundaries). Bare
		// digit runs are NOT caught — admins need refs/phones for parsing.
		{
			Name: "ACCOUNT",
			Re:   regexp.MustCompile(`(?i)\b(account|a/c|acct?|from\s+account|to\s+account)\b([^\d]{0,40})(\d{8,17})\b`),
			Mask: maskContextAccount,
		},
		// Greeting-line names. \p{L} so Cyrillic/accented names match;
		// Go's \b is ASCII-only, hence the (^|\s) anchor.
		{
			Name: "GREETING_NAME",
			// ponytail: 5-part cap; raise if real names exceed it.
			// Group 5 anchors to a punctuation delimiter or end-of-line so running
			// prose ("Hello Customer your account...") is never consumed as a name.
			Re: regexp.MustCompile(`(?im)(^|\s)(Hi|Hello|Dear)(\s+(?:Mr\.?|Mrs\.?|Ms\.?|Miss|Dr\.?)?\s*)(\p{L}+(?:[ \t-]\p{L}+){0,4})([,!?]|[ \t]*$)`),
			Mask: maskGreetingName,
		},
	}
}

// maskAllDigits replaces digits with X, preserving separators.
func maskAllDigits(match string, _ []string) string {
	return strings.Map(func(r rune) rune {
		if r >= '0' && r <= '9' {
			return 'X'
		}
		return r
	}, match)
}

// maskPAN keeps the last 4 digits visible.
func maskPAN(match string, _ []string) string {
	digits := 0
	for _, r := range match {
		if r >= '0' && r <= '9' {
			digits++
		}
	}
	keep := 4
	if digits <= keep {
		return maskAllDigits(match, nil)
	}
	seenDigits := 0
	out := make([]rune, 0, len(match))
	for _, r := range match {
		if r >= '0' && r <= '9' {
			seenDigits++
			if seenDigits <= digits-keep {
				out = append(out, 'X')
			} else {
				out = append(out, r)
			}
		} else {
			out = append(out, r)
		}
	}
	return string(out)
}

// maskIBAN keeps the country code + check digits visible.
func maskIBAN(match string, _ []string) string {
	if len(match) <= 4 {
		return strings.Repeat("X", len(match))
	}
	return match[:4] + strings.Repeat("X", len(match)-4)
}

// maskKRAPIN keeps the leading + trailing letters.
func maskKRAPIN(match string, _ []string) string {
	if len(match) != 11 {
		return maskAllDigits(match, nil)
	}
	return string(match[0]) + strings.Repeat("X", 9) + string(match[10])
}

// maskContextID (BVN, NIN): keep the label prefix, mask the digits.
func maskContextID(_ string, groups []string) string {
	if len(groups) < 3 {
		return strings.Repeat("X", 11)
	}
	return groups[1] + strings.Repeat("X", len(groups[2]))
}

// maskContextAccount: 1=label, 2=gap, 3=digits.
func maskContextAccount(match string, groups []string) string {
	if len(groups) < 4 {
		return match
	}
	return groups[1] + groups[2] + strings.Repeat("X", len(groups[3]))
}

// maskGreetingName: 1=anchor, 2=greeting, 3=honorific, 4=name, 5=delimiter.
func maskGreetingName(_ string, groups []string) string {
	if len(groups) < 6 {
		return "[NAME]"
	}
	return groups[1] + groups[2] + groups[3] + "[NAME]" + groups[5]
}

// luhnValid filters PAN false positives: a 16-digit account that doesn't
// luhn-validate falls through to the ACCOUNT rule.
func luhnValid(s string) bool {
	sum := 0
	alt := false
	for i := len(s) - 1; i >= 0; i-- {
		c := s[i]
		if c < '0' || c > '9' {
			continue
		}
		n := int(c - '0')
		if alt {
			n *= 2
			if n > 9 {
				n -= 9
			}
		}
		sum += n
		alt = !alt
	}
	return sum%10 == 0
}
