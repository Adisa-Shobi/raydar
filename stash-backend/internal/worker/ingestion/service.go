package ingestion

import (
	"context"
	"fmt"
	"log/slog"
	"net/mail"
	"strings"
	"time"

	"github.com/shobi/stash-backend/internal/domain"
	"github.com/shobi/stash-backend/internal/parser"
	"github.com/shobi/stash-backend/internal/provider"
	"github.com/shobi/stash-backend/internal/provider/email"
	oauthRepo "github.com/shobi/stash-backend/internal/repository/oauth"
	"github.com/shobi/stash-backend/internal/repository/senderconfig"
	"github.com/shobi/stash-backend/internal/repository/transaction"
	"github.com/shobi/stash-backend/internal/service"
)

const maxMessagesPerFetch = 20

type Service struct {
	providers       *provider.Registry[email.EmailProvider]
	oauthSvc        *service.OAuthService
	oauthRepo       oauthRepo.Repository
	senderRepo      senderconfig.Repository
	transactionRepo transaction.Repository
	queue           Queue
	dirtyFlags      DirtyFlagger
	mode            string
	templateSvc     *service.TemplateService
	notificationSvc *service.NotificationService
	logger          *slog.Logger
}

func NewService(
	providers *provider.Registry[email.EmailProvider],
	oauthSvc *service.OAuthService,
	oauthRepo oauthRepo.Repository,
	senderRepo senderconfig.Repository,
	transactionRepo transaction.Repository,
	queue Queue,
	dirtyFlags DirtyFlagger,
	mode string,
	templateSvc *service.TemplateService,
	notificationSvc *service.NotificationService,
	logger *slog.Logger,
) *Service {
	return &Service{
		providers:       providers,
		oauthSvc:        oauthSvc,
		oauthRepo:       oauthRepo,
		senderRepo:      senderRepo,
		transactionRepo: transactionRepo,
		queue:           queue,
		dirtyFlags:      dirtyFlags,
		mode:            mode,
		templateSvc:     templateSvc,
		notificationSvc: notificationSvc,
		logger:          logger,
	}
}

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

	switch s.mode {
	case "sweep":
		return s.markDirty(ctx, providerName, notification.EmailAddress)
	default: // "immediate" or unknown
		return s.enqueueImmediate(ctx, providerName, notification.EmailAddress)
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

func (s *Service) ProcessJob(ctx context.Context, job Job) error {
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
	if len(configs) == 0 {
		log.InfoContext(ctx, "no active sender configurations, skipping")
		return nil
	}

	configByEmail := make(map[string]domain.SenderConfiguration, len(configs))
	addresses := make([]string, 0, len(configs))
	for _, cfg := range configs {
		configByEmail[strings.ToLower(cfg.EmailPattern)] = cfg
		addresses = append(addresses, cfg.EmailPattern)
	}

	query := p.BuildSenderQuery(addresses)

	lastSync, err := s.oauthRepo.GetLastSync(ctx, userID, p.OAuthProvider())
	if err != nil {
		log.ErrorContext(ctx, "failed to get last sync", "error", err)
		return fmt.Errorf("get last sync: %w", err)
	}
	afterEpoch := startOfTodayUTC()
	if lastSync != nil {
		afterEpoch = lastSync.Unix()
	}
	query += fmt.Sprintf(" after:%d", afterEpoch)

	messages, provErr := p.ListMessages(ctx, accessToken, query, maxMessagesPerFetch)
	if provErr != nil {
		log.ErrorContext(ctx, "failed to list messages", "error", provErr)
		return fmt.Errorf("list messages: %s", provErr)
	}

	var processed int
	for _, stub := range messages {
		exists, err := s.transactionRepo.ExistsByMessageID(ctx, userID, stub.MessageID)
		if err != nil {
			log.ErrorContext(ctx, "dedup check failed",
				"message_id", stub.MessageID, "error", err)
			continue
		}
		if exists {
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

		tmpl, tplErr := s.templateSvc.Get(ctx, *senderCfg.TemplateID)
		if tplErr != nil {
			log.WarnContext(ctx, "failed to fetch template",
				"message_id", msg.MessageID, "template_id", *senderCfg.TemplateID, "error", tplErr)
			continue
		}

		extracted, parseErr := parser.Parse(msg, tmpl)
		if parseErr != nil {
			log.WarnContext(ctx, "template parse failed",
				"message_id", msg.MessageID, "error", parseErr)
			continue
		}

		txn, createErr := s.transactionRepo.Create(ctx, domain.CreateTransactionParams{
			UserID:                userID,
			SenderConfigurationID: senderCfg.ID,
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
			Category:              tmpl.CategoryDefault,
		})
		if createErr != nil {
			log.ErrorContext(ctx, "failed to create transaction",
				"message_id", msg.MessageID, "error", createErr)
			continue
		}

		if txn != nil && s.notificationSvc != nil {
			go s.notificationSvc.CheckLargeTransaction(context.WithoutCancel(ctx), userID, txn)
			go s.notificationSvc.CheckMonthlySpending(context.WithoutCancel(ctx), userID, txn)
		}

		processed++
	}

	log.InfoContext(ctx, "ingestion batch complete",
		"listed", len(messages), "processed", processed)

	if err := s.oauthRepo.UpdateLastSync(ctx, userID, p.OAuthProvider()); err != nil {
		log.ErrorContext(ctx, "failed to update last sync", "error", err)
	}
	return nil
}

func extractEmailAddr(from string) string {
	addr, err := mail.ParseAddress(from)
	if err != nil {
		return strings.ToLower(strings.TrimSpace(from))
	}
	return strings.ToLower(addr.Address)
}
