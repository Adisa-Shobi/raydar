package scan

import (
	"errors"
	"fmt"
	"log/slog"
	"net/http"

	"github.com/hibiken/asynq"

	"github.com/gofiber/fiber/v2"
	"github.com/shobi/raydar-backend/internal/domain"
	"github.com/shobi/raydar-backend/internal/httputil"
	"github.com/shobi/raydar-backend/internal/service"
)

const defaultLookbackDays = 30

type Handler struct {
	scanSvc *service.ScanService
	logger  *slog.Logger
}

func NewHandler(scanSvc *service.ScanService, logger *slog.Logger) *Handler {
	return &Handler{
		scanSvc: scanSvc,
		logger:  logger,
	}
}

func (h *Handler) RegisterRoutes(router fiber.Router, requireAuth fiber.Handler, rateLimit fiber.Handler) {
	scanGroup := router.Group("/scan", requireAuth, rateLimit)
	scanGroup.Post("/", h.Scan)
}

type scanRequest struct {
	LookbackDays *int     `json:"lookback_days" validate:"omitempty,min=1,max=90"`
	SenderIDs    []string `json:"sender_ids" validate:"omitempty,max=50,dive,uuid"`
}

func (h *Handler) Scan(c *fiber.Ctx) error {
	user := c.Locals("user").(*domain.AuthUser)

	var req scanRequest
	if len(c.Body()) > 0 {
		var err error
		if req, err = httputil.BindAndValidate[scanRequest](c); err != nil {
			return nil
		}
	}

	lookbackDays := defaultLookbackDays
	if req.LookbackDays != nil {
		lookbackDays = *req.LookbackDays
	}

	jobID, err := h.scanSvc.EnqueueScan(c.Context(), user.ID, lookbackDays, req.SenderIDs)
	if err != nil {
		if errors.Is(err, asynq.ErrDuplicateTask) {
			return httputil.NoCacheJSON(c, http.StatusConflict, httputil.ErrorResponse{
				Error: httputil.ErrorBody{
					Code:    "CONFLICT",
					Message: "A scan is already in progress for this user.",
				},
			})
		}
		h.logger.ErrorContext(c.Context(), "failed to enqueue scan task", "user_id", user.ID, "error", err)
		return httputil.NoCacheJSON(c, http.StatusInternalServerError, httputil.ErrorResponse{
			Error: httputil.ErrorBody{
				Code:    "INTERNAL_ERROR",
				Message: "Failed to start inbox scan",
			},
		})
	}

	// Follow REST best practices for async jobs by returning 202 Accepted and a Location header.
	c.Set("Location", fmt.Sprintf("/api/v1/job/%s", jobID))
	return c.SendStatus(http.StatusAccepted)
}
