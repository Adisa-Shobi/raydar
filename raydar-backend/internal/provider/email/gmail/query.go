package gmail

import (
	"fmt"
	"strings"
)

// BuildSenderQueries returns one query per group: addresses as-is, and
// bulkFiltered (senders with no parsing template, whose promotional mail is
// excluded — the AI path already drops it at processjob.go, so it's never
// worth fetching). Two flat queries rather than one nested one: Gmail only
// documents parentheses for grouping values within a single operator
// (from:(a OR b)), not for nesting -category:promotions under just one side
// of an OR, so a combined query risks the exclusion silently applying to
// both groups. Returns nil if both lists are empty.
func (p *Provider) BuildSenderQueries(addresses, bulkFiltered []string) []string {
	var queries []string
	if plain := fromClause(addresses); plain != "" {
		queries = append(queries, plain)
	}
	if filtered := fromClause(bulkFiltered); filtered != "" {
		queries = append(queries, filtered+" -category:promotions")
	}
	return queries
}

func fromClause(addresses []string) string {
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
