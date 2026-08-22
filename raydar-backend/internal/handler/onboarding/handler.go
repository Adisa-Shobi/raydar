package onboarding

import (
	"log/slog"

	"github.com/gofiber/fiber/v2"
	"github.com/shobi/raydar-backend/internal/domain"
	"github.com/shobi/raydar-backend/internal/httputil"
	"github.com/shobi/raydar-backend/internal/service"
)

const defaultDiscoveryLookbackDays = 90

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
	sendersGroup := router.Group("/onboarding/senders", requireAuth, rateLimit)
	sendersGroup.Post("/discover", h.Discover)
}

// Discover kicks off sender discovery for the caller's connected inbox:
// sampling From headers, ranking candidates by frequency, for the onboarding
// checklist. Results are read back through the existing job status endpoint.
func (h *Handler) Discover(c *fiber.Ctx) error {
	user := c.Locals("user").(*domain.AuthUser)

	jobID, err := h.scanSvc.EnqueueDiscovery(c.UserContext(), user.ID, defaultDiscoveryLookbackDays)
	return httputil.RespondEnqueued(c, h.logger, user.ID, jobID, err,
		"Sender discovery is already in progress for this user.",
		"Failed to start sender discovery")
}
