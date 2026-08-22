package scan

import (
	"log/slog"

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

	jobID, err := h.scanSvc.EnqueueScan(c.UserContext(), user.ID, lookbackDays, req.SenderIDs)
	return httputil.RespondEnqueued(c, h.logger, user.ID, jobID, err,
		"A scan is already in progress for this user.",
		"Failed to start inbox scan")
}
