// Package notification exposes the in-app inbox: a paginated feed, unread count,
// and read/archive mutations. All routes are user-scoped via RequireAuth's RLS tx.
package notification

import (
	"net/http"
	"time"

	"github.com/gofiber/fiber/v2"

	"github.com/shobi/raydar-backend/internal/domain"
	"github.com/shobi/raydar-backend/internal/httputil"
	notifrepo "github.com/shobi/raydar-backend/internal/repository/notification"
	"github.com/shobi/raydar-backend/internal/service"
)

type Handler struct {
	service *service.NotificationService
}

func NewHandler(svc *service.NotificationService) *Handler {
	return &Handler{service: svc}
}

func (h *Handler) RegisterRoutes(router fiber.Router, requireAuth fiber.Handler) {
	n := router.Group("/notifications", requireAuth)
	n.Get("/", h.List)
	n.Get("/unread-count", h.UnreadCount)
	n.Post("/read-all", h.MarkAllRead)
	n.Post("/:id/read", h.MarkRead)
	n.Post("/:id/archive", h.Archive)
}

// --- DTOs ---

type notificationDTO struct {
	ID         string            `json:"id"`
	Category   string            `json:"category"`
	Title      string            `json:"title"`
	Body       string            `json:"body"`
	Data       map[string]string `json:"data"`
	ReadAt     *time.Time        `json:"read_at"`
	ArchivedAt *time.Time        `json:"archived_at"`
	CreatedAt  time.Time         `json:"created_at"`
}

type listResponse struct {
	Items      []notificationDTO `json:"items"`
	NextCursor *string           `json:"next_cursor"`
	HasMore    bool              `json:"has_more"`
}

type unreadCountResponse struct {
	Count int `json:"count"`
}

func toDTO(it notifrepo.Item) notificationDTO {
	data := it.Data
	if data == nil {
		data = map[string]string{}
	}
	return notificationDTO{
		ID:         it.ID,
		Category:   it.Category,
		Title:      it.Title,
		Body:       it.Body,
		Data:       data,
		ReadAt:     it.ReadAt,
		ArchivedAt: it.ArchivedAt,
		CreatedAt:  it.CreatedAt,
	}
}

// --- Handlers ---

func (h *Handler) List(c *fiber.Ctx) error {
	user := c.Locals("user").(*domain.AuthUser)
	pp := httputil.ParsePagination(c)

	if err := httputil.ValidateCursor(pp.Cursor); err != nil {
		return httputil.NoCacheJSON(c, http.StatusBadRequest, httputil.ErrorResponse{
			Error: httputil.ErrorBody{Code: "VALIDATION_ERROR", Message: "invalid cursor"},
		})
	}

	items, hasMore, listErr := h.service.List(c.UserContext(), user.ID, pp.Cursor, pp.Limit)
	if listErr != nil {
		return httputil.WriteProviderError(c, domain.NewInternalError("notifications", "list", listErr))
	}

	resp := listResponse{Items: make([]notificationDTO, 0, len(items)), HasMore: hasMore}
	for _, it := range items {
		resp.Items = append(resp.Items, toDTO(it))
	}
	if hasMore && len(items) > 0 {
		last := items[len(items)-1]
		cur := httputil.EncodeCursorFields(last.CreatedAt, last.ID)
		resp.NextCursor = &cur
	}

	return httputil.NoCacheJSON(c, http.StatusOK, resp)
}

func (h *Handler) UnreadCount(c *fiber.Ctx) error {
	user := c.Locals("user").(*domain.AuthUser)

	count, err := h.service.UnreadCount(c.UserContext(), user.ID)
	if err != nil {
		return httputil.WriteProviderError(c, domain.NewInternalError("notifications", "unread_count", err))
	}
	return httputil.NoCacheJSON(c, http.StatusOK, unreadCountResponse{Count: count})
}

func (h *Handler) MarkRead(c *fiber.Ctx) error {
	user := c.Locals("user").(*domain.AuthUser)
	if err := h.service.MarkRead(c.UserContext(), user.ID, c.Params("id")); err != nil {
		return httputil.WriteProviderError(c, domain.NewInternalError("notifications", "mark_read", err))
	}
	return httputil.NoCacheJSON(c, http.StatusOK, httputil.MessageResponse{Message: "ok"})
}

func (h *Handler) MarkAllRead(c *fiber.Ctx) error {
	user := c.Locals("user").(*domain.AuthUser)
	if err := h.service.MarkAllRead(c.UserContext(), user.ID); err != nil {
		return httputil.WriteProviderError(c, domain.NewInternalError("notifications", "mark_all_read", err))
	}
	return httputil.NoCacheJSON(c, http.StatusOK, httputil.MessageResponse{Message: "ok"})
}

func (h *Handler) Archive(c *fiber.Ctx) error {
	user := c.Locals("user").(*domain.AuthUser)
	if err := h.service.Archive(c.UserContext(), user.ID, c.Params("id")); err != nil {
		return httputil.WriteProviderError(c, domain.NewInternalError("notifications", "archive", err))
	}
	return httputil.NoCacheJSON(c, http.StatusOK, httputil.MessageResponse{Message: "ok"})
}
