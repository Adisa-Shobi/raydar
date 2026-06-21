// Package submissioncleanup garbage-collects expired awaiting_forward rows.
// Read paths already filter at query time; this keeps the table bounded.
package submissioncleanup

import (
	"context"
	"log/slog"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/shobi/raydar-backend/internal/middleware/rls"
	templatesubmissionRepo "github.com/shobi/raydar-backend/internal/repository/templatesubmission"
)

const interval = time.Hour

// Worker runs the submission-cleanup loop on a fixed interval.
type Worker struct {
	repo   templatesubmissionRepo.Repository
	pool   *pgxpool.Pool
	logger *slog.Logger
}

func NewWorker(repo templatesubmissionRepo.Repository, pool *pgxpool.Pool, logger *slog.Logger) *Worker {
	return &Worker{repo: repo, pool: pool, logger: logger}
}

func (w *Worker) Run(ctx context.Context) {
	w.logger.InfoContext(ctx, "submission cleanup worker started", "interval", interval)
	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			w.logger.InfoContext(ctx, "submission cleanup worker stopping")
			return
		case <-ticker.C:
			w.tick(ctx)
		}
	}
}

func (w *Worker) tick(ctx context.Context) {
	defer func() {
		if r := recover(); r != nil {
			w.logger.ErrorContext(ctx, "submission cleanup panic recovered", "panic", r)
		}
	}()
	// Cleanup acts on rows across users — run as admin so RLS read+delete
	// policies don't filter by app.current_user_id (not meaningful here).
	err := rls.RunAsAdmin(ctx, w.pool, func(ctx context.Context) error {
		n, err := w.repo.DeleteExpired(ctx)
		if err != nil {
			return err
		}
		if n > 0 {
			w.logger.InfoContext(ctx, "submission cleanup ran", "deleted", n)
		}
		return nil
	})
	if err != nil {
		w.logger.ErrorContext(ctx, "submission cleanup failed", "error", err)
	}
}
