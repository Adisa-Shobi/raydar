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
func (s *ScanService) EnqueueScan(ctx context.Context, userID string, lookbackDays int) (string, error) {
	spec := job.JobSpec{
		Type:       job.TypeScan,
		UserID:     userID,
		Queue:      job.QueueCritical,
		MaxRetries: 3,
		Unique:     1 * time.Hour,
		Metadata: map[string]any{
			"user_id":       userID,
			"lookback_days": lookbackDays,
		},
	}

	return s.pipeline.Dispatch(ctx, spec)
}
