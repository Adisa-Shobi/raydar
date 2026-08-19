package gmail

import (
	"fmt"
	"strings"
)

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

// BuildDiscoveryQuery is deliberately broad: recency only, no keyword or
// content filtering. Discovery ranks by frequency, not by guessing what a
// transaction email looks like. It excludes chats, sent mail, and drafts —
// discovery is looking for who emails the user, not who the user emails.
func (p *Provider) BuildDiscoveryQuery(afterEpoch int64) string {
	return fmt.Sprintf("-in:chats -in:sent -in:draft after:%d", afterEpoch)
}
