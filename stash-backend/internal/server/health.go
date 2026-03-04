package server

import (
	"github.com/gofiber/fiber/v2"
	"github.com/jackc/pgx/v5/pgxpool"
	goredis "github.com/redis/go-redis/v9"
)

func healthHandler(pool *pgxpool.Pool, rdb *goredis.Client) fiber.Handler {
	return func(c *fiber.Ctx) error {
		status := "ok"
		httpStatus := fiber.StatusOK

		dbStatus := "healthy"
		if err := pool.Ping(c.Context()); err != nil {
			dbStatus = "unhealthy"
			status = "degraded"
			httpStatus = fiber.StatusServiceUnavailable
		}

		redisStatus := "healthy"
		if err := rdb.Ping(c.Context()).Err(); err != nil {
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
