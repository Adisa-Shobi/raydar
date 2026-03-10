package service

import (
	"context"
	"fmt"
	"log/slog"

	"github.com/shobi/stash-backend/internal/domain"
	"github.com/shobi/stash-backend/internal/repository/transaction"
)

type TransactionService struct {
	repo   transaction.Repository
	logger *slog.Logger
}

func NewTransactionService(repo transaction.Repository, logger *slog.Logger) *TransactionService {
	return &TransactionService{repo: repo, logger: logger}
}

func (s *TransactionService) Get(ctx context.Context, userID, id string) (*domain.Transaction, *domain.ProviderError) {
	txn, err := s.repo.FindByID(ctx, id)
	if err != nil {
		return nil, domain.NewInternalError("transaction", "Get", err)
	}
	if txn == nil || txn.UserID != userID {
		return nil, domain.NewNotFoundError("transaction", "Get",
			fmt.Errorf("transaction %s not found", id))
	}
	return txn, nil
}

func (s *TransactionService) List(ctx context.Context, userID, cursor string, limit int, filters domain.TransactionFilters) ([]domain.Transaction, bool, *domain.ProviderError) {
	items, err := s.repo.List(ctx, userID, cursor, limit, filters)
	if err != nil {
		return nil, false, domain.NewInternalError("transaction", "List", err)
	}

	hasMore := len(items) > limit
	if hasMore {
		items = items[:limit]
	}

	return items, hasMore, nil
}
