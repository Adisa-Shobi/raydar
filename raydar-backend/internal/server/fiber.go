package server

import (
	"time"

	"github.com/gofiber/fiber/v2"

	"github.com/shobi/raydar-backend/internal/httputil"
)

func newFiberApp(env string) *fiber.App {
	return fiber.New(fiber.Config{
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 10 * time.Second,
		IdleTimeout:  120 * time.Second,
		BodyLimit:    1 * 1024 * 1024, // 1 MB
		DisableStartupMessage: env == "production",
		ErrorHandler: func(c *fiber.Ctx, err error) error {
			code := fiber.StatusInternalServerError
			if e, ok := err.(*fiber.Error); ok {
				code = e.Code
			}
			return c.Status(code).JSON(httputil.ErrorResponse{
				Error: httputil.ErrorBody{
					Code:    "INTERNAL_ERROR",
					Message: err.Error(),
				},
			})
		},
	})
}
