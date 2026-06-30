package submission

import (
	"net/http"
	"time"

	"github.com/gofiber/fiber/v2"

	"github.com/shobi/raydar-backend/internal/domain"
	"github.com/shobi/raydar-backend/internal/httputil"
	"github.com/shobi/raydar-backend/internal/service"
)

type Handler struct {
	svc *service.TemplateSubmissionService
}

func NewHandler(svc *service.TemplateSubmissionService) *Handler {
	return &Handler{svc: svc}
}

func (h *Handler) RegisterRoutes(router fiber.Router, middleware ...fiber.Handler) {
	g := router.Group("/submissions", middleware...)
	g.Get("/", h.List)
	g.Get("/:id", h.Get)
	g.Post("/:id/test", h.Test)
	g.Post("/:id/approve", h.Approve)
	g.Post("/:id/reject", h.Reject)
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

type testRequest struct {
	EmailIndex *int         `json:"email_index"`
	Rules      rulesRequest `json:"rules" validate:"required"`
}

type approveRequest struct {
	BankEmail       string       `json:"bank_email"       validate:"required,email"`
	LogoURL         *string      `json:"logo_url"`
	CategoryDefault *string      `json:"category_default"`
	Regions         []string     `json:"regions"`
	Rules           rulesRequest `json:"rules"            validate:"required"`
	Types           []string     `json:"types"            validate:"required,min=1"`
}

type rejectRequest struct {
	Reason string `json:"reason" validate:"required,max=500"`
}

// --- Response DTOs ---

type emailResponse struct {
	ID          string  `json:"id"`
	Subject     string  `json:"subject"`
	Body        string  `json:"body"`
	BankEmail   string  `json:"bank_email"`
	ReceivedAt  *string `json:"received_at"`
}

type submissionResponse struct {
	ID              string          `json:"id"`
	BankName        string          `json:"bank_name"`
	Country         string          `json:"country"`
	TransactionType string          `json:"transaction_type"`
	Status          string          `json:"status"`
	SubmittedAt     string          `json:"submitted_at"`
	ReviewedAt      *string         `json:"reviewed_at"`
	ReviewedByEmail *string         `json:"reviewed_by_email"`
	RejectionReason *string         `json:"rejection_reason"`
	Emails          []emailResponse `json:"emails"`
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

func toSubmissionResponse(s *domain.TemplateSubmission) submissionResponse {
	emails := make([]emailResponse, len(s.Emails))
	for i, e := range s.Emails {
		var recAt *string
		if e.ReceivedAt != nil {
			formatted := e.ReceivedAt.Format(time.RFC3339)
			recAt = &formatted
		}
		emails[i] = emailResponse{
			ID:          e.ID,
			Subject:     e.Subject,
			Body:        e.Body,
			BankEmail:   e.BankEmail,
			ReceivedAt:  recAt,
		}
	}
	var reviewedAt *string
	if s.ReviewedAt != nil {
		formatted := s.ReviewedAt.Format(time.RFC3339)
		reviewedAt = &formatted
	}
	return submissionResponse{
		ID:              s.ID,
		BankName:        s.BankName,
		Country:         s.Country,
		TransactionType: s.TransactionType,
		Status:          s.Status,
		SubmittedAt:     s.SubmittedAt.Format(time.RFC3339),
		ReviewedAt:      reviewedAt,
		ReviewedByEmail: s.ReviewedByEmail,
		RejectionReason: s.RejectionReason,
		Emails:          emails,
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
	sort := c.Query("sort", "submitted_at")
	order := c.Query("order", "desc")
	limit := c.QueryInt("limit", 20)
	offset := c.QueryInt("offset", 0)
	if limit > 100 {
		limit = 100
	}

	subs, total, provErr := h.svc.ListPending(c.Context(), sort, order, limit, offset)
	if provErr != nil {
		return httputil.WriteProviderError(c, provErr)
	}

	items := make([]submissionResponse, len(subs))
	for i := range subs {
		items[i] = toSubmissionResponse(&subs[i])
	}
	return httputil.NoCacheJSON(c, http.StatusOK, fiber.Map{
		"submissions": items,
		"total":       total,
	})
}

func (h *Handler) Get(c *fiber.Ctx) error {
	sub, provErr := h.svc.GetForAdmin(c.Context(), c.Params("id"))
	if provErr != nil {
		return httputil.WriteProviderError(c, provErr)
	}
	return httputil.NoCacheJSON(c, http.StatusOK, toSubmissionResponse(sub))
}

func (h *Handler) Test(c *fiber.Ctx) error {
	req, err := httputil.BindAndValidate[testRequest](c)
	if err != nil {
		return nil
	}
	emailIndex := 0
	if req.EmailIndex != nil {
		emailIndex = *req.EmailIndex
	}

	extracted, provErr := h.svc.TestSubmissionRules(c.Context(), c.Params("id"), emailIndex, toRules(req.Rules))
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

func (h *Handler) Approve(c *fiber.Ctx) error {
	req, err := httputil.BindAndValidate[approveRequest](c)
	if err != nil {
		return nil
	}

	adminEmail := c.Locals("user").(*domain.AuthUser).Email

	templates, provErr := h.svc.AdminApprove(c.Context(), c.Params("id"), adminEmail, service.AdminApproveInput{
		BankEmail:       req.BankEmail,
		LogoURL:         req.LogoURL,
		CategoryDefault: req.CategoryDefault,
		Regions:         req.Regions,
		Rules:           toRules(req.Rules),
		Types:           req.Types,
	})
	if provErr != nil {
		return httputil.WriteProviderError(c, provErr)
	}

	type tplSummary struct {
		ID              string `json:"id"`
		TransactionType string `json:"transaction_type"`
	}
	summaries := make([]tplSummary, len(templates))
	for i, t := range templates {
		summaries[i] = tplSummary{ID: t.ID, TransactionType: t.TransactionType}
	}
	return httputil.NoCacheJSON(c, http.StatusOK, fiber.Map{"templates": summaries})
}

func (h *Handler) Reject(c *fiber.Ctx) error {
	req, err := httputil.BindAndValidate[rejectRequest](c)
	if err != nil {
		return nil
	}

	adminEmail := c.Locals("user").(*domain.AuthUser).Email

	if provErr := h.svc.AdminReject(c.Context(), c.Params("id"), adminEmail, req.Reason); provErr != nil {
		return httputil.WriteProviderError(c, provErr)
	}
	return c.SendStatus(http.StatusNoContent)
}
