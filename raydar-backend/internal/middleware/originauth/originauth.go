package originauth

import (
	"crypto/subtle"
	"log/slog"

	"github.com/gofiber/fiber/v2"
)

// Config defines the configuration for the Origin Authentication middleware.
type Config struct {
	// Secret is the high-entropy value expected in the X-Raydar-Origin-Token header.
	// Required.
	Secret string

	// SkipPaths are exact path matches that bypass this middleware (e.g. /health).
	SkipPaths []string

	// Logger is used to emit warnings (e.g. if the secret is missing).
	Logger *slog.Logger
}

// New returns a fiber.Handler that verifies the X-Raydar-Origin-Token header.
func New(cfg Config) fiber.Handler {
	if cfg.Secret == "" {
		if cfg.Logger != nil {
			cfg.Logger.Warn("CF_ORIGIN_TOKEN is not set. Origin is unprotected against WAF bypass!")
		}
		return func(c *fiber.Ctx) error {
			return c.Next()
		}
	}

	skipMap := make(map[string]bool)
	for _, p := range cfg.SkipPaths {
		skipMap[p] = true
	}

	return func(c *fiber.Ctx) error {
		if skipMap[c.Path()] {
			return c.Next()
		}

		if subtle.ConstantTimeCompare([]byte(c.Get("X-Raydar-Origin-Token")), []byte(cfg.Secret)) != 1 {
			return c.Status(fiber.StatusForbidden).JSON(fiber.Map{
				"error": "Forbidden",
			})
		}

		return c.Next()
	}
}
