package ingestion

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"github.com/shobi/raydar-backend/internal/core/access"
	"github.com/shobi/raydar-backend/internal/core/database"
	"github.com/shobi/raydar-backend/internal/core/featureflags"
	"github.com/shobi/raydar-backend/internal/domain"
	"github.com/shobi/raydar-backend/internal/middleware/rls"
	"github.com/shobi/raydar-backend/internal/parser"
	"github.com/shobi/raydar-backend/internal/provider/email"
	"github.com/shobi/raydar-backend/internal/repository/parsingfailure"
	"github.com/shobi/raydar-backend/internal/service"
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

	// Fail-open Plus gate. Only a resolved "no Plus" drops the message; errors retry.
	if s.accessGate != nil {
		ev := s.accessGate.EvaluateForUser(ctx, userID)
		if ev.FlagEnabled(featureflags.FlagEnforceTrialGate) {
			hasPlus, entErr := ev.HasPlusOrErr()
			if entErr != nil {
				log.ErrorContext(ctx, "trial gate: failed to resolve entitlement", "error", entErr)
				return fmt.Errorf("resolve entitlement: %w", entErr)
			}
			if !hasPlus {
				log.InfoContext(ctx, "trial lapsed, skipping ingestion")
				return nil
			}
		}
	}

	_, imported, err := s.processJobLocked(ctx, log, job, userID, opts)
	if err != nil {
		return err
	}

	// imported (not processed) so a re-list of already-imported mail inside the
	// sync overlap window doesn't push a spurious "new transactions" alert.
	if s.txnSvc != nil && imported > 0 {
		if err := s.runAsUserIfPool(ctx, userID, func(c context.Context) error {
			s.txnSvc.NotifyNewTransactions(c, userID, imported)
			return nil
		}); err != nil {
			log.WarnContext(ctx, "new transactions notification failed to open tx", "error", err)
		}
	}

	// Submission scan gets its own tx: a submission-side error can't roll back
	// ingestion's last_sync, and the ingestion tx isn't held across Gmail calls.
	// Worker-only; skipped entirely when the fork is disabled.
	if s.submissionsEnabled() {
		if err := s.runAsUserIfPool(ctx, userID, func(ctx context.Context) error {
			s.scanSubmissions(ctx, log, job.ProviderName, userID)
			return nil
		}); err != nil {
			log.ErrorContext(ctx, "submission scan failed to open tx", "error", err)
		}
	}
	return nil
}

// processJobLocked opens its own short-lived RLS transaction for each
// DB-touching phase (config lookup, then last-sync update) instead of one
// transaction held for the whole call. processMessages already gives each
// message its own transaction (rls.RunEachInTx); wrapping this whole function
// in one ambient transaction would just leave that connection open and idle
// for the entire batch (every Gmail fetch and AI parse call) on top of the
// per-message ones.
// processJobLocked returns (processed, imported, error) — see processMessages
// for what the two counts mean.
func (s *Service) processJobLocked(ctx context.Context, log *slog.Logger, job Job, userID string, opts *domain.ProcessOptions) (processed, imported int, err error) {
	p, err := s.providers.Get(job.ProviderName)
	if err != nil {
		log.ErrorContext(ctx, "unknown provider in job", "error", err)
		return 0, 0, nil
	}

	var tokenSource *TokenSource
	var configByEmail map[string]domain.SenderConfiguration
	var configs []domain.SenderConfiguration
	var afterEpoch int64

	prepErr := s.runAsUserIfPool(ctx, userID, func(ctx context.Context) error {
		ts, err := NewTokenSource(ctx, s.oauthSvc, userID, p.OAuthProvider())
		if err != nil {
			log.ErrorContext(ctx, "failed to initialize token source", "error", err)
			return err
		}
		tokenSource = ts

		var cfgErr error
		configs, cfgErr = s.senderRepo.ListActiveConfigs(ctx, userID, job.ProviderName)
		if cfgErr != nil {
			log.ErrorContext(ctx, "failed to list sender configs", "error", cfgErr)
			return fmt.Errorf("list sender configs: %w", cfgErr)
		}
		configByEmail = buildConfigMap(configs)

		if opts != nil && opts.AfterEpoch > 0 {
			afterEpoch = opts.AfterEpoch
			return nil
		}
		lastSync, err := s.oauthRepo.GetLastSync(ctx, userID, p.OAuthProvider())
		if err != nil {
			log.ErrorContext(ctx, "failed to get last sync", "error", err)
			return fmt.Errorf("get last sync: %w", err)
		}
		afterEpoch = startOfTodayUTC()
		if lastSync != nil {
			afterEpoch = lastSync.Unix() - SyncOverlapSeconds
		}
		return nil
	})
	if prepErr != nil {
		return 0, 0, prepErr
	}

	maxMessages := maxMessagesPerFetch
	if opts != nil && opts.MaxMessages > 0 {
		maxMessages = opts.MaxMessages
	}

	// Transaction scan: sender-only query, never RDR-. Skipped when the user has
	// no sender configs. Advances last_sync only when it actually runs.
	queries := buildSenderQueries(p, configs, afterEpoch)
	if len(queries) == 0 {
		return 0, 0, nil
	}

	syncPoint := time.Now()
	token, err := tokenSource.Token(ctx, false)
	if err != nil {
		return 0, 0, err
	}
	// One query per group (see BuildSenderQueries), so maxMessages applies per
	// group, not per sweep — accepted, since last_sync advances past any
	// truncated tail regardless (see syncPoint above).
	var messages []domain.EmailMessage
	for _, query := range queries {
		batch, provErr := p.ListMessages(ctx, token, query, maxMessages)
		if provErr != nil {
			log.ErrorContext(ctx, "failed to list messages", "error", provErr)
			return 0, 0, fmt.Errorf("list messages: %s", provErr)
		}
		messages = append(messages, batch...)
	}

	processed, imported, procErr := s.processMessages(ctx, log, userID, p, tokenSource, messages, configByEmail, nil, true)
	log.InfoContext(ctx, "ingestion batch complete",
		"listed", len(messages), "processed", processed, "imported", imported)

	if procErr != nil {
		// Transient failure (e.g. ml-worker unavailable): don't advance last_sync,
		// so the next attempt re-lists these same messages instead of skipping them.
		return 0, 0, procErr
	}

	if err := s.runAsUserIfPool(ctx, userID, func(ctx context.Context) error {
		return s.oauthRepo.UpdateLastSyncTo(ctx, userID, p.OAuthProvider(), syncPoint)
	}); err != nil {
		log.ErrorContext(ctx, "failed to update last sync", "error", err)
	}

	return processed, imported, nil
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
	tokenSource, err := NewTokenSource(ctx, s.oauthSvc, userID, p.OAuthProvider())
	if err != nil {
		log.ErrorContext(ctx, "failed to initialize token source for submission scan", "error", err)
		return
	}
	accessToken, err := tokenSource.Token(ctx, false)
	if err != nil {
		log.ErrorContext(ctx, "failed to get access token for submission scan", "error", err)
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
		if provErr != nil && provErr.Kind == domain.ErrAuthentication {
			log.DebugContext(ctx, "access token expired mid-scan, refreshing", "message_id", stub.MessageID)
			accessToken, err = tokenSource.Token(ctx, true)
			if err != nil {
				log.ErrorContext(ctx, "failed to refresh access token for submission scan", "error", err)
				return
			}
			msg, provErr = p.GetMessage(ctx, accessToken, stub.MessageID)
		}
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
	parsingMethodAI       = "llm"
)

// maxTransientAttempts caps how many times a single message is retried after
// a Retryable provider error (e.g. ml-worker timeout/unavailable) before it's
// treated as a permanent failure, so a message that fails the same way every
// attempt can't block an account's ingestion forever.
const maxTransientAttempts = 3

// errBulkMail marks messages skipped by the bulk-mail gate (see msg.BulkReason).
var errBulkMail = errors.New("skipped: bulk mail")

// parsing_failures.error_type values (see recordFailure). ErrorTypeTransient
// lives in parsingfailure since PermanentlyFailedMessageIDs also filters on
// it directly.
const (
	errorTypeRules    = "rules"
	errorTypeAmount   = "amount"
	errorTypeCurrency = "currency"
	errorTypeBulkMail = "bulk_mail"
)

// isRetryable reports whether err is a batch-level failure the job should retry
// later without advancing last_sync: a transient provider error (e.g. ml-worker
// timeout/unavailable) or a dead access token. A 401 must halt the batch so the
// rest of the inbox isn't skipped before the user reconnects.
func isRetryable(err error) bool {
	var provErr *domain.ProviderError
	if !errors.As(err, &provErr) {
		return false
	}
	return provErr.Retryable || provErr.Kind == domain.ErrAuthentication
}

// processMessages fetches, parses, and persists a batch of message stubs.
// Duplicate email_message_ids are handled by the DB unique constraint.
//
// Each message runs in its own RLS transaction (rls.RunEachInTx) rather than
// sharing the caller's batch-wide tx: a DB error on one message must not abort
// Postgres's transaction for every message after it, nor get silently
// discarded when the batch's eventual Commit no-ops into a rollback.
//
// Returns processed (messages that shouldn't be re-listed next sync — already
// existed, or newly imported) and imported (messages that actually became a
// new transaction). A re-list of already-processed mail within the sync
// overlap window advances processed without moving imported, which is what
// callers alerting on "new" activity (e.g. NotifyNewTransactions) must use.
func (s *Service) processMessages(
	ctx context.Context,
	log *slog.Logger,
	userID string,
	p email.EmailProvider,
	tokenSource *TokenSource,
	messages []domain.EmailMessage,
	configByEmail map[string]domain.SenderConfiguration,
	onMessageProcessed func(created bool),
	dispatchAlerts bool,
) (processed, imported int, err error) {
	var firstRetryErr error
	templateCache := make(map[string]*domain.ParsingTemplate)

	canUseAI := s.accessGate != nil && s.accessGate.CanAccess(ctx, userID, access.PlusAi)

	// One batch query flags already-imported/permanently-failed messages so
	// re-scans skip the Gmail fetch + ML call. ExistsByEmailMessageID below
	// stays the authoritative check, guarding against a concurrent scan.
	ids := make([]string, len(messages))
	for i, m := range messages {
		ids[i] = m.MessageID
	}
	alreadyImported, batchErr := s.transactionRepo.ExistingEmailMessageIDs(ctx, userID, ids)
	if batchErr != nil {
		log.WarnContext(ctx, "batch exists check failed, falling back to per-message checks", "error", batchErr)
	}
	var permanentlyFailed map[string]struct{}
	if s.failureRepo != nil {
		var pfErr error
		permanentlyFailed, pfErr = s.failureRepo.PermanentlyFailedMessageIDs(ctx, ids, maxTransientAttempts)
		if pfErr != nil {
			log.WarnContext(ctx, "batch permanent-failure check failed, skipping pre-filter", "error", pfErr)
		}
	}

	toProcess := make([]domain.EmailMessage, 0, len(messages))
	for _, stub := range messages {
		_, wasImported := alreadyImported[stub.MessageID]
		_, wasFailed := permanentlyFailed[stub.MessageID]
		if wasImported || wasFailed {
			processed++
			if onMessageProcessed != nil {
				onMessageProcessed(false)
			}
			continue
		}
		toProcess = append(toProcess, stub)
	}

	rls.RunEachInTx(ctx, s.pool, userID, toProcess, func(ctx context.Context, stub domain.EmailMessage) error {
		exists, existsErr := s.transactionRepo.ExistsByEmailMessageID(ctx, userID, stub.MessageID)
		if existsErr != nil {
			return fmt.Errorf("check transaction existence: %w", existsErr)
		}
		if exists {
			log.DebugContext(ctx, "transaction already exists, skipping fetch and parse", "message_id", stub.MessageID)
			processed++
			if onMessageProcessed != nil {
				onMessageProcessed(false)
			}
			return nil
		}

		created, err := s.processOneMessage(ctx, log, userID, p, tokenSource, stub, configByEmail, templateCache, canUseAI, dispatchAlerts)
		if created {
			processed++
			imported++
		}
		if onMessageProcessed != nil {
			onMessageProcessed(created)
		}
		return err
	}, func(stub domain.EmailMessage, err error) {
		log.ErrorContext(ctx, "message transaction rolled back", "message_id", stub.MessageID, "error", err)
		if firstRetryErr == nil && isRetryable(err) {
			firstRetryErr = err
		}
	})

	return processed, imported, firstRetryErr
}

// processOneMessage fetches, parses, and persists a single message stub within
// its own RLS transaction (see processMessages; the exists-check that used to
// live here now runs in the caller's loop, so every call here is a genuine
// import attempt). created is true when a transaction was written for it. A
// returned error rolls back only this message's transaction.
func (s *Service) processOneMessage(
	ctx context.Context,
	log *slog.Logger,
	userID string,
	p email.EmailProvider,
	tokenSource *TokenSource,
	stub domain.EmailMessage,
	configByEmail map[string]domain.SenderConfiguration,
	templateCache map[string]*domain.ParsingTemplate,
	canUseAI bool,
	dispatchAlerts bool,
) (created bool, err error) {
	token, err := tokenSource.Token(ctx, false)
	if err != nil {
		log.ErrorContext(ctx, "failed to get access token", "error", err)
		return false, err
	}

	msg, provErr := p.GetMessage(ctx, token, stub.MessageID)
	if provErr != nil {
		if provErr.Kind == domain.ErrAuthentication {
			log.DebugContext(ctx, "access token expired mid-batch, refreshing", "message_id", stub.MessageID)
			token, err = tokenSource.Token(ctx, true)
			if err != nil {
				log.ErrorContext(ctx, "failed to refresh access token", "error", err)
				return false, err
			}
			msg, provErr = p.GetMessage(ctx, token, stub.MessageID)
		}
	}

	if provErr != nil {
		if provErr.Kind == domain.ErrNotFound {
			log.WarnContext(ctx, "message deleted before fetch",
				"message_id", stub.MessageID)
			return false, nil
		}
		log.ErrorContext(ctx, "failed to get message",
			"message_id", stub.MessageID, "error", provErr)
		return false, provErr
	}

	// Security: Drop messages exceeding the size limit to prevent HTML parsing bombs / memory exhaustion.
	// (This serves as a secondary fallback if the provider didn't enforce it upstream).
	if len(msg.Body) > domain.MaxEmailPayloadBytes || len(msg.BodyHTML) > domain.MaxEmailPayloadBytes {
		log.WarnContext(ctx, "dropping massive email payload to prevent parsing bomb",
			"message_id", msg.MessageID, "body_size", len(msg.Body), "html_size", len(msg.BodyHTML))
		return false, nil
	}

	normalizedFrom := extractEmailAddr(msg.From)
	senderCfg, ok := configByEmail[normalizedFrom]
	if !ok {
		log.DebugContext(ctx, "no sender config for from address",
			"message_id", msg.MessageID, "from", msg.From)
		return false, nil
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
				return false, nil
			}
			tmpl = t
			templateCache[*senderCfg.TemplateID] = tmpl
		}

		extracted, parseErr = parser.Parse(msg, tmpl)
		if parseErr != nil {
			log.WarnContext(ctx, "template parse failed",
				"message_id", msg.MessageID, "error", parseErr)
			s.recordFailure(ctx, tmpl.ID, senderCfg.ID, msg.MessageID, parseErr)
			return false, nil
		}
		templateID = &tmpl.ID
		parsingMethod = parsingMethodTemplate
		category = domain.CategoryOrDefault(tmpl.CategoryDefault)
	} else {
		// AI fallback path
		if !canUseAI {
			log.DebugContext(ctx, "sender config has no template and user lacks AI entitlement",
				"message_id", msg.MessageID, "sender_config_id", senderCfg.ID)
			return false, nil
		}
		if s.txnParser == nil {
			log.WarnContext(ctx, "transaction parser not configured for AI parsing",
				"message_id", msg.MessageID)
			return false, nil
		}
		if msg.BulkReason != "" {
			// Recorded, not dropped, so a wrong call is visible and replayable.
			s.recordFailure(ctx, "", senderCfg.ID, msg.MessageID,
				fmt.Errorf("%w: %s", errBulkMail, msg.BulkReason))
			return false, nil
		}
		body := msg.BodyHTML
		if body == "" {
			body = msg.Body
		}
		extracted, parseErr = s.txnParser.ParseTransaction(ctx, msg.MessageID, body, msg.ReceivedAt)
		if parseErr != nil {
			if isRetryable(parseErr) && s.failureRepo != nil {
				// Transient (e.g. ml-worker timeout/unavailable): propagate so the
				// job retries instead of silently dropping this message. Capped at
				// maxTransientAttempts so a message that fails the same way every
				// time (e.g. one that reliably exceeds ml-worker's timeout) can't
				// freeze this account's last_sync forever.
				priorFailures, cntErr := s.failureRepo.CountByMessage(ctx, msg.MessageID, parsingfailure.ErrorTypeTransient)
				if cntErr != nil {
					// Can't tell how many attempts this message has had, so we can't
					// tell whether the cap was hit. Retry rather than risk silently
					// dropping the message and advancing last_sync past it.
					log.WarnContext(ctx, "failed to count prior transient failures, retrying job",
						"message_id", msg.MessageID, "error", cntErr)
					s.recordFailure(ctx, "", senderCfg.ID, msg.MessageID, parseErr)
					return false, parseErr
				}
				if priorFailures < maxTransientAttempts {
					s.recordFailure(ctx, "", senderCfg.ID, msg.MessageID, parseErr)
					log.WarnContext(ctx, "AI parse failed transiently, job will retry",
						"message_id", msg.MessageID, "attempt", priorFailures+1, "max_attempts", maxTransientAttempts)
					return false, parseErr
				}
				log.WarnContext(ctx, "AI parse failed transiently too many times, giving up on this message",
					"message_id", msg.MessageID, "error", parseErr)
			} else {
				log.WarnContext(ctx, "AI parse failed",
					"message_id", msg.MessageID, "error", parseErr)
			}
			s.recordFailure(ctx, "", senderCfg.ID, msg.MessageID, parseErr)
			return false, nil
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
		return false, fmt.Errorf("create transaction: %w", createErr)
	}

	if txn != nil && s.txnSvc != nil && dispatchAlerts {
		// Detach the tx — this message's own RunInTx commits when
		// processOneMessage returns, before these goroutines finish. Each
		// goroutine reopens its own user-scoped tx so the spending queries pass RLS.
		bgCtx := database.WithoutTx(context.WithoutCancel(ctx))
		go func() {
			if err := s.runAsUserIfPool(bgCtx, userID, func(c context.Context) error {
				s.txnSvc.CheckLargeTransaction(c, userID, txn)
				return nil
			}); err != nil {
				log.ErrorContext(bgCtx, "large transaction check failed to open tx",
					"message_id", txn.EmailMessageID, "error", err)
			}
		}()
		go func() {
			if err := s.runAsUserIfPool(bgCtx, userID, func(c context.Context) error {
				s.txnSvc.CheckMonthlySpending(c, userID, txn, false)
				return nil
			}); err != nil {
				log.ErrorContext(bgCtx, "monthly spending check failed to open tx",
					"message_id", txn.EmailMessageID, "error", err)
			}
		}()
	}

	return true, nil
}

// recordFailure persists a parse failure. Errors here are only logged — they
// must never interrupt the ingestion loop.
func (s *Service) recordFailure(ctx context.Context, templateID, senderConfigID, messageID string, parseErr error) {
	if s.failureRepo == nil {
		return
	}
	errorType := errorTypeRules
	switch {
	case errors.Is(parseErr, errBulkMail):
		errorType = errorTypeBulkMail
	case isRetryable(parseErr):
		errorType = parsingfailure.ErrorTypeTransient
	case errors.Is(parseErr, parser.ErrAmountExtraction), errors.Is(parseErr, service.ErrMissingAmount):
		errorType = errorTypeAmount
	case errors.Is(parseErr, parser.ErrCurrencyResolution), errors.Is(parseErr, service.ErrMissingCurrency):
		errorType = errorTypeCurrency
	}
	var tID *string
	if templateID != "" {
		tID = &templateID
	}

	// Strip the transaction so this insert survives the message's rollback
	detachedCtx := database.WithoutTx(context.WithoutCancel(ctx))
	if err := s.failureRepo.Insert(detachedCtx, parsingfailure.Failure{
		TemplateID:            tID,
		SenderConfigurationID: senderConfigID,
		EmailMessageID:        messageID,
		ErrorType:             errorType,
		ErrorMessage:          parseErr.Error(),
	}); err != nil {
		s.logger.WarnContext(ctx, "failed to record parsing failure", "error", err)
	}
}
