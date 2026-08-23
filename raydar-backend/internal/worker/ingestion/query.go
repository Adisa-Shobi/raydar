package ingestion

import (
	"fmt"
	"net/mail"
	"strings"
	"time"

	"github.com/shobi/raydar-backend/internal/domain"
	"github.com/shobi/raydar-backend/internal/provider/email"
	"github.com/shobi/raydar-backend/internal/service"
)

func startOfTodayUTC() int64 {
	now := time.Now().UTC()
	return time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.UTC).Unix()
}

// buildSenderQueries composes the transaction Gmail queries: sender match
// ANDed with the lookback. Returns nil when the user has no sender configs.
// Never RDR- — the submission scan is separate (see buildSubmissionQuery).
//
// Configs with no template go through the AI parser, which already drops
// promotional mail (see BulkReason in processjob.go) — so their promotional
// mail is excluded from the query itself, saving a fetch that would only be
// thrown away. Template-backed senders are exempt: Gmail sometimes files a
// real alert as promotional, and a hand-written template can tell the
// difference. The two groups come back as separate queries rather than one
// combined query — see BuildSenderQueries for why.
func buildSenderQueries(p email.EmailProvider, configs []domain.SenderConfiguration, afterEpoch int64) []string {
	var plain, bulkFiltered []string
	for _, cfg := range configs {
		if cfg.TemplateID != nil {
			plain = append(plain, cfg.EmailPattern)
		} else {
			bulkFiltered = append(bulkFiltered, cfg.EmailPattern)
		}
	}
	senderQs := p.BuildSenderQueries(plain, bulkFiltered)
	queries := make([]string, len(senderQs))
	for i, q := range senderQs {
		queries[i] = q + fmt.Sprintf(" after:%d", afterEpoch)
	}
	return queries
}

// buildSubmissionQuery composes the forward-token query: RDR- subject ANDed with
// the lookback. Worker-only; windows on token lifetime, not last_sync.
func buildSubmissionQuery(p email.EmailProvider, afterEpoch int64) string {
	subjectQ := p.BuildSubjectQuery(service.SubmissionTokenPrefix)
	if subjectQ == "" {
		return ""
	}
	return subjectQ + fmt.Sprintf(" after:%d", afterEpoch)
}

// filterConfigsByID narrows configs to the given sender IDs; empty senderIDs
// is a no-op (every active sender).
func filterConfigsByID(configs []domain.SenderConfiguration, senderIDs []string) []domain.SenderConfiguration {
	if len(senderIDs) == 0 {
		return configs
	}
	want := make(map[string]struct{}, len(senderIDs))
	for _, id := range senderIDs {
		want[id] = struct{}{}
	}
	filtered := make([]domain.SenderConfiguration, 0, len(configs))
	for _, cfg := range configs {
		if _, ok := want[cfg.ID]; ok {
			filtered = append(filtered, cfg)
		}
	}
	return filtered
}

// buildConfigMap indexes sender configurations by lowercased email pattern.
func buildConfigMap(configs []domain.SenderConfiguration) map[string]domain.SenderConfiguration {
	byEmail := make(map[string]domain.SenderConfiguration, len(configs))
	for _, cfg := range configs {
		byEmail[strings.ToLower(cfg.EmailPattern)] = cfg
	}
	return byEmail
}

func extractEmailAddr(from string) string {
	addr, _ := parseFromHeader(from)
	return addr
}

// parseFromHeader extracts (address, displayName) from a raw From header
// like `"Standard Chartered" <alerts@stanchart.com>`.
func parseFromHeader(from string) (addr, name string) {
	a, err := mail.ParseAddress(from)
	if err != nil {
		return strings.ToLower(strings.TrimSpace(from)), ""
	}
	return strings.ToLower(a.Address), a.Name
}
