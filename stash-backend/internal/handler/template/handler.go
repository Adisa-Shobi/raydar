package template

import (
	"encoding/json"
	"log/slog"
	"net/http"
	"time"

	"github.com/gofiber/fiber/v2"

	"github.com/shobi/stash-backend/internal/domain"
	"github.com/shobi/stash-backend/internal/httputil"
	"github.com/shobi/stash-backend/internal/service"
)

type Handler struct {
	service *service.TemplateService
	logger  *slog.Logger
}

func NewHandler(svc *service.TemplateService, logger *slog.Logger) *Handler {
	return &Handler{service: svc, logger: logger}
}

func (h *Handler) RegisterRoutes(router fiber.Router, requireAuth fiber.Handler) {
	templates := router.Group("/templates", requireAuth)
	templates.Get("/", h.List)
	templates.Get("/regions", h.ListRegions)
	templates.Get("/:id", h.Get)
}

// --- Response DTOs ---

type templateResponse struct {
	ID              string          `json:"id"`
	ProviderName    string          `json:"provider_name"`
	SenderEmail     string          `json:"sender_email"`
	Version         int             `json:"version"`
	IsCurrent       bool            `json:"is_current"`
	CategoryDefault *string         `json:"category_default,omitempty"`
	ParsingRules    json.RawMessage `json:"parsing_rules"`
	Regions         []string        `json:"regions"`
	CreatedAt       string          `json:"created_at"`
}

type listTemplatesResponse struct {
	Templates  []templateResponse `json:"templates"`
	Pagination httputil.Pagination `json:"pagination"`
}

type regionResponse struct {
	Code string `json:"code"`
	Name string `json:"name"`
}

type listRegionsResponse struct {
	Regions []regionResponse `json:"regions"`
}

func toTemplateResponse(t *domain.ParsingTemplate) templateResponse {
	regions := t.Regions
	if regions == nil {
		regions = []string{}
	}
	return templateResponse{
		ID:              t.ID,
		ProviderName:    t.ProviderName,
		SenderEmail:     t.SenderEmail,
		Version:         t.Version,
		IsCurrent:       t.IsCurrent,
		CategoryDefault: t.CategoryDefault,
		ParsingRules:    t.ParsingRules,
		Regions:         regions,
		CreatedAt:       t.CreatedAt.Format(time.RFC3339),
	}
}

// --- Handlers ---

func (h *Handler) List(c *fiber.Ctx) error {
	pp := httputil.ParsePagination(c)

	if err := httputil.ValidateCursor(pp.Cursor); err != nil {
		return httputil.NoCacheJSON(c, http.StatusBadRequest, httputil.ErrorResponse{Error: httputil.ErrorBody{Code: "VALIDATION_ERROR", Message: "invalid cursor"}})
	}

	regionCode := c.Query("region")

	items, hasMore, provErr := h.service.List(c.Context(), regionCode, pp.Cursor, pp.Limit)
	if provErr != nil {
		status, body := httputil.MapProviderError(provErr)
		return httputil.NoCacheJSON(c, status, body)
	}

	templates := make([]templateResponse, len(items))
	for i := range items {
		templates[i] = toTemplateResponse(&items[i])
	}

	var cursor string
	if hasMore && len(items) > 0 {
		last := items[len(items)-1]
		cursor = httputil.EncodeCursorFields(last.CreatedAt, last.ID)
	}

	return httputil.NoCacheJSON(c, http.StatusOK, listTemplatesResponse{
		Templates: templates,
		Pagination: httputil.Pagination{
			Cursor:  cursor,
			HasMore: hasMore,
			Limit:   pp.Limit,
		},
	})
}

func (h *Handler) ListRegions(c *fiber.Ctx) error {
	regions, provErr := h.service.ListRegions(c.Context())
	if provErr != nil {
		status, body := httputil.MapProviderError(provErr)
		return httputil.NoCacheJSON(c, status, body)
	}

	resp := make([]regionResponse, len(regions))
	for i, r := range regions {
		resp[i] = regionResponse{Code: r.Code, Name: r.Name}
	}

	return httputil.NoCacheJSON(c, http.StatusOK, listRegionsResponse{Regions: resp})
}

func (h *Handler) Get(c *fiber.Ctx) error {
	id := c.Params("id")

	t, provErr := h.service.Get(c.Context(), id)
	if provErr != nil {
		status, body := httputil.MapProviderError(provErr)
		return httputil.NoCacheJSON(c, status, body)
	}

	return httputil.NoCacheJSON(c, http.StatusOK, toTemplateResponse(t))
}
