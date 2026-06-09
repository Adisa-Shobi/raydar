// Package outbox provides a generic outbox-draining worker: on a ticker it
// claims due items and processes them, isolating panics so one poison item
// can't kill the loop. Failures are handed to Fail (which retries with backoff,
// then DLQs). Billing and notifications both run on it.
package outbox

import (
	"context"
	"fmt"
	"log/slog"
	"time"
)

// Processor is the per-domain logic a Worker drives. ClaimDue leases a batch of
// due rows; Process handles one; Fail records a processing failure (backoff/DLQ).
type Processor[T any] interface {
	ClaimDue(ctx context.Context, limit int, lease time.Duration) ([]T, error)
	Process(ctx context.Context, item T) error
	Fail(ctx context.Context, item T, cause error)
}

// logContexter lets an item contribute structured key/value fields (e.g. an
// event id) to the worker's log lines. Implementing it is optional.
type logContexter interface{ LogContext() []any }

// itemLogFields returns the item's LogContext when it implements logContexter,
// else nil — so panic/error logs carry domain identifiers without the generic
// worker knowing the item's shape.
func itemLogFields(item any) []any {
	if lc, ok := item.(logContexter); ok {
		return lc.LogContext()
	}
	return nil
}

// Worker polls a Processor's outbox and drains it each tick.
type Worker[T any] struct {
	proc      Processor[T]
	name      string // used in log lines, e.g. "billing webhook"
	interval  time.Duration
	batchSize int
	lease     time.Duration
	logger    *slog.Logger
}

// NewWorker builds a Worker with the same defaults the billing worker used: 15s
// interval, batch 20, and a lease of 5 intervals (min 1m) so a healthy worker
// keeps its claim while a crashed worker's rows are reclaimed within a few ticks.
func NewWorker[T any](name string, proc Processor[T], interval time.Duration, batchSize int, logger *slog.Logger) *Worker[T] {
	if interval <= 0 {
		interval = 15 * time.Second
	}
	if batchSize <= 0 {
		batchSize = 20
	}
	lease := 5 * interval
	if lease < time.Minute {
		lease = time.Minute
	}
	return &Worker[T]{proc: proc, name: name, interval: interval, batchSize: batchSize, lease: lease, logger: logger}
}

// Run blocks until ctx is cancelled, draining the outbox each tick.
func (w *Worker[T]) Run(ctx context.Context) {
	w.logger.Info("starting "+w.name+" worker", "interval", w.interval, "batch_size", w.batchSize)
	ticker := time.NewTicker(w.interval)
	defer ticker.Stop()

	w.drain(ctx) // process anything already queued before the first tick
	for {
		select {
		case <-ctx.Done():
			w.logger.Info("stopping " + w.name + " worker")
			return
		case <-ticker.C:
			w.drain(ctx)
		}
	}
}

func (w *Worker[T]) drain(ctx context.Context) {
	items, err := w.proc.ClaimDue(ctx, w.batchSize, w.lease)
	if err != nil {
		w.logger.ErrorContext(ctx, w.name+": claiming items failed", "error", err)
		return
	}
	for _, it := range items {
		w.process(ctx, it)
	}
}

// process handles one item, isolating panics so one poison row can't kill the
// worker. A panic is treated as a processing failure (retry, then DLQ).
func (w *Worker[T]) process(ctx context.Context, item T) {
	defer func() {
		if r := recover(); r != nil {
			w.logger.ErrorContext(ctx, w.name+": panic processing item",
				append([]any{"panic", r}, itemLogFields(item)...)...)
			w.proc.Fail(ctx, item, fmt.Errorf("panic processing item: %v", r))
		}
	}()
	if err := w.proc.Process(ctx, item); err != nil {
		w.proc.Fail(ctx, item, err)
	}
}
