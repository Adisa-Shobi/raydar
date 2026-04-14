package ingestion

import (
	"context"
	"fmt"
	"strings"

	goredis "github.com/redis/go-redis/v9"
)

const dirtySetKey = "raydar:ingestion:dirty_accounts"

// DirtyFlagger marks and lists email accounts that have pending notifications.
type DirtyFlagger interface {
	MarkDirty(ctx context.Context, provider, email string) error
	ClearDirty(ctx context.Context, provider, email string) error
	ListDirty(ctx context.Context) ([]Job, error)
}

// RedisDirtyFlags implements DirtyFlagger using a Redis Set (SADD/SREM/SMEMBERS).
// This avoids a full keyspace SCAN and gives O(1) add/remove with a single-call list.
type RedisDirtyFlags struct {
	rdb *goredis.Client
}

func NewRedisDirtyFlags(rdb *goredis.Client) *RedisDirtyFlags {
	return &RedisDirtyFlags{rdb: rdb}
}

func dirtyMember(provider, email string) string {
	return provider + ":" + email
}

func (d *RedisDirtyFlags) MarkDirty(ctx context.Context, provider, email string) error {
	return d.rdb.SAdd(ctx, dirtySetKey, dirtyMember(provider, email)).Err()
}

func (d *RedisDirtyFlags) ClearDirty(ctx context.Context, provider, email string) error {
	return d.rdb.SRem(ctx, dirtySetKey, dirtyMember(provider, email)).Err()
}

func (d *RedisDirtyFlags) ListDirty(ctx context.Context) ([]Job, error) {
	members, err := d.rdb.SMembers(ctx, dirtySetKey).Result()
	if err != nil {
		return nil, fmt.Errorf("listing dirty accounts: %w", err)
	}
	jobs := make([]Job, 0, len(members))
	for _, m := range members {
		job, ok := parseDirtyMember(m)
		if ok {
			jobs = append(jobs, job)
		}
	}
	return jobs, nil
}

// parseDirtyMember extracts provider and email from a set member like "{provider}:{email}".
func parseDirtyMember(member string) (Job, bool) {
	idx := strings.Index(member, ":")
	if idx <= 0 || idx >= len(member)-1 {
		return Job{}, false
	}
	return Job{
		ProviderName: member[:idx],
		EmailAddress: member[idx+1:],
	}, true
}
