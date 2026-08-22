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
func (h *Handler) RegisterRoutes(router fiber.Router, requireAuth, gate fiber.Handler) {
	grp := router.Group("/budget", requireAuth, gate)
	grp.Get("/overview", h.Overview)
}

// --- Response DTOs ---

type budgetPaceResponse struct {
	Status            string              `json:"status"`
	PaceRatio         float64             `json:"pace_ratio"`
	ExpectedMTD       money.Amount        `json:"expected_mtd"`
	ActualMTD         money.Amount        `json:"actual_mtd"`
	DaysLeft          int                 `json:"days_left"`
	Currency          string              `json:"currency"`
	BaselineAvailable bool                `json:"baseline_available"`
	Series            []budgetSeriesPoint `json:"series"`
}

// budgetSeriesPoint is one day of the trend chart. Amounts are bare strings, not the
// full money.Amount DTO — the series is single-currency (base currency, stated once
// at the top level), so repeating currency/display per point would just be waste.
type budgetSeriesPoint struct {
	Day      int     `json:"day"`
	Actual   *string `json:"actual,omitempty"`
	Expected *string `json:"expected,omitempty"`
}

func toBudgetPaceResponse(p *domain.BudgetPace) budgetPaceResponse {
	dp := int32(p.DecimalPlaces)
	return budgetPaceResponse{
		Status:            p.Status,
		PaceRatio:         p.PaceRatio,
		ExpectedMTD:       money.NewAmount(p.ExpectedMTD, p.Currency, dp),
		ActualMTD:         money.NewAmount(p.ActualMTD, p.Currency, dp),
		DaysLeft:          p.DaysLeft,
		Currency:          p.Currency,
		BaselineAvailable: p.Status != domain.BudgetStatusBuildingBaseline,
		Series:            toSeriesResponse(p.Series, dp),
	}
}

func toSeriesResponse(points []domain.BudgetSeriesPoint, decimalPlaces int32) []budgetSeriesPoint {
	out := make([]budgetSeriesPoint, len(points))
	for i, p := range points {
		point := budgetSeriesPoint{Day: p.Day}
		if p.Actual != nil {
			v := money.Format(*p.Actual, decimalPlaces)
			point.Actual = &v
		}
		if p.Expected != nil {
			v := money.Format(*p.Expected, decimalPlaces)
			point.Expected = &v
		}
		out[i] = point
	}
	return out
}

// --- Handlers ---

// Overview returns the budget pace signal for the current month.
func (h *Handler) Overview(c *fiber.Ctx) error {
	user := c.Locals("user").(*domain.AuthUser)

	pace, provErr := h.service.GetBudgetPace(c.UserContext(), user.ID)
	if provErr != nil {
		return httputil.WriteProviderError(c, provErr)
	}

	return httputil.NoCacheJSON(c, http.StatusOK, toBudgetPaceResponse(pace))
}
