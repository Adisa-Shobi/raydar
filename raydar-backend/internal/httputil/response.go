package httputil

import (
	"errors"
	"fmt"
	"log/slog"
	"net/http"

	"github.com/gofiber/fiber/v2"
	"github.com/hibiken/asynq"
)

type MessageResponse struct {
	Message string `json:"message"`
}

// NoCacheJSON writes a JSON response with Cache-Control: no-store to prevent
// browsers and proxies from caching authentication responses.
func NoCacheJSON(c *fiber.Ctx, status int, body any) error {
	c.Set("Cache-Control", "no-store")
	return c.Status(status).JSON(body)
}

// RespondEnqueued maps the result of dispatching an async background job onto
// the standard contract shared by every job-kickoff endpoint (scan,
// onboarding discovery, ...): 202 + Location on success, 409 when one is
// already in flight for this user, 500 otherwise.
func RespondEnqueued(c *fiber.Ctx, logger *slog.Logger, userID, jobID string, err error, conflictMessage, failMessage string) error {
	if err != nil {
		if errors.Is(err, asynq.ErrDuplicateTask) {
			return NoCacheJSON(c, http.StatusConflict, ErrorResponse{
				Error: ErrorBody{Code: "CONFLICT", Message: conflictMessage},
			})
		}
		logger.ErrorContext(c.Context(), failMessage, "user_id", userID, "error", err)
		return NoCacheJSON(c, http.StatusInternalServerError, ErrorResponse{
			Error: ErrorBody{Code: "INTERNAL_ERROR", Message: failMessage},
		})
	}

	c.Set("Location", fmt.Sprintf("/api/v1/job/%s", jobID))
	return c.SendStatus(http.StatusAccepted)
}
