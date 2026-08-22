package job

import (
	"log/slog"
	"net/http"

	"github.com/gofiber/fiber/v2"
	"github.com/shobi/raydar-backend/internal/domain"
	"github.com/shobi/raydar-backend/internal/httputil"
	"github.com/shobi/raydar-backend/internal/worker/job"
)

type Handler struct {
	statusStore *job.StatusStore
	logger      *slog.Logger
}

func NewHandler(statusStore *job.StatusStore, logger *slog.Logger) *Handler {
	return &Handler{
		statusStore: statusStore,
		logger:      logger,
	}
}

func (h *Handler) RegisterRoutes(router fiber.Router, requireAuth fiber.Handler) {
	jobGroup := router.Group("/job", requireAuth)
	jobGroup.Get("/:job_id", h.GetJobStatus)
}

func (h *Handler) GetJobStatus(c *fiber.Ctx) error {
	user := c.Locals("user").(*domain.AuthUser)
	jobID := c.Params("job_id")

	st, err := h.statusStore.Get(c.UserContext(), jobID)
	if err != nil {
		h.logger.ErrorContext(c.UserContext(), "failed to get job status", "job_id", jobID, "error", err)
		return httputil.NoCacheJSON(c, http.StatusInternalServerError, httputil.ErrorResponse{
			Error: httputil.ErrorBody{
				Code:    "INTERNAL_ERROR",
				Message: "Failed to retrieve job status",
			},
		})
	}

	if st == nil || st.UserID != user.ID {
		return c.SendStatus(http.StatusNotFound)
	}

	return httputil.NoCacheJSON(c, http.StatusOK, st)
}
