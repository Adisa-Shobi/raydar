package job

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/hibiken/asynq"
)

// Dispatcher is the interface for enqueuing generic background jobs.
// It decouples the service layer from the underlying queueing infrastructure (asynq).
type Dispatcher interface {
	Dispatch(ctx context.Context, spec JobSpec) (string, error)
}

// JobSpec represents the payload and configuration for a generic background task.
type JobSpec struct {
	Type       string         // The topic/type of the job (e.g. "onboarding:scan")
	UserID     string         // The ID of the user triggering the job
	JobID      string         // Optional: Deterministic ID for deduplication. If empty, a random one is generated.
	Queue      string         // Optional: Target queue (e.g. "critical", "default"). Defaults to "default".
	MaxRetries int            // Number of retries for transient failures. 0 means no retries.
	Unique     time.Duration  // Optional: Duration for asynq to deduplicate identical tasks
	Metadata   map[string]any // The actual business payload
}

const (
	TypeScan      = "onboarding:scan"
	QueueCritical = "critical"
	QueueDefault  = "default"
)

// Pipeline is the concrete implementation of the generic multiplexer for background tasks.
type Pipeline struct {
	client      *asynq.Client
	statusStore *StatusStore
}

func NewPipeline(client *asynq.Client, statusStore *StatusStore) *Pipeline {
	return &Pipeline{
		client:      client,
		statusStore: statusStore,
	}
}

// Dispatch enqueues the job into Asynq and tracks its lifecycle in the StatusStore.
func (p *Pipeline) Dispatch(ctx context.Context, spec JobSpec) (string, error) {
	// 1. Check if an active job already exists for this user and type
	activeJobID, err := p.statusStore.GetActiveJob(ctx, spec.UserID, spec.Type)
	if err != nil {
		return "", fmt.Errorf("failed to check active job pointer: %w", err)
	}
	if activeJobID != "" {
		existing, err := p.statusStore.Get(ctx, activeJobID)
		if err != nil {
			return "", fmt.Errorf("failed to check existing job status: %w", err)
		}
		if existing != nil && (existing.Status == StatusQueued || existing.Status == StatusRunning) {
			// Already queued/running, safely return existing JobID (Idempotent 202)
			return activeJobID, nil
		}
	}

	if spec.JobID == "" {
		spec.JobID = fmt.Sprintf("%s:%s:%d", spec.Type, spec.UserID, time.Now().UnixNano())
	}

	// 2. Set Initial Job Status in Redis (before enqueueing to prevent race conditions)
	st := JobStatus{
		JobID:    spec.JobID,
		Type:     spec.Type,
		UserID:   spec.UserID,
		Status:   StatusQueued,
		Metadata: spec.Metadata,
	}
	if err := p.statusStore.Set(ctx, st); err != nil {
		return "", fmt.Errorf("set initial job status: %w", err)
	}

	// 3. Set Active Job Pointer (atomically check for race conditions)
	set, err := p.statusStore.SetActiveJobNX(ctx, spec.UserID, spec.Type, spec.JobID, spec.Unique)
	if err != nil {
		_ = p.statusStore.Delete(ctx, spec.JobID)
		return "", fmt.Errorf("set active job pointer: %w", err)
	}
	if !set {
		// Someone else won the race and set their pointer first!
		_ = p.statusStore.Delete(ctx, spec.JobID)
		if winnerID, err := p.statusStore.GetActiveJob(ctx, spec.UserID, spec.Type); err == nil && winnerID != "" {
			return winnerID, nil
		}
		return "", fmt.Errorf("duplicate task race condition, but couldn't get winner")
	}

	// 4. Serialize payload
	payload, err := json.Marshal(spec.Metadata)
	if err != nil {
		_ = p.statusStore.DeleteActiveJob(ctx, spec.UserID, spec.Type)
		_ = p.statusStore.Delete(ctx, spec.JobID)
		return "", fmt.Errorf("marshal job metadata: %w", err)
	}

	// 5. Build Asynq task options
	opts := []asynq.Option{
		asynq.TaskID(spec.JobID),
		asynq.MaxRetry(spec.MaxRetries),
	}
	if spec.Queue != "" {
		opts = append(opts, asynq.Queue(spec.Queue))
	}
	if spec.Unique > 0 {
		opts = append(opts, asynq.Unique(spec.Unique))
	}

	// 6. Enqueue in Asynq
	task := asynq.NewTask(spec.Type, payload)
	_, err = p.client.EnqueueContext(ctx, task, opts...)
	if err != nil {
		if errors.Is(err, asynq.ErrDuplicateTask) {
			// Asynq unique lock exists, but our active pointer didn't!
			// We can't recover the original JobID cleanly, so we must return the error.
			_ = p.statusStore.DeleteActiveJob(ctx, spec.UserID, spec.Type)
			_ = p.statusStore.Delete(ctx, spec.JobID)
			return "", err
		}
		_ = p.statusStore.DeleteActiveJob(ctx, spec.UserID, spec.Type)
		_ = p.statusStore.Delete(ctx, spec.JobID)
		return "", fmt.Errorf("enqueue task: %w", err)
	}

	return spec.JobID, nil
}
