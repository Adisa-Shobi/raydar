package ingestion

import (
	"context"
	"log/slog"
	"time"

	"github.com/shobi/raydar-backend/internal/worker/job"
)

// NewScanProcessor returns a job.ProcessFunc that handles the core inbox scan logic.
func NewScanProcessor(svc *Service, logger *slog.Logger) job.ProcessFunc {
	return func(ctx context.Context, st *job.JobStatus, progress func(int)) error {
		// The payload is passed implicitly through the JobStatus envelope,
		// but we can also extract it properly to strongly-type the variables.
		lookbackDays := 30 // default
		if days, ok := st.Metadata["lookback_days"].(float64); ok {
			lookbackDays = int(days)
		} else if days, ok := st.Metadata["lookback_days"].(int); ok {
			lookbackDays = days
		}

		logger.InfoContext(ctx, "processing scan task", "job_id", st.JobID, "user_id", st.UserID)

		afterEpoch := time.Now().Add(-time.Duration(lookbackDays) * 24 * time.Hour).Unix()
		total, err := svc.RunScan(ctx, st.UserID, afterEpoch, progress)

		if err != nil {
			return err
		}

		// Update final progress if needed before wrapper marks it as completed
		st.Processed = total
		return nil
	}
}
