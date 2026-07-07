package ingestion

import (
	"context"
	"log/slog"
	"time"
)

const dequeueTimeout = 5 * time.Second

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
				if reErr := w.queue.Enqueue(ctx, *job); reErr != nil {
					w.logger.ErrorContext(ctx, "failed to requeue job for retry", "error", reErr)
				}
			}
		}
	}
}
