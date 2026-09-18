package transaction

import (
	"fmt"
	"log/slog"
	"net/http"
	"strings"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"github.com/shopspring/decimal"

	"github.com/shobi/raydar-backend/internal/domain"
	"github.com/shobi/raydar-backend/internal/handler/dto"
	"github.com/shobi/raydar-backend/internal/httputil"
	"github.com/shobi/raydar-backend/internal/money"
	"github.com/shobi/raydar-backend/internal/service"
)

type Handler struct {
	service *service.TransactionService
	logger  *slog.Logger
}

func NewHandler(svc *service.TransactionService, logger *slog.Logger) *Handler {
	return &Handler{service: svc, logger: logger}
}

func (h *Handler) RegisterRoutes(router fiber.Router, requireAuth fiber.Handler) {
	txns := router.Group("/transactions", requireAuth)
	txns.Post("/", h.CreateManualTransaction)
	txns.Get("/", h.List)
	txns.Get("/search", h.Search)
	txns.Get("/transaction-review", h.ListTransactionReview)
	txns.Get("/:id", h.Get)
	txns.Post("/:id/review", h.Review)
}

// --- Response DTOs ---

type listResponse struct {
	Transactions []dto.TransactionResponse `json:"transactions"`
	Pagination   httputil.Pagination       `json:"pagination"`
}

type createManualTransactionRequest struct {
	Amount        string  `json:"amount" validate:"required"`
	Currency      string  `json:"currency" validate:"omitempty,len=3"`
	Category      *string `json:"category" validate:"omitempty,max=65535,min=1"`
	Merchant      *string `json:"merchant" validate:"omitempty,max=65535,min=1"`
	ClientEntryID string  `json:"client_entry_id" validate:"required"`
	OccurredAt    string  `json:"occurred_at" validate:"required"`
	// Omitted means debit. 'reversal' is parser-derived, never hand-logged.
	TransactionType string `json:"transaction_type" validate:"omitempty,oneof=debit credit"`
}

type reviewRequest struct {
	Action            string  `json:"action" validate:"required"`
	CorrectedCategory *string `json:"corrected_category" validate:"omitempty,min=1"`
	CorrectedAmount   *string `json:"corrected_amount" validate:"omitempty"`
	CorrectedMerchant *string `json:"corrected_merchant" validate:"omitempty,min=1"`
}

// --- Handlers ---

func parseTransactionFilters(c *fiber.Ctx) (domain.TransactionFilters, error) {
	var filters domain.TransactionFilters
	filters.SenderConfigurationID = c.Query("sender_id")
	filters.Category = c.Query("category")

	if v := c.Query("date_from"); v != "" {
		t, err := time.Parse(time.RFC3339, v)
		if err != nil {
			return filters, fmt.Errorf("invalid date_from format, expected RFC3339")
		}
		filters.DateFrom = &t
	}
	if v := c.Query("date_to"); v != "" {
		t, err := time.Parse(time.RFC3339, v)
		if err != nil {
			return filters, fmt.Errorf("invalid date_to format, expected RFC3339")
		}
		filters.DateTo = &t
	}
	if v := c.Query("min_amount"); v != "" {
		d, err := money.Parse(v)
		if err != nil {
			return filters, fmt.Errorf("invalid min_amount")
		}
		filters.MinAmount = decimal.NullDecimal{Decimal: d, Valid: true}
	}
	if v := c.Query("max_amount"); v != "" {
		d, err := money.Parse(v)
		if err != nil {
			return filters, fmt.Errorf("invalid max_amount")
		}
		filters.MaxAmount = decimal.NullDecimal{Decimal: d, Valid: true}
	}

	return filters, nil
}

func (h *Handler) CreateManualTransaction(c *fiber.Ctx) error {
	user := c.Locals("user").(*domain.AuthUser)

	req, err := httputil.BindAndValidate[createManualTransactionRequest](c)
	if err != nil {
		return nil // response already written
	}

	amount, err := money.Parse(req.Amount)
	// column is NUMERIC(12, 2) — ten integer digits max
	if err != nil || !amount.IsPositive() || amount.GreaterThanOrEqual(decimal.NewFromInt(10000000000)) {
		return httputil.NoCacheJSON(c, http.StatusBadRequest, httputil.ErrorResponse{
			Error: httputil.ErrorBody{Code: "VALIDATION_ERROR", Message: "amount must be a positive number within limits"},
		})
	}

	// uuid.Parse, not a `uuid` validate tag: that tag's regex is lowercase-only
	// and Swift's UUID().uuidString is uppercase, so the shortcut's retries all
	// bounced off it.
	clientEntryID, err := uuid.Parse(req.ClientEntryID)
	if err != nil {
		return httputil.NoCacheJSON(c, http.StatusBadRequest, httputil.ErrorResponse{
			Error: httputil.ErrorBody{Code: "VALIDATION_ERROR", Message: "client_entry_id must be a UUID"},
		})
	}

	occurredAt, err := time.Parse(time.RFC3339, req.OccurredAt)
	// A clock-skewed device must not file a spend years out of range.
	now := time.Now()
	if err != nil || occurredAt.After(now.Add(24*time.Hour)) || occurredAt.Before(now.AddDate(-10, 0, 0)) {
		return httputil.NoCacheJSON(c, http.StatusBadRequest, httputil.ErrorResponse{
			Error: httputil.ErrorBody{Code: "VALIDATION_ERROR", Message: "occurred_at must be RFC3339 within the last 10 years"},
		})
	}

	txn, provErr := h.service.CreateManual(c.Context(), domain.CreateManualTransactionParams{
		UserID:          user.ID,
		ClientEntryID:   clientEntryID,
		Amount:          amount,
		Currency:        strings.ToUpper(req.Currency),
		Category:        req.Category,
		MerchantName:    req.Merchant,
		OccurredAt:      occurredAt,
		TransactionType: req.TransactionType,
	})
	if provErr != nil {
		return httputil.WriteProviderError(c, provErr)
	}

	return httputil.NoCacheJSON(c, http.StatusCreated, dto.ToTransactionResponse(txn))
}

func (h *Handler) List(c *fiber.Ctx) error {
	user := c.Locals("user").(*domain.AuthUser)
	pp := httputil.ParsePagination(c)

	if err := httputil.ValidateCursor(pp.Cursor); err != nil {
		return httputil.NoCacheJSON(c, http.StatusBadRequest, httputil.ErrorResponse{Error: httputil.ErrorBody{Code: "VALIDATION_ERROR", Message: "invalid cursor"}})
	}

	filters, err := parseTransactionFilters(c)
	if err != nil {
		return httputil.NoCacheJSON(c, http.StatusBadRequest, httputil.ErrorResponse{Error: httputil.ErrorBody{Code: "VALIDATION_ERROR", Message: err.Error()}})
	}

	items, hasMore, provErr := h.service.List(c.Context(), user.ID, pp.Cursor, pp.Limit, filters)
	if provErr != nil {
		return httputil.WriteProviderError(c, provErr)
	}

	transactions := make([]dto.TransactionResponse, len(items))
	for i := range items {
		transactions[i] = dto.ToTransactionResponse(&items[i])
	}

	var cursor string
	if hasMore && len(items) > 0 {
		last := items[len(items)-1]
		cursor = httputil.EncodeCursorFields(last.TransactionDate, last.ID)
	}

	return httputil.NoCacheJSON(c, http.StatusOK, listResponse{
		Transactions: transactions,
		Pagination: httputil.Pagination{
			Cursor:  cursor,
			HasMore: hasMore,
			Limit:   pp.Limit,
		},
	})
}

func (h *Handler) Search(c *fiber.Ctx) error {
	q := strings.TrimSpace(c.Query("q"))
	if q == "" {
		return httputil.NoCacheJSON(c, http.StatusBadRequest, httputil.ErrorResponse{
			Error: httputil.ErrorBody{Code: "VALIDATION_ERROR", Message: "q query parameter is required"},
		})
	}

	user := c.Locals("user").(*domain.AuthUser)
	pp := httputil.ParsePagination(c)

	if err := httputil.ValidateCursor(pp.Cursor); err != nil {
		return httputil.NoCacheJSON(c, http.StatusBadRequest, httputil.ErrorResponse{Error: httputil.ErrorBody{Code: "VALIDATION_ERROR", Message: "invalid cursor"}})
	}

	filters, err := parseTransactionFilters(c)
	if err != nil {
		return httputil.NoCacheJSON(c, http.StatusBadRequest, httputil.ErrorResponse{Error: httputil.ErrorBody{Code: "VALIDATION_ERROR", Message: err.Error()}})
	}
	filters.Query = q

	items, hasMore, provErr := h.service.List(c.Context(), user.ID, pp.Cursor, pp.Limit, filters)
	if provErr != nil {
		return httputil.WriteProviderError(c, provErr)
	}

	transactions := make([]dto.TransactionResponse, len(items))
	for i := range items {
		transactions[i] = dto.ToTransactionResponse(&items[i])
	}

	var cursor string
	if hasMore && len(items) > 0 {
		last := items[len(items)-1]
		cursor = httputil.EncodeCursorFields(last.TransactionDate, last.ID)
	}

	return httputil.NoCacheJSON(c, http.StatusOK, listResponse{
		Transactions: transactions,
		Pagination: httputil.Pagination{
			Cursor:  cursor,
			HasMore: hasMore,
			Limit:   pp.Limit,
		},
	})
}

func (h *Handler) Get(c *fiber.Ctx) error {
	user := c.Locals("user").(*domain.AuthUser)
	id := c.Params("id")

	txn, provErr := h.service.Get(c.Context(), user.ID, id)
	if provErr != nil {
		return httputil.WriteProviderError(c, provErr)
	}

	return httputil.NoCacheJSON(c, http.StatusOK, dto.ToTransactionResponse(txn))
}

func (h *Handler) Review(c *fiber.Ctx) error {
	user := c.Locals("user").(*domain.AuthUser)
	id := c.Params("id")

	req, err := httputil.BindAndValidate[reviewRequest](c)
	if err != nil {
		return nil // response already written
	}

	action := domain.ReviewAction(req.Action)
	if !action.IsValid() {
		return httputil.NoCacheJSON(c, http.StatusBadRequest, httputil.ErrorResponse{
			Error: httputil.ErrorBody{Code: "VALIDATION_ERROR", Message: req.Action + " is not a valid action"},
		})
	}

	var correctedAmount decimal.NullDecimal
	if req.CorrectedAmount != nil {
		d, err := money.Parse(*req.CorrectedAmount)
		if err != nil || !d.IsPositive() {
			return httputil.NoCacheJSON(c, http.StatusBadRequest, httputil.ErrorResponse{
				Error: httputil.ErrorBody{Code: "VALIDATION_ERROR", Message: "corrected_amount must be a positive number"},
			})
		}
		correctedAmount = decimal.NullDecimal{Decimal: d, Valid: true}
	}

	params := domain.ReviewTransactionParams{
		Action:            action,
		CorrectedCategory: req.CorrectedCategory,
		CorrectedAmount:   correctedAmount,
		CorrectedMerchant: req.CorrectedMerchant,
	}

	txn, provErr := h.service.Review(c.Context(), user.ID, id, params)
	if provErr != nil {
		return httputil.WriteProviderError(c, provErr)
	}

	return httputil.NoCacheJSON(c, http.StatusOK, dto.ToTransactionResponse(txn))
}

func (h *Handler) ListTransactionReview(c *fiber.Ctx) error {
	user := c.Locals("user").(*domain.AuthUser)
	pp := httputil.ParsePagination(c)

	if err := httputil.ValidateScoreCursor(pp.Cursor); err != nil {
		return httputil.NoCacheJSON(c, http.StatusBadRequest, httputil.ErrorResponse{
			Error: httputil.ErrorBody{Code: "VALIDATION_ERROR", Message: "invalid cursor"},
		})
	}

	items, hasMore, total, provErr := h.service.ListTransactionReview(c.Context(), user.ID, pp.Cursor, pp.Limit)
	if provErr != nil {
		return httputil.WriteProviderError(c, provErr)
	}

	transactions := make([]dto.TransactionResponse, len(items))
	for i := range items {
		transactions[i] = dto.ToTransactionResponse(&items[i])
	}

	var cursor string
	if hasMore && len(items) > 0 {
		last := items[len(items)-1]
		cursor = httputil.EncodeCursorScoreFields(last.ConfidenceScore, last.ID)
	}

	return httputil.NoCacheJSON(c, http.StatusOK, listResponse{
		Transactions: transactions,
		Pagination: httputil.Pagination{
			Cursor:  cursor,
			HasMore: hasMore,
			Limit:   pp.Limit,
			Total:   total,
		},
	})
}
