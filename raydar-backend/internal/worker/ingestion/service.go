package ingestion

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/mail"
	"strings"
	"time"

	"github.com/shobi/raydar-backend/internal/domain"
	"github.com/shobi/raydar-backend/internal/parser"
	"github.com/shobi/raydar-backend/internal/provider"
	"github.com/shobi/raydar-backend/internal/provider/email"
	oauthRepo "github.com/shobi/raydar-backend/internal/repository/oauth"
	"github.com/shobi/raydar-backend/internal/repository/parsingfailure"
	"github.com/shobi/raydar-backend/internal/repository/senderconfig"
	"github.com/shobi/raydar-backend/internal/repository/transaction"
	"github.com/shobi/raydar-backend/internal/service"
)

const maxMessagesPerFetch = 20

const SyncOverlapSeconds = 5

// dispatchTimeout bounds the async notification dispatch so a stuck Redis
// can't accumulate goroutines indefinitely under burst load.
const dispatchTimeout = 10 * time.Second

// scanMaxMessages is the high limit used for onboarding scans.
const scanMaxMessages = 500

// scanAsyncThreshold is the message count above which processing is sent to the background.
const scanAsyncThreshold = 100


// SubmissionIngester routes forwarded emails matched by token. A nil
// ingester makes the fork a no-op. userID is required to prevent cross-user
// binding via a leaked token.
type SubmissionIngester interface {
	AttachForward(ctx context.Context, userID, token string, msg *domain.EmailMessage) error
}

// SubmissionTokenExtractor returns the token in subject, or "" if none.
type SubmissionTokenExtractor func(subject string) string

type Service struct {
	providers       *provider.Registry[email.EmailProvider]
	oauthSvc        *service.OAuthService
	oauthRepo       oauthRepo.Repository
	senderRepo      senderconfig.Repository
	transactionRepo transaction.Repository
	failureRepo     parsingfailure.Repository
	queue           Queue
	dirtyFlags      DirtyFlagger
	mode            string
	templateSvc *service.TemplateService
	txnSvc      *service.TransactionService

	// Optional template-submission fork; both nil disables it.
	submissions  SubmissionIngester
	extractToken SubmissionTokenExtractor

	logger *slog.Logger
}

func NewService(
	providers *provider.Registry[email.EmailProvider],
	oauthSvc *service.OAuthService,
	oauthRepo oauthRepo.Repository,
	senderRepo senderconfig.Repository,
	transactionRepo transaction.Repository,
	failureRepo parsingfailure.Repository,
	queue Queue,
	dirtyFlags DirtyFlagger,
	mode string,
	templateSvc *service.TemplateService,
	txnSvc *service.TransactionService,
	logger *slog.Logger,
) *Service {
	return &Service{
		providers:       providers,
		oauthSvc:        oauthSvc,
		oauthRepo:       oauthRepo,
		senderRepo:      senderRepo,
		transactionRepo: transactionRepo,
		failureRepo:     failureRepo,
		queue:           queue,
		dirtyFlags:      dirtyFlags,
		mode:            mode,
		templateSvc:     templateSvc,
		txnSvc:          txnSvc,
		logger:          logger,
	}
}

// WithSubmissions activates the template-submission fork. Both args must be
// non-nil; otherwise messages flow to the normal parsing path. Must be called
// during startup before HandleNotification / ProcessJob run — these fields
// are read without synchronisation.
func (s *Service) WithSubmissions(submissions SubmissionIngester, extractor SubmissionTokenExtractor) *Service {
	s.submissions = submissions
	s.extractToken = extractor
	return s
}

// submissionsEnabled reports whether the template-submission fork is wired.
func (s *Service) submissionsEnabled() bool {
	return s.submissions != nil && s.extractToken != nil
}

// HandleNotification validates a push payload and fires the dispatch
// asynchronously so the webhook can 200 quickly. Validation errors
// (unknown provider, malformed body) are returned synchronously.
func (s *Service) HandleNotification(ctx context.Context, providerName string, data []byte) *domain.ProviderError {
	p, err := s.providers.Get(providerName)
	if err != nil {
		return domain.NewValidationError("email_ingestion", "HandleNotification",
			"unsupported email provider: "+providerName, nil)
	}

	notification, provErr := p.ParseNotification(data)
	if provErr != nil {
		return provErr
	}

	s.logger.InfoContext(ctx, "push notification received",
		"provider", providerName,
		"email", notification.EmailAddress,
		"history_id", notification.HistoryID)

	detached, cancel := context.WithTimeout(context.WithoutCancel(ctx), dispatchTimeout)
	go func() {
		defer cancel()
		defer func() {
			if r := recover(); r != nil {
				s.logger.ErrorContext(detached, "notification dispatch panic", "panic", r)
			}
		}()
		if err := s.Dispatch(detached, providerName, notification.EmailAddress); err != nil {
			s.logger.ErrorContext(detached, "notification dispatch failed",
				"provider", providerName, "email", notification.EmailAddress, "error", err)
		}
	}()
	return nil
}

// Dispatch routes a parsed notification to the sweep or immediate path.
// Exposed so tests can drive the routing synchronously.
func (s *Service) Dispatch(ctx context.Context, providerName, emailAddr string) *domain.ProviderError {
	switch s.mode {
	case "sweep":
		return s.markDirty(ctx, providerName, emailAddr)
	default:
		return s.enqueueImmediate(ctx, providerName, emailAddr)
	}
}

func (s *Service) enqueueImmediate(ctx context.Context, providerName, emailAddr string) *domain.ProviderError {
	job := Job{ProviderName: providerName, EmailAddress: emailAddr}
	if err := s.queue.Enqueue(ctx, job); err != nil {
		return domain.NewInternalError("email_ingestion", "HandleNotification", err)
	}
	s.logger.InfoContext(ctx, "ingestion job enqueued",
		"provider", providerName, "email", emailAddr)
	return nil
}

func (s *Service) markDirty(ctx context.Context, providerName, emailAddr string) *domain.ProviderError {
	if err := s.dirtyFlags.MarkDirty(ctx, providerName, emailAddr); err != nil {
		return domain.NewInternalError("email_ingestion", "HandleNotification", err)
	}
	s.logger.InfoContext(ctx, "dirty flag set",
		"provider", providerName, "email", emailAddr)
	return nil
}

func startOfTodayUTC() int64 {
	now := time.Now().UTC()
	return time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.UTC).Unix()
}

// ProcessJob fetches and processes emails for a single connected account.
// When opts is nil, default behaviour is preserved (lastSync lookback, 20 messages).
func (s *Service) ProcessJob(ctx context.Context, job Job, opts *domain.ProcessOptions) error {
	log := s.logger.With("provider", job.ProviderName, "email", job.EmailAddress)

	userID, err := s.oauthRepo.FindUserIDByConnectedEmail(ctx, job.EmailAddress)
	if err != nil {
		log.ErrorContext(ctx, "failed to find user by connected email", "error", err)
		return fmt.Errorf("find user by connected email: %w", err)
	}
	if userID == "" {
		log.WarnContext(ctx, "notification for unknown connected email, discarding job")
		return nil
	}
	log = log.With("user_id", userID)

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

	// Determine the lookback epoch.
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

	query := s.buildIngestionQuery(p, addresses, afterEpoch)
	if query == "" {
		log.InfoContext(ctx, "no sender configs and no submission fork, skipping")
		return nil
	}

	// Determine max messages to fetch.
	maxMessages := maxMessagesPerFetch
	if opts != nil && opts.MaxMessages > 0 {
		maxMessages = opts.MaxMessages
	}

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
	return nil
}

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
	for _, stub := range messages {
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

		// Tokenised forwards bypass the transaction parser. Failure
		// semantics match the parser path: real errors don't increment
		// processed; stale-token no-ops do.
		if s.submissionsEnabled() {
			if token := s.extractToken(msg.Subject); token != "" {
				err := s.submissions.AttachForward(ctx, userID, token, msg)
				switch {
				case err == nil:
					processed++
				case errors.Is(err, service.ErrStaleSubmissionToken):
					log.InfoContext(ctx, "forwarded email matched no active intent — dropping",
						"message_id", msg.MessageID, "token", token)
					processed++
				default:
					log.ErrorContext(ctx, "template submission attach failed",
						"message_id", msg.MessageID, "token", token, "error", err)
				}
				continue
			}
		}

		normalizedFrom := extractEmailAddr(msg.From)
		senderCfg, ok := configByEmail[normalizedFrom]
		if !ok {
			log.DebugContext(ctx, "no sender config for from address",
				"message_id", msg.MessageID, "from", msg.From)
			continue
		}

		if senderCfg.TemplateID == nil {
			log.DebugContext(ctx, "sender config has no template",
				"message_id", msg.MessageID, "sender_config_id", senderCfg.ID)
			continue
		}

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

		extracted, parseErr := parser.Parse(msg, tmpl)
		if parseErr != nil {
			log.WarnContext(ctx, "template parse failed",
				"message_id", msg.MessageID, "error", parseErr)
			s.recordFailure(ctx, tmpl.ID, senderCfg.ID, msg.MessageID, parseErr)
			continue
		}

		txn, createErr := s.transactionRepo.Create(ctx, domain.CreateTransactionParams{
			UserID:                userID,
			SenderConfigurationID: senderCfg.ID,
			TemplateID:            *senderCfg.TemplateID,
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
			ParsingMethod:         "template",
			Category:              domain.CategoryOrDefault(tmpl.CategoryDefault),
		})
		if createErr != nil {
			log.ErrorContext(ctx, "failed to create transaction",
				"message_id", msg.MessageID, "error", createErr)
			continue
		}

		if txn != nil && s.txnSvc != nil {
			go s.txnSvc.CheckLargeTransaction(context.WithoutCancel(ctx), userID, txn)
			go s.txnSvc.CheckMonthlySpending(context.WithoutCancel(ctx), userID, txn, false)
		}

		processed++
	}
	return processed
}

// accountWork bundles everything needed to process messages for one connected account.
type accountWork struct {
	providerName  string
	provider      email.EmailProvider
	accessToken   string
	messages      []domain.EmailMessage
	configByEmail map[string]domain.SenderConfiguration
}

// ProcessUserScan fetches messages for all of a user's connected accounts, then
// either processes them synchronously or in the background based on volume.
func (s *Service) ProcessUserScan(ctx context.Context, userID string, afterEpoch int64) (*domain.ScanResult, error) {
	log := s.logger.With("user_id", userID)

	// 1. List user's connected email accounts.
	conns, err := s.oauthRepo.ListProviders(ctx, userID)
	if err != nil {
		log.ErrorContext(ctx, "failed to list connected emails", "error", err)
		return nil, fmt.Errorf("list connected emails: %w", err)
	}
	if len(conns) == 0 {
		return nil, fmt.Errorf("no connected email accounts found")
	}

	// 2. For each connected account, resolve provider + fetch message stubs.
	syncPoint := time.Now()
	var work []accountWork
	var totalMessages int

	for _, conn := range conns {
		emailProvName := s.resolveEmailProviderName(conn.Provider)
		if emailProvName == "" {
			log.WarnContext(ctx, "no email provider for oauth provider",
				"oauth_provider", conn.Provider)
			continue
		}

		p, pErr := s.providers.Get(emailProvName)
		if pErr != nil {
			log.ErrorContext(ctx, "failed to get email provider",
				"provider", emailProvName, "error", pErr)
			continue
		}

		accessToken, provErr := s.oauthSvc.GetAccessToken(ctx, userID, p.OAuthProvider(), false)
		if provErr != nil {
			log.ErrorContext(ctx, "failed to get access token",
				"provider", emailProvName, "error", provErr)
			continue
		}

		configs, cfgErr := s.senderRepo.ListActiveConfigs(ctx, userID, emailProvName)
		if cfgErr != nil {
			log.ErrorContext(ctx, "failed to list sender configs",
				"provider", emailProvName, "error", cfgErr)
			continue
		}

		configByEmail, addresses := buildConfigMap(configs)
		query := s.buildIngestionQuery(p, addresses, afterEpoch)
		if query == "" {
			continue
		}

		messages, listErr := p.ListMessages(ctx, accessToken, query, scanMaxMessages)
		if listErr != nil {
			log.ErrorContext(ctx, "failed to list messages",
				"provider", emailProvName, "error", listErr)
			continue
		}

		if len(messages) == 0 {
			continue
		}

		work = append(work, accountWork{
			providerName:  emailProvName,
			provider:      p,
			accessToken:   accessToken,
			messages:      messages,
			configByEmail: configByEmail,
		})
		totalMessages += len(messages)
	}

	if len(work) == 0 {
		return &domain.ScanResult{Found: 0, Async: false}, nil
	}

	// 3. Decide sync vs async based on threshold.
	if totalMessages > scanAsyncThreshold {
		log.InfoContext(ctx, "onboarding scan exceeds threshold, processing in background",
			"found", totalMessages, "threshold", scanAsyncThreshold)
		go s.processWorkInBackground(context.WithoutCancel(ctx), userID, syncPoint, work)
		return &domain.ScanResult{Found: totalMessages, Async: true}, nil
	}

	// 4. Process synchronously.
	log.InfoContext(ctx, "onboarding scan processing synchronously", "found", totalMessages)
	_ = s.processWork(ctx, userID, syncPoint, work)
	return &domain.ScanResult{Found: totalMessages, Async: false}, nil
}

func (s *Service) processWorkInBackground(ctx context.Context, userID string, syncPoint time.Time, work []accountWork) {
	processed := s.processWork(ctx, userID, syncPoint, work)
	s.logger.InfoContext(ctx, "background onboarding scan complete",
		"user_id", userID, "processed", processed)
}

func (s *Service) processWork(ctx context.Context, userID string, syncPoint time.Time, work []accountWork) int {
	log := s.logger.With("user_id", userID)
	var total int
	for _, w := range work {
		processed := s.processMessages(ctx, log, userID, w.provider, w.accessToken, w.messages, w.configByEmail)
		total += processed

		if err := s.oauthRepo.UpdateLastSyncTo(ctx, userID, w.provider.OAuthProvider(), syncPoint); err != nil {
			log.ErrorContext(ctx, "failed to update last sync",
				"provider", w.providerName, "error", err)
		}
	}
	return total
}

// resolveEmailProviderName finds the email provider whose OAuthProvider() matches
// the given OAuth provider name (e.g. "google" → "gmail").
func (s *Service) resolveEmailProviderName(oauthProvider string) string {
	for _, name := range s.providers.List() {
		p, err := s.providers.Get(name)
		if err != nil {
			continue
		}
		if p.OAuthProvider() == oauthProvider {
			return name
		}
	}
	return ""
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
	if err := s.failureRepo.Insert(ctx, parsingfailure.Failure{
		TemplateID:            templateID,
		SenderConfigurationID: senderConfigID,
		EmailMessageID:        messageID,
		ErrorType:             errorType,
		ErrorMessage:          errMsg,
	}); err != nil {
		s.logger.WarnContext(ctx, "failed to record parsing failure", "error", err)
	}
}

// buildIngestionQuery composes the Gmail query: sender match OR submission
// token in subject, then ANDed with the lookback. Returns "" when no path
// is active so the caller can skip the job.
func (s *Service) buildIngestionQuery(p email.EmailProvider, addresses []string, afterEpoch int64) string {
	senderQ := p.BuildSenderQuery(addresses)
	var submissionQ string
	if s.submissionsEnabled() {
		submissionQ = p.BuildSubjectQuery(service.SubmissionTokenPrefix)
	}

	var filter string
	switch {
	case senderQ != "" && submissionQ != "":
		filter = "(" + senderQ + ") OR (" + submissionQ + ")"
	case senderQ != "":
		filter = senderQ
	case submissionQ != "":
		filter = submissionQ
	default:
		return ""
	}
	return filter + fmt.Sprintf(" after:%d", afterEpoch)
}

// buildConfigMap indexes sender configurations by lowercased email pattern and
// returns the map alongside a slice of the raw email patterns for query building.
func buildConfigMap(configs []domain.SenderConfiguration) (map[string]domain.SenderConfiguration, []string) {
	byEmail := make(map[string]domain.SenderConfiguration, len(configs))
	addresses := make([]string, 0, len(configs))
	for _, cfg := range configs {
		byEmail[strings.ToLower(cfg.EmailPattern)] = cfg
		addresses = append(addresses, cfg.EmailPattern)
	}
	return byEmail, addresses
}

func extractEmailAddr(from string) string {
	addr, err := mail.ParseAddress(from)
	if err != nil {
		return strings.ToLower(strings.TrimSpace(from))
	}
	return strings.ToLower(addr.Address)
}
