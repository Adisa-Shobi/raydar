package service

import (
	"context"
	"time"

	"github.com/shobi/raydar-backend/internal/worker/job"
)

// ScanService orchestrates inbox scanning and provides a decoupled interface
// for enqueuing scans through the generic job pipeline.
type ScanService struct {
	pipeline job.Dispatcher
}

// NewScanService creates a new ScanService.
func NewScanService(pipeline job.Dispatcher) *ScanService {
	return &ScanService{
		pipeline: pipeline,
	}
}

// EnqueueScan triggers an asynchronous scan of a user's inbox for transactions.
// When senderIDs is non-empty the scan is scoped to just those senders (e.g.
// a bank just added) instead of re-scanning every active sender, and uses its
// own job type so it doesn't collide with a full scan's active-job lock.
func (s *ScanService) EnqueueScan(ctx context.Context, userID string, lookbackDays int, senderIDs []string) (string, error) {
	jobType := job.TypeScan
	metadata := map[string]any{
		"user_id":       userID,
		"lookback_days": lookbackDays,
	}
	if len(senderIDs) > 0 {
		jobType = job.TypeSenderScan
		metadata["sender_ids"] = senderIDs
	}

	spec := job.JobSpec{
		Type:       jobType,
		UserID:     userID,
		Queue:      job.QueueMLWorker,
		MaxRetries: 3,
		Unique:     1 * time.Hour,
		Metadata:   metadata,
	}

	return s.pipeline.Dispatch(ctx, spec)
}
