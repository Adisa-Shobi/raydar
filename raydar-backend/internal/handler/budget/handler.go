package budget

import (
	"log/slog"
	"net/http"

	"github.com/gofiber/fiber/v2"

	"github.com/shobi/raydar-backend/internal/domain"
	"github.com/shobi/raydar-backend/internal/httputil"
	"github.com/shobi/raydar-backend/internal/money"
	"github.com/shobi/raydar-backend/internal/service"
)

// Handler serves the budget endpoints.
type Handler struct {
	service *service.TransactionService
	logger  *slog.Logger
}

// NewHandler creates a new budget handler.
func NewHandler(svc *service.TransactionService, logger *slog.Logger) *Handler {
	return &Handler{service: svc, logger: logger}
}

// RegisterRoutes adds budget routes to the router.
func (h *Handler) RegisterRoutes(router fiber.Router, requireAuth fiber.Handler) {
	grp := router.Group("/budget", requireAuth)
	grp.Get("/overview", h.Overview)
}

// --- Response DTOs ---

type budgetPaceResponse struct {
	Status            string  `json:"status"`
	PaceRatio         float64 `json:"pace_ratio"`
	ExpectedMTD       string  `json:"expected_mtd"`
	ActualMTD         string  `json:"actual_mtd"`
	DaysLeft          int     `json:"days_left"`
	Currency          string  `json:"currency"`
	BaselineAvailable bool    `json:"baseline_available"`
}

func toBudgetPaceResponse(p *domain.BudgetPace) budgetPaceResponse {
	return budgetPaceResponse{
		Status:      p.Status,
		PaceRatio:   p.PaceRatio,
		// ponytail: hardcode 2dp — BudgetPace carries no DecimalPlaces; pull from
		// currency meta if a non-2dp base currency ever ships.
		ExpectedMTD:       money.Format(p.ExpectedMTD, 2),
		ActualMTD:         money.Format(p.ActualMTD, 2),
		DaysLeft:          p.DaysLeft,
		Currency:          p.Currency,
		BaselineAvailable: p.Status != domain.BudgetStatusBuildingBaseline,
	}
}

// --- Handlers ---

// Overview returns the budget pace signal for the current month.
func (h *Handler) Overview(c *fiber.Ctx) error {
	user := c.Locals("user").(*domain.AuthUser)

	pace, provErr := h.service.GetBudgetPace(c.Context(), user.ID)
	if provErr != nil {
		return httputil.WriteProviderError(c, provErr)
	}

	return httputil.NoCacheJSON(c, http.StatusOK, toBudgetPaceResponse(pace))
}
