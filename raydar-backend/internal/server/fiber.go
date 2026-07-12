package server

import (
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"

	"github.com/shobi/raydar-backend/internal/httputil"
)

func newFiberApp(env, allowedOrigins string) *fiber.App {
	app := fiber.New(fiber.Config{
		ReadTimeout:           10 * time.Second,
		WriteTimeout:          10 * time.Second,
		IdleTimeout:           120 * time.Second,
		BodyLimit:             1 * 1024 * 1024, // 1 MB
		DisableStartupMessage: env == "production",

		EnableTrustedProxyCheck: true,
		TrustedProxies:          []string{"10.0.0.0/8", "127.0.0.1"},
		ProxyHeader:             "CF-Connecting-IP",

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
	app.Use(cors.New(cors.Config{
		AllowOrigins: allowedOrigins,
		AllowMethods: "GET,POST,HEAD,PUT,PATCH,DELETE,OPTIONS",
		MaxAge:       7200,
	}))
	return app
}
