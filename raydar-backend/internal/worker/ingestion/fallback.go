package ingestion

import (
	"context"
	"log/slog"
	"time"

	oauthRepo "github.com/shobi/raydar-backend/internal/repository/oauth"
)

// FallbackSweepWorker catches dropped Pub/Sub notifications by periodically
// processing all connected email accounts. Runs in all modes as a safety net.
type FallbackSweepWorker struct {
	oauthRepo oauthRepo.Repository
	service   *Service
	interval  time.Duration
	logger    *slog.Logger
}

func NewFallbackSweepWorker(
	oauthRepo oauthRepo.Repository,
	service *Service,
	interval time.Duration,
	logger *slog.Logger,
) *FallbackSweepWorker {
	return &FallbackSweepWorker{
		oauthRepo: oauthRepo,
		service:   service,
		interval:  interval,
		logger:    logger,
	}
}

func (w *FallbackSweepWorker) Run(ctx context.Context) {
	w.logger.InfoContext(ctx, "fallback sweep worker started", "interval", w.interval)
	ticker := time.NewTicker(w.interval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			w.logger.InfoContext(ctx, "fallback sweep worker stopping")
			return
		case <-ticker.C:
			w.sweep(ctx)
		}
	}
}

func (w *FallbackSweepWorker) sweep(ctx context.Context) {
	conns, err := w.oauthRepo.ListConnectedEmails(ctx)
	if err != nil {
		w.logger.ErrorContext(ctx, "fallback sweep: failed to list connected emails", "error", err)
		return
	}
	if len(conns) == 0 {
		return
	}

	w.logger.InfoContext(ctx, "fallback sweep processing", "count", len(conns))
	for _, conn := range conns {
		emailProvName := w.service.ResolveEmailProviderName(conn.Provider)
		if emailProvName == "" {
			continue
		}
		if err := w.service.ProcessJob(ctx, Job{
			ProviderName: emailProvName,
			EmailAddress: conn.Email,
		}, nil); err != nil {
			w.logger.ErrorContext(ctx, "fallback sweep: job failed",
				"provider", emailProvName, "email", conn.Email, "error", err)
		}
	}
}
