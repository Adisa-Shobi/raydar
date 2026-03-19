package service

import (
	"context"
	"fmt"
	"log/slog"

	"github.com/shobi/raydar-backend/internal/domain"
	"github.com/shobi/raydar-backend/internal/repository/template"
)

type TemplateService struct {
	repo   template.Repository
	logger *slog.Logger
}

func NewTemplateService(repo template.Repository, logger *slog.Logger) *TemplateService {
	return &TemplateService{repo: repo, logger: logger}
}

func (s *TemplateService) Get(ctx context.Context, id string) (*domain.ParsingTemplate, *domain.ProviderError) {
	t, err := s.repo.FindByID(ctx, id)
	if err != nil {
		return nil, domain.NewInternalError("template", "Get", err)
	}
	if t == nil {
		return nil, domain.NewNotFoundError("template", "Get",
			fmt.Errorf("parsing template %s not found", id))
	}
	return t, nil
}

func (s *TemplateService) FindBySenderEmail(ctx context.Context, email string) (*domain.ParsingTemplate, *domain.ProviderError) {
	t, err := s.repo.FindBySenderEmail(ctx, email)
	if err != nil {
		return nil, domain.NewInternalError("template", "FindBySenderEmail", err)
	}
	if t == nil {
		return nil, domain.NewNotFoundError("template", "FindBySenderEmail",
			fmt.Errorf("no current template for sender email %s", email))
	}
	return t, nil
}

func (s *TemplateService) List(ctx context.Context, regionCode, cursor string, limit int) ([]domain.ParsingTemplate, bool, *domain.ProviderError) {
	items, err := s.repo.List(ctx, regionCode, cursor, limit)
	if err != nil {
		return nil, false, domain.NewInternalError("template", "List", err)
	}

	hasMore := len(items) > limit
	if hasMore {
		items = items[:limit]
	}

	return items, hasMore, nil
}

func (s *TemplateService) ListRegions(ctx context.Context) ([]domain.Region, *domain.ProviderError) {
	regions, err := s.repo.ListRegions(ctx)
	if err != nil {
		return nil, domain.NewInternalError("template", "ListRegions", err)
	}
	return regions, nil
}
