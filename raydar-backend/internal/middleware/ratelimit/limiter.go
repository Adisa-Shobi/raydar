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
	Group   string
	Limit   int64
	Window  time.Duration
	KeyFunc KeyFunc
	Store   Store
	Logger  *slog.Logger
}

func defaultKeyFunc(c *fiber.Ctx) string {
	return c.IP()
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
			return c.Next() // fail open
		}

		c.Set("X-RateLimit-Limit", fmt.Sprintf("%d", result.Limit))
		c.Set("X-RateLimit-Remaining", fmt.Sprintf("%d", result.Remaining()))

		if !result.Allowed {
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

		return c.Next()
	}
}
