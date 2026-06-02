package featureflags

import (
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"
	"testing"
)

// TestFlagRegistryDrift asserts every flag in docs/feature-flags.yaml has a
// matching Go constant in AllFlags and a matching Dart constant in
// raydar_mobile/lib/core/feature_flags/flag.dart. Run as part of standard
// go test ./internal/core/featureflags/...
func TestFlagRegistryDrift(t *testing.T) {
	repoRoot := findRepoRoot(t)

	yamlKeys := readYAMLKeys(t, filepath.Join(repoRoot, "docs", "feature-flags.yaml"))
	goKeys := goConstantKeys()

	for _, k := range yamlKeys {
		if !contains(goKeys, k) {
			t.Errorf("flag %q exists in docs/feature-flags.yaml but no matching Go constant in AllFlags (raydar-backend/internal/core/featureflags/flags.go)", k)
		}
	}
	for _, k := range goKeys {
		if !contains(yamlKeys, k) {
			t.Errorf("flag %q exists in Go AllFlags but no matching row in docs/feature-flags.yaml", k)
		}
	}

	dartPath := filepath.Join(repoRoot, "raydar_mobile", "lib", "core", "feature_flags", "flag.dart")
	if _, err := os.Stat(dartPath); err != nil {
		t.Skip("dart flag.dart not yet present; skipping cross-stack check")
	}
	dartKeys := readDartKeys(t, dartPath)
	for _, k := range yamlKeys {
		if !contains(dartKeys, k) {
			t.Errorf("flag %q exists in docs/feature-flags.yaml but no matching Dart constant in raydar_mobile/lib/core/feature_flags/flag.dart", k)
		}
	}
	for _, k := range dartKeys {
		if !contains(yamlKeys, k) {
			t.Errorf("flag %q exists in Dart Flag class but no matching row in docs/feature-flags.yaml", k)
		}
	}
}

func findRepoRoot(t *testing.T) string {
	t.Helper()
	_, file, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("runtime.Caller failed")
	}
	dir := filepath.Dir(file)
	for i := 0; i < 8; i++ {
		if _, err := os.Stat(filepath.Join(dir, "docs", "feature-flags.yaml")); err == nil {
			return dir
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			break
		}
		dir = parent
	}
	t.Fatal("could not locate repo root (no docs/feature-flags.yaml found walking up)")
	return ""
}

func readYAMLKeys(t *testing.T, path string) []string {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read %s: %v", path, err)
	}
	re := regexp.MustCompile(`(?m)^\s*-\s*key:\s*([A-Za-z0-9_]+)`)
	matches := re.FindAllStringSubmatch(string(data), -1)
	keys := make([]string, 0, len(matches))
	for _, m := range matches {
		keys = append(keys, m[1])
	}
	if len(keys) == 0 {
		t.Fatalf("no flag keys parsed from %s", path)
	}
	return keys
}

func readDartKeys(t *testing.T, path string) []string {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read %s: %v", path, err)
	}
	re := regexp.MustCompile(`Flag\s*\(\s*key:\s*'([A-Za-z0-9_]+)'`)
	matches := re.FindAllStringSubmatch(string(data), -1)
	keys := make([]string, 0, len(matches))
	for _, m := range matches {
		keys = append(keys, m[1])
	}
	return keys
}

func goConstantKeys() []string {
	out := make([]string, 0, len(AllFlags))
	for _, f := range AllFlags {
		out = append(out, f.Key)
	}
	return out
}

func contains(haystack []string, needle string) bool {
	for _, s := range haystack {
		if s == needle {
			return true
		}
	}
	return false
}

// Sanity check: flag keys follow snake_case convention.
func TestFlagKeysAreSnakeCase(t *testing.T) {
	for _, f := range AllFlags {
		if strings.ToLower(f.Key) != f.Key {
			t.Errorf("flag key %q is not lowercase", f.Key)
		}
		if strings.Contains(f.Key, "-") || strings.Contains(f.Key, " ") {
			t.Errorf("flag key %q should use snake_case (no dashes or spaces)", f.Key)
		}
	}
}
