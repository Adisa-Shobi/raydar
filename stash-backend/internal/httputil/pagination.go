package httputil

import (
	"encoding/base64"

	"github.com/gofiber/fiber/v2"
)

const (
	DefaultPageLimit = 50
	MaxPageLimit     = 200
)

// Pagination is the standard cursor-based pagination envelope.
type Pagination struct {
	Cursor  string `json:"cursor"`
	HasMore bool   `json:"has_more"`
	Limit   int    `json:"limit"`
}

// PaginationParams holds the parsed pagination query parameters.
type PaginationParams struct {
	Cursor string
	Limit  int
}

// ParsePagination extracts cursor and limit from query parameters.
func ParsePagination(c *fiber.Ctx) PaginationParams {
	limit := c.QueryInt("limit", DefaultPageLimit)
	if limit <= 0 {
		limit = DefaultPageLimit
	}
	if limit > MaxPageLimit {
		limit = MaxPageLimit
	}
	return PaginationParams{
		Cursor: c.Query("cursor"),
		Limit:  limit,
	}
}

// EncodeCursor base64-encodes an opaque cursor value.
func EncodeCursor(raw string) string {
	return base64.URLEncoding.EncodeToString([]byte(raw))
}

// DecodeCursor base64-decodes a cursor value. Returns "" on invalid input.
func DecodeCursor(encoded string) string {
	b, err := base64.URLEncoding.DecodeString(encoded)
	if err != nil {
		return ""
	}
	return string(b)
}
