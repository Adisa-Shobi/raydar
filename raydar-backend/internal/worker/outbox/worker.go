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

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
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
	proc          Processor[T]
	name          string // used in log lines, e.g. "billing webhook"
	interval      time.Duration
	batchSize     int
	lease         time.Duration
	logger        *slog.Logger
	listenPool    *pgxpool.Pool // optional; enables Postgres LISTEN/NOTIFY
	listenChannel string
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

// WithListenNotify enables Postgres LISTEN/NOTIFY for immediate wakeup on new
// inserts. The worker acquires a dedicated connection (via Hijack so it is
// removed from pool management) and listens on channel. The ticker remains as
// a fallback for rows that become due while the worker is idle.
func (w *Worker[T]) WithListenNotify(pool *pgxpool.Pool, channel string) *Worker[T] {
	w.listenPool = pool
	w.listenChannel = channel
	return w
}

// Run blocks until ctx is cancelled, draining the outbox each tick.
func (w *Worker[T]) Run(ctx context.Context) {
	w.logger.Info("starting "+w.name+" worker", "interval", w.interval, "batch_size", w.batchSize)

	ticker := time.NewTicker(w.interval)
	defer ticker.Stop()

	var wakeup <-chan struct{}
	if w.listenPool != nil {
		ch := make(chan struct{}, 1)
		go w.listenNotify(ctx, ch)
		wakeup = ch
	}

	w.drain(ctx) // process anything already queued before the first tick
	for {
		select {
		case <-ctx.Done():
			w.logger.Info("stopping " + w.name + " worker")
			return
		case <-wakeup:
			w.drain(ctx)
		case <-ticker.C:
			w.drain(ctx)
		}
	}
}

// listenNotify maintains a dedicated LISTEN connection and sends to wakeup
// whenever a notification arrives. Uses Hijack so the connection is not
// returned to the pool while subscribed — pool borrowing without hijacking
// would corrupt subsequent users of that connection.
func (w *Worker[T]) listenNotify(ctx context.Context, wakeup chan<- struct{}) {
	var attempt int
	for {
		if ctx.Err() != nil {
			return
		}
		if attempt > 0 {
			backoff := time.Duration(attempt) * time.Second
			if backoff > 30*time.Second {
				backoff = 30 * time.Second
			}
			w.logger.Warn("outbox: LISTEN goroutine reconnecting",
				"worker", w.name, "attempt", attempt, "delay", backoff)
			select {
			case <-ctx.Done():
				return
			case <-time.After(backoff):
			}
		}
		attempt++

		acquired, err := w.listenPool.Acquire(ctx)
		if err != nil {
			continue
		}
		conn := acquired.Hijack() // removes conn from pool — caller now owns lifetime
		if _, err := conn.Exec(ctx, "LISTEN "+pgx.Identifier{w.listenChannel}.Sanitize()); err != nil {
			_ = conn.Close(ctx)
			continue
		}
		attempt = 0 // reset on successful connect

		for {
			if _, err := conn.WaitForNotification(ctx); err != nil {
				_ = conn.Close(ctx)
				break
			}
			select {
			case wakeup <- struct{}{}:
			default: // already a pending wakeup; collapse
			}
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
