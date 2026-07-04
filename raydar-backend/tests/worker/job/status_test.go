package job_test

import (
	"context"
	"testing"

	"github.com/alicebob/miniredis/v2"
	"github.com/redis/go-redis/v9"
	"github.com/shobi/raydar-backend/internal/worker/job"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestStatusStore(t *testing.T) {
	mr := miniredis.RunT(t)
	client := redis.NewClient(&redis.Options{Addr: mr.Addr()})
	ctx := context.Background()

	store := job.NewStatusStore(client)

	t.Run("Get Nonexistent Job", func(t *testing.T) {
		st, err := store.Get(ctx, "missing_job")
		require.NoError(t, err)
		assert.Nil(t, st)
	})

	t.Run("Set and Get Job Status", func(t *testing.T) {
		jobID := "job-123"
		
		status := job.JobStatus{
			JobID:     jobID,
			Type:      "test_job",
			UserID:    "user-1",
			Status:    job.StatusQueued,
			Processed: 0,
			Metadata: map[string]any{
				"test_key": "test_val",
				"count":    float64(42), // JSON marshals numbers to float64
			},
		}

		err := store.Set(ctx, status)
		require.NoError(t, err)

		fetched, err := store.Get(ctx, jobID)
		require.NoError(t, err)
		require.NotNil(t, fetched)

		assert.Equal(t, jobID, fetched.JobID)
		assert.Equal(t, "test_job", fetched.Type)
		assert.Equal(t, "user-1", fetched.UserID)
		assert.Equal(t, job.StatusQueued, fetched.Status)
		assert.Equal(t, 0, fetched.Processed)
		assert.Equal(t, "test_val", fetched.Metadata["test_key"])
		assert.Equal(t, float64(42), fetched.Metadata["count"])
		assert.NotZero(t, fetched.CreatedAt)
		assert.NotZero(t, fetched.UpdatedAt)
		
		// Update status
		fetched.Status = job.StatusRunning
		fetched.Processed = 10
		
		err = store.Set(ctx, *fetched)
		require.NoError(t, err)
		
		updated, err := store.Get(ctx, jobID)
		require.NoError(t, err)
		assert.Equal(t, job.StatusRunning, updated.Status)
		assert.Equal(t, 10, updated.Processed)
		assert.True(t, updated.UpdatedAt.After(fetched.UpdatedAt) || updated.UpdatedAt.Equal(fetched.UpdatedAt))
	})

	t.Run("Active Job Pointer", func(t *testing.T) {
		userID := "user-1"
		jobType := "test_job"
		jobID := "job-456"

		// Should be empty initially
		fetched, err := store.GetActiveJob(ctx, userID, jobType)
		require.NoError(t, err)
		assert.Equal(t, "", fetched)

		// Set and fetch
		err = store.SetActiveJob(ctx, userID, jobType, jobID, 0)
		require.NoError(t, err)
		
		fetched, err = store.GetActiveJob(ctx, userID, jobType)
		require.NoError(t, err)
		assert.Equal(t, jobID, fetched)

		// Delete and fetch
		err = store.DeleteActiveJob(ctx, userID, jobType)
		require.NoError(t, err)

		fetched, err = store.GetActiveJob(ctx, userID, jobType)
		require.NoError(t, err)
		assert.Equal(t, "", fetched)

		// Test SetActiveJobNX
		set, err := store.SetActiveJobNX(ctx, userID, jobType, "job-nx-1", 0)
		require.NoError(t, err)
		assert.True(t, set)

		set, err = store.SetActiveJobNX(ctx, userID, jobType, "job-nx-2", 0)
		require.NoError(t, err)
		assert.False(t, set) // Should be false because it already exists

		fetched, err = store.GetActiveJob(ctx, userID, jobType)
		require.NoError(t, err)
		assert.Equal(t, "job-nx-1", fetched) // Should not have been overwritten
	})
}
