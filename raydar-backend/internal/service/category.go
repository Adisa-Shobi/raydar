package service

import (
	"context"
	"log/slog"

	"github.com/shobi/raydar-backend/internal/domain"
	"github.com/shobi/raydar-backend/internal/middleware/rls"
	"github.com/shobi/raydar-backend/internal/repository/category"
)

type CategoryService struct {
	repo   category.Repository
	logger *slog.Logger
}

func NewCategoryService(repo category.Repository, logger *slog.Logger) *CategoryService {
	return &CategoryService{repo: repo, logger: logger}
}

func (s *CategoryService) ListCategories(ctx context.Context) ([]domain.TransactionCategory, *domain.ProviderError) {
	var categories []domain.TransactionCategory
	err := rls.Do(ctx, func(ctx context.Context) error {
		var err error
		categories, err = s.repo.List(ctx)
		return err
	})
	if err != nil {
		return nil, domain.NewInternalError("category", "ListCategories", err)
	}
	return categories, nil
}
