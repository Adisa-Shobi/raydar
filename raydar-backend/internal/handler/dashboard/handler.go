package dashboard

import (
	"log/slog"
	"net/http"
	"time"

	"github.com/gofiber/fiber/v2"

	"github.com/shobi/raydar-backend/internal/domain"
	"github.com/shobi/raydar-backend/internal/httputil"
	"github.com/shobi/raydar-backend/internal/service"
)

// Handler serves the dashboard endpoints.
type Handler struct {
	service *service.TransactionService
	logger  *slog.Logger
}

// NewHandler creates a new dashboard handler.
func NewHandler(svc *service.TransactionService, logger *slog.Logger) *Handler {
	return &Handler{service: svc, logger: logger}
}

// RegisterRoutes adds dashboard routes to the router.
func (h *Handler) RegisterRoutes(router fiber.Router, requireAuth fiber.Handler) {
	dash := router.Group("/dashboard", requireAuth)
	dash.Get("/overview", h.Overview)
}

// --- Response DTOs ---

type overviewResponse struct {
	CurrentMonthSpending        monthSpendingResponse `json:"current_month_spending"`
	PreviousMonthSpending       monthSpendingResponse `json:"previous_month_spending"`
	MonthOverMonthChangePercent float64               `json:"month_over_month_change_percent"`
	CategoryBreakdown           []categoryResponse    `json:"category_breakdown"`
	RecentTransactions          []transactionResponse `json:"recent_transactions"`
	PendingReviewCount          int                   `json:"pending_review_count"`
}

type monthSpendingResponse struct {
	Total          float64 `json:"total"`
	Currency       string  `json:"currency"`
	CurrencySymbol string  `json:"currency_symbol"`
	DecimalPlaces  int     `json:"decimal_places"`
}

type categoryResponse struct {
	Category       string  `json:"category"`
	Amount         float64 `json:"amount"`
	Percentage     float64 `json:"percentage"`
	Currency       string  `json:"currency"`
	CurrencySymbol string  `json:"currency_symbol"`
	DecimalPlaces  int     `json:"decimal_places"`
}

type transactionResponse struct {
	ID                string   `json:"id"`
	MerchantName      *string  `json:"merchant_name,omitempty"`
	Category          string   `json:"category"`
	Amount            float64  `json:"amount"`
	OriginalCurrency  string   `json:"original_currency"`
	ConvertedAmount   *float64 `json:"converted_amount,omitempty"`
	ConvertedCurrency *string  `json:"converted_currency,omitempty"`
	CurrencySymbol    string   `json:"currency_symbol"`
	ConfidenceScore   float64  `json:"confidence_score"`
	TransactionDate   string   `json:"transaction_date"`
	ReviewStatus      string   `json:"review_status"`
	DecimalPlaces     int      `json:"decimal_places"`
}

func toTransactionResponse(txn *domain.Transaction) transactionResponse {
	return transactionResponse{
		ID:                txn.ID,
		MerchantName:      txn.MerchantName,
		Category:          txn.Category,
		Amount:            txn.Amount,
		OriginalCurrency:  txn.OriginalCurrency,
		ConvertedAmount:   txn.ConvertedAmount,
		ConvertedCurrency: txn.ConvertedCurrency,
		CurrencySymbol:    txn.CurrencySymbol,
		ConfidenceScore:   txn.ConfidenceScore,
		TransactionDate:   txn.TransactionDate.Format(time.RFC3339),
		ReviewStatus:      txn.ReviewStatus,
		DecimalPlaces:     txn.DecimalPlaces,
	}
}

func toOverviewResponse(o *domain.DashboardOverview) overviewResponse {
	categories := make([]categoryResponse, 0, len(o.CategoryBreakdown))
	for _, cb := range o.CategoryBreakdown {
		categories = append(categories, categoryResponse{
			Category:       cb.Category,
			Amount:         cb.Amount,
			Percentage:     cb.Percentage,
			Currency:       cb.Currency,
			CurrencySymbol: cb.CurrencySymbol,
			DecimalPlaces:  cb.DecimalPlaces,
		})
	}

	transactions := make([]transactionResponse, 0, len(o.RecentTransactions))
	for i := range o.RecentTransactions {
		transactions = append(transactions, toTransactionResponse(&o.RecentTransactions[i]))
	}

	return overviewResponse{
		CurrentMonthSpending: monthSpendingResponse{
			Total:          o.CurrentMonthSpending.Total,
			Currency:       o.CurrentMonthSpending.Currency,
			CurrencySymbol: o.CurrentMonthSpending.CurrencySymbol,
			DecimalPlaces:  o.CurrentMonthSpending.DecimalPlaces,
		},
		PreviousMonthSpending: monthSpendingResponse{
			Total:          o.PreviousMonthSpending.Total,
			Currency:       o.PreviousMonthSpending.Currency,
			CurrencySymbol: o.PreviousMonthSpending.CurrencySymbol,
			DecimalPlaces:  o.PreviousMonthSpending.DecimalPlaces,
		},
		MonthOverMonthChangePercent: o.MonthOverMonthChangePercent,
		CategoryBreakdown:           categories,
		RecentTransactions:          transactions,
		PendingReviewCount:          o.PendingReviewCount,
	}
}

// --- Handlers ---

// Overview returns the dashboard overview data.
func (h *Handler) Overview(c *fiber.Ctx) error {
	user := c.Locals("user").(*domain.AuthUser)

	overview, provErr := h.service.GetDashboardOverview(c.Context(), user.ID)
	if provErr != nil {
		status, body := httputil.MapProviderError(provErr)
		return httputil.NoCacheJSON(c, status, body)
	}

	return httputil.NoCacheJSON(c, http.StatusOK, toOverviewResponse(overview))
}
