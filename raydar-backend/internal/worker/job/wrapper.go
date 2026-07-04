package job

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"github.com/hibiken/asynq"
)

// ProcessFunc is the business logic function wrapped by HandlerWrapper.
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

func (h *HandlerWrapper) ProcessTask(ctx context.Context, task *asynq.Task) error {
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

	st.Status = StatusRunning
	if err := h.statusStore.Set(ctx, *st); err != nil {
		h.logger.ErrorContext(ctx, "failed to update status to running", "job_id", jobID, "error", err)
	}

	lastUpdate := time.Now()
	updateInterval := 2 * time.Second

	progressFunc := func(n int, metadata map[string]any) {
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

	processErr := h.process(ctx, st, progressFunc)

	if processErr != nil {
		retried, _ := asynq.GetRetryCount(ctx)
		maxRetry, _ := asynq.GetMaxRetry(ctx)

		// Mark the job as permanently failed if this is the final attempt OR if the error explicitly skips retries.
		if retried >= maxRetry || errors.Is(processErr, asynq.SkipRetry) {
			st.Status = StatusFailed
			st.Error = processErr.Error()
			if err := h.statusStore.Set(ctx, *st); err != nil {
				h.logger.ErrorContext(ctx, "failed to set status failed", "job_id", jobID, "error", err)
			}
			_ = h.statusStore.DeleteActiveJob(ctx, st.UserID, st.Type)
		} else {
			// Leave the job as running/queued so it can be retried cleanly.
			h.logger.WarnContext(ctx, "job failed transiently, will retry", "job_id", jobID, "retry", retried+1, "max_retry", maxRetry, "error", processErr)
		}
		return processErr
	}

	st.Status = StatusCompleted
	st.Progress = 100
	if err := h.statusStore.Set(ctx, *st); err != nil {
		h.logger.ErrorContext(ctx, "failed to set status completed", "job_id", jobID, "error", err)
	}
	_ = h.statusStore.DeleteActiveJob(ctx, st.UserID, st.Type)

	return nil
}
