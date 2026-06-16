package service

import (
	"net/mail"
	"regexp"
	"strings"
)

// forwardMarker matches the "begin of forwarded message" dividers written by
// major email clients (Gmail, Apple Mail, Outlook) across the 20+ locales
// supported by crisp-oss/email-forward-parser. Locale patterns are inlined so
// we take no external dependency on the library itself.
var forwardMarker = regexp.MustCompile(`(?i)` +
	`(?:` +
	`-{3,}\s*(?:` +
	`forwarded message|` +
	`message transf[eé]r[eé]|` +
	`weitergeleitete nachricht|` +
	`mensaje reenviado|` +
	`mensagem encaminhada|` +
	`inoltrato da|` +
	`doorgestuurd bericht|` +
	`vidarebefordrat meddelande|` +
	`videresent melding|` +
	`videresendt meddelelse|` +
	`välitetty viesti|` +
	`iletilmiş ileti|` +
	`proslijeđena poruka|` +
	`přeposlaná zpráva|` +
	`posredovaná správa|` +
	`mesaj redirecționat|` +
	`továbbított üzenet|` +
	`перенаправлено|` +
	`пересланное сообщение|` +
	`пересланий лист` +
	`)\s*-{3,}` +
	`|begin forwarded message` +
	`|original message` +
	`)`)

// fromLabel matches the "From:" header line for every locale covered by
// crisp-oss/email-forward-parser and captures the address value.
// "de la" must appear before "de" so Romanian "De la:" doesn't consume "de".
var fromLabel = regexp.MustCompile(`(?i)^(?:` +
	`from|` +      // English
	`de la|` +     // Romanian (must precede "de")
	`de|` +        // French, Spanish, Portuguese
	`von|` +       // German
	`van|` +       // Dutch
	`da|` +        // Italian
	`från|` +      // Swedish
	`fra|` +       // Norwegian, Danish
	`lähettäjä|` + // Finnish
	`kimden|` +    // Turkish
	`od|` +        // Croatian, Czech, Slovak, Polish
	`feladó|` +    // Hungarian
	`від|` +       // Ukrainian
	`от|` +        // Russian
	`差出人` +       // Japanese
	`)\s*:\s*(.+)`)

// ExtractForwardedFrom parses the bank's real sender address out of a
// plain-text forwarded email body. Searches for the "From:" line inside the
// forwarded-message block; falls back to scanning the whole body if no marker
// is present. Returns "" when the address cannot be found or parsed.
func ExtractForwardedFrom(plain string) string {
	lines := strings.Split(plain, "\n")

	start := -1
	for i, line := range lines {
		if forwardMarker.MatchString(strings.TrimSpace(line)) {
			start = i + 1
			break
		}
	}
	if start == -1 {
		start = 0 // no marker — scan whole body
	}

	for _, line := range lines[start:] {
		m := fromLabel.FindStringSubmatch(strings.TrimSpace(line))
		if m == nil {
			continue
		}
		addr, err := mail.ParseAddress(strings.TrimSpace(m[1]))
		if err != nil {
			continue
		}
		return strings.ToLower(addr.Address)
	}
	return ""
}
