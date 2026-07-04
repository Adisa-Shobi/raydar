package onboarding

import (
	"log/slog"
	"net/http"

	"github.com/gofiber/fiber/v2"

	"github.com/shobi/raydar-backend/internal/domain"
	"github.com/shobi/raydar-backend/internal/httputil"
	"github.com/shobi/raydar-backend/internal/service"
)

type Handler struct {
	settingsSvc *service.UserSettingsService
	logger      *slog.Logger
}

func NewHandler(settingsSvc *service.UserSettingsService, logger *slog.Logger) *Handler {
	return &Handler{settingsSvc: settingsSvc, logger: logger}
}

func (h *Handler) RegisterRoutes(router fiber.Router, requireAuth fiber.Handler) {
	onboarding := router.Group("/onboarding", requireAuth)
	onboarding.Post("/complete", h.Complete)
}

func (h *Handler) Complete(c *fiber.Ctx) error {
	user := c.Locals("user").(*domain.AuthUser)

	if err := h.settingsSvc.CompleteOnboarding(c.Context(), user.ID); err != nil {
		h.logger.ErrorContext(c.Context(), "failed to mark onboarding complete",
			"user_id", user.ID, "error", err)
		return httputil.NoCacheJSON(c, http.StatusInternalServerError, httputil.ErrorResponse{
			Error: httputil.ErrorBody{
				Code:    "INTERNAL_ERROR",
				Message: "Failed to mark onboarding as complete",
			},
		})
	}

	return c.SendStatus(http.StatusOK)
}
