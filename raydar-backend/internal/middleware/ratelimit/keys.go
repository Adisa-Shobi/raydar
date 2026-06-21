package ratelimit

import (
	"encoding/json"
	"strings"

	"github.com/gofiber/fiber/v2"
)

// IPKey keys the rate limit by the request IP address.
func IPKey() KeyFunc {
	return func(c *fiber.Ctx) string {
		return c.IP()
	}
}

// EmailBodyKey keys by the lowercase-trimmed email field in the JSON body.
// Falls back to the request IP when the body has no parseable email, so a
// blank or malformed body cannot bypass the bucket.
func EmailBodyKey() KeyFunc {
	return func(c *fiber.Ctx) string {
		var body struct {
			Email string `json:"email"`
		}
		if err := json.Unmarshal(c.Body(), &body); err == nil {
			if email := strings.ToLower(strings.TrimSpace(body.Email)); email != "" {
				return email
			}
		}
		return c.IP()
	}
}
