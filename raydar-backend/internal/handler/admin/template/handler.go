package template

import (
	"context"
	"net/http"

	"github.com/gofiber/fiber/v2"

	"github.com/shobi/raydar-backend/internal/domain"
	"github.com/shobi/raydar-backend/internal/handler/admin/dto"
	"github.com/shobi/raydar-backend/internal/httputil"
	"github.com/shobi/raydar-backend/internal/repository/parsingfailure"
	"github.com/shobi/raydar-backend/internal/service"
)

type parseFailureService interface {
	StatsForTemplate(ctx context.Context, templateID string) (parsingfailure.Stats, error)
}

type submissionNotifier interface {
	NotifyContributorPublished(ctx context.Context, submissionID, bankName string)
	NotifyContributorsForPublishedTemplate(ctx context.Context, templateID, bankName string)
}

// TemplateService is satisfied by service.TemplateService.
type TemplateService interface {
	Get(ctx context.Context, id string) (*domain.ParsingTemplate, *domain.ProviderError)
	List(ctx context.Context, regionCode, cursor string, limit int, publishedOnly bool) ([]domain.ParsingTemplate, bool, *domain.ProviderError)
	ListRegions(ctx context.Context) ([]domain.Region, *domain.ProviderError)
	FindByBankEmail(ctx context.Context, email string) (*domain.ParsingTemplate, *domain.ProviderError)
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
	g.Get("/by-bank", h.GetByBank)
	g.Get("/:id", h.Get)
	g.Get("/:id/stats", h.Stats)
	g.Post("/", h.Create)
	g.Patch("/:id", h.Update)
	g.Post("/:id/publish", h.Publish)
	g.Delete("/:id", h.Delete)
	g.Post("/:id/test", h.Test)
}

func (h *Handler) List(c *fiber.Ctx) error {
	pp := httputil.ParsePagination(c)
	if err := httputil.ValidateCursor(pp.Cursor); err != nil {
		return httputil.NoCacheJSON(c, http.StatusBadRequest, httputil.ErrorResponse{
			Error: httputil.ErrorBody{Code: "VALIDATION_ERROR", Message: "invalid cursor"},
		})
	}

	items, hasMore, provErr := h.service.List(c.UserContext(), c.Query("region"), pp.Cursor, pp.Limit, false)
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
	regions, provErr := h.service.ListRegions(c.UserContext())
	if provErr != nil {
		return httputil.WriteProviderError(c, provErr)
	}
	return httputil.NoCacheJSON(c, http.StatusOK, fiber.Map{"regions": regions})
}

func (h *Handler) Get(c *fiber.Ctx) error {
	t, provErr := h.service.Get(c.UserContext(), c.Params("id"))
	if provErr != nil {
		return httputil.WriteProviderError(c, provErr)
	}
	return httputil.NoCacheJSON(c, http.StatusOK, toTemplateResponse(t))
}

func (h *Handler) GetByBank(c *fiber.Ctx) error {
	email := c.Query("email")
	t, provErr := h.service.FindByBankEmail(c.UserContext(), domain.NormalizeBankEmail(email))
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

	created, provErr := h.service.Create(c.UserContext(), service.CreateTemplateInput{
		ProviderName:    req.ProviderName,
		BankEmail:       req.BankEmail,
		CategoryDefault: req.CategoryDefault,
		LogoURL:         req.LogoURL,
		Regions:         req.Regions,
		Rules:           dto.ToRules(req.Rules),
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

	updated, provErr := h.service.Update(c.UserContext(), c.Params("id"), service.UpdateTemplateInput{
		ProviderName:    req.ProviderName,
		CategoryDefault: req.CategoryDefault,
		LogoURL:         req.LogoURL,
		Regions:         req.Regions,
		Rules:           dto.ToRules(req.Rules),
	})
	if provErr != nil {
		return httputil.WriteProviderError(c, provErr)
	}
	return httputil.NoCacheJSON(c, http.StatusOK, toTemplateResponse(updated))
}

func (h *Handler) Publish(c *fiber.Ctx) error {
	id := c.Params("id")
	tpl, justPublished, provErr := h.service.Publish(c.UserContext(), id)
	if provErr != nil {
		return httputil.WriteProviderError(c, provErr)
	}
	if h.notifier != nil && justPublished {
		h.notifier.NotifyContributorsForPublishedTemplate(c.UserContext(), tpl.ID, tpl.ProviderName)
	}
	return httputil.NoCacheJSON(c, http.StatusOK, toTemplateResponse(tpl))
}

func (h *Handler) Delete(c *fiber.Ctx) error {
	if provErr := h.service.Delete(c.UserContext(), c.Params("id")); provErr != nil {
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

	extracted, provErr := h.service.Test(c.UserContext(), c.Params("id"), msg)
	if provErr != nil {
		return httputil.WriteProviderError(c, provErr)
	}

	return httputil.NoCacheJSON(c, http.StatusOK, testResponse{
		Amount:          extracted.Amount.String(),
		Currency:        extracted.Currency,
		MerchantName:    extracted.MerchantName,
		RawMerchantName: extracted.RawMerchantName,
		TransactionDate: extracted.TransactionDate,
		TransactionType: extracted.TransactionType,
		Description:     extracted.Description,
		Category:        extracted.Category,
		PaymentMethod:   extracted.PaymentMethod,
		IsRecurring:     extracted.IsRecurring,
		Confidence:      extracted.Confidence,
	})
}

func (h *Handler) Stats(c *fiber.Ctx) error {
	if _, provErr := h.service.Get(c.UserContext(), c.Params("id")); provErr != nil {
		return httputil.WriteProviderError(c, provErr)
	}

	stats, err := h.failures.StatsForTemplate(c.UserContext(), c.Params("id"))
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
