package ratelimit

import (
	"fmt"
	"log/slog"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
)

// LimiterSpec describes one rate-limit check within a combined limiter.
type LimiterSpec struct {
	Group      string
	Limit      int64
	Window     time.Duration
	KeyFunc    KeyFunc
	FailClosed bool
}

// Factory captures a Store and Logger so building limiters is a one-liner.
type Factory struct {
	store  Store
	logger *slog.Logger
}

// NewFactory creates a Factory backed by the given store and logger.
func NewFactory(store Store, logger *slog.Logger) *Factory {
	return &Factory{store: store, logger: logger}
}

// Build returns a single-key rate-limit middleware.
func (f *Factory) Build(group string, limit int64, window time.Duration, key KeyFunc, failClosed bool) fiber.Handler {
	return Middleware(Config{
		Group:      group,
		Limit:      limit,
		Window:     window,
		KeyFunc:    key,
		Store:      f.store,
		Logger:     f.logger,
		FailClosed: failClosed,
	})
}

// BuildCombined returns a middleware that evaluates all specs in a single Redis
// round-trip when the backing store implements MultiStore (i.e. RedisStore).
// Falls back to sequential Allow calls for MemoryStore used in tests.
// The middleware is fail-closed if any spec has FailClosed set.
func (f *Factory) BuildCombined(specs ...LimiterSpec) fiber.Handler {
	failClosed := false
	for _, s := range specs {
		if s.FailClosed {
			failClosed = true
			break
		}
	}

	return func(c *fiber.Ctx) error {
		member := uuid.New().String()

		multiSpecs := make([]MultiSpec, len(specs))
		for i, s := range specs {
			kf := s.KeyFunc
			if kf == nil {
				kf = IPKey()
			}
			multiSpecs[i] = MultiSpec{
				Key:    fmt.Sprintf("rl:%s:%s", s.Group, kf(c)),
				Limit:  s.Limit,
				Window: s.Window,
			}
		}

		var result Result
		var err error

		if ms, ok := f.store.(MultiStore); ok {
			result, err = ms.AllowMulti(c.Context(), multiSpecs, member)
		} else {
			// Sequential fallback for MemoryStore in tests.
			for _, spec := range multiSpecs {
				var r Result
				r, err = f.store.Allow(c.Context(), spec.Key, spec.Limit, spec.Window)
				if err != nil {
					break
				}
				result = r
				if !r.Allowed {
					break
				}
			}
		}

		if err != nil {
			f.logger.ErrorContext(c.Context(), "rate limiter store error", "error", err)
			if failClosed {
				return writeServiceUnavailable(c)
			}
			return c.Next()
		}

		if result.Limit > 0 {
			setRateLimitHeaders(c, result)
		}

		if !result.Allowed {
			return writeRateLimited(c, result)
		}

		return c.Next()
	}
}
