package service

import (
	"context"
	"errors"
	"fmt"
	"log/slog"

	"github.com/shobi/stash-backend/internal/domain"
	"github.com/shobi/stash-backend/internal/repository/senderconfig"
)

type SenderService struct {
	repo   senderconfig.Repository
	logger *slog.Logger
}

func NewSenderService(repo senderconfig.Repository, logger *slog.Logger) *SenderService {
	return &SenderService{repo: repo, logger: logger}
}

func (s *SenderService) Create(ctx context.Context, userID, providerName, emailPattern string) (*domain.SenderConfiguration, *domain.ProviderError) {
	// Idempotency: if same user+email exists, return existing record.
	existing, err := s.repo.FindByUserAndEmail(ctx, userID, emailPattern)
	if err != nil {
		return nil, domain.NewInternalError("sender", "Create", err)
	}
	if existing != nil {
		return existing, nil
	}

	sc, err := s.repo.Create(ctx, userID, providerName, emailPattern)
	if err != nil {
		if errors.Is(err, senderconfig.ErrInvalidProvider) {
			return nil, domain.NewValidationError("sender", "Create",
				fmt.Sprintf("unsupported provider: %s", providerName), err)
		}
		// TOCTOU: a concurrent insert may have won the unique constraint race.
		// Retry the lookup — if found, return it (idempotent); otherwise propagate.
		if dup, lookupErr := s.repo.FindByUserAndEmail(ctx, userID, emailPattern); lookupErr == nil && dup != nil {
			return dup, nil
		}
		return nil, domain.NewInternalError("sender", "Create", err)
	}
	return sc, nil
}

func (s *SenderService) Get(ctx context.Context, userID, id string) (*domain.SenderConfiguration, *domain.ProviderError) {
	sc, err := s.repo.FindByID(ctx, id)
	if err != nil {
		return nil, domain.NewInternalError("sender", "Get", err)
	}
	if sc == nil || sc.UserID != userID {
		return nil, domain.NewNotFoundError("sender", "Get",
			fmt.Errorf("sender configuration %s not found", id))
	}
	return sc, nil
}

func (s *SenderService) List(ctx context.Context, userID, cursor string, limit int) ([]domain.SenderConfiguration, bool, *domain.ProviderError) {
	items, err := s.repo.List(ctx, userID, cursor, limit)
	if err != nil {
		return nil, false, domain.NewInternalError("sender", "List", err)
	}

	hasMore := len(items) > limit
	if hasMore {
		items = items[:limit]
	}

	return items, hasMore, nil
}

func (s *SenderService) Update(ctx context.Context, userID, id string, providerName, emailPattern *string, isActive *bool) (*domain.SenderConfiguration, *domain.ProviderError) {
	sc, err := s.repo.FindByID(ctx, id)
	if err != nil {
		return nil, domain.NewInternalError("sender", "Update", err)
	}
	if sc == nil || sc.UserID != userID {
		return nil, domain.NewNotFoundError("sender", "Update",
			fmt.Errorf("sender configuration %s not found", id))
	}

	updated, err := s.repo.Update(ctx, id, providerName, emailPattern, isActive)
	if err != nil {
		if errors.Is(err, senderconfig.ErrInvalidProvider) {
			return nil, domain.NewValidationError("sender", "Update",
				"unsupported provider name", err)
		}
		return nil, domain.NewInternalError("sender", "Update", err)
	}
	if updated == nil {
		return nil, domain.NewNotFoundError("sender", "Update",
			fmt.Errorf("sender configuration %s was deleted concurrently", id))
	}
	return updated, nil
}

func (s *SenderService) Delete(ctx context.Context, userID, id string) *domain.ProviderError {
	sc, err := s.repo.FindByID(ctx, id)
	if err != nil {
		return domain.NewInternalError("sender", "Delete", err)
	}
	if sc == nil || sc.UserID != userID {
		return domain.NewNotFoundError("sender", "Delete",
			fmt.Errorf("sender configuration %s not found", id))
	}

	if err := s.repo.Delete(ctx, id); err != nil {
		if errors.Is(err, senderconfig.ErrNotFound) {
			return domain.NewNotFoundError("sender", "Delete",
				fmt.Errorf("sender configuration %s was deleted concurrently", id))
		}
		return domain.NewInternalError("sender", "Delete", err)
	}
	return nil
}

func (s *SenderService) BulkCreate(ctx context.Context, userID string, items []senderconfig.BulkItem) ([]domain.SenderConfiguration, *domain.ProviderError) {
	results, err := s.repo.BulkCreate(ctx, userID, items)
	if err != nil {
		if errors.Is(err, senderconfig.ErrInvalidProvider) {
			return nil, domain.NewValidationError("sender", "BulkCreate",
				"one or more senders have an unsupported provider name", err)
		}
		return nil, domain.NewInternalError("sender", "BulkCreate", err)
	}
	return results, nil
}
