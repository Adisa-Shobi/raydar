package sender

import (
	"log/slog"
	"net/http"
	"time"

	"github.com/gofiber/fiber/v2"

	"github.com/shobi/stash-backend/internal/domain"
	"github.com/shobi/stash-backend/internal/httputil"
	"github.com/shobi/stash-backend/internal/repository/senderconfig"
	"github.com/shobi/stash-backend/internal/service"
)

type Handler struct {
	service     *service.SenderService
	templateSvc *service.TemplateService
	logger      *slog.Logger
}

func NewHandler(svc *service.SenderService, tplSvc *service.TemplateService, logger *slog.Logger) *Handler {
	return &Handler{service: svc, templateSvc: tplSvc, logger: logger}
}

func (h *Handler) RegisterRoutes(router fiber.Router, requireAuth fiber.Handler) {
	senders := router.Group("/senders", requireAuth)
	senders.Get("/", h.List)
	senders.Post("/", h.Create)
	senders.Post("/bulk", h.BulkCreate)
	senders.Post("/import", h.ImportFromTemplates)
	senders.Get("/:id", h.Get)
	senders.Patch("/:id", h.Update)
	senders.Delete("/:id", h.Delete)
}

// --- Request / Response DTOs ---

type createRequest struct {
	ProviderName  string `json:"provider_name" validate:"required"`
	EmailProvider string `json:"email_provider" validate:"required"`
	EmailPattern  string `json:"email_pattern" validate:"required"`
}

type updateRequest struct {
	ProviderName  *string `json:"provider_name" validate:"omitempty,min=1"`
	EmailProvider *string `json:"email_provider" validate:"omitempty,min=1"`
	EmailPattern  *string `json:"email_pattern" validate:"omitempty,min=1"`
	IsActive      *bool   `json:"is_active"`
}

type bulkCreateRequest struct {
	Senders []createRequest `json:"senders" validate:"required,min=1,dive"`
}

type importRequest struct {
	TemplateIDs   []string `json:"template_ids" validate:"required,min=1"`
	EmailProvider string   `json:"email_provider" validate:"required"`
}

type senderResponse struct {
	ID              string  `json:"id"`
	UserID          string  `json:"user_id"`
	ProviderName    string  `json:"provider_name"`
	EmailProvider   string  `json:"email_provider"`
	EmailPattern    string  `json:"email_pattern"`
	IsActive        bool    `json:"is_active"`
	TemplateID      *string `json:"template_id,omitempty"`
	TemplateVersion *int    `json:"template_version,omitempty"`
	CreatedAt       string  `json:"created_at"`
	UpdatedAt       string  `json:"updated_at"`
}

type listResponse struct {
	Senders    []senderResponse   `json:"senders"`
	Pagination httputil.Pagination `json:"pagination"`
}

type bulkResponse struct {
	Senders []senderResponse `json:"senders"`
}

func toSenderResponse(sc *domain.SenderConfiguration) senderResponse {
	return senderResponse{
		ID:              sc.ID,
		UserID:          sc.UserID,
		ProviderName:    sc.ProviderName,
		EmailProvider:   sc.EmailProvider,
		EmailPattern:    sc.EmailPattern,
		IsActive:        sc.IsActive,
		TemplateID:      sc.TemplateID,
		TemplateVersion: sc.TemplateVersion,
		CreatedAt:       sc.CreatedAt.Format(time.RFC3339),
		UpdatedAt:       sc.UpdatedAt.Format(time.RFC3339),
	}
}

// --- Handlers ---

func (h *Handler) Create(c *fiber.Ctx) error {
	req, err := httputil.BindAndValidate[createRequest](c)
	if err != nil {
		return nil
	}

	user := c.Locals("user").(*domain.AuthUser)
	sc, provErr := h.service.Create(c.Context(), user.ID, req.ProviderName, req.EmailProvider, req.EmailPattern)
	if provErr != nil {
		status, body := httputil.MapProviderError(provErr)
		return httputil.NoCacheJSON(c, status, body)
	}

	return httputil.NoCacheJSON(c, http.StatusCreated, toSenderResponse(sc))
}

func (h *Handler) Get(c *fiber.Ctx) error {
	user := c.Locals("user").(*domain.AuthUser)
	id := c.Params("id")

	sc, provErr := h.service.Get(c.Context(), user.ID, id)
	if provErr != nil {
		status, body := httputil.MapProviderError(provErr)
		return httputil.NoCacheJSON(c, status, body)
	}

	return httputil.NoCacheJSON(c, http.StatusOK, toSenderResponse(sc))
}

func (h *Handler) List(c *fiber.Ctx) error {
	user := c.Locals("user").(*domain.AuthUser)
	pp := httputil.ParsePagination(c)

	if err := httputil.ValidateCursor(pp.Cursor); err != nil {
		return httputil.NoCacheJSON(c, http.StatusBadRequest, httputil.ErrorResponse{Error: httputil.ErrorBody{Code: "VALIDATION_ERROR", Message: "invalid cursor"}})
	}

	items, hasMore, provErr := h.service.List(c.Context(), user.ID, pp.Cursor, pp.Limit)
	if provErr != nil {
		status, body := httputil.MapProviderError(provErr)
		return httputil.NoCacheJSON(c, status, body)
	}

	senders := make([]senderResponse, len(items))
	for i := range items {
		senders[i] = toSenderResponse(&items[i])
	}

	var cursor string
	if hasMore && len(items) > 0 {
		last := items[len(items)-1]
		cursor = httputil.EncodeCursorFields(last.CreatedAt, last.ID)
	}

	return httputil.NoCacheJSON(c, http.StatusOK, listResponse{
		Senders: senders,
		Pagination: httputil.Pagination{
			Cursor:  cursor,
			HasMore: hasMore,
			Limit:   pp.Limit,
		},
	})
}

func (h *Handler) Update(c *fiber.Ctx) error {
	user := c.Locals("user").(*domain.AuthUser)
	id := c.Params("id")

	req, err := httputil.BindAndValidate[updateRequest](c)
	if err != nil {
		return nil
	}

	sc, provErr := h.service.Update(c.Context(), user.ID, id, req.ProviderName, req.EmailProvider, req.EmailPattern, req.IsActive)
	if provErr != nil {
		status, body := httputil.MapProviderError(provErr)
		return httputil.NoCacheJSON(c, status, body)
	}

	return httputil.NoCacheJSON(c, http.StatusOK, toSenderResponse(sc))
}

func (h *Handler) Delete(c *fiber.Ctx) error {
	user := c.Locals("user").(*domain.AuthUser)
	id := c.Params("id")

	provErr := h.service.Delete(c.Context(), user.ID, id)
	if provErr != nil {
		status, body := httputil.MapProviderError(provErr)
		return httputil.NoCacheJSON(c, status, body)
	}

	return httputil.NoCacheJSON(c, http.StatusOK, httputil.MessageResponse{Message: "sender configuration deleted"})
}

func (h *Handler) BulkCreate(c *fiber.Ctx) error {
	req, err := httputil.BindAndValidate[bulkCreateRequest](c)
	if err != nil {
		return nil
	}

	items := make([]senderconfig.BulkItem, len(req.Senders))
	for i, s := range req.Senders {
		items[i] = senderconfig.BulkItem{
			ProviderName:  s.ProviderName,
			EmailProvider: s.EmailProvider,
			EmailPattern:  s.EmailPattern,
		}
	}

	user := c.Locals("user").(*domain.AuthUser)
	results, provErr := h.service.BulkCreate(c.Context(), user.ID, items)
	if provErr != nil {
		status, body := httputil.MapProviderError(provErr)
		return httputil.NoCacheJSON(c, status, body)
	}

	senders := make([]senderResponse, len(results))
	for i := range results {
		senders[i] = toSenderResponse(&results[i])
	}

	return httputil.NoCacheJSON(c, http.StatusCreated, bulkResponse{Senders: senders})
}

func (h *Handler) ImportFromTemplates(c *fiber.Ctx) error {
	req, err := httputil.BindAndValidate[importRequest](c)
	if err != nil {
		return nil
	}

	var templates []domain.ParsingTemplate
	for _, id := range req.TemplateIDs {
		tpl, provErr := h.templateSvc.Get(c.Context(), id)
		if provErr != nil {
			status, body := httputil.MapProviderError(provErr)
			return httputil.NoCacheJSON(c, status, body)
		}
		templates = append(templates, *tpl)
	}

	user := c.Locals("user").(*domain.AuthUser)
	results, provErr := h.service.ImportFromTemplates(c.Context(), user.ID, req.EmailProvider, templates)
	if provErr != nil {
		status, body := httputil.MapProviderError(provErr)
		return httputil.NoCacheJSON(c, status, body)
	}

	senders := make([]senderResponse, len(results))
	for i := range results {
		senders[i] = toSenderResponse(&results[i])
	}

	return httputil.NoCacheJSON(c, http.StatusCreated, bulkResponse{Senders: senders})
}
