package ingestion

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"time"

	"github.com/shobi/raydar-backend/internal/core/database"
	"github.com/shobi/raydar-backend/internal/domain"
	"github.com/shobi/raydar-backend/internal/middleware/rls"
	"github.com/shobi/raydar-backend/internal/parser"
	"github.com/shobi/raydar-backend/internal/provider/email"
	"github.com/shobi/raydar-backend/internal/repository/parsingfailure"
	"github.com/shobi/raydar-backend/internal/service"
	"github.com/shobi/raydar-backend/internal/core/access"
)

// ProcessJob fetches and processes emails for a single connected account.
// When opts is nil, default behaviour is preserved (lastSync lookback, 20 messages).
//
// RLS: the email→userID lookup hits user_oauth_connections (RLS-protected)
// before we know whose request this is, so it runs in an admin-scoped tx.
// All subsequent work runs in a user-scoped tx with app.current_user_id set.
func (s *Service) ProcessJob(ctx context.Context, job Job, opts *domain.ProcessOptions) error {
	log := s.logger.With("provider", job.ProviderName, "email", job.EmailAddress)

	var userID string
	if err := s.runAsAdminIfPool(ctx, func(ctx context.Context) error {
		var lookupErr error
		userID, lookupErr = s.oauthRepo.FindUserIDByConnectedEmail(ctx, job.EmailAddress)
		return lookupErr
	}); err != nil {
		log.ErrorContext(ctx, "failed to find user by connected email", "error", err)
		return fmt.Errorf("find user by connected email: %w", err)
	}
	if userID == "" {
		log.WarnContext(ctx, "notification for unknown connected email, discarding job")
		return nil
	}
	log = log.With("user_id", userID)

	if err := s.runAsUserIfPool(ctx, userID, func(ctx context.Context) error {
		return s.processJobLocked(ctx, log, job, userID, opts)
	}); err != nil {
		return err
	}

	// Submission scan gets its own tx: a submission-side error can't roll back
	// ingestion's last_sync, and the ingestion tx isn't held across Gmail calls.
	// Worker-only; skipped entirely when the fork is disabled.
	if s.submissionsEnabled() {
		_ = s.runAsUserIfPool(ctx, userID, func(ctx context.Context) error {
			s.scanSubmissions(ctx, log, job.ProviderName, userID)
			return nil
		})
	}
	return nil
}

// processJobLocked runs with the user's RLS context already set on ctx.
func (s *Service) processJobLocked(ctx context.Context, log *slog.Logger, job Job, userID string, opts *domain.ProcessOptions) error {
	p, err := s.providers.Get(job.ProviderName)
	if err != nil {
		log.ErrorContext(ctx, "unknown provider in job", "error", err)
		return nil
	}

	accessToken, provErr := s.oauthSvc.GetAccessToken(ctx, userID, p.OAuthProvider(), false)
	if provErr != nil {
		log.ErrorContext(ctx, "failed to get access token", "error", provErr)
		return fmt.Errorf("get access token: %s", provErr)
	}

	configs, err := s.senderRepo.ListActiveConfigs(ctx, userID, job.ProviderName)
	if err != nil {
		log.ErrorContext(ctx, "failed to list sender configs", "error", err)
		return fmt.Errorf("list sender configs: %w", err)
	}

	configByEmail, addresses := buildConfigMap(configs)

	var afterEpoch int64
	if opts != nil && opts.AfterEpoch > 0 {
		afterEpoch = opts.AfterEpoch
	} else {
		lastSync, err := s.oauthRepo.GetLastSync(ctx, userID, p.OAuthProvider())
		if err != nil {
			log.ErrorContext(ctx, "failed to get last sync", "error", err)
			return fmt.Errorf("get last sync: %w", err)
		}
		afterEpoch = startOfTodayUTC()
		if lastSync != nil {
			afterEpoch = lastSync.Unix() - SyncOverlapSeconds
		}
	}

	maxMessages := maxMessagesPerFetch
	if opts != nil && opts.MaxMessages > 0 {
		maxMessages = opts.MaxMessages
	}

	// Transaction scan: sender-only query, never RDR-. Skipped when the user has
	// no sender configs. Advances last_sync only when it actually runs.
	if query := buildSenderQuery(p, addresses, afterEpoch); query != "" {
		syncPoint := time.Now()
		messages, provErr := p.ListMessages(ctx, accessToken, query, maxMessages)
		if provErr != nil {
			log.ErrorContext(ctx, "failed to list messages", "error", provErr)
			return fmt.Errorf("list messages: %s", provErr)
		}
		processed := s.processMessages(ctx, log, userID, p, accessToken, messages, configByEmail)
		log.InfoContext(ctx, "ingestion batch complete",
			"listed", len(messages), "processed", processed)
		if err := s.oauthRepo.UpdateLastSyncTo(ctx, userID, p.OAuthProvider(), syncPoint); err != nil {
			log.ErrorContext(ctx, "failed to update last sync", "error", err)
		}
	}

	return nil
}

// scanSubmissions catches forwarded sample emails for a user with a live
// awaiting_forward intent. Separate from transaction ingestion: own RDR- query
// windowed by SubmissionTokenLifetime (not last_sync), results route only to
// AttachForward. No-op when the fork is unwired or there's no active intent.
func (s *Service) scanSubmissions(ctx context.Context, log *slog.Logger, providerName, userID string) {
	if !s.submissionsEnabled() {
		return
	}
	active, err := s.submissions.HasActiveIntent(ctx, userID)
	if err != nil {
		// Never block transaction ingestion on this; the forward is retried on
		// the next push / sweep.
		log.WarnContext(ctx, "active-intent check failed; skipping submission scan", "error", err)
		return
	}
	if !active {
		return
	}

	p, err := s.providers.Get(providerName)
	if err != nil {
		log.ErrorContext(ctx, "unknown provider in submission scan", "error", err)
		return
	}
	accessToken, provErr := s.oauthSvc.GetAccessToken(ctx, userID, p.OAuthProvider(), false)
	if provErr != nil {
		log.ErrorContext(ctx, "failed to get access token for submission scan", "error", provErr)
		return
	}

	afterEpoch := time.Now().Add(-service.SubmissionTokenLifetime).Unix()
	query := buildSubmissionQuery(p, afterEpoch)
	if query == "" {
		return
	}
	messages, provErr := p.ListMessages(ctx, accessToken, query, maxMessagesPerFetch)
	if provErr != nil {
		log.ErrorContext(ctx, "failed to list submission messages", "error", provErr)
		return
	}
	for _, stub := range messages {
		msg, provErr := p.GetMessage(ctx, accessToken, stub.MessageID)
		if provErr != nil {
			if provErr.Kind == domain.ErrNotFound {
				continue
			}
			log.ErrorContext(ctx, "failed to get submission message",
				"message_id", stub.MessageID, "error", provErr)
			continue
		}
		token := s.extractToken(msg.Subject)
		if token == "" {
			continue
		}
		switch err := s.submissions.AttachForward(ctx, userID, token, msg); {
		case err == nil:
			log.InfoContext(ctx, "forwarded email attached to intent",
				"message_id", msg.MessageID, "token", token)
		case errors.Is(err, service.ErrStaleSubmissionToken):
			// Benign: token matches no active intent (already attached or stale).
		default:
			log.ErrorContext(ctx, "template submission attach failed",
				"message_id", msg.MessageID, "token", token, "error", err)
		}
	}
}

// runAsUserIfPool wraps fn in a user-scoped RLS tx when a pool is configured
// and ctx doesn't already carry one. If ctx came from HTTP middleware that
// already opened a tx, the existing GUCs are trusted and fn runs directly.
func (s *Service) runAsUserIfPool(ctx context.Context, userID string, fn func(context.Context) error) error {
	return rls.RunAsUserIfPool(ctx, s.pool, userID, fn)
}

// runAsAdminIfPool wraps fn in an admin-scoped RLS tx when a pool is
// configured and ctx doesn't already carry one.
func (s *Service) runAsAdminIfPool(ctx context.Context, fn func(context.Context) error) error {
	return rls.RunAsAdminIfPool(ctx, s.pool, fn)
}

const (
	parsingMethodTemplate = "template"
	parsingMethodAI       = "ai"
)

// processMessages fetches, parses, and persists a batch of message stubs.
// Duplicate email_message_ids are handled by the DB unique constraint.
func (s *Service) processMessages(
	ctx context.Context,
	log *slog.Logger,
	userID string,
	p email.EmailProvider,
	accessToken string,
	messages []domain.EmailMessage,
	configByEmail map[string]domain.SenderConfiguration,
) int {
	var processed int
	templateCache := make(map[string]*domain.ParsingTemplate)
	
	canUseAI := s.accessGate != nil && s.accessGate.CanAccess(ctx, userID, access.PlusAi)

	for _, stub := range messages {
		// Short-circuit: skip fetching and parsing if already in DB
		exists, err := s.transactionRepo.ExistsByEmailMessageID(ctx, userID, stub.MessageID)
		if err != nil {
			log.ErrorContext(ctx, "failed to check transaction existence", "message_id", stub.MessageID, "error", err)
			continue
		}
		if exists {
			log.DebugContext(ctx, "transaction already exists, skipping fetch and parse", "message_id", stub.MessageID)
			processed++ // Treat as processed so we don't stall
			continue
		}

		msg, provErr := p.GetMessage(ctx, accessToken, stub.MessageID)
		if provErr != nil {
			if provErr.Kind == domain.ErrNotFound {
				log.WarnContext(ctx, "message deleted before fetch",
					"message_id", stub.MessageID)
				continue
			}
			log.ErrorContext(ctx, "failed to get message",
				"message_id", stub.MessageID, "error", provErr)
			continue
		}

		// Security: Drop messages exceeding the size limit to prevent HTML parsing bombs / memory exhaustion.
		// (This serves as a secondary fallback if the provider didn't enforce it upstream).
		if len(msg.Body) > domain.MaxEmailPayloadBytes || len(msg.BodyHTML) > domain.MaxEmailPayloadBytes {
			log.WarnContext(ctx, "dropping massive email payload to prevent parsing bomb",
				"message_id", msg.MessageID, "body_size", len(msg.Body), "html_size", len(msg.BodyHTML))
			continue
		}

		normalizedFrom := extractEmailAddr(msg.From)
		senderCfg, ok := configByEmail[normalizedFrom]
		if !ok {
			log.DebugContext(ctx, "no sender config for from address",
				"message_id", msg.MessageID, "from", msg.From)
			continue
		}

		var extracted *domain.ExtractedTransaction
		var parseErr error
		var parsingMethod string
		var category string
		var templateID *string

		if senderCfg.TemplateID != nil {
			tmpl, ok := templateCache[*senderCfg.TemplateID]
			if !ok {
				t, tplErr := s.templateSvc.Get(ctx, *senderCfg.TemplateID)
				if tplErr != nil {
					log.WarnContext(ctx, "failed to fetch template",
						"message_id", msg.MessageID, "template_id", *senderCfg.TemplateID, "error", tplErr)
					continue
				}
				tmpl = t
				templateCache[*senderCfg.TemplateID] = tmpl
			}

			extracted, parseErr = parser.Parse(msg, tmpl)
			if parseErr != nil {
				log.WarnContext(ctx, "template parse failed",
					"message_id", msg.MessageID, "error", parseErr)
				s.recordFailure(ctx, tmpl.ID, senderCfg.ID, msg.MessageID, parseErr)
				continue
			}
			templateID = &tmpl.ID
			parsingMethod = parsingMethodTemplate
			category = domain.CategoryOrDefault(tmpl.CategoryDefault)
		} else {
			// AI fallback path
			if !canUseAI {
				log.DebugContext(ctx, "sender config has no template and user lacks AI entitlement",
					"message_id", msg.MessageID, "sender_config_id", senderCfg.ID)
				continue
			}
			if s.txnParser == nil {
				log.WarnContext(ctx, "transaction parser not configured for AI parsing",
					"message_id", msg.MessageID)
				continue
			}
			body := msg.BodyHTML
			if body == "" {
				body = msg.Body
			}
			extracted, parseErr = s.txnParser.ParseTransaction(ctx, msg.MessageID, body)
			if parseErr != nil {
				log.WarnContext(ctx, "AI parse failed",
					"message_id", msg.MessageID, "error", parseErr)
				s.recordFailure(ctx, "", senderCfg.ID, msg.MessageID, parseErr)
				continue
			}
			parsingMethod = parsingMethodAI
			category = domain.CategoryOrDefault(&extracted.Category)
		}

		txn, createErr := s.transactionRepo.Create(ctx, domain.CreateTransactionParams{
			UserID:                userID,
			SenderConfigurationID: senderCfg.ID,
			TemplateID:            templateID,
			EmailMessageID:        msg.MessageID,
			Amount:                extracted.Amount,
			OriginalCurrency:      extracted.Currency,
			RawMerchantName:       extracted.RawMerchantName,
			MerchantName:          extracted.MerchantName,
			Description:           extracted.Description,
			TransactionDate:       extracted.TransactionDate,
			PaymentMethod:         extracted.PaymentMethod,
			IsRecurring:           extracted.IsRecurring,
			TransactionType:       extracted.TransactionType,
			ConfidenceScore:       extracted.Confidence,
			ParsingMethod:         parsingMethod,
			Category:              category,
		})
		if createErr != nil {
			log.ErrorContext(ctx, "failed to create transaction",
				"message_id", msg.MessageID, "error", createErr)
			continue
		}

		if txn != nil && s.txnSvc != nil {
			// Detach the tx — the outer RunInTx commits when processJobLocked
			// returns, before these goroutines finish. Each goroutine reopens
			// its own user-scoped tx so the spending queries pass RLS.
			bgCtx := database.WithoutTx(context.WithoutCancel(ctx))
			go func() {
				_ = s.runAsUserIfPool(bgCtx, userID, func(c context.Context) error {
					s.txnSvc.CheckLargeTransaction(c, userID, txn)
					return nil
				})
			}()
			go func() {
				_ = s.runAsUserIfPool(bgCtx, userID, func(c context.Context) error {
					s.txnSvc.CheckMonthlySpending(c, userID, txn, false)
					return nil
				})
			}()
		}

		processed++
	}
	return processed
}

// recordFailure persists a parse failure. Errors here are only logged — they
// must never interrupt the ingestion loop.
func (s *Service) recordFailure(ctx context.Context, templateID, senderConfigID, messageID string, parseErr error) {
	if s.failureRepo == nil {
		return
	}
	errMsg := parseErr.Error()
	errorType := "rules"
	switch {
	case strings.HasPrefix(errMsg, "extract amount"):
		errorType = "amount"
	case strings.HasPrefix(errMsg, "resolve currency"):
		errorType = "currency"
	}
	var tID *string
	if templateID != "" {
		tID = &templateID
	}
	if err := s.failureRepo.Insert(ctx, parsingfailure.Failure{
		TemplateID:            tID,
		SenderConfigurationID: senderConfigID,
		EmailMessageID:        messageID,
		ErrorType:             errorType,
		ErrorMessage:          errMsg,
	}); err != nil {
		s.logger.WarnContext(ctx, "failed to record parsing failure", "error", err)
	}
}
