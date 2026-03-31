package httputil

import (
	"encoding/base64"
	"fmt"
	"strconv"
	"strings"
	"time"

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
	Total   int    `json:"total"`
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

// EncodeCursorFields encodes a (time, id) pair into a base64 cursor.
func EncodeCursorFields(t time.Time, id string) string {
	return EncodeCursor(t.Format(time.RFC3339Nano) + "|" + id)
}

// ValidateCursor checks that a non-empty cursor can be decoded. Returns an error
// suitable for returning as an HTTP 400 response if the cursor is malformed.
func ValidateCursor(cursor string) error {
	if cursor == "" {
		return nil
	}
	_, _, err := DecodeCursorFields(cursor)
	return err
}

// DecodeCursor base64-decodes a cursor value. Returns "" on invalid input.
func DecodeCursor(encoded string) string {
	b, err := base64.URLEncoding.DecodeString(encoded)
	if err != nil {
		return ""
	}
	return string(b)
}

// DecodeCursorFields decodes a base64 cursor and parses it into its
// (time, id) components. The cursor format is "RFC3339Nano|id".
func DecodeCursorFields(encoded string) (time.Time, string, error) {
	decoded := DecodeCursor(encoded)
	if decoded == "" {
		return time.Time{}, "", fmt.Errorf("invalid cursor")
	}

	parts := strings.SplitN(decoded, "|", 2)
	if len(parts) != 2 || parts[1] == "" {
		return time.Time{}, "", fmt.Errorf("invalid cursor format")
	}

	t, err := time.Parse(time.RFC3339Nano, parts[0])
	if err != nil {
		return time.Time{}, "", fmt.Errorf("invalid cursor time: %w", err)
	}
	return t, parts[1], nil
}

// EncodeCursorScoreFields encodes a (score, id) pair into a base64 cursor.
func EncodeCursorScoreFields(score float64, id string) string {
	return EncodeCursor(strconv.FormatFloat(score, 'f', -1, 64) + "|" + id)
}

// DecodeCursorScoreFields decodes a base64 cursor into its (score, id)
// components. The cursor format is "score|id".
func DecodeCursorScoreFields(encoded string) (float64, string, error) {
	decoded := DecodeCursor(encoded)
	if decoded == "" {
		return 0, "", fmt.Errorf("invalid cursor")
	}

	parts := strings.SplitN(decoded, "|", 2)
	if len(parts) != 2 || parts[1] == "" {
		return 0, "", fmt.Errorf("invalid cursor format")
	}

	score, err := strconv.ParseFloat(parts[0], 64)
	if err != nil {
		return 0, "", fmt.Errorf("invalid cursor score: %w", err)
	}
	return score, parts[1], nil
}

// ValidateScoreCursor checks that a non-empty score cursor can be decoded.
func ValidateScoreCursor(cursor string) error {
	if cursor == "" {
		return nil
	}
	_, _, err := DecodeCursorScoreFields(cursor)
	return err
}
