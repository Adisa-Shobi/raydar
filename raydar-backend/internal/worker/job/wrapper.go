package job

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"sync"
	"time"

	"github.com/hibiken/asynq"
)

// ProcessFunc is the business logic function wrapped by HandlerWrapper. The
// progress callback it receives is safe to call concurrently — process
// implementations that fan work out across goroutines (e.g. sender
// discovery) don't need their own locking around it.
type ProcessFunc func(ctx context.Context, st *JobStatus, progress func(progress int, metadata map[string]any)) error

// HandlerWrapper centralizes the boilerplate for generic background jobs,
// handling status fetching, progress throttling, and robust retry/error handling.
type HandlerWrapper struct {
	statusStore *StatusStore
	logger      *slog.Logger
	process     ProcessFunc
}

func NewHandlerWrapper(statusStore *StatusStore, logger *slog.Logger, process ProcessFunc) *HandlerWrapper {
	return &HandlerWrapper{
		statusStore: statusStore,
		logger:      logger,
		process:     process,
	}
}

func (h *HandlerWrapper) ProcessTask(ctx context.Context, task *asynq.Task) (err error) {
	jobID, _ := asynq.GetTaskID(ctx)

	st, err := h.statusStore.Get(ctx, jobID)
	if err != nil {
		// A transient Redis error means we should definitely retry the job!
		return fmt.Errorf("redis error retrieving job status for %s: %w", jobID, err)
	}
	if st == nil {
		// If the status envelope doesn't exist at all, retrying won't help.
		return fmt.Errorf("job status envelope missing for job_id %s: %w", jobID, asynq.SkipRetry)
	}

	// Runs on every exit path, including a panic in h.process, so the active-job
	// Redis pointer (pipeline.go SetActiveJobNX, 24h TTL) never outlives the task.
	defer func() {
		if r := recover(); r != nil {
			err = fmt.Errorf("panic in job %s: %v", jobID, r)
			h.logger.ErrorContext(ctx, "job panicked", "job_id", jobID, "panic", r)
		}
		if err == nil {
			return
		}

		retried, _ := asynq.GetRetryCount(ctx)
		maxRetry, _ := asynq.GetMaxRetry(ctx)

		// Mark the job as permanently failed if this is the final attempt OR if the error explicitly skips retries.
		if retried >= maxRetry || errors.Is(err, asynq.SkipRetry) {
			st.Status = StatusFailed
			st.Error = err.Error()
			if setErr := h.statusStore.Set(ctx, *st); setErr != nil {
				h.logger.ErrorContext(ctx, "failed to set status failed", "job_id", jobID, "error", setErr)
			}
			if delErr := h.statusStore.DeleteActiveJob(ctx, st.UserID, st.Type); delErr != nil {
				h.logger.ErrorContext(ctx, "failed to delete active job pointer", "job_id", jobID, "error", delErr)
			}
		} else {
			// Leave the job as running/queued so it can be retried cleanly.
			h.logger.WarnContext(ctx, "job failed transiently, will retry", "job_id", jobID, "retry", retried+1, "max_retry", maxRetry, "error", err)
		}
	}()

	st.Status = StatusRunning
	if err := h.statusStore.Set(ctx, *st); err != nil {
		h.logger.ErrorContext(ctx, "failed to update status to running", "job_id", jobID, "error", err)
	}

	lastUpdate := time.Now()
	updateInterval := 2 * time.Second
	var progressMu sync.Mutex

	progressFunc := func(n int, metadata map[string]any) {
		progressMu.Lock()
		defer progressMu.Unlock()

		if time.Since(lastUpdate) < updateInterval {
			return
		}
		lastUpdate = time.Now()
		st.Progress = n
		if st.Metadata == nil {
			st.Metadata = make(map[string]any)
		}
		for k, v := range metadata {
			st.Metadata[k] = v
		}
		if err := h.statusStore.Set(ctx, *st); err != nil {
			h.logger.ErrorContext(ctx, "failed to update progress", "job_id", jobID, "error", err)
		}
	}

	if err = h.process(ctx, st, progressFunc); err != nil {
		return err
	}

	st.Status = StatusCompleted
	st.Progress = 100
	if err := h.statusStore.Set(ctx, *st); err != nil {
		h.logger.ErrorContext(ctx, "failed to set status completed", "job_id", jobID, "error", err)
	}
	if delErr := h.statusStore.DeleteActiveJob(ctx, st.UserID, st.Type); delErr != nil {
		h.logger.ErrorContext(ctx, "failed to delete active job pointer", "job_id", jobID, "error", delErr)
	}

	return nil
}
