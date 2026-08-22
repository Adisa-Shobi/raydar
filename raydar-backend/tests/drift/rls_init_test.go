// TestRLSInitDrift guards against a new cmd/*/main.go that never calls
// rls.Init — rls.Do fails open (no RLS) rather than erroring when pool is nil.
package drift

import (
	"os"
	"path/filepath"
	"regexp"
	"testing"
)

var rlsInitCall = regexp.MustCompile(`\brls\.Init\(`)

func TestRLSInitDrift(t *testing.T) {
	root := repoRoot(t)
	cmdDir := filepath.Join(root, "cmd")

	entries, err := os.ReadDir(cmdDir)
	if err != nil {
		t.Fatalf("reading %s: %v", cmdDir, err)
	}
	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}
		mainPath := filepath.Join(cmdDir, entry.Name(), "main.go")
		body, err := os.ReadFile(mainPath)
		if err != nil {
			if os.IsNotExist(err) {
				continue
			}
			t.Fatalf("reading %s: %v", mainPath, err)
		}
		if !rlsInitCall.Match(body) {
			t.Errorf("%s: never calls rls.Init — every rls.Do call in this binary silently "+
				"skips RLS instead of erroring. Call rls.Init(pool, timeout) during startup.",
				filepath.Join("cmd", entry.Name(), "main.go"))
		}
	}
}
