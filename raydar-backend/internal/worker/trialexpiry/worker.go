// Package trialexpiry sweeps lapsed app-managed Plus trials to 'expired_trial' on
// a ticker (#201). The sweep is a single set-based UPDATE; access is already gated
// by PlusEntitlement.IsActive at read time, so a late sweep can never over-grant —
// this only keeps the durable status label accurate, including for dormant users.
package trialexpiry

import (
	"context"
	"log/slog"
	"time"

	"github.com/shobi/raydar-backend/internal/service"
)

// Worker downgrades expired trials on an interval.
type Worker struct {
	svc      *service.BillingService
	interval time.Duration
	logger   *slog.Logger
}

func NewWorker(svc *service.BillingService, interval time.Duration, logger *slog.Logger) *Worker {
	if interval <= 0 {
		interval = 24 * time.Hour
	}
	return &Worker{svc: svc, interval: interval, logger: logger}
}

// Run blocks until ctx is cancelled, sweeping once on boot then each interval.
func (w *Worker) Run(ctx context.Context) {
	w.logger.Info("starting trial expiry worker", "interval", w.interval)
	ticker := time.NewTicker(w.interval)
	defer ticker.Stop()

	w.tick(ctx) // sweep any already-lapsed trials before the first tick
	for {
		select {
		case <-ctx.Done():
			w.logger.Info("stopping trial expiry worker")
			return
		case <-ticker.C:
			w.tick(ctx)
		}
	}
}

// tick runs one sweep, isolating panics so a transient failure can't kill the
// worker. The sweep is idempotent (status='active' predicate), so retrying next
// tick — or running on multiple replicas — is safe.
func (w *Worker) tick(ctx context.Context) {
	defer func() {
		if r := recover(); r != nil {
			w.logger.ErrorContext(ctx, "trial expiry: panic in sweep", "panic", r)
		}
	}()
	n, err := w.svc.ExpireTrials(ctx)
	if err != nil {
		w.logger.ErrorContext(ctx, "trial expiry: sweep failed", "error", err)
		return
	}
	if n > 0 {
		w.logger.InfoContext(ctx, "trial expiry: swept lapsed trials", "expired", n)
	}
}
