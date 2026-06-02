package featureflags

import (
	"context"
	"log/slog"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/shobi/raydar-backend/internal/core/config"
)

func configFor(clientKey, secret string) config.FeatureFlagsConfig {
	return config.FeatureFlagsConfig{
		APIHost:      "https://invalid.example.invalid",
		ClientKey:    clientKey,
		EnableSSE:    false,
		InitTimeout:  10 * time.Millisecond,
		UserIDSecret: secret,
	}
}

func TestNoopReturnsDefault(t *testing.T) {
	n := noop{}
	cases := []struct {
		name string
		flag Flag
		want bool
	}{
		{"default false", Flag{Key: "x", Default: false}, false},
		{"default true (kill-switch)", Flag{Key: "y", Default: true}, true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := n.IsEnabled(context.Background(), tc.flag, EvalContext{})
			if got != tc.want {
				t.Errorf("noop.IsEnabled(%v) = %v, want %v", tc.flag, got, tc.want)
			}
		})
	}
}

func TestParseOverride(t *testing.T) {
	cases := []struct {
		name string
		in   string
		want map[string]bool
	}{
		{"empty", "", nil},
		{"single true", "a=true", map[string]bool{"a": true}},
		{"single false", "a=false", map[string]bool{"a": false}},
		{"multiple", "a=true,b=false,c=on", map[string]bool{"a": true, "b": false, "c": true}},
		{"whitespace tolerated", " a = true , b = 0 ", map[string]bool{"a": true, "b": false}},
		{"unknown value drops", "a=maybe,b=true", map[string]bool{"b": true}},
		{"malformed pair drops", "a,b=true", map[string]bool{"b": true}},
		{"empty key drops", "=true,b=false", map[string]bool{"b": false}},
		{"whitespace-only key drops", "  =true,b=false", map[string]bool{"b": false}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := parseOverride(tc.in)
			if len(got) != len(tc.want) {
				t.Fatalf("parseOverride(%q) = %v, want %v", tc.in, got, tc.want)
			}
			for k, v := range tc.want {
				if got[k] != v {
					t.Errorf("parseOverride(%q)[%q] = %v, want %v", tc.in, k, got[k], v)
				}
			}
		})
	}
}

func TestOverrideWrapsInner(t *testing.T) {
	ff := withOverrides(noop{}, "enable_plus_paywall=true,other_flag=false")
	if !ff.IsEnabled(context.Background(), FlagPlusPaywall, EvalContext{}) {
		t.Error("override should force enable_plus_paywall=true")
	}
	if ff.IsEnabled(context.Background(), Flag{Key: "other_flag", Default: true}, EvalContext{}) {
		t.Error("override should force other_flag=false (despite default true)")
	}
	if ff.IsEnabled(context.Background(), Flag{Key: "unspecified", Default: false}, EvalContext{}) {
		t.Error("unspecified flag should fall through to noop default (false)")
	}
}

func TestOverrideEmptyReturnsInner(t *testing.T) {
	ff := withOverrides(noop{}, "")
	if _, ok := ff.(*override); ok {
		t.Error("empty override string should return inner impl directly")
	}
}

func TestErrorDedupe(t *testing.T) {
	d := &errorDedupe{}
	if !d.shouldLog("a", "kind") {
		t.Error("first call should log")
	}
	if d.shouldLog("a", "kind") {
		t.Error("second call within window should be suppressed")
	}
	if !d.shouldLog("a", "other") {
		t.Error("different errKind should log")
	}
	if !d.shouldLog("b", "kind") {
		t.Error("different flag should log")
	}
}

func TestErrorDedupeWindowExpiry(t *testing.T) {
	d := &errorDedupe{}
	d.shouldLog("a", "kind")
	d.last.Store("a|kind", time.Now().Add(-dedupeWindow-time.Second))
	if !d.shouldLog("a", "kind") {
		t.Error("call after window should log again")
	}
}

func TestErrorDedupeConcurrent(t *testing.T) {
	d := &errorDedupe{}
	var logged int
	var mu sync.Mutex
	var wg sync.WaitGroup
	for i := 0; i < 100; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if d.shouldLog("a", "kind") {
				mu.Lock()
				logged++
				mu.Unlock()
			}
		}()
	}
	wg.Wait()
	if logged != 1 {
		t.Errorf("concurrent shouldLog returned true %d times, want exactly 1", logged)
	}
}

func TestLogOnceNilSafe(t *testing.T) {
	// Should not panic with nil dedupe or nil logger.
	logOnce(nil, slog.Default(), FlagPlusPaywall, "k", "msg")
	logOnce(&errorDedupe{}, nil, FlagPlusPaywall, "k", "msg")
}

func TestHashUserIDStable(t *testing.T) {
	secret := "test-secret-32-bytes-of-something-here"
	uuid := "550e8400-e29b-41d4-a716-446655440000"
	h1 := HashUserID(uuid, secret)
	h2 := HashUserID(uuid, secret)
	if h1 != h2 {
		t.Errorf("HashUserID not stable: %q vs %q", h1, h2)
	}
	if h1 == "" {
		t.Error("HashUserID returned empty for valid input")
	}
	if h1 == uuid {
		t.Error("HashUserID returned raw uuid (no hashing)")
	}
	if !strings.ContainsAny(h1, "0123456789abcdef") {
		t.Error("HashUserID output should be hex")
	}
}

func TestHashUserIDDifferentSecrets(t *testing.T) {
	uuid := "550e8400-e29b-41d4-a716-446655440000"
	if HashUserID(uuid, "secret-a") == HashUserID(uuid, "secret-b") {
		t.Error("different secrets should produce different hashes")
	}
}

func TestHashUserIDEmpty(t *testing.T) {
	if HashUserID("", "secret") != "" {
		t.Error("empty uuid should return empty")
	}
	if HashUserID("uuid", "") != "" {
		t.Error("empty secret should return empty")
	}
}

func TestNewRejectsShortUserIDSecret(t *testing.T) {
	cases := []struct {
		name      string
		secret    string
		clientKey string
		wantErr   bool
	}{
		{"empty secret with empty client key (noop)", "", "", false},
		{"empty secret with client key set", "", "sdk-abc", true},
		{"short secret with client key set", "short", "sdk-abc", true},
		{"32-byte secret with client key set ok at config gate", strings.Repeat("a", 32), "sdk-abc", true},
	}
	logger := slog.Default()
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			cfg := configFor(tc.clientKey, tc.secret)
			_, err := New(context.Background(), cfg, logger)
			gotErr := err != nil
			if tc.name == "32-byte secret with client key set ok at config gate" {
				// 32-byte secret passes our gate; whatever error follows is
				// from the SDK trying to reach the bogus host, which is fine —
				// we only assert the gate doesn't reject a valid-length secret.
				if err != nil && !strings.Contains(err.Error(), "GROWTHBOOK_USER_ID_SECRET") {
					return
				}
				if err != nil && strings.Contains(err.Error(), "GROWTHBOOK_USER_ID_SECRET") {
					t.Errorf("32-byte secret should pass length gate, got: %v", err)
				}
				return
			}
			if gotErr != tc.wantErr {
				t.Errorf("New() err=%v, want err=%v", err, tc.wantErr)
			}
		})
	}
}

