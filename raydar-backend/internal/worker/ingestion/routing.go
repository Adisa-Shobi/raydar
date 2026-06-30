package ingestion

import (
	"context"

	"github.com/shobi/raydar-backend/internal/domain"
)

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
		return domain.NewInternalError("email_ingestion", "Dispatch", err)
	}
	s.logger.InfoContext(ctx, "ingestion job enqueued",
		"provider", providerName, "email", emailAddr)
	return nil
}

func (s *Service) markDirty(ctx context.Context, providerName, emailAddr string) *domain.ProviderError {
	if err := s.dirtyFlags.MarkDirty(ctx, providerName, emailAddr); err != nil {
		return domain.NewInternalError("email_ingestion", "Dispatch", err)
	}
	s.logger.InfoContext(ctx, "dirty flag set",
		"provider", providerName, "email", emailAddr)
	return nil
}
