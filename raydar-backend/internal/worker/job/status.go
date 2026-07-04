package job

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"
)

type Status string

const (
	StatusQueued    Status = "queued"
	StatusRunning   Status = "running"
	StatusCompleted Status = "completed"
	StatusFailed    Status = "failed"
)

// JobStatus is the generic payload for tracking background jobs.
// It separates the envelope (Status, Progress, Error) from the business
// specific payload (Metadata).
type JobStatus struct {
	JobID     string         `json:"job_id"`
	Type      string         `json:"type"`
	UserID    string         `json:"user_id"`
	Status    Status         `json:"status"`
	Processed int            `json:"processed"`
	Error     string         `json:"error,omitempty"`
	Metadata  map[string]any `json:"metadata,omitempty"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
}

const DefaultStatusTTL = 24 * time.Hour

// StatusStore provides a generic way to save and retrieve background job statuses from Redis.
type StatusStore struct {
	rdb *redis.Client
	ttl time.Duration
}

func NewStatusStore(rdb *redis.Client) *StatusStore {
	return &StatusStore{
		rdb: rdb,
		ttl: DefaultStatusTTL,
	}
}

// WithTTL returns a new StatusStore with a custom TTL for stored statuses.
func (s *StatusStore) WithTTL(ttl time.Duration) *StatusStore {
	return &StatusStore{
		rdb: s.rdb,
		ttl: ttl,
	}
}

// Set saves or updates a job status in Redis.
func (s *StatusStore) Set(ctx context.Context, st JobStatus) error {
	st.UpdatedAt = time.Now()
	if st.CreatedAt.IsZero() {
		st.CreatedAt = st.UpdatedAt
	}

	data, err := json.Marshal(st)
	if err != nil {
		return fmt.Errorf("marshal job status: %w", err)
	}
	key := fmt.Sprintf("job:status:%s", st.JobID)
	return s.rdb.Set(ctx, key, data, s.ttl).Err()
}

// Get retrieves a job status from Redis. Returns nil, nil if not found.
func (s *StatusStore) Get(ctx context.Context, jobID string) (*JobStatus, error) {
	key := fmt.Sprintf("job:status:%s", jobID)
	data, err := s.rdb.Get(ctx, key).Bytes()
	if err != nil {
		if err == redis.Nil {
			return nil, nil
		}
		return nil, fmt.Errorf("get job status: %w", err)
	}
	var st JobStatus
	if err := json.Unmarshal(data, &st); err != nil {
		return nil, fmt.Errorf("unmarshal job status: %w", err)
	}
	return &st, nil
}

// Delete removes a job status from Redis.
func (s *StatusStore) Delete(ctx context.Context, jobID string) error {
	key := fmt.Sprintf("job:status:%s", jobID)
	return s.rdb.Del(ctx, key).Err()
}

// SetActiveJob sets a pointer to the currently active job ID for a specific user and type.
func (s *StatusStore) SetActiveJob(ctx context.Context, userID string, jobType string, jobID string, ttl time.Duration) error {
	key := fmt.Sprintf("job:active:%s:%s", userID, jobType)
	if ttl == 0 {
		ttl = s.ttl
	}
	return s.rdb.Set(ctx, key, jobID, ttl).Err()
}

// SetActiveJobNX sets a pointer to the currently active job ID only if it does not exist.
func (s *StatusStore) SetActiveJobNX(ctx context.Context, userID string, jobType string, jobID string, ttl time.Duration) (bool, error) {
	key := fmt.Sprintf("job:active:%s:%s", userID, jobType)
	if ttl == 0 {
		ttl = s.ttl
	}
	err := s.rdb.SetArgs(ctx, key, jobID, redis.SetArgs{
		Mode: "NX",
		TTL:  ttl,
	}).Err()
	if err == redis.Nil {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	return true, nil
}

// GetActiveJob retrieves the currently active job ID for a user and type, if any.
func (s *StatusStore) GetActiveJob(ctx context.Context, userID string, jobType string) (string, error) {
	key := fmt.Sprintf("job:active:%s:%s", userID, jobType)
	jobID, err := s.rdb.Get(ctx, key).Result()
	if err != nil {
		if err == redis.Nil {
			return "", nil
		}
		return "", fmt.Errorf("get active job: %w", err)
	}
	return jobID, nil
}

// DeleteActiveJob removes the active job pointer.
func (s *StatusStore) DeleteActiveJob(ctx context.Context, userID string, jobType string) error {
	key := fmt.Sprintf("job:active:%s:%s", userID, jobType)
	return s.rdb.Del(ctx, key).Err()
}

