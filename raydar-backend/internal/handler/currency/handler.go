package currency

import (
	"net/http"

	"github.com/gofiber/fiber/v2"

	"github.com/shobi/raydar-backend/internal/httputil"
	"github.com/shobi/raydar-backend/internal/service"
)

type Handler struct {
	service *service.CurrencyService
}

func NewHandler(svc *service.CurrencyService) *Handler {
	return &Handler{service: svc}
}

func (h *Handler) RegisterRoutes(router fiber.Router, requireAuth fiber.Handler) {
	currencies := router.Group("/currencies", requireAuth)
	currencies.Get("/", h.List)
}

// --- Response DTOs ---

type currencyResponse struct {
	Code          string `json:"code"`
	Name          string `json:"name"`
	Symbol        string `json:"symbol"`
	DecimalPlaces int    `json:"decimal_places"`
}

type listCurrenciesResponse struct {
	Currencies []currencyResponse `json:"currencies"`
}

// --- Handlers ---

func (h *Handler) List(c *fiber.Ctx) error {
	currencies, provErr := h.service.List(c.Context())
	if provErr != nil {
		status, body := httputil.MapProviderError(provErr)
		return httputil.NoCacheJSON(c, status, body)
	}

	resp := make([]currencyResponse, len(currencies))
	for i, cur := range currencies {
		resp[i] = currencyResponse{
			Code:          cur.Code,
			Name:          cur.Name,
			Symbol:        cur.Symbol,
			DecimalPlaces: cur.DecimalPlaces,
		}
	}

	return httputil.NoCacheJSON(c, http.StatusOK, listCurrenciesResponse{Currencies: resp})
}
