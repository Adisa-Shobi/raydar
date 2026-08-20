package service

import (
	"context"
	"errors"
	"fmt"
	"log/slog"

	"github.com/shobi/raydar-backend/internal/domain"
	"github.com/shobi/raydar-backend/internal/repository/senderconfig"
)

type SenderService struct {
	repo      senderconfig.Repository
	logger    *slog.Logger
	maxActive int
}

func NewSenderService(repo senderconfig.Repository, logger *slog.Logger, maxActive int) *SenderService {
	return &SenderService{repo: repo, logger: logger, maxActive: maxActive}
}

// checkSenderCap errors if adding more active senders would push the user
// over maxActive, so a mis-picked sender is bounded to one of a small few
// rather than an unlimited number.
func (s *SenderService) checkSenderCap(ctx context.Context, userID string, adding int, op string) *domain.ProviderError {
	if adding <= 0 {
		return nil
	}
	if err := s.repo.LockUser(ctx, userID); err != nil {
		return domain.NewInternalError("sender", op, err)
	}
	active, err := s.repo.CountActive(ctx, userID)
	if err != nil {
		return domain.NewInternalError("sender", op, err)
	}
	if active+adding > s.maxActive {
		return domain.NewValidationError("sender", op,
			fmt.Sprintf("cannot exceed %d active senders", s.maxActive), nil)
	}
	return nil
}

// checkSenderCapBatch charges only patterns the user doesn't already have:
// both bulk writes upsert on (user_id, email_pattern) and leave is_active
// alone, so re-submitting an existing sender adds no active row.
func (s *SenderService) checkSenderCapBatch(ctx context.Context, userID string, patterns []string, op string) *domain.ProviderError {
	if err := s.repo.LockUser(ctx, userID); err != nil {
		return domain.NewInternalError("sender", op, err)
	}
	seen := make(map[string]struct{}, len(patterns))
	unique := make([]string, 0, len(patterns))
	for _, p := range patterns {
		if _, dup := seen[p]; dup {
			continue
		}
		seen[p] = struct{}{}
		unique = append(unique, p)
	}

	existing, err := s.repo.CountExisting(ctx, userID, unique)
	if err != nil {
		return domain.NewInternalError("sender", op, err)
	}
	return s.checkSenderCap(ctx, userID, len(unique)-existing, op)
}

func (s *SenderService) Create(ctx context.Context, userID, providerName, emailProvider, emailPattern string) (*domain.SenderConfiguration, *domain.ProviderError) {
	// Idempotency: if same user+email exists, return existing record.
	existing, err := s.repo.FindByUserAndEmail(ctx, userID, emailPattern)
	if err != nil {
		return nil, domain.NewInternalError("sender", "Create", err)
	}
	if existing != nil {
		return existing, nil
	}

	if provErr := s.checkSenderCap(ctx, userID, 1, "Create"); provErr != nil {
		return nil, provErr
	}

	sc, err := s.repo.Create(ctx, userID, providerName, emailProvider, emailPattern)
	if err != nil {
		if errors.Is(err, senderconfig.ErrInvalidProvider) {
			return nil, domain.NewValidationError("sender", "Create",
				fmt.Sprintf("unsupported email provider: %s", emailProvider), err)
		}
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

func (s *SenderService) Update(ctx context.Context, userID, id string, providerName, emailProvider, emailPattern *string, isActive *bool) (*domain.SenderConfiguration, *domain.ProviderError) {
	sc, err := s.repo.FindByID(ctx, id)
	if err != nil {
		return nil, domain.NewInternalError("sender", "Update", err)
	}
	if sc == nil || sc.UserID != userID {
		return nil, domain.NewNotFoundError("sender", "Update",
			fmt.Errorf("sender configuration %s not found", id))
	}

	if isActive != nil && *isActive && !sc.IsActive {
		if provErr := s.checkSenderCap(ctx, userID, 1, "Update"); provErr != nil {
			return nil, provErr
		}
	}

	updated, err := s.repo.Update(ctx, id, providerName, emailProvider, emailPattern, isActive)
	if err != nil {
		if errors.Is(err, senderconfig.ErrInvalidProvider) {
			return nil, domain.NewValidationError("sender", "Update",
				"unsupported email provider", err)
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

func (s *SenderService) ImportFromTemplates(ctx context.Context, userID, emailProvider string, templates []domain.ParsingTemplate) ([]domain.SenderConfiguration, *domain.ProviderError) {
	patterns := make([]string, len(templates))
	for i, tpl := range templates {
		patterns[i] = tpl.BankEmail
	}
	if provErr := s.checkSenderCapBatch(ctx, userID, patterns, "ImportFromTemplates"); provErr != nil {
		return nil, provErr
	}

	var results []domain.SenderConfiguration
	for _, tpl := range templates {
		sc, err := s.repo.CreateWithTemplate(ctx, userID, tpl.ProviderName, emailProvider, tpl.BankEmail, tpl.ID, tpl.Version)
		if err != nil {
			if errors.Is(err, senderconfig.ErrInvalidProvider) {
				return nil, domain.NewValidationError("sender", "ImportFromTemplates",
					fmt.Sprintf("unsupported email provider: %s", emailProvider), err)
			}
			return nil, domain.NewInternalError("sender", "ImportFromTemplates", err)
		}
		results = append(results, *sc)
	}
	return results, nil
}

func (s *SenderService) BulkCreate(ctx context.Context, userID string, items []senderconfig.BulkItem) ([]domain.SenderConfiguration, *domain.ProviderError) {
	patterns := make([]string, len(items))
	for i, item := range items {
		patterns[i] = item.EmailPattern
	}
	if provErr := s.checkSenderCapBatch(ctx, userID, patterns, "BulkCreate"); provErr != nil {
		return nil, provErr
	}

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
