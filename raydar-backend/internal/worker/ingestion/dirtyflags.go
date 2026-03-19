package ingestion

import (
	"context"
	"fmt"
	"strings"

	goredis "github.com/redis/go-redis/v9"
)

const dirtyKeyPrefix = "raydar:ingestion:dirty:"

// DirtyFlagger marks and lists email accounts that have pending notifications.
type DirtyFlagger interface {
	MarkDirty(ctx context.Context, provider, email string) error
	ClearDirty(ctx context.Context, provider, email string) error
	ListDirty(ctx context.Context) ([]Job, error)
}

// RedisDirtyFlags implements DirtyFlagger using Redis SET/DEL/SCAN.
type RedisDirtyFlags struct {
	rdb *goredis.Client
}

func NewRedisDirtyFlags(rdb *goredis.Client) *RedisDirtyFlags {
	return &RedisDirtyFlags{rdb: rdb}
}

func dirtyKey(provider, email string) string {
	return dirtyKeyPrefix + provider + ":" + email
}

func (d *RedisDirtyFlags) MarkDirty(ctx context.Context, provider, email string) error {
	return d.rdb.Set(ctx, dirtyKey(provider, email), "1", 0).Err()
}

func (d *RedisDirtyFlags) ClearDirty(ctx context.Context, provider, email string) error {
	return d.rdb.Del(ctx, dirtyKey(provider, email)).Err()
}

func (d *RedisDirtyFlags) ListDirty(ctx context.Context) ([]Job, error) {
	var jobs []Job
	var cursor uint64
	for {
		keys, next, err := d.rdb.Scan(ctx, cursor, dirtyKeyPrefix+"*", 100).Result()
		if err != nil {
			return nil, fmt.Errorf("scanning dirty flags: %w", err)
		}
		for _, key := range keys {
			job, ok := parseDirtyKey(key)
			if ok {
				jobs = append(jobs, job)
			}
		}
		cursor = next
		if cursor == 0 {
			break
		}
	}
	return jobs, nil
}

// parseDirtyKey extracts provider and email from a key like
// "raydar:ingestion:dirty:{provider}:{email}".
func parseDirtyKey(key string) (Job, bool) {
	suffix := strings.TrimPrefix(key, dirtyKeyPrefix)
	if suffix == key {
		return Job{}, false
	}
	idx := strings.Index(suffix, ":")
	if idx <= 0 || idx >= len(suffix)-1 {
		return Job{}, false
	}
	return Job{
		ProviderName: suffix[:idx],
		EmailAddress: suffix[idx+1:],
	}, true
}
