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
	TypeScan = "onboarding:scan"
	// TypeSenderScan is scoped to specific sender IDs. Separate from TypeScan
	// so its active-job lock (keyed on userID+Type) doesn't collide with a
	// concurrently running full scan.
	TypeSenderScan = "sender:scan"
	// TypeSenderDiscovery samples a newly connected inbox for candidate
	// senders (see internal/worker/ingestion/discover.go).
	TypeSenderDiscovery = "onboarding:discover"
	QueueCritical       = "critical"
	QueueDefault        = "default"
	// QueueMLWorker isolates jobs that call the ml-worker sidecar (which
	// serializes inference behind a single lock in one process) so their
	// concurrency can be capped independently of other job types.
	QueueMLWorker = "ml-worker"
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
	if spec.JobID == "" {
		spec.JobID = fmt.Sprintf("%s:%s:%d", spec.Type, spec.UserID, time.Now().UnixNano())
	}

	// 1. Acquire active job pointer atomically using SETNX.
	// Passing 0 as TTL defaults to DefaultStatusTTL (24h) to ensure the pointer
	// outlives long-running tasks and protects idempotency.
	set, err := p.statusStore.SetActiveJobNX(ctx, spec.UserID, spec.Type, spec.JobID, 0)
	if err != nil {
		return "", fmt.Errorf("check active job pointer: %w", err)
	}
	if !set {
		// Active job pointer already exists. Fetch and return existing JobID for idempotency.
		winnerID, getErr := p.statusStore.GetActiveJob(ctx, spec.UserID, spec.Type)
		if getErr == nil && winnerID != "" {
			return winnerID, nil
		}
		// Wrap transient retrieval errors in ErrDuplicateTask to ensure the upstream HTTP
		// handler correctly translates this into a 409 Conflict rather than a 500 error.
		if getErr != nil {
			return "", fmt.Errorf("%w: duplicate task detected, but couldn't resolve active job: %v", asynq.ErrDuplicateTask, getErr)
		}
		return "", fmt.Errorf("%w: duplicate task detected, but active job pointer disappeared", asynq.ErrDuplicateTask)
	}

	// 2. Set Initial Job Status in Redis
	st := JobStatus{
		JobID:    spec.JobID,
		Type:     spec.Type,
		UserID:   spec.UserID,
		Status:   StatusQueued,
		Metadata: spec.Metadata,
	}
	if err := p.statusStore.Set(ctx, st); err != nil {
		_ = p.statusStore.DeleteActiveJob(ctx, spec.UserID, spec.Type)
		return "", fmt.Errorf("set initial job status: %w", err)
	}

	// 3. Serialize payload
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
		if errors.Is(err, asynq.ErrDuplicateTask) || errors.Is(err, asynq.ErrTaskIDConflict) {
			// Asynq unique lock exists, but the active pointer does not.
			// The original JobID cannot be cleanly recovered, so an error is returned.
			_ = p.statusStore.DeleteActiveJob(ctx, spec.UserID, spec.Type)
			_ = p.statusStore.Delete(ctx, spec.JobID)
			return "", asynq.ErrDuplicateTask
		}
		_ = p.statusStore.DeleteActiveJob(ctx, spec.UserID, spec.Type)
		_ = p.statusStore.Delete(ctx, spec.JobID)
		return "", fmt.Errorf("enqueue task: %w", err)
	}

	return spec.JobID, nil
}
