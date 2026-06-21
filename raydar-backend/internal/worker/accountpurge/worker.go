// Package accountpurge hard-deletes users whose grace window has elapsed,
// revoking OAuth and social grants per user before the cascade delete fires.
package accountpurge

import (
	"context"
	"log/slog"
	"time"

	"github.com/shobi/raydar-backend/internal/service"
)

const interval = 4 * time.Hour

// Worker runs the account-purge loop on a fixed interval.
type Worker struct {
	svc    *service.AccountService
	logger *slog.Logger
}

func NewWorker(svc *service.AccountService, logger *slog.Logger) *Worker {
	return &Worker{svc: svc, logger: logger}
}

func (w *Worker) Run(ctx context.Context) {
	w.logger.InfoContext(ctx, "account purge worker started", "interval", interval)
	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			w.logger.InfoContext(ctx, "account purge worker stopping")
			return
		case <-ticker.C:
			w.tick(ctx)
		}
	}
}

func (w *Worker) tick(ctx context.Context) {
	defer func() {
		if r := recover(); r != nil {
			w.logger.ErrorContext(ctx, "account purge panic recovered", "panic", r)
		}
	}()
	purged, candidates, revokeFailures := w.svc.PurgeExpired(ctx)
	w.logger.InfoContext(ctx, "account purge ran",
		"purged", purged,
		"candidates", candidates,
		"revoke_failures", revokeFailures,
	)
}
