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
	`from|` + // English
	`de la|` + // Romanian (must precede "de")
	`de|` + // French, Spanish, Portuguese
	`von|` + // German
	`van|` + // Dutch
	`da|` + // Italian
	`från|` + // Swedish
	`fra|` + // Norwegian, Danish
	`lähettäjä|` + // Finnish
	`kimden|` + // Turkish
	`od|` + // Croatian, Czech, Slovak, Polish
	`feladó|` + // Hungarian
	`від|` + // Ukrainian
	`от|` + // Russian
	`差出人` + // Japanese
	`)\s*:\s*(.+)`)

// toLabel matches the "To:" recipient header line for the same locales
// fromLabel covers and captures the address value(s). Prefix relations
// ("till" vs "til", the single-letter Italian "a") are ordered longest-first
// so the longer word isn't shadowed, mirroring fromLabel's "de la"/"de" note.
var toLabel = regexp.MustCompile(`(?i)^(?:` +
	`to|` + // English
	`către|` + // Romanian
	`à|` + // French
	`para|` + // Spanish, Portuguese
	`aan|` + // Dutch
	`an|` + // German
	`till|` + // Swedish (must precede "til")
	`til|` + // Norwegian, Danish
	`vastaanottaja|` + // Finnish
	`kime|` + // Turkish
	`prima|` + // Croatian
	`komu|` + // Czech, Slovak
	`do|` + // Polish
	`címzett|` + // Hungarian
	`кому|` + // Ukrainian, Russian
	`送信先|` + // Japanese
	`a` + // Italian (must be last: prefix of "an"/"aan")
	`)\s*:\s*(.+)`)

// forwardBlockStart returns the index of the first line after the
// forwarded-message marker, or 0 to scan the whole body if no marker is found.
func forwardBlockStart(lines []string) int {
	for i, line := range lines {
		if forwardMarker.MatchString(strings.TrimSpace(line)) {
			return i + 1
		}
	}
	return 0
}

// ExtractForwardedFrom parses the bank's real sender address out of a
// plain-text forwarded email body. Searches for the "From:" line inside the
// forwarded-message block; falls back to scanning the whole body if no marker
// is present. Returns "" when the address cannot be found or parsed.
func ExtractForwardedFrom(plain string) string {
	lines := strings.Split(plain, "\n")

	for _, line := range lines[forwardBlockStart(lines):] {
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

// ExtractForwardedRecipients parses the contributor's own address(es) out of
// the "To:" line(s) of a forwarded email body — user-identifying PII that
// must be redacted from the sample (unlike the bank's From address, which is
// kept). A To line may list multiple addresses; all are returned, lowercased
// and deduplicated.
func ExtractForwardedRecipients(plain string) []string {
	lines := strings.Split(plain, "\n")

	var out []string
	seen := map[string]bool{}
	for _, line := range lines[forwardBlockStart(lines):] {
		m := toLabel.FindStringSubmatch(strings.TrimSpace(line))
		if m == nil {
			continue
		}
		addrs, err := mail.ParseAddressList(strings.TrimSpace(m[1]))
		if err != nil {
			continue
		}
		for _, a := range addrs {
			e := strings.ToLower(a.Address)
			if !seen[e] {
				seen[e] = true
				out = append(out, e)
			}
		}
	}
	return out
}
