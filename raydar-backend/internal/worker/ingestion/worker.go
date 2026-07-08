package ingestion

import (
	"context"
	"log/slog"
	"time"
)

const dequeueTimeout = 5 * time.Second

// retryDelay backs off a requeue after a retryable failure. Dequeue clears
// the inflight dedup key before processing, so an immediate Enqueue would let
// the same job come straight back around the loop with no delay at all —
// hammering a still-struggling dependency and burning through
// maxTransientAttempts in milliseconds instead of over a meaningful window.
const retryDelay = 5 * time.Second

// Worker pulls jobs from the queue and processes them via the Service.
type Worker struct {
	queue   Queue
	service *Service
	logger  *slog.Logger
}

func NewWorker(queue Queue, service *Service, logger *slog.Logger) *Worker {
	return &Worker{queue: queue, service: service, logger: logger}
}

// Run starts the worker loop. It blocks until ctx is cancelled.
func (w *Worker) Run(ctx context.Context) {
	w.logger.InfoContext(ctx, "email ingestion worker started")

	for {
		select {
		case <-ctx.Done():
			w.logger.InfoContext(ctx, "email ingestion worker stopping")
			return
		default:
		}

		job, err := w.queue.Dequeue(ctx, dequeueTimeout)
		if err != nil {
			if ctx.Err() != nil {
				return
			}
			w.logger.ErrorContext(ctx, "failed to dequeue job", "error", err)
			continue
		}
		if job == nil {
			continue
		}

		if err := w.service.ProcessJob(ctx, *job, nil); err != nil {
			w.logger.ErrorContext(ctx, "job processing failed", "error", err)
			// Dequeue already removed this job from the queue. A transient
			// failure (e.g. ml-worker unavailable) needs to go back on the
			// queue, or the message is silently dropped until the next full
			// fallback sweep instead of being retried soon.
			if isRetryable(err) {
				go w.requeueAfterDelay(ctx, *job)
			}
		}
	}
}

// requeueAfterDelay waits retryDelay (or until ctx is cancelled) before
// putting job back on the queue, so retries don't spin tight against a
// dependency that's still down.
func (w *Worker) requeueAfterDelay(ctx context.Context, job Job) {
	select {
	case <-ctx.Done():
		// Worker is shutting down. Skip the delay to immediately save the job!
	case <-time.After(retryDelay):
	}

	// Detach from the cancelled context so the Enqueue doesn't abort instantly.
	enqueueCtx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	if err := w.queue.Enqueue(enqueueCtx, job); err != nil {
		w.logger.ErrorContext(ctx, "failed to requeue job for retry during shutdown", "error", err)
	}
}
