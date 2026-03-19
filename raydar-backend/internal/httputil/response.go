package httputil

import "github.com/gofiber/fiber/v2"

type MessageResponse struct {
	Message string `json:"message"`
}

// NoCacheJSON writes a JSON response with Cache-Control: no-store to prevent
// browsers and proxies from caching authentication responses.
func NoCacheJSON(c *fiber.Ctx, status int, body any) error {
	c.Set("Cache-Control", "no-store")
	return c.Status(status).JSON(body)
}
