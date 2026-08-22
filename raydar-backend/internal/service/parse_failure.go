package service

import (
	"context"
	"log/slog"

	"github.com/shobi/raydar-backend/internal/middleware/rls"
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
	var stats parsingfailure.Stats
	err := rls.Do(ctx, func(ctx context.Context) error {
		var err error
		stats, err = s.repo.StatsForTemplate(ctx, templateID)
		return err
	})
	return stats, err
}
