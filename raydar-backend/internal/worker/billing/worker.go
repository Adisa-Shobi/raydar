// Package billing drains the billing_webhook_events outbox: it claims due rows
// on a ticker and processes them by re-syncing from RevenueCat. Failures retry
// with backoff; past the cap they land in the DLQ.
package billing

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"github.com/shobi/raydar-backend/internal/repository/billingwebhookevent"
	"github.com/shobi/raydar-backend/internal/service"
)

// Worker polls the outbox and processes claimed events.
type Worker struct {
	svc       *service.BillingService
	interval  time.Duration
	batchSize int
	lease     time.Duration
	logger    *slog.Logger
}

func NewWorker(svc *service.BillingService, interval time.Duration, batchSize int, logger *slog.Logger) *Worker {
	if interval <= 0 {
		interval = 15 * time.Second
	}
	if batchSize <= 0 {
		batchSize = 20
	}
	// Lease exceeds one processing pass so a healthy worker keeps its claim,
	// while a crashed worker's rows are reclaimed within a few ticks.
	lease := 5 * interval
	if lease < time.Minute {
		lease = time.Minute
	}
	return &Worker{svc: svc, interval: interval, batchSize: batchSize, lease: lease, logger: logger}
}

// Run blocks until ctx is cancelled, draining the outbox each tick.
func (w *Worker) Run(ctx context.Context) {
	w.logger.Info("starting billing webhook worker", "interval", w.interval, "batch_size", w.batchSize)
	ticker := time.NewTicker(w.interval)
	defer ticker.Stop()

	w.drain(ctx) // process anything already queued before the first tick
	for {
		select {
		case <-ctx.Done():
			w.logger.Info("stopping billing webhook worker")
			return
		case <-ticker.C:
			w.drain(ctx)
		}
	}
}

func (w *Worker) drain(ctx context.Context) {
	events, err := w.svc.ClaimDueEvents(ctx, w.batchSize, w.lease)
	if err != nil {
		w.logger.ErrorContext(ctx, "billing: claiming events failed", "error", err)
		return
	}
	for _, e := range events {
		w.process(ctx, e)
	}
}

// process handles one event, isolating panics so one poison row can't kill the
// worker. A panic is treated as a processing failure (retry, then DLQ).
func (w *Worker) process(ctx context.Context, e billingwebhookevent.Event) {
	defer func() {
		if r := recover(); r != nil {
			w.logger.ErrorContext(ctx, "billing: panic processing event",
				"rc_event_id", e.RCEventID, "event_type", e.EventType, "panic", r)
			w.svc.FailEvent(ctx, e, fmt.Errorf("panic processing event: %v", r))
		}
	}()
	if err := w.svc.ProcessEvent(ctx, e); err != nil {
		w.svc.FailEvent(ctx, e, err)
	}
}
