package ingestion_test

import (
	"context"
	"testing"
	"time"

	"github.com/alicebob/miniredis/v2"
	goredis "github.com/redis/go-redis/v9"

	"github.com/shobi/raydar-backend/internal/worker/ingestion"
)

func newTestRedisQueue(t *testing.T) (*ingestion.RedisQueue, *miniredis.Miniredis) {
	t.Helper()
	mr := miniredis.RunT(t)
	rdb := goredis.NewClient(&goredis.Options{Addr: mr.Addr()})
	t.Cleanup(func() { _ = rdb.Close() })
	return ingestion.NewRedisQueue(rdb), mr
}

var testJob = ingestion.Job{ProviderName: "gmail", EmailAddress: "user@example.com"}
var otherJob = ingestion.Job{ProviderName: "gmail", EmailAddress: "other@example.com"}

func queueLen(t *testing.T, mr *miniredis.Miniredis) int {
	t.Helper()
	items, err := mr.List("raydar:email_ingestion:jobs")
	if err != nil {
		return 0
	}
	return len(items)
}

// TestRedisQueue_Enqueue_Deduplicates verifies that enqueueing the same job
// twice results in only one entry in the Redis list.
func TestRedisQueue_Enqueue_Deduplicates(t *testing.T) {
	q, mr := newTestRedisQueue(t)
	ctx := context.Background()

	if err := q.Enqueue(ctx, testJob); err != nil {
		t.Fatalf("first Enqueue: %v", err)
	}
	if err := q.Enqueue(ctx, testJob); err != nil {
		t.Fatalf("second Enqueue: %v", err)
	}

	if n := queueLen(t, mr); n != 1 {
		t.Errorf("expected 1 job in queue, got %d", n)
	}
}

// TestRedisQueue_Enqueue_DifferentJobs_BothQueued verifies that distinct
// accounts are each enqueued independently.
func TestRedisQueue_Enqueue_DifferentJobs_BothQueued(t *testing.T) {
	q, mr := newTestRedisQueue(t)
	ctx := context.Background()

	if err := q.Enqueue(ctx, testJob); err != nil {
		t.Fatalf("Enqueue testJob: %v", err)
	}
	if err := q.Enqueue(ctx, otherJob); err != nil {
		t.Fatalf("Enqueue otherJob: %v", err)
	}

	if n := queueLen(t, mr); n != 2 {
		t.Errorf("expected 2 jobs in queue, got %d", n)
	}
}

// TestRedisQueue_Dequeue_ClearsInflightKey verifies that after dequeue the
// inflight key is removed, allowing the same job to be re-enqueued.
func TestRedisQueue_Dequeue_ClearsInflightKey(t *testing.T) {
	q, _ := newTestRedisQueue(t)
	ctx := context.Background()

	if err := q.Enqueue(ctx, testJob); err != nil {
		t.Fatalf("Enqueue: %v", err)
	}

	job, err := q.Dequeue(ctx, time.Second)
	if err != nil {
		t.Fatalf("Dequeue: %v", err)
	}
	if job == nil {
		t.Fatal("expected a job, got nil")
	}

	// After dequeue the inflight key should be gone, so re-enqueue must succeed.
	if err := q.Enqueue(ctx, testJob); err != nil {
		t.Fatalf("re-Enqueue after dequeue: %v", err)
	}
}

// TestRedisQueue_Dequeue_ReturnsCorrectJob verifies the job round-trips cleanly.
func TestRedisQueue_Dequeue_ReturnsCorrectJob(t *testing.T) {
	q, _ := newTestRedisQueue(t)
	ctx := context.Background()

	if err := q.Enqueue(ctx, testJob); err != nil {
		t.Fatalf("Enqueue: %v", err)
	}

	got, err := q.Dequeue(ctx, time.Second)
	if err != nil {
		t.Fatalf("Dequeue: %v", err)
	}
	if got == nil {
		t.Fatal("expected job, got nil")
		return
	}
	if got.ProviderName != testJob.ProviderName || got.EmailAddress != testJob.EmailAddress {
		t.Errorf("job mismatch: got %+v, want %+v", got, testJob)
	}
}

// TestRedisQueue_Dequeue_EmptyQueue_ReturnsNil verifies timeout with no jobs
// returns nil without error.
func TestRedisQueue_Dequeue_EmptyQueue_ReturnsNil(t *testing.T) {
	q, _ := newTestRedisQueue(t)
	ctx := context.Background()

	job, err := q.Dequeue(ctx, 50*time.Millisecond)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if job != nil {
		t.Errorf("expected nil job on empty queue, got %+v", job)
	}
}

// TestRedisQueue_InflightTTL_Expires verifies that after the inflight key TTL
// expires, the same job can be re-enqueued (simulates crash recovery).
func TestRedisQueue_InflightTTL_Expires(t *testing.T) {
	q, mr := newTestRedisQueue(t)
	ctx := context.Background()

	if err := q.Enqueue(ctx, testJob); err != nil {
		t.Fatalf("Enqueue: %v", err)
	}

	// Simulate the inflight key expiring without a normal dequeue (e.g. crash).
	mr.FastForward(61 * time.Second)

	// Should now be possible to enqueue again.
	if err := q.Enqueue(ctx, testJob); err != nil {
		t.Fatalf("re-Enqueue after TTL expiry: %v", err)
	}
	if n := queueLen(t, mr); n != 2 {
		t.Errorf("expected 2 entries in list after TTL expiry re-enqueue, got %d", n)
	}
}
