package category

import (
	"net/http"

	"github.com/gofiber/fiber/v2"

	"github.com/shobi/raydar-backend/internal/httputil"
	"github.com/shobi/raydar-backend/internal/service"
)

type Handler struct {
	service *service.CategoryService
}

func NewHandler(svc *service.CategoryService) *Handler {
	return &Handler{service: svc}
}

func (h *Handler) RegisterRoutes(router fiber.Router, requireAuth fiber.Handler) {
	router.Get("/transaction-categories", requireAuth, h.List)
}

// --- Response DTOs ---

type categoryResponse struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

type listCategoriesResponse struct {
	Categories []categoryResponse `json:"categories"`
}

// --- Handlers ---

func (h *Handler) List(c *fiber.Ctx) error {
	categories, provErr := h.service.ListCategories(c.Context())
	if provErr != nil {
		status, body := httputil.MapProviderError(provErr)
		return httputil.NoCacheJSON(c, status, body)
	}

	resp := make([]categoryResponse, len(categories))
	for i, cat := range categories {
		resp[i] = categoryResponse{
			ID:   cat.ID,
			Name: cat.Name,
		}
	}

	return httputil.NoCacheJSON(c, http.StatusOK, listCategoriesResponse{Categories: resp})
}
