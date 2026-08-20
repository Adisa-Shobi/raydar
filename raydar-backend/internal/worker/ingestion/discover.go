package ingestion

import (
	"context"
	"fmt"
	"log/slog"
	"sort"
	"sync"
	"time"

	"github.com/hibiken/asynq"
	"golang.org/x/sync/errgroup"

	"github.com/shobi/raydar-backend/internal/domain"
	"github.com/shobi/raydar-backend/internal/provider/email"
	oauthrepo "github.com/shobi/raydar-backend/internal/repository/oauth"
	"github.com/shobi/raydar-backend/internal/worker/job"
)

// discoverWork bundles one connected account's sampled message IDs for the
// metadata fan-out.
type discoverWork struct {
	provider    email.EmailProvider
	tokenSource *TokenSource
	messages    []domain.EmailMessage
}

const (
	// discoveryMaxMessages bounds how many message IDs are sampled per
	// account. Gmail's per-user quota is 6,000 units/minute and
	// messages.get costs 20 units (developers.google.com/workspace/gmail/api/reference/quota),
	// so 250 messages (5,000 units) leaves headroom for the onboarding scan
	// that runs minutes later on the same user.
	discoveryMaxMessages = 250
	// discoveryPoolSize bounds concurrent metadata fetches. Gmail publishes
	// no per-mailbox concurrency ceiling; the real constraint is the quota
	// above, which discoveryMaxMessages already keeps under budget.
	// ponytail: fixed pool size. Gmail's batch endpoint
	// (gmail.googleapis.com/batch/gmail/v1) would cut this to a handful of
	// requests but doesn't reduce quota units spent — only worth adding if
	// request-count (not quota) becomes the bottleneck.
	discoveryPoolSize = 8
	// discoveryTopN caps how many candidates the client has to render.
	discoveryTopN = 30
)

// DiscoverSenders samples a user's connected inbox for candidate senders,
// ranked by how often they email. It reads only From headers — never
// message bodies or subjects — so it can't misclassify content; the user
// supplies the precision by recognising and ticking their own bank.
func (s *Service) DiscoverSenders(ctx context.Context, userID string, afterEpoch int64, progress func(progress int, metadata map[string]any)) ([]domain.SenderCandidate, error) {
	log := s.logger.With("user_id", userID)

	work, err := s.collectDiscoverWork(ctx, userID, afterEpoch, log)
	if err != nil {
		return nil, err
	}
	if len(work) == 0 {
		return nil, nil
	}

	counts, err := s.tallySenders(ctx, work, progress)
	if err != nil {
		return nil, err
	}

	candidates := rankCandidates(counts)
	if err := s.flagCoveredCandidates(ctx, candidates, log); err != nil {
		return nil, err
	}
	return candidates, nil
}

// collectDiscoverWork lists the user's connected accounts and, for each,
// resolves a token and samples message IDs to fetch. Only ListProviders runs
// inside the RLS transaction — everything else here is network calls to the
// email provider, which must not hold a pooled DB connection idle for their
// duration.
func (s *Service) collectDiscoverWork(ctx context.Context, userID string, afterEpoch int64, log *slog.Logger) ([]discoverWork, error) {
	var conns []oauthrepo.ConnectedEmail
	err := s.runAsUserIfPool(ctx, userID, func(ctx context.Context) error {
		var listErr error
		conns, listErr = s.oauthRepo.ListProviders(ctx, userID)
		return listErr
	})
	if err != nil {
		return nil, fmt.Errorf("list connected emails: %w", err)
	}
	if len(conns) == 0 {
		return nil, fmt.Errorf("%w: no connected email accounts found", asynq.SkipRetry)
	}

	var work []discoverWork
	for _, conn := range conns {
		emailProvName := s.ResolveEmailProviderName(conn.Provider)
		if emailProvName == "" {
			log.WarnContext(ctx, "no email provider for oauth provider", "oauth_provider", conn.Provider)
			continue
		}
		p, pErr := s.providers.Get(emailProvName)
		if pErr != nil {
			log.ErrorContext(ctx, "failed to get email provider", "provider", emailProvName, "error", pErr)
			continue
		}
		ts, tsErr := NewTokenSource(ctx, s.oauthSvc, userID, p.OAuthProvider())
		if tsErr != nil {
			log.ErrorContext(ctx, "failed to initialize token source", "provider", emailProvName, "error", tsErr)
			continue
		}
		token, tokErr := ts.Token(ctx, false)
		if tokErr != nil {
			log.ErrorContext(ctx, "failed to get access token", "provider", emailProvName, "error", tokErr)
			continue
		}

		query := p.BuildDiscoveryQuery(afterEpoch)
		messages, listErr := p.ListMessages(ctx, token, query, discoveryMaxMessages)
		if listErr != nil {
			log.ErrorContext(ctx, "failed to list messages for discovery", "provider", emailProvName, "error", listErr)
			continue
		}
		if len(messages) == 0 {
			continue
		}
		work = append(work, discoverWork{provider: p, tokenSource: ts, messages: messages})
	}
	return work, nil
}

// tallySenders fans out metadata fetches across every sampled message,
// bounded to discoveryPoolSize concurrent requests. A dead token or a
// rate-limit response aborts the whole run (via isRetryable) instead of
// logging hundreds of doomed follow-up requests and returning a
// rank-skewed partial sample as if it were complete.
func (s *Service) tallySenders(ctx context.Context, work []discoverWork, progress func(progress int, metadata map[string]any)) (map[string]*senderTally, error) {
	log := s.logger

	total := 0
	for _, w := range work {
		total += len(w.messages)
	}

	g, gCtx := errgroup.WithContext(ctx)
	g.SetLimit(discoveryPoolSize)

	var mu sync.Mutex
	counts := make(map[string]*senderTally)
	done := 0

	for _, w := range work {
		for _, m := range w.messages {
			g.Go(func() error {
				token, tokErr := w.tokenSource.Token(gCtx, false)
				if tokErr != nil {
					return tokErr
				}
				meta, metaErr := w.provider.GetMessageMetadata(gCtx, token, m.MessageID)
				if metaErr != nil {
					if isRetryable(metaErr) {
						return metaErr
					}
					log.ErrorContext(gCtx, "failed to fetch message metadata", "message_id", m.MessageID, "error", metaErr)
					meta = nil
				}

				mu.Lock()
				done++
				n := done
				if meta != nil && meta.From != "" {
					if addr, name := parseFromHeader(meta.From); addr != "" {
						t, ok := counts[addr]
						if !ok {
							t = &senderTally{}
							counts[addr] = t
						}
						t.count++
						if t.displayName == "" && name != "" {
							t.displayName = name
						}
					}
				}
				mu.Unlock()

				if progress != nil {
					pct := n * 100 / total
					if pct > 99 {
						pct = 99
					}
					progress(pct, nil)
				}
				return nil
			})
		}
	}

	if err := g.Wait(); err != nil {
		return nil, fmt.Errorf("sender discovery aborted: %w", err)
	}
	return counts, nil
}

type senderTally struct {
	displayName string
	count       int
}

// rankCandidates sorts by frequency (ties broken alphabetically) and
// truncates to discoveryTopN.
func rankCandidates(counts map[string]*senderTally) []domain.SenderCandidate {
	candidates := make([]domain.SenderCandidate, 0, len(counts))
	for addr, t := range counts {
		name := t.displayName
		if name == "" {
			name = addr
		}
		candidates = append(candidates, domain.SenderCandidate{DisplayName: name, Email: addr, Count: t.count})
	}

	sort.Slice(candidates, func(i, j int) bool {
		if candidates[i].Count != candidates[j].Count {
			return candidates[i].Count > candidates[j].Count
		}
		return candidates[i].Email < candidates[j].Email
	})
	if len(candidates) > discoveryTopN {
		candidates = candidates[:discoveryTopN]
	}
	return candidates
}

// flagCoveredCandidates looks up known parsing templates in one query and
// sets TemplateID on any matching candidate, so the client can offer a
// template-backed import. parsing_templates is a reference table excluded
// from RLS (see migration 000010), so this runs outside any user-scoped tx.
func (s *Service) flagCoveredCandidates(ctx context.Context, candidates []domain.SenderCandidate, log *slog.Logger) error {
	if len(candidates) == 0 {
		return nil
	}
	emails := make([]string, len(candidates))
	for i, c := range candidates {
		emails[i] = domain.NormalizeBankEmail(c.Email)
	}

	ids, provErr := s.templateSvc.FindCurrentIDsByBankEmails(ctx, emails)
	if provErr != nil {
		log.ErrorContext(ctx, "template lookup failed during discovery", "error", provErr)
		return nil
	}
	for i := range candidates {
		if id, ok := ids[emails[i]]; ok {
			candidates[i].TemplateID = &id
		}
	}
	return nil
}

// NewDiscoveryProcessor returns a job.ProcessFunc that samples a newly
// connected inbox and writes ranked candidates to the job's Metadata, where
// the existing job-status polling endpoint already exposes them.
func NewDiscoveryProcessor(svc *Service, logger *slog.Logger) job.ProcessFunc {
	return func(ctx context.Context, st *job.JobStatus, progress func(progress int, metadata map[string]any)) error {
		// 90 days default: enough history for a first-run inbox to show real patterns.
		lookbackDays := metaInt(st.Metadata, "lookback_days", 90)

		logger.InfoContext(ctx, "processing sender discovery task", "job_id", st.JobID, "user_id", st.UserID)

		afterEpoch := time.Now().Add(-time.Duration(lookbackDays) * 24 * time.Hour).Unix()
		candidates, err := svc.DiscoverSenders(ctx, st.UserID, afterEpoch, progress)
		if err != nil {
			return err
		}

		if st.Metadata == nil {
			st.Metadata = make(map[string]any)
		}
		st.Metadata["candidates"] = candidates
		// 0 means WithSenderMaxActive was never called; omit it rather than
		// tell the picker to allow zero selections.
		if svc.senderMaxActive > 0 {
			st.Metadata["max_selectable"] = svc.senderMaxActive
		}

		// The wrapper will mark the job as completed (progress 100%) and
		// persist st.Metadata, including the candidates set above.
		return nil
	}
}

// metaInt reads an int-valued field out of job metadata, which round-trips
// through JSON in Redis and so decodes numbers as float64.
func metaInt(m map[string]any, key string, fallback int) int {
	switch v := m[key].(type) {
	case float64:
		return int(v)
	case int:
		return v
	default:
		return fallback
	}
}
