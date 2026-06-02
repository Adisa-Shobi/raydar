package featureflags

import "context"

type noop struct{}

func (noop) IsEnabled(_ context.Context, flag Flag, _ EvalContext) bool {
	return flag.Default
}

func (noop) Close() error { return nil }
