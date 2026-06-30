package featureflags

import (
	"context"
	"strings"
)

type override struct {
	values map[string]bool
	inner  FeatureFlags
}

// parseOverride parses "key1=true,key2=false" into a map. Unknown values
// (anything other than true/false) silently drop.
func parseOverride(s string) map[string]bool {
	if s == "" {
		return nil
	}
	out := make(map[string]bool)
	for _, pair := range strings.Split(s, ",") {
		k, v, ok := strings.Cut(strings.TrimSpace(pair), "=")
		if !ok {
			continue
		}
		key := strings.TrimSpace(k)
		if key == "" {
			continue
		}
		switch strings.ToLower(strings.TrimSpace(v)) {
		case "true", "1", "on":
			out[key] = true
		case "false", "0", "off":
			out[key] = false
		}
	}
	if len(out) == 0 {
		return nil
	}
	return out
}

func withOverrides(inner FeatureFlags, overrideStr string) FeatureFlags {
	values := parseOverride(overrideStr)
	if values == nil {
		return inner
	}
	return &override{values: values, inner: inner}
}

func (o *override) IsEnabled(ctx context.Context, flag Flag, evalCtx EvalContext) bool {
	if v, ok := o.values[flag.Key]; ok {
		return v
	}
	return o.inner.IsEnabled(ctx, flag, evalCtx)
}

func (o *override) Close() error { return o.inner.Close() }
