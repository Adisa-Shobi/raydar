package service

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"github.com/shobi/stash-backend/internal/domain"
	"github.com/shobi/stash-backend/internal/provider/notification"
	"github.com/shobi/stash-backend/internal/repository/transaction"
	"golang.org/x/sync/singleflight"
)

type NotificationService struct {
	provider        notification.NotificationProvider
	userSettingsSvc *UserSettingsService
	exchangeRateSvc *ExchangeRateService
	transactionRepo transaction.Repository
	spendingTracker SpendingTracker
	alertDedup      AlertDedup
	logger          *slog.Logger
	seedSF          singleflight.Group
}

func NewNotificationService(
	provider notification.NotificationProvider,
	userSettingsSvc *UserSettingsService,
	exchangeRateSvc *ExchangeRateService,
	transactionRepo transaction.Repository,
	spendingTracker SpendingTracker,
	alertDedup AlertDedup,
	logger *slog.Logger,
) *NotificationService {
	return &NotificationService{
		provider:        provider,
		userSettingsSvc: userSettingsSvc,
		exchangeRateSvc: exchangeRateSvc,
		transactionRepo: transactionRepo,
		spendingTracker: spendingTracker,
		alertDedup:      alertDedup,
		logger:          logger,
	}
}

func alertTopic(userID string) string {
	return (&domain.AuthUser{ID: userID}).AlertTopic()
}

// CheckLargeTransaction sends a push notification if the transaction amount
// exceeds the user's configured threshold. Best-effort: errors are logged, never returned.
func (s *NotificationService) CheckLargeTransaction(ctx context.Context, userID string, txn *domain.Transaction) {
	log := s.logger.With("user_id", userID, "txn_id", txn.ID)

	settings, provErr := s.userSettingsSvc.Get(ctx, userID)
	if provErr != nil {
		log.WarnContext(ctx, "failed to get user settings for large txn check", "error", provErr)
		return
	}

	prefs := settings.NotificationPreferences
	if !prefs.SpendingAlerts {
		return
	}
	if prefs.LargeTransactionThreshold <= 0 {
		return
	}

	convertedAmount := s.convertToBase(ctx, txn.Amount, txn.OriginalCurrency, settings.BaseCurrency)
	if convertedAmount == nil {
		return
	}

	if *convertedAmount < prefs.LargeTransactionThreshold {
		return
	}

	dedupKey := fmt.Sprintf("stash:txn_alert:%s:%s", userID, txn.ID)
	if s.alertDedup.AlreadySent(ctx, dedupKey) {
		return
	}

	body := fmt.Sprintf("A transaction of %.2f %s was recorded", *convertedAmount, settings.BaseCurrency)
	if txn.MerchantName != nil && *txn.MerchantName != "" {
		body += " at " + *txn.MerchantName
	}

	n := domain.Notification{
		Type:  domain.NotificationPush,
		Topic: alertTopic(userID),
		Title: "Large Transaction Alert",
		Body:  body,
		Data: map[string]string{
			"type":           "large_transaction",
			"transaction_id": txn.ID,
			"amount":         fmt.Sprintf("%.2f", *convertedAmount),
		},
	}

	if _, sendErr := s.provider.Send(ctx, n); sendErr != nil {
		log.WarnContext(ctx, "failed to send large transaction alert", "error", sendErr)
		return
	}

	if err := s.alertDedup.MarkSent(ctx, dedupKey, 24*time.Hour); err != nil {
		log.WarnContext(ctx, "failed to mark large txn alert as sent", "error", err)
	}
}

// CheckMonthlySpending sends a push notification if the user's monthly spending
// approaches (80%) or exceeds their configured limit. Best-effort.
func (s *NotificationService) CheckMonthlySpending(ctx context.Context, userID string, txn *domain.Transaction) {
	log := s.logger.With("user_id", userID, "txn_id", txn.ID)

	settings, provErr := s.userSettingsSvc.Get(ctx, userID)
	if provErr != nil {
		log.WarnContext(ctx, "failed to get user settings for monthly spending check", "error", provErr)
		return
	}

	prefs := settings.NotificationPreferences
	if !prefs.SpendingAlerts {
		return
	}
	if prefs.MonthlySpendingLimit <= 0 {
		return
	}

	convertedAmount := s.convertToBase(ctx, txn.Amount, txn.OriginalCurrency, settings.BaseCurrency)
	if convertedAmount == nil {
		return
	}

	loc, err := time.LoadLocation(settings.Timezone)
	if err != nil {
		loc = time.UTC
	}
	now := time.Now().In(loc)
	month := now.Format("2006-01")
	monthStart := time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, loc)
	monthEnd := monthStart.AddDate(0, 1, 0)
	ttlToEndOfMonth := time.Until(monthEnd.Add(24 * time.Hour))

	baseCurrency := settings.BaseCurrency

	_, found, getErr := s.spendingTracker.Get(ctx, userID, baseCurrency, month)
	if getErr != nil {
		log.WarnContext(ctx, "failed to get spending total", "error", getErr)
		return
	}

	var newTotal float64

	if !found {
		sfKey := fmt.Sprintf("seed_spend:%s:%s:%s", userID, baseCurrency, month)
		result, sfErr, _ := s.seedSF.Do(sfKey, func() (interface{}, error) {
			if cachedTotal, ok, err := s.spendingTracker.Get(ctx, userID, baseCurrency, month); err == nil && ok {
				return cachedTotal, nil
			}

			sums, sumErr := s.transactionRepo.SumByCurrency(ctx, userID, monthStart, monthEnd)
			if sumErr != nil {
				return nil, sumErr
			}

			var seedTotal float64
			if len(sums) > 0 {
				items := make([]ConvertBatchItem, 0, len(sums))
				for currency, amount := range sums {
					items = append(items, ConvertBatchItem{Amount: amount, Currency: currency})
				}
				results := s.exchangeRateSvc.ConvertBatch(ctx, items, baseCurrency)
				for _, r := range results {
					if r != nil {
						seedTotal += r.ConvertedAmount
					}
				}
			}

			if setErr := s.spendingTracker.Set(ctx, userID, baseCurrency, month, seedTotal, ttlToEndOfMonth); setErr != nil {
				log.WarnContext(ctx, "failed to cache seeded spending total", "error", setErr)
			}
			return seedTotal, nil
		})
		if sfErr != nil {
			log.WarnContext(ctx, "failed to seed monthly spending", "error", sfErr)
			return
		}
		newTotal = result.(float64)
	} else {
		var addErr error
		newTotal, addErr = s.spendingTracker.Add(ctx, userID, baseCurrency, month, *convertedAmount)
		if addErr != nil {
			log.WarnContext(ctx, "failed to add to spending total", "error", addErr)
			return
		}
	}

	limit := prefs.MonthlySpendingLimit
	var level string
	switch {
	case newTotal >= limit:
		level = "exceeded"
	case newTotal >= limit*0.80:
		level = "approaching"
	default:
		return
	}

	dedupKey := fmt.Sprintf("stash:monthly_alert:%s:%s:%s", userID, month, level)
	if s.alertDedup.AlreadySent(ctx, dedupKey) {
		return
	}

	percentage := (newTotal / limit) * 100

	n := domain.Notification{
		Type:  domain.NotificationPush,
		Topic: alertTopic(userID),
		Title: "Monthly Spending Alert",
		Body:  fmt.Sprintf("You've spent %.2f of your %.2f %s monthly limit (%.0f%%)", newTotal, limit, baseCurrency, percentage),
		Data: map[string]string{
			"type":  "monthly_spending",
			"total": fmt.Sprintf("%.2f", newTotal),
			"limit": fmt.Sprintf("%.2f", limit),
			"level": level,
		},
	}

	if _, sendErr := s.provider.Send(ctx, n); sendErr != nil {
		log.WarnContext(ctx, "failed to send monthly spending alert", "error", sendErr)
		return
	}

	if markErr := s.alertDedup.MarkSent(ctx, dedupKey, ttlToEndOfMonth); markErr != nil {
		log.WarnContext(ctx, "failed to mark monthly alert as sent", "error", markErr)
	}
}

// NotifyUser sends a notification to the user's alert topic.
func (s *NotificationService) NotifyUser(ctx context.Context, userID string, n domain.Notification) {
	n.Topic = alertTopic(userID)
	if _, err := s.provider.Send(ctx, n); err != nil {
		s.logger.WarnContext(ctx, "failed to send user notification",
			"user_id", userID, "error", err)
	}
}

// convertToBase converts an amount to the user's base currency.
// Returns nil if conversion is unavailable.
func (s *NotificationService) convertToBase(ctx context.Context, amount float64, from, to string) *float64 {
	if from == to {
		return &amount
	}
	if s.exchangeRateSvc == nil {
		return nil
	}
	result := s.exchangeRateSvc.Convert(ctx, amount, from, to)
	if result == nil {
		return nil
	}
	return &result.ConvertedAmount
}
