package template

import (
	"context"
	"encoding/json"
	"net/http"
	"time"

	"github.com/gofiber/fiber/v2"

	"github.com/shobi/raydar-backend/internal/domain"
	"github.com/shobi/raydar-backend/internal/httputil"
	"github.com/shobi/raydar-backend/internal/repository/parsingfailure"
	"github.com/shobi/raydar-backend/internal/service"
)

type parseFailureService interface {
	StatsForTemplate(ctx context.Context, templateID string) (parsingfailure.Stats, error)
}

type submissionNotifier interface {
	NotifyContributorPublished(ctx context.Context, submissionID, bankName string)
}

// TemplateService is satisfied by service.TemplateService.
type TemplateService interface {
	Get(ctx context.Context, id string) (*domain.ParsingTemplate, *domain.ProviderError)
	List(ctx context.Context, regionCode, cursor string, limit int, publishedOnly bool) ([]domain.ParsingTemplate, bool, *domain.ProviderError)
	ListRegions(ctx context.Context) ([]domain.Region, *domain.ProviderError)
	Create(ctx context.Context, input service.CreateTemplateInput) (*domain.ParsingTemplate, *domain.ProviderError)
	Update(ctx context.Context, id string, input service.UpdateTemplateInput) (*domain.ParsingTemplate, *domain.ProviderError)
	Publish(ctx context.Context, id string) (*domain.ParsingTemplate, bool, *domain.ProviderError)
	Delete(ctx context.Context, id string) *domain.ProviderError
	Test(ctx context.Context, id string, msg *domain.EmailMessage) (*domain.ExtractedTransaction, *domain.ProviderError)
}

type Handler struct {
	service  TemplateService
	failures parseFailureService
	notifier submissionNotifier
}

func NewHandler(svc TemplateService, failures parseFailureService, notifier submissionNotifier) *Handler {
	return &Handler{service: svc, failures: failures, notifier: notifier}
}

func (h *Handler) RegisterRoutes(router fiber.Router, middleware ...fiber.Handler) {
	g := router.Group("/templates", middleware...)
	g.Get("/", h.List)
	g.Get("/regions", h.ListRegions)
	g.Get("/:id", h.Get)
	g.Get("/:id/stats", h.Stats)
	g.Post("/", h.Create)
	g.Patch("/:id", h.Update)
	g.Post("/:id/publish", h.Publish)
	g.Delete("/:id", h.Delete)
	g.Post("/:id/test", h.Test)
}

// --- Request DTOs ---

type rulesRequest struct {
	AmountPattern      string                    `json:"amount_pattern"      validate:"required"`
	MerchantExtraction domain.MerchantExtraction `json:"merchant_extraction"`
	DateFormats        []string                  `json:"date_formats"`
	Currency           *string                   `json:"currency"`
	CurrencyPattern    *string                   `json:"currency_pattern"`
	TypePattern        *string                   `json:"type_pattern"`
	TypeDefault        *string                   `json:"type_default"`
}

type createRequest struct {
	ProviderName    string       `json:"provider_name"    validate:"required"`
	BankEmail       string       `json:"bank_email"       validate:"required,email"`
	CategoryDefault *string      `json:"category_default"`
	LogoURL         *string      `json:"logo_url"`
	Regions         []string     `json:"regions"`
	Rules           rulesRequest `json:"rules"            validate:"required"`
}

type updateRequest struct {
	ProviderName    string       `json:"provider_name"    validate:"required"`
	CategoryDefault *string      `json:"category_default"`
	LogoURL         *string      `json:"logo_url"`
	Regions         []string     `json:"regions"`
	Rules           rulesRequest `json:"rules"            validate:"required"`
}

// testRequest mirrors domain.EmailMessage so the test endpoint runs under
// identical conditions to the real ingestion pipeline.
type testRequest struct {
	From       string    `json:"from"        validate:"required"`
	Subject    string    `json:"subject"`
	Body       string    `json:"body"        validate:"required"`
	ReceivedAt time.Time `json:"received_at"`
}

// --- Response DTOs ---

type templateResponse struct {
	ID              string          `json:"id"`
	ProviderName    string          `json:"provider_name"`
	BankEmail       string          `json:"bank_email"`
	Version         int             `json:"version"`
	IsCurrent       bool            `json:"is_current"`
	IsPublished     bool            `json:"is_published"`
	CategoryDefault *string         `json:"category_default,omitempty"`
	LogoURL         *string         `json:"logo_url,omitempty"`
	Regions         []string        `json:"regions"`
	Rules           json.RawMessage `json:"rules"`
	CreatedAt       string          `json:"created_at"`
}

type testResponse struct {
	Amount          float64   `json:"amount"`
	Currency        string    `json:"currency"`
	MerchantName    string    `json:"merchant_name"`
	RawMerchantName string    `json:"raw_merchant_name"`
	TransactionDate time.Time `json:"transaction_date"`
	TransactionType string    `json:"transaction_type"`
	Description     string    `json:"description"`
	Confidence      float64   `json:"confidence"`
}

type failureResponse struct {
	ID              string    `json:"id"`
	EmailMessageID  string    `json:"email_message_id"`
	ErrorType       string    `json:"error_type"`
	ErrorMessage    string    `json:"error_message"`
	CreatedAt       time.Time `json:"created_at"`
}

type statsResponse struct {
	TotalParsed    int               `json:"total_parsed"`
	Corrected      int               `json:"corrected"`
	Rejected       int               `json:"rejected"`
	CorrectionRate float64           `json:"correction_rate"`
	RejectionRate  float64           `json:"rejection_rate"`
	Failures7d     int               `json:"failures_7d"`
	Failures30d    int               `json:"failures_30d"`
	RecentFailures []failureResponse `json:"recent_failures"`
}

func toTemplateResponse(t *domain.ParsingTemplate) templateResponse {
	regions := t.Regions
	if regions == nil {
		regions = []string{}
	}
	return templateResponse{
		ID:              t.ID,
		ProviderName:    t.ProviderName,
		BankEmail:       t.BankEmail,
		Version:         t.Version,
		IsCurrent:       t.IsCurrent,
		IsPublished:     t.IsPublished,
		CategoryDefault: t.CategoryDefault,
		LogoURL:         t.LogoURL,
		Regions:         regions,
		Rules:           t.ParsingRules,
		CreatedAt:       t.CreatedAt.Format(time.RFC3339),
	}
}

func toFailureResponse(f parsingfailure.Failure) failureResponse {
	return failureResponse{
		ID:             f.ID,
		EmailMessageID: f.EmailMessageID,
		ErrorType:      f.ErrorType,
		ErrorMessage:   f.ErrorMessage,
		CreatedAt:      f.CreatedAt,
	}
}

func toRules(r rulesRequest) domain.ParsingRules {
	return domain.ParsingRules{
		AmountPattern:      r.AmountPattern,
		MerchantExtraction: r.MerchantExtraction,
		DateFormats:        r.DateFormats,
		Currency:           r.Currency,
		CurrencyPattern:    r.CurrencyPattern,
		TypePattern:        r.TypePattern,
		TypeDefault:        r.TypeDefault,
	}
}

// --- Handlers ---

func (h *Handler) List(c *fiber.Ctx) error {
	pp := httputil.ParsePagination(c)
	if err := httputil.ValidateCursor(pp.Cursor); err != nil {
		return httputil.NoCacheJSON(c, http.StatusBadRequest, httputil.ErrorResponse{
			Error: httputil.ErrorBody{Code: "VALIDATION_ERROR", Message: "invalid cursor"},
		})
	}

	items, hasMore, provErr := h.service.List(c.Context(), c.Query("region"), pp.Cursor, pp.Limit, false)
	if provErr != nil {
		return httputil.WriteProviderError(c, provErr)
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

	return httputil.NoCacheJSON(c, http.StatusOK, fiber.Map{
		"templates":  templates,
		"pagination": httputil.Pagination{Cursor: cursor, HasMore: hasMore, Limit: pp.Limit},
	})
}

func (h *Handler) ListRegions(c *fiber.Ctx) error {
	regions, provErr := h.service.ListRegions(c.Context())
	if provErr != nil {
		return httputil.WriteProviderError(c, provErr)
	}
	return httputil.NoCacheJSON(c, http.StatusOK, fiber.Map{"regions": regions})
}

func (h *Handler) Get(c *fiber.Ctx) error {
	t, provErr := h.service.Get(c.Context(), c.Params("id"))
	if provErr != nil {
		return httputil.WriteProviderError(c, provErr)
	}
	return httputil.NoCacheJSON(c, http.StatusOK, toTemplateResponse(t))
}

func (h *Handler) Create(c *fiber.Ctx) error {
	req, err := httputil.BindAndValidate[createRequest](c)
	if err != nil {
		return nil
	}

	created, provErr := h.service.Create(c.Context(), service.CreateTemplateInput{
		ProviderName:    req.ProviderName,
		BankEmail:       req.BankEmail,
		CategoryDefault: req.CategoryDefault,
		LogoURL:         req.LogoURL,
		Regions:         req.Regions,
		Rules:           toRules(req.Rules),
		IsPublished:     true,
	})
	if provErr != nil {
		return httputil.WriteProviderError(c, provErr)
	}
	return httputil.NoCacheJSON(c, http.StatusCreated, toTemplateResponse(created))
}

func (h *Handler) Update(c *fiber.Ctx) error {
	req, err := httputil.BindAndValidate[updateRequest](c)
	if err != nil {
		return nil
	}

	updated, provErr := h.service.Update(c.Context(), c.Params("id"), service.UpdateTemplateInput{
		ProviderName:    req.ProviderName,
		CategoryDefault: req.CategoryDefault,
		LogoURL:         req.LogoURL,
		Regions:         req.Regions,
		Rules:           toRules(req.Rules),
	})
	if provErr != nil {
		return httputil.WriteProviderError(c, provErr)
	}
	return httputil.NoCacheJSON(c, http.StatusOK, toTemplateResponse(updated))
}

func (h *Handler) Publish(c *fiber.Ctx) error {
	id := c.Params("id")
	tpl, justPublished, provErr := h.service.Publish(c.Context(), id)
	if provErr != nil {
		return httputil.WriteProviderError(c, provErr)
	}
	if h.notifier != nil && justPublished && tpl.SourceSubmissionID != nil {
		h.notifier.NotifyContributorPublished(c.Context(), *tpl.SourceSubmissionID, tpl.ProviderName)
	}
	return httputil.NoCacheJSON(c, http.StatusOK, toTemplateResponse(tpl))
}

func (h *Handler) Delete(c *fiber.Ctx) error {
	if provErr := h.service.Delete(c.Context(), c.Params("id")); provErr != nil {
		return httputil.WriteProviderError(c, provErr)
	}
	return c.SendStatus(http.StatusNoContent)
}

func (h *Handler) Test(c *fiber.Ctx) error {
	req, err := httputil.BindAndValidate[testRequest](c)
	if err != nil {
		return nil
	}

	msg := &domain.EmailMessage{
		From:       req.From,
		Subject:    req.Subject,
		Body:       req.Body,
		ReceivedAt: req.ReceivedAt,
	}

	extracted, provErr := h.service.Test(c.Context(), c.Params("id"), msg)
	if provErr != nil {
		return httputil.WriteProviderError(c, provErr)
	}

	return httputil.NoCacheJSON(c, http.StatusOK, testResponse{
		Amount:          extracted.Amount,
		Currency:        extracted.Currency,
		MerchantName:    extracted.MerchantName,
		RawMerchantName: extracted.RawMerchantName,
		TransactionDate: extracted.TransactionDate,
		TransactionType: extracted.TransactionType,
		Description:     extracted.Description,
		Confidence:      extracted.Confidence,
	})
}

func (h *Handler) Stats(c *fiber.Ctx) error {
	if _, provErr := h.service.Get(c.Context(), c.Params("id")); provErr != nil {
		return httputil.WriteProviderError(c, provErr)
	}

	stats, err := h.failures.StatsForTemplate(c.Context(), c.Params("id"))
	if err != nil {
		return httputil.NoCacheJSON(c, http.StatusInternalServerError, httputil.ErrorResponse{
			Error: httputil.ErrorBody{Code: "INTERNAL_ERROR", Message: "failed to load stats"},
		})
	}

	failures := make([]failureResponse, len(stats.RecentFailures))
	for i, f := range stats.RecentFailures {
		failures[i] = toFailureResponse(f)
	}

	var correctionRate, rejectionRate float64
	if stats.TotalParsed > 0 {
		correctionRate = float64(stats.Corrected) / float64(stats.TotalParsed)
		rejectionRate = float64(stats.Rejected) / float64(stats.TotalParsed)
	}

	return httputil.NoCacheJSON(c, http.StatusOK, statsResponse{
		TotalParsed:    stats.TotalParsed,
		Corrected:      stats.Corrected,
		Rejected:       stats.Rejected,
		CorrectionRate: correctionRate,
		RejectionRate:  rejectionRate,
		Failures7d:     stats.Failures7d,
		Failures30d:    stats.Failures30d,
		RecentFailures: failures,
	})
}
