package ingestion

import (
	"context"
	"log/slog"
	"time"
)

// SweepWorker periodically drains dirty flags and processes them.
type SweepWorker struct {
	dirtyFlags DirtyFlagger
	service    *Service
	interval   time.Duration
	logger     *slog.Logger
}

func NewSweepWorker(dirtyFlags DirtyFlagger, service *Service, interval time.Duration, logger *slog.Logger) *SweepWorker {
	return &SweepWorker{
		dirtyFlags: dirtyFlags,
		service:    service,
		interval:   interval,
		logger:     logger,
	}
}

func (w *SweepWorker) Run(ctx context.Context) {
	w.logger.InfoContext(ctx, "sweep worker started", "interval", w.interval)
	ticker := time.NewTicker(w.interval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			w.logger.InfoContext(ctx, "sweep worker stopping")
			return
		case <-ticker.C:
			w.sweep(ctx)
		}
	}
}

func (w *SweepWorker) sweep(ctx context.Context) {
	jobs, err := w.dirtyFlags.ListDirty(ctx)
	if err != nil {
		w.logger.ErrorContext(ctx, "failed to list dirty flags", "error", err)
		return
	}
	if len(jobs) == 0 {
		return
	}

	w.logger.InfoContext(ctx, "sweep processing dirty flags", "count", len(jobs))
	for _, job := range jobs {
		if err := w.service.ProcessJob(ctx, job, nil); err != nil {
			w.logger.ErrorContext(ctx, "sweep: job failed, keeping dirty flag for retry",
				"provider", job.ProviderName, "email", job.EmailAddress, "error", err)
			continue
		}
		if err := w.dirtyFlags.ClearDirty(ctx, job.ProviderName, job.EmailAddress); err != nil {
			w.logger.ErrorContext(ctx, "failed to clear dirty flag",
				"provider", job.ProviderName, "email", job.EmailAddress, "error", err)
		}
	}
}
