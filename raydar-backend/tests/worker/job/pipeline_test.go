package job_test

import (
	"context"
	"sync"
	"testing"
	"time"

	"github.com/alicebob/miniredis/v2"
	"github.com/hibiken/asynq"
	"github.com/redis/go-redis/v9"
	"github.com/shobi/raydar-backend/internal/worker/job"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestPipeline_DispatchRaceCondition(t *testing.T) {
	mr := miniredis.RunT(t)

	redisOpt, err := asynq.ParseRedisURI("redis://" + mr.Addr())
	require.NoError(t, err)

	asynqClient := asynq.NewClient(redisOpt)
	defer func() { _ = asynqClient.Close() }()

	rdb := redis.NewClient(&redis.Options{Addr: mr.Addr()})
	statusStore := job.NewStatusStore(rdb)
	pipeline := job.NewPipeline(asynqClient, statusStore)

	ctx := context.Background()

	t.Run("Concurrent Dispatch SetNX Race", func(t *testing.T) {
		const numConcurrent = 20
		results := make(chan string, numConcurrent)
		errors := make(chan error, numConcurrent)
		
		var wg sync.WaitGroup
		wg.Add(numConcurrent)

		// Fire 20 goroutines at the exact same time
		for i := 0; i < numConcurrent; i++ {
			go func() {
				defer wg.Done()
				jobID, err := pipeline.Dispatch(ctx, job.JobSpec{
					Type:       "race_test",
					UserID:     "user-race",
					Queue:      job.QueueDefault,
					MaxRetries: 3,
					Unique:     1 * time.Hour,
					Metadata:   map[string]any{"hello": "world"},
				})
				if err != nil {
					errors <- err
				} else {
					results <- jobID
				}
			}()
		}

		wg.Wait()
		close(results)
		close(errors)

		// Ensure no errors occurred
		for err := range errors {
			t.Errorf("Unexpected error during concurrent dispatch: %v", err)
		}

		// Ensure all returned JobIDs are exactly the SAME (the winner's JobID)
		var winnerID string
		for jobID := range results {
			if winnerID == "" {
				winnerID = jobID
			}
			assert.Equal(t, winnerID, jobID, "All concurrent dispatches should return the exact same JobID")
		}

		// Verify the pointer actually points to the winner
		activeID, err := statusStore.GetActiveJob(ctx, "user-race", "race_test")
		require.NoError(t, err)
		assert.Equal(t, winnerID, activeID)

		// Verify the status envelope was only kept for the winner
		winnerStatus, err := statusStore.Get(ctx, winnerID)
		require.NoError(t, err)
		require.NotNil(t, winnerStatus)
		assert.Equal(t, job.StatusQueued, winnerStatus.Status)
	})
}
