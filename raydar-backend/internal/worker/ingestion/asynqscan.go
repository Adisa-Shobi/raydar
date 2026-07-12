package ingestion

import (
	"context"
	"log/slog"
	"time"

	"github.com/shobi/raydar-backend/internal/worker/job"
)

// NewScanProcessor returns a job.ProcessFunc that handles the core inbox scan logic.
func NewScanProcessor(svc *Service, logger *slog.Logger) job.ProcessFunc {
	return func(ctx context.Context, st *job.JobStatus, progress func(progress int, metadata map[string]any)) error {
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
		count, err := svc.RunScan(ctx, st.UserID, afterEpoch, progress)

		if err != nil {
			return err
		}

		// Per-transaction alerts are suppressed during the scan (see
		// processMessages' dispatchAlerts=false in processWork); this single
		// completion notification is the payoff instead. RunScan's RLS tx has
		// already closed by the time it returns, so reopen a user-scoped one.
		if svc.txnSvc != nil {
			if rlsErr := svc.runAsUserIfPool(ctx, st.UserID, func(c context.Context) error {
				svc.txnSvc.NotifyScanComplete(c, st.UserID, st.JobID, count)
				svc.txnSvc.InvalidateCurrentMonthSpend(c, st.UserID)
				return nil
			}); rlsErr != nil {
				logger.WarnContext(ctx, "post-scan notification/cache invalidation failed", "job_id", st.JobID, "user_id", st.UserID, "error", rlsErr)
			}
		}

		// The wrapper will mark the job as completed (progress 100%).
		return nil
	}
}
