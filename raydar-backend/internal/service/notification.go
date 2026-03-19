package service

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"github.com/shobi/raydar-backend/internal/domain"
	"github.com/shobi/raydar-backend/internal/provider/notification"
)

type NotificationService struct {
	provider   notification.NotificationProvider
	alertDedup AlertDedup
	logger     *slog.Logger
}

func NewNotificationService(
	provider notification.NotificationProvider,
	alertDedup AlertDedup,
	logger *slog.Logger,
) *NotificationService {
	return &NotificationService{
		provider:   provider,
		alertDedup: alertDedup,
		logger:     logger,
	}
}

func alertTopic(userID string) string {
	return (&domain.AuthUser{ID: userID}).AlertTopic()
}

// SendLargeTransactionAlert handles dedup and dispatch for large transaction alerts.
// Best-effort: errors are logged, never returned.
func (s *NotificationService) SendLargeTransactionAlert(ctx context.Context, userID, txnID string, amount float64, baseCurrency string, merchantName *string) {
	dedupKey := fmt.Sprintf("raydar:txn_alert:%s:%s", userID, txnID)
	if s.alertDedup.AlreadySent(ctx, dedupKey) {
		return
	}

	body := fmt.Sprintf("A transaction of %.2f %s was recorded", amount, baseCurrency)
	if merchantName != nil && *merchantName != "" {
		body += " at " + *merchantName
	}

	n := domain.Notification{
		Type:  domain.NotificationPush,
		Topic: alertTopic(userID),
		Title: "Large Transaction Alert",
		Body:  body,
		Data: map[string]string{
			"type":           "large_transaction",
			"transaction_id": txnID,
			"amount":         fmt.Sprintf("%.2f", amount),
		},
	}

	if _, sendErr := s.provider.Send(ctx, n); sendErr != nil {
		s.logger.WarnContext(ctx, "failed to send large transaction alert",
			"user_id", userID, "txn_id", txnID, "error", sendErr)
		return
	}

	if err := s.alertDedup.MarkSent(ctx, dedupKey, 24*time.Hour); err != nil {
		s.logger.WarnContext(ctx, "failed to mark large txn alert as sent",
			"user_id", userID, "txn_id", txnID, "error", err)
	}
}

// SendMonthlySpendingAlert handles dedup and dispatch for monthly spending alerts.
// Best-effort: errors are logged, never returned.
func (s *NotificationService) SendMonthlySpendingAlert(ctx context.Context, userID, month string, total, limit float64, baseCurrency, level string, ttl time.Duration) {
	dedupKey := fmt.Sprintf("raydar:monthly_alert:%s:%s:%s", userID, month, level)
	if s.alertDedup.AlreadySent(ctx, dedupKey) {
		return
	}

	percentage := (total / limit) * 100

	n := domain.Notification{
		Type:  domain.NotificationPush,
		Topic: alertTopic(userID),
		Title: "Monthly Spending Alert",
		Body:  fmt.Sprintf("You've spent %.2f of your %.2f %s monthly limit (%.0f%%)", total, limit, baseCurrency, percentage),
		Data: map[string]string{
			"type":  "monthly_spending",
			"total": fmt.Sprintf("%.2f", total),
			"limit": fmt.Sprintf("%.2f", limit),
			"level": level,
		},
	}

	if _, sendErr := s.provider.Send(ctx, n); sendErr != nil {
		s.logger.WarnContext(ctx, "failed to send monthly spending alert", "error", sendErr)
		return
	}

	if markErr := s.alertDedup.MarkSent(ctx, dedupKey, ttl); markErr != nil {
		s.logger.WarnContext(ctx, "failed to mark monthly alert as sent", "error", markErr)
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
