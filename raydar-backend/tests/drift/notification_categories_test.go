// Package drift guards the notification category x channel matrix against drift
// across its sources of truth: docs/notification-categories.yaml, the Go
// constants (domain.AllNotificationCategories), the migration 000003 default
// JSON, and (once it lands) the mobile NotificationCategory enum. Mirrors the
// feature-flag drift test.
package drift

import (
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"sort"
	"testing"

	"github.com/shobi/raydar-backend/internal/domain"
)

func TestNotificationCategoryDrift(t *testing.T) {
	root := repoRoot(t)

	yamlKeys := readCategoryKeys(t, filepath.Join(root, "docs", "notification-categories.yaml"))
	goKeys := append([]string(nil), domain.AllNotificationCategories...)
	migrationKeys := readMigrationChannelKeys(t,
		filepath.Join(root, "internal", "core", "database", "migrations", "000003_create_core_tables.up.sql"))

	assertSameSet(t, "docs/notification-categories.yaml", yamlKeys, "Go domain.AllNotificationCategories", goKeys)

	// CategoryChannelDefaults categories have no migration JSON entry; ChannelsFor falls back to it instead.
	var goKeysWithMigrationDefault []string
	for _, k := range goKeys {
		if _, ok := domain.CategoryChannelDefaults[k]; !ok {
			goKeysWithMigrationDefault = append(goKeysWithMigrationDefault, k)
		}
	}
	assertSameSet(t, "Go domain.AllNotificationCategories (excluding CategoryChannelDefaults)", goKeysWithMigrationDefault, "migration 000003 default channels", migrationKeys)

	// Cross-stack check lands with PR2's Dart enum.
	dartPath := filepath.Join(root, "raydar_mobile", "lib", "core", "models", "user_settings.dart")
	if _, err := os.Stat(dartPath); err == nil {
		dartKeys := readDartCategoryKeys(dartPath)
		if len(dartKeys) > 0 {
			assertSameSet(t, "Go domain.AllNotificationCategories", goKeys, "Dart NotificationCategory", dartKeys)
		}
	}
}

func assertSameSet(t *testing.T, aName string, a []string, bName string, b []string) {
	t.Helper()
	am, bm := toSet(a), toSet(b)
	for k := range am {
		if !bm[k] {
			t.Errorf("category %q in %s but missing from %s", k, aName, bName)
		}
	}
	for k := range bm {
		if !am[k] {
			t.Errorf("category %q in %s but missing from %s", k, bName, aName)
		}
	}
}

func toSet(xs []string) map[string]bool {
	m := make(map[string]bool, len(xs))
	for _, x := range xs {
		m[x] = true
	}
	return m
}

func repoRoot(t *testing.T) string {
	t.Helper()
	_, file, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("runtime.Caller failed")
	}
	dir := filepath.Dir(file)
	for i := 0; i < 8; i++ {
		if _, err := os.Stat(filepath.Join(dir, "docs", "notification-categories.yaml")); err == nil {
			return dir
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			break
		}
		dir = parent
	}
	t.Fatal("could not locate repo root")
	return ""
}

func readCategoryKeys(t *testing.T, path string) []string {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read %s: %v", path, err)
	}
	re := regexp.MustCompile(`(?m)^\s*-\s*key:\s*([a-z0-9_]+)`)
	return extract(re, string(data))
}

// readMigrationChannelKeys pulls the category keys from the channels object in
// the notification_preferences default. The keys are the quoted object keys that
// precede a {push: ...} value.
func readMigrationChannelKeys(t *testing.T, path string) []string {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read %s: %v", path, err)
	}
	re := regexp.MustCompile(`"([a-z0-9_]+)":\s*\{"push"`)
	keys := extract(re, string(data))
	if len(keys) == 0 {
		t.Fatalf("no channel category keys parsed from %s", path)
	}
	return keys
}

func readDartCategoryKeys(path string) []string {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil
	}
	// Matches: NotificationCategory(key: 'large_transaction', ...) or a wireKey: '...'
	re := regexp.MustCompile(`(?:key|wireKey):\s*'([a-z0-9_]+)'`)
	return extract(re, string(data))
}

func extract(re *regexp.Regexp, s string) []string {
	matches := re.FindAllStringSubmatch(s, -1)
	out := make([]string, 0, len(matches))
	for _, m := range matches {
		out = append(out, m[1])
	}
	sort.Strings(out)
	return out
}
