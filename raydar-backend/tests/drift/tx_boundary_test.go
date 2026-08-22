// TestTxBoundaryDrift guards against the nested-checkout deadlock class this
// codebase already hit once: code opening a transaction straight off the
// pool (pool.BeginTx / pool.Acquire) instead of joining an existing
// ctx-carried tx via database.From(ctx, r.db).Begin(ctx) or an rls helper.
package drift

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// txBoundaryAllowedFiles lists files permitted to call pool-level
// BeginTx/Acquire or rls.RunInTx directly. Each is audited: they either *are*
// the reentrant wrapper (rls.go) or open a dedicated, self-contained
// connection with no ambient request tx to nest under.
var txBoundaryAllowedFiles = map[string]bool{
	"middleware/rls/rls.go":   true, // the reentrant wrapper itself
	"worker/outbox/worker.go": true, // dedicated LISTEN/NOTIFY connection, not a request-scoped acquire
	// auth surface, unauthenticated entry points: no principal/ambient tx exists yet.
	"provider/auth/custom/token/pg_refresh_store.go": true,
	"provider/auth/custom/otp/store.go":              true,
	"provider/auth/custom/social/identity_store.go":  true,
}

// [Pp]ool\.Acquire\( scopes the acquire match to pool-like receivers (pool,
// listenPool, ...) so it doesn't also match unrelated .Acquire( calls on
// other types (e.g. golang.org/x/sync/semaphore's sem.Acquire) — a receiver
// that doesn't end in "pool"/"Pool" was never a DB connection checkout.
var txBoundaryCall = regexp.MustCompile(`\.BeginTx\(|[Pp]ool\.Acquire\(|\brls\.RunInTx\(`)

func TestTxBoundaryDrift(t *testing.T) {
	root := repoRoot(t)
	internalDir := filepath.Join(root, "internal")

	err := filepath.Walk(internalDir, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		if info.IsDir() || filepath.Ext(path) != ".go" || strings.HasSuffix(path, "_test.go") {
			return nil
		}
		rel, err := filepath.Rel(internalDir, path)
		if err != nil {
			return err
		}
		if txBoundaryAllowedFiles[rel] {
			return nil
		}
		body, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		for _, loc := range txBoundaryCall.FindAllIndex(body, -1) {
			line := 1
			for _, b := range body[:loc[0]] {
				if b == '\n' {
					line++
				}
			}
			t.Errorf("%s:%d: opens a transaction/connection straight off the pool instead of going through "+
				"database.From(ctx, r.db).Begin(ctx) or an rls.Do/RunAsUserIfPool helper. This is the nested-"+
				"checkout pattern that deadlocked the pool under concurrent requests. If this really is a "+
				"self-contained connection with no ambient request tx, add it to txBoundaryAllowedFiles.",
				filepath.Join("internal", rel), line)
		}
		return nil
	})
	if err != nil {
		t.Fatalf("walking %s: %v", internalDir, err)
	}
}
