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
	service *service.SenderService
	logger  *slog.Logger
}

func NewHandler(svc *service.SenderService, logger *slog.Logger) *Handler {
	return &Handler{service: svc, logger: logger}
}

func (h *Handler) RegisterRoutes(router fiber.Router, requireAuth fiber.Handler) {
	senders := router.Group("/senders", requireAuth)
	senders.Get("/", h.List)
	senders.Post("/", h.Create)
	senders.Post("/bulk", h.BulkCreate)
	senders.Get("/:id", h.Get)
	senders.Put("/:id", h.Update)
	senders.Delete("/:id", h.Delete)
}

// --- Request / Response DTOs ---

type createRequest struct {
	ProviderName string `json:"provider_name"`
	EmailPattern string `json:"email_pattern"`
}

type updateRequest struct {
	ProviderName *string `json:"provider_name"`
	EmailPattern *string `json:"email_pattern"`
	IsActive     *bool   `json:"is_active"`
}

type bulkCreateRequest struct {
	Senders []createRequest `json:"senders"`
}

type senderResponse struct {
	ID              string  `json:"id"`
	UserID          string  `json:"user_id"`
	ProviderName    string  `json:"provider_name"`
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
	if c.Get("Idempotency-Key") == "" {
		return httputil.NoCacheJSON(c, http.StatusBadRequest, httputil.ErrorResponse{
			Error: httputil.ErrorBody{
				Code:    "VALIDATION_ERROR",
				Message: "Idempotency-Key header is required",
			},
		})
	}

	var req createRequest
	if err := c.BodyParser(&req); err != nil {
		return httputil.NoCacheJSON(c, http.StatusBadRequest, httputil.ErrorResponse{
			Error: httputil.ErrorBody{Code: "VALIDATION_ERROR", Message: "invalid request body"},
		})
	}

	if req.ProviderName == "" || req.EmailPattern == "" {
		return httputil.NoCacheJSON(c, http.StatusBadRequest, httputil.ErrorResponse{
			Error: httputil.ErrorBody{Code: "VALIDATION_ERROR", Message: "provider_name and email_pattern are required"},
		})
	}

	user := c.Locals("user").(*domain.AuthUser)
	sc, provErr := h.service.Create(c.Context(), user.ID, req.ProviderName, req.EmailPattern)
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
		cursor = httputil.EncodeCursor(last.CreatedAt.Format(time.RFC3339Nano) + "|" + last.ID)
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

	var req updateRequest
	if err := c.BodyParser(&req); err != nil {
		return httputil.NoCacheJSON(c, http.StatusBadRequest, httputil.ErrorResponse{
			Error: httputil.ErrorBody{Code: "VALIDATION_ERROR", Message: "invalid request body"},
		})
	}

	sc, provErr := h.service.Update(c.Context(), user.ID, id, req.ProviderName, req.EmailPattern, req.IsActive)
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
	if c.Get("Idempotency-Key") == "" {
		return httputil.NoCacheJSON(c, http.StatusBadRequest, httputil.ErrorResponse{
			Error: httputil.ErrorBody{
				Code:    "VALIDATION_ERROR",
				Message: "Idempotency-Key header is required",
			},
		})
	}

	var req bulkCreateRequest
	if err := c.BodyParser(&req); err != nil {
		return httputil.NoCacheJSON(c, http.StatusBadRequest, httputil.ErrorResponse{
			Error: httputil.ErrorBody{Code: "VALIDATION_ERROR", Message: "invalid request body"},
		})
	}

	if len(req.Senders) == 0 {
		return httputil.NoCacheJSON(c, http.StatusBadRequest, httputil.ErrorResponse{
			Error: httputil.ErrorBody{Code: "VALIDATION_ERROR", Message: "senders array is required and must not be empty"},
		})
	}

	items := make([]senderconfig.BulkItem, len(req.Senders))
	for i, s := range req.Senders {
		if s.ProviderName == "" || s.EmailPattern == "" {
			return httputil.NoCacheJSON(c, http.StatusBadRequest, httputil.ErrorResponse{
				Error: httputil.ErrorBody{Code: "VALIDATION_ERROR", Message: "each sender requires provider_name and email_pattern"},
			})
		}
		items[i] = senderconfig.BulkItem{
			ProviderName: s.ProviderName,
			EmailPattern: s.EmailPattern,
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
