package server

import (
	"context"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/jackc/pgx/v5/pgxpool"
	goredis "github.com/redis/go-redis/v9"
)

func healthHandler(pool *pgxpool.Pool, rdb *goredis.Client) fiber.Handler {
	return func(c *fiber.Ctx) error {
		// Render's health check times out at 5s; keep dependency pings well under that
		// so a stuck pool/connection reports "unhealthy" instead of hanging the whole check.
		ctx, cancel := context.WithTimeout(c.Context(), 2*time.Second)
		defer cancel()

		status := "ok"
		httpStatus := fiber.StatusOK

		dbStatus := "healthy"
		if err := pool.Ping(ctx); err != nil {
			dbStatus = "unhealthy"
			status = "degraded"
			httpStatus = fiber.StatusServiceUnavailable
		}

		redisStatus := "healthy"
		if err := rdb.Ping(ctx).Err(); err != nil {
			redisStatus = "unhealthy"
			status = "degraded"
			httpStatus = fiber.StatusServiceUnavailable
		}

		return c.Status(httpStatus).JSON(fiber.Map{
			"status":   status,
			"database": dbStatus,
			"redis":    redisStatus,
		})
	}
}
