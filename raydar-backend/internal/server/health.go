package server

import (
	"context"
	"sync"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/jackc/pgx/v5/pgxpool"
	goredis "github.com/redis/go-redis/v9"
)

func healthHandler(pool *pgxpool.Pool, rdb *goredis.Client) fiber.Handler {
	return func(c *fiber.Ctx) error {
		// Render's health check times out at 5s; keep dependency pings well under that
		// so a stuck pool/connection reports "unhealthy" instead of hanging the whole check.
		// Pinged concurrently so one slow-but-healthy dependency can't starve the other's budget.
		ctx, cancel := context.WithTimeout(c.Context(), 2*time.Second)
		defer cancel()

		dbStatus := "healthy"
		redisStatus := "healthy"

		var wg sync.WaitGroup
		wg.Add(2)
		go func() {
			defer wg.Done()
			if err := pool.Ping(ctx); err != nil {
				dbStatus = "unhealthy"
			}
		}()
		go func() {
			defer wg.Done()
			if err := rdb.Ping(ctx).Err(); err != nil {
				redisStatus = "unhealthy"
			}
		}()
		wg.Wait()

		status := "ok"
		httpStatus := fiber.StatusOK
		if dbStatus == "unhealthy" || redisStatus == "unhealthy" {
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
