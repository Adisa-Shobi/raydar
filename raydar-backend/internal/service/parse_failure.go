package service

import (
	"context"
	"log/slog"

	"github.com/shobi/raydar-backend/internal/repository/parsingfailure"
)

type ParseFailureService struct {
	repo   parsingfailure.Repository
	logger *slog.Logger
}

func NewParseFailureService(repo parsingfailure.Repository, logger *slog.Logger) *ParseFailureService {
	return &ParseFailureService{repo: repo, logger: logger}
}

func (s *ParseFailureService) StatsForTemplate(ctx context.Context, templateID string) (parsingfailure.Stats, error) {
	return s.repo.StatsForTemplate(ctx, templateID)
}
