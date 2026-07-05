package job_test

import (
	"context"
	"fmt"
	"io"
	"log/slog"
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

func TestHandlerWrapper_SkipRetryTerminalFailure(t *testing.T) {
	mr := miniredis.RunT(t)
	rdb := redis.NewClient(&redis.Options{Addr: mr.Addr()})
	statusStore := job.NewStatusStore(rdb)

	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	ctx := context.Background()

	// 1. Setup mock job status and active pointer
	spec := job.JobSpec{
		Type:   "test:job",
		UserID: "user_123",
		JobID:  "test_job_123",
	}

	st := job.JobStatus{
		JobID:  spec.JobID,
		Type:   spec.Type,
		UserID: spec.UserID,
		Status: job.StatusQueued,
	}
	require.NoError(t, statusStore.Set(ctx, st))
	_, err := statusStore.SetActiveJobNX(ctx, spec.UserID, spec.Type, spec.JobID, 0)
	require.NoError(t, err)

	// Verify pointer is set
	activeJobID, err := statusStore.GetActiveJob(ctx, spec.UserID, spec.Type)
	require.NoError(t, err)
	require.Equal(t, spec.JobID, activeJobID)

	var wg sync.WaitGroup
	wg.Add(1)

	// 2. Create the wrapper with a process func that intentionally returns asynq.SkipRetry
	processFunc := func(ctx context.Context, st *job.JobStatus, progress func(int, map[string]any)) error {
		defer wg.Done()
		return fmt.Errorf("fatal non-retriable error: %w", asynq.SkipRetry)
	}
	wrapper := job.NewHandlerWrapper(statusStore, logger, processFunc)

	// 3. Run inline Asynq Server
	redisOpt, err := asynq.ParseRedisURI("redis://" + mr.Addr())
	require.NoError(t, err)

	srv := asynq.NewServer(redisOpt, asynq.Config{Concurrency: 1})
	mux := asynq.NewServeMux()
	mux.HandleFunc(spec.Type, wrapper.ProcessTask)
	require.NoError(t, srv.Start(mux))
	defer srv.Stop()

	// 4. Enqueue task using Asynq Client
	client := asynq.NewClient(redisOpt)
	defer func() { _ = client.Close() }()
	_, err = client.Enqueue(asynq.NewTask(spec.Type, nil), asynq.TaskID(spec.JobID))
	require.NoError(t, err)

	// Wait for processFunc to execute, then poll until the wrapper's deferred
	// cleanup (which runs after processFunc returns) has landed in Redis.
	wg.Wait()
	require.Eventually(t, func() bool {
		activeJobID, err := statusStore.GetActiveJob(ctx, spec.UserID, spec.Type)
		return err == nil && activeJobID == ""
	}, time.Second, 10*time.Millisecond, "active job pointer was never cleared")

	// 5. Verify the job status is set to failed
	updatedSt, err := statusStore.Get(ctx, spec.JobID)
	require.NoError(t, err)
	assert.Equal(t, job.StatusFailed, updatedSt.Status)

	// 6. Verify the active job pointer is completely deleted
	activeJobID, err = statusStore.GetActiveJob(ctx, spec.UserID, spec.Type)
	require.NoError(t, err)
	assert.Empty(t, activeJobID, "Active job pointer should be deleted after a terminal failure")
}

// A panic in the process func must not leak the active-job pointer: it used
// to skip the wrapper's cleanup entirely, leaving the pointer stuck for its
// full TTL even though the job was long dead.
func TestHandlerWrapper_PanicClearsActiveJob(t *testing.T) {
	mr := miniredis.RunT(t)
	rdb := redis.NewClient(&redis.Options{Addr: mr.Addr()})
	statusStore := job.NewStatusStore(rdb)

	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	ctx := context.Background()

	spec := job.JobSpec{
		Type:   "test:panic-job",
		UserID: "user_456",
		JobID:  "test_job_456",
	}

	st := job.JobStatus{
		JobID:  spec.JobID,
		Type:   spec.Type,
		UserID: spec.UserID,
		Status: job.StatusQueued,
	}
	require.NoError(t, statusStore.Set(ctx, st))
	_, err := statusStore.SetActiveJobNX(ctx, spec.UserID, spec.Type, spec.JobID, 0)
	require.NoError(t, err)

	var wg sync.WaitGroup
	wg.Add(1)

	processFunc := func(ctx context.Context, st *job.JobStatus, progress func(int, map[string]any)) error {
		defer wg.Done()
		panic("boom: nil pointer somewhere in the scan pipeline")
	}
	wrapper := job.NewHandlerWrapper(statusStore, logger, processFunc)

	redisOpt, err := asynq.ParseRedisURI("redis://" + mr.Addr())
	require.NoError(t, err)

	srv := asynq.NewServer(redisOpt, asynq.Config{Concurrency: 1})
	mux := asynq.NewServeMux()
	mux.HandleFunc(spec.Type, wrapper.ProcessTask)
	require.NoError(t, srv.Start(mux))
	defer srv.Stop()

	client := asynq.NewClient(redisOpt)
	defer func() { _ = client.Close() }()
	_, err = client.Enqueue(asynq.NewTask(spec.Type, nil), asynq.TaskID(spec.JobID), asynq.MaxRetry(0))
	require.NoError(t, err)

	wg.Wait()
	require.Eventually(t, func() bool {
		activeJobID, err := statusStore.GetActiveJob(ctx, spec.UserID, spec.Type)
		return err == nil && activeJobID == ""
	}, time.Second, 10*time.Millisecond, "active job pointer was never cleared")

	updatedSt, err := statusStore.Get(ctx, spec.JobID)
	require.NoError(t, err)
	assert.Equal(t, job.StatusFailed, updatedSt.Status)

	activeJobID, err := statusStore.GetActiveJob(ctx, spec.UserID, spec.Type)
	require.NoError(t, err)
	assert.Empty(t, activeJobID, "Active job pointer should be deleted even when the process func panics")
}
