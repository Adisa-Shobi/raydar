package gmail

import "strings"

func (p *Provider) BuildSenderQuery(addresses []string) string {
	if len(addresses) == 0 {
		return ""
	}
	if len(addresses) == 1 {
		return "from:" + addresses[0]
	}
	return "from:(" + strings.Join(addresses, " OR ") + ")"
}

func (p *Provider) BuildSubjectQuery(prefix string) string {
	// Gmail tokenises on '-', so a trailing hyphen would match nothing.
	// The worker re-validates with the canonical regex anyway.
	trimmed := strings.TrimRight(prefix, "-")
	if trimmed == "" {
		return ""
	}
	return "subject:" + trimmed
}
