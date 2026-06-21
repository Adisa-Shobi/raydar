package ratelimit

import (
	"fmt"
	"log/slog"
	"math"
	"net/http"
	"time"

	"github.com/gofiber/fiber/v2"

	"github.com/shobi/raydar-backend/internal/httputil"
)

type KeyFunc func(c *fiber.Ctx) string

type Config struct {
	Group      string
	Limit      int64
	Window     time.Duration
	KeyFunc    KeyFunc
	Store      Store
	Logger     *slog.Logger
	FailClosed bool // return 503 on store error instead of failing open
}

func defaultKeyFunc(c *fiber.Ctx) string {
	return c.IP()
}

// setRateLimitHeaders writes X-RateLimit-Limit and X-RateLimit-Remaining.
func setRateLimitHeaders(c *fiber.Ctx, result Result) {
	c.Set("X-RateLimit-Limit", fmt.Sprintf("%d", result.Limit))
	c.Set("X-RateLimit-Remaining", fmt.Sprintf("%d", result.Remaining()))
}

// writeRateLimited sets Retry-After and writes a 429 RATE_LIMITED body.
func writeRateLimited(c *fiber.Ctx, result Result) error {
	retryAfter := int(math.Ceil(result.RetryAfter.Seconds()))
	if retryAfter < 1 {
		retryAfter = 1
	}
	c.Set("Retry-After", fmt.Sprintf("%d", retryAfter))
	return httputil.NoCacheJSON(c, http.StatusTooManyRequests, httputil.ErrorResponse{
		Error: httputil.ErrorBody{
			Code:    "RATE_LIMITED",
			Message: "rate limit exceeded",
		},
	})
}

// writeServiceUnavailable sets Retry-After and writes a 503 SERVICE_UNAVAILABLE body.
func writeServiceUnavailable(c *fiber.Ctx) error {
	c.Set("Retry-After", "60")
	return httputil.NoCacheJSON(c, http.StatusServiceUnavailable, httputil.ErrorResponse{
		Error: httputil.ErrorBody{
			Code:    "SERVICE_UNAVAILABLE",
			Message: "service temporarily unavailable",
		},
	})
}

// Middleware returns a Fiber handler that enforces sliding window rate limiting.
func Middleware(cfg Config) fiber.Handler {
	if cfg.KeyFunc == nil {
		cfg.KeyFunc = defaultKeyFunc
	}

	return func(c *fiber.Ctx) error {
		key := fmt.Sprintf("rl:%s:%s", cfg.Group, cfg.KeyFunc(c))

		result, err := cfg.Store.Allow(c.Context(), key, cfg.Limit, cfg.Window)
		if err != nil {
			cfg.Logger.ErrorContext(c.Context(), "rate limiter store error", "error", err, "key", key)
			if cfg.FailClosed {
				return writeServiceUnavailable(c)
			}
			return c.Next()
		}

		setRateLimitHeaders(c, result)

		if !result.Allowed {
			return writeRateLimited(c, result)
		}

		return c.Next()
	}
}
