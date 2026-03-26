package transaction

import (
	"fmt"
	"log/slog"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/gofiber/fiber/v2"

	"github.com/shobi/raydar-backend/internal/domain"
	"github.com/shobi/raydar-backend/internal/httputil"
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
	txns.Get("/", h.List)
	txns.Get("/search", h.Search)
	txns.Get("/review-queue", h.ListReviewQueue)
	txns.Get("/:id", h.Get)
	txns.Post("/:id/review", h.Review)
}

// --- Response DTOs ---

type transactionResponse struct {
	ID                    string   `json:"id"`
	UserID                string   `json:"user_id"`
	SenderConfigurationID string   `json:"sender_configuration_id"`
	EmailMessageID        string   `json:"email_message_id"`
	Amount                float64  `json:"amount"`
	OriginalCurrency      string   `json:"original_currency"`
	ConvertedAmount       *float64 `json:"converted_amount,omitempty"`
	ConvertedCurrency     *string  `json:"converted_currency,omitempty"`
	ExchangeRate          *float64 `json:"exchange_rate,omitempty"`
	ExchangeRateSource    *string  `json:"exchange_rate_source,omitempty"`
	RateTimestamp         *string  `json:"rate_timestamp,omitempty"`
	CurrencySymbol        string  `json:"currency_symbol"`
	DecimalPlaces         int     `json:"decimal_places"`
	RawMerchantName       *string  `json:"raw_merchant_name,omitempty"`
	MerchantName          *string  `json:"merchant_name,omitempty"`
	Description           *string  `json:"description,omitempty"`
	TransactionDate       string   `json:"transaction_date"`
	Category              string   `json:"category"`
	Subcategory           *string  `json:"subcategory,omitempty"`
	PaymentMethod         string   `json:"payment_method"`
	IsRecurring           bool     `json:"is_recurring"`
	TransactionType       string   `json:"transaction_type"`
	ConfidenceScore       float64  `json:"confidence_score"`
	ParsingMethod         string   `json:"parsing_method"`
	ReviewStatus          string   `json:"review_status"`
	CorrectedCategory     *string  `json:"corrected_category,omitempty"`
	CorrectedAmount       *float64 `json:"corrected_amount,omitempty"`
	ReviewedAt            *string  `json:"reviewed_at,omitempty"`
	CreatedAt             string   `json:"created_at"`
	UpdatedAt             string   `json:"updated_at"`
}

type listResponse struct {
	Transactions []transactionResponse `json:"transactions"`
	Pagination   httputil.Pagination   `json:"pagination"`
}

func formatTimePtr(t *time.Time) *string {
	if t == nil {
		return nil
	}
	s := t.Format(time.RFC3339)
	return &s
}

func toTransactionResponse(txn *domain.Transaction) transactionResponse {
	return transactionResponse{
		ID:                    txn.ID,
		UserID:                txn.UserID,
		SenderConfigurationID: txn.SenderConfigurationID,
		EmailMessageID:        txn.EmailMessageID,
		Amount:                txn.Amount,
		OriginalCurrency:      txn.OriginalCurrency,
		ConvertedAmount:       txn.ConvertedAmount,
		ConvertedCurrency:     txn.ConvertedCurrency,
		ExchangeRate:          txn.ExchangeRate,
		ExchangeRateSource:    txn.ExchangeRateSource,
		RateTimestamp:         formatTimePtr(txn.RateTimestamp),
		CurrencySymbol:        txn.CurrencySymbol,
		DecimalPlaces:         txn.DecimalPlaces,
		RawMerchantName:       txn.RawMerchantName,
		MerchantName:          txn.MerchantName,
		Description:           txn.Description,
		TransactionDate:       txn.TransactionDate.Format(time.RFC3339),
		Category:              txn.Category,
		Subcategory:           txn.Subcategory,
		PaymentMethod:         txn.PaymentMethod,
		IsRecurring:           txn.IsRecurring,
		TransactionType:       txn.TransactionType,
		ConfidenceScore:       txn.ConfidenceScore,
		ParsingMethod:         txn.ParsingMethod,
		ReviewStatus:          txn.ReviewStatus,
		CorrectedCategory:     txn.CorrectedCategory,
		CorrectedAmount:       txn.CorrectedAmount,
		ReviewedAt:            formatTimePtr(txn.ReviewedAt),
		CreatedAt:             txn.CreatedAt.Format(time.RFC3339),
		UpdatedAt:             txn.UpdatedAt.Format(time.RFC3339),
	}
}

type reviewRequest struct {
	Action            string   `json:"action" validate:"required"`
	CorrectedCategory *string  `json:"corrected_category" validate:"omitempty,min=1"`
	CorrectedAmount   *float64 `json:"corrected_amount" validate:"omitempty,gt=0"`
	CorrectedMerchant *string  `json:"corrected_merchant" validate:"omitempty,min=1"`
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
		f, err := strconv.ParseFloat(v, 64)
		if err != nil {
			return filters, fmt.Errorf("invalid min_amount")
		}
		filters.MinAmount = &f
	}
	if v := c.Query("max_amount"); v != "" {
		f, err := strconv.ParseFloat(v, 64)
		if err != nil {
			return filters, fmt.Errorf("invalid max_amount")
		}
		filters.MaxAmount = &f
	}

	return filters, nil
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
		status, body := httputil.MapProviderError(provErr)
		return httputil.NoCacheJSON(c, status, body)
	}

	transactions := make([]transactionResponse, len(items))
	for i := range items {
		transactions[i] = toTransactionResponse(&items[i])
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
		status, body := httputil.MapProviderError(provErr)
		return httputil.NoCacheJSON(c, status, body)
	}

	transactions := make([]transactionResponse, len(items))
	for i := range items {
		transactions[i] = toTransactionResponse(&items[i])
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
		status, body := httputil.MapProviderError(provErr)
		return httputil.NoCacheJSON(c, status, body)
	}

	return httputil.NoCacheJSON(c, http.StatusOK, toTransactionResponse(txn))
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

	params := domain.ReviewTransactionParams{
		Action:            action,
		CorrectedCategory: req.CorrectedCategory,
		CorrectedAmount:   req.CorrectedAmount,
		CorrectedMerchant: req.CorrectedMerchant,
	}

	txn, provErr := h.service.Review(c.Context(), user.ID, id, params)
	if provErr != nil {
		status, body := httputil.MapProviderError(provErr)
		return httputil.NoCacheJSON(c, status, body)
	}

	return httputil.NoCacheJSON(c, http.StatusOK, toTransactionResponse(txn))
}

func (h *Handler) ListReviewQueue(c *fiber.Ctx) error {
	user := c.Locals("user").(*domain.AuthUser)
	pp := httputil.ParsePagination(c)

	if err := httputil.ValidateScoreCursor(pp.Cursor); err != nil {
		return httputil.NoCacheJSON(c, http.StatusBadRequest, httputil.ErrorResponse{
			Error: httputil.ErrorBody{Code: "VALIDATION_ERROR", Message: "invalid cursor"},
		})
	}

	items, hasMore, total, provErr := h.service.ListReviewQueue(c.Context(), user.ID, pp.Cursor, pp.Limit)
	if provErr != nil {
		status, body := httputil.MapProviderError(provErr)
		return httputil.NoCacheJSON(c, status, body)
	}

	transactions := make([]transactionResponse, len(items))
	for i := range items {
		transactions[i] = toTransactionResponse(&items[i])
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
