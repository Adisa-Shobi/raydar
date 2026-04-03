package onboarding

import (
	"log/slog"
	"net/http"
	"time"

	"github.com/gofiber/fiber/v2"

	"github.com/shobi/raydar-backend/internal/domain"
	"github.com/shobi/raydar-backend/internal/httputil"
	"github.com/shobi/raydar-backend/internal/service"
	"github.com/shobi/raydar-backend/internal/worker/ingestion"
)

const defaultLookbackDays = 30

type Handler struct {
	ingestionSvc *ingestion.Service
	settingsSvc  *service.UserSettingsService
	logger       *slog.Logger
}

func NewHandler(ingestionSvc *ingestion.Service, settingsSvc *service.UserSettingsService, logger *slog.Logger) *Handler {
	return &Handler{ingestionSvc: ingestionSvc, settingsSvc: settingsSvc, logger: logger}
}

func (h *Handler) RegisterRoutes(router fiber.Router, requireAuth fiber.Handler) {
	onboarding := router.Group("/onboarding", requireAuth)
	onboarding.Post("/scan", h.Scan)
}

// --- Request / Response DTOs ---

type scanRequest struct {
	LookbackDays *int `json:"lookback_days" validate:"omitempty,min=1,max=90"`
}

type scanResponse struct {
	Processed int    `json:"processed"`
	Message   string `json:"message"`
}

// --- Handler ---

func (h *Handler) Scan(c *fiber.Ctx) error {
	user := c.Locals("user").(*domain.AuthUser)

	var req scanRequest
	if len(c.Body()) > 0 {
		var err error
		if req, err = httputil.BindAndValidate[scanRequest](c); err != nil {
			return err
		}
	}

	lookbackDays := defaultLookbackDays
	if req.LookbackDays != nil {
		lookbackDays = *req.LookbackDays
	}

	afterEpoch := time.Now().Add(-time.Duration(lookbackDays) * 24 * time.Hour).Unix()

	result, err := h.ingestionSvc.ProcessUserScan(c.Context(), user.ID, afterEpoch)
	if err != nil {
		h.logger.ErrorContext(c.Context(), "onboarding scan failed",
			"user_id", user.ID, "error", err)
		return httputil.NoCacheJSON(c, http.StatusBadRequest, httputil.ErrorResponse{
			Error: httputil.ErrorBody{
				Code:    "SCAN_FAILED",
				Message: err.Error(),
			},
		})
	}

	// Mark onboarding as complete after a successful scan.
	if provErr := h.settingsSvc.CompleteOnboarding(c.Context(), user.ID); provErr != nil {
		h.logger.ErrorContext(c.Context(), "failed to mark onboarding complete",
			"user_id", user.ID, "error", provErr)
	}

	if result.Async {
		return httputil.NoCacheJSON(c, http.StatusAccepted, scanResponse{
			Processed: result.Found,
			Message:   "we will keep processing your alerts in the background",
		})
	}

	return httputil.NoCacheJSON(c, http.StatusOK, scanResponse{
		Processed: result.Found,
		Message:   "scan complete",
	})
}
