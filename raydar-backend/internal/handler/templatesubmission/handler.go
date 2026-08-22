// Package templatesubmission exposes the forward-based bank template intake.
// Endpoints (all behind auth):
//
//	POST   /templates/submissions/intents      — create intent (rate-limited)
//	GET    /templates/submissions/coverage     — banks with taken transaction types
//	GET    /templates/submissions/:id          — read one
//	GET    /templates/submissions/mine         — list caller's submissions
//	POST   /templates/submissions/:id/confirm  — flip to pending
//	DELETE /templates/submissions/:id          — discard
package templatesubmission

import (
	"net/http"
	"time"

	"github.com/gofiber/fiber/v2"

	"github.com/shobi/raydar-backend/internal/domain"
	"github.com/shobi/raydar-backend/internal/httputil"
	"github.com/shobi/raydar-backend/internal/service"
)

type Handler struct {
	service *service.TemplateSubmissionService
}

func NewHandler(svc *service.TemplateSubmissionService) *Handler {
	return &Handler{service: svc}
}

// intentRL caps how often a user can create new intents (token pollution).
func (h *Handler) RegisterRoutes(router fiber.Router, requireAuth, gate, intentRL fiber.Handler) {
	g := router.Group("/templates/submissions", requireAuth, gate)
	g.Post("/intents", intentRL, h.CreateIntent)
	// /mine and /coverage MUST precede /:id — fiber matches in registration order.
	g.Get("/mine", h.ListMine)
	g.Get("/coverage", h.Coverage)
	g.Get("/:id", h.Get)
	g.Post("/:id/confirm", h.Confirm)
	g.Delete("/:id", h.Discard)
}

// --- Request / Response DTOs ---

type createIntentRequest struct {
	BankName        string `json:"bank_name"        validate:"required,min=1,max=200"`
	TransactionType string `json:"transaction_type" validate:"required,oneof=debit credit reversal"`
}

type sampleEmailResponse struct {
	ID                string                   `json:"id"`
	Subject           string                   `json:"subject"`
	Body              string                   `json:"body"`
	BankEmail         string                   `json:"bank_email,omitempty"`
	ReceivedAt        *time.Time               `json:"received_at,omitempty"`
	RedactionMetadata domain.RedactionMetadata `json:"redaction_metadata"`
}

type submissionResponse struct {
	ID              string                `json:"id"`
	BankName        string                `json:"bank_name"`
	TransactionType string                `json:"transaction_type"`
	Status          string                `json:"status"`
	Token           string                `json:"submission_token"`
	TokenExpiresAt  time.Time             `json:"token_expires_at"`
	SubmittedAt     time.Time             `json:"submitted_at"`
	ReviewedAt      *time.Time            `json:"reviewed_at,omitempty"`
	RejectionReason *string               `json:"rejection_reason,omitempty"`
	SampleEmails    []sampleEmailResponse `json:"sample_emails"`
}

type listMineResponse struct {
	Submissions []submissionResponse `json:"submissions"`
}

type takenTypeResponse struct {
	Type   string `json:"type"`
	Status string `json:"status"` // live | in_review
}

type bankCoverageResponse struct {
	BankName string              `json:"bank_name"`
	LogoURL  *string             `json:"logo_url,omitempty"`
	Taken    []takenTypeResponse `json:"taken"`
}

type coverageResponse struct {
	Banks []bankCoverageResponse `json:"banks"`
}

func toSampleEmailResponses(emails []domain.TemplateSubmissionEmail) []sampleEmailResponse {
	out := make([]sampleEmailResponse, len(emails))
	for i, e := range emails {
		out[i] = sampleEmailResponse{
			ID:                e.ID,
			Subject:           e.Subject,
			Body:              e.Body,
			BankEmail:         e.BankEmail,
			ReceivedAt:        e.ReceivedAt,
			RedactionMetadata: e.RedactionMetadata,
		}
	}
	return out
}

func toSubmissionResponse(s *domain.TemplateSubmission) submissionResponse {
	return submissionResponse{
		ID:              s.ID,
		BankName:        s.BankName,
		TransactionType: s.TransactionType,
		Status:          s.Status,
		Token:           s.Token,
		TokenExpiresAt:  s.TokenExpiresAt,
		SubmittedAt:     s.SubmittedAt,
		ReviewedAt:      s.ReviewedAt,
		RejectionReason: s.RejectionReason,
		SampleEmails:    toSampleEmailResponses(s.Emails),
	}
}

// --- Handlers ---

func (h *Handler) CreateIntent(c *fiber.Ctx) error {
	req, err := httputil.BindAndValidate[createIntentRequest](c)
	if err != nil {
		return nil
	}
	user := c.Locals("user").(*domain.AuthUser)

	sub, provErr := h.service.CreateIntent(c.UserContext(), user.ID, domain.CreateIntentParams{
		BankName:        req.BankName,
		TransactionType: req.TransactionType,
	})
	if provErr != nil {
		return httputil.WriteProviderError(c, provErr)
	}
	return httputil.NoCacheJSON(c, http.StatusCreated, toSubmissionResponse(sub))
}

func (h *Handler) Get(c *fiber.Ctx) error {
	user := c.Locals("user").(*domain.AuthUser)
	sub, provErr := h.service.Get(c.UserContext(), user.ID, c.Params("id"))
	if provErr != nil {
		return httputil.WriteProviderError(c, provErr)
	}
	return httputil.NoCacheJSON(c, http.StatusOK, toSubmissionResponse(sub))
}

func (h *Handler) Confirm(c *fiber.Ctx) error {
	user := c.Locals("user").(*domain.AuthUser)
	sub, provErr := h.service.Confirm(c.UserContext(), user.ID, c.Params("id"))
	if provErr != nil {
		return httputil.WriteProviderError(c, provErr)
	}
	return httputil.NoCacheJSON(c, http.StatusOK, toSubmissionResponse(sub))
}

func (h *Handler) Discard(c *fiber.Ctx) error {
	user := c.Locals("user").(*domain.AuthUser)
	if provErr := h.service.Discard(c.UserContext(), user.ID, c.Params("id")); provErr != nil {
		return httputil.WriteProviderError(c, provErr)
	}
	return c.SendStatus(http.StatusNoContent)
}

func (h *Handler) ListMine(c *fiber.Ctx) error {
	user := c.Locals("user").(*domain.AuthUser)
	submissions, provErr := h.service.ListMine(c.UserContext(), user.ID)
	if provErr != nil {
		return httputil.WriteProviderError(c, provErr)
	}
	out := make([]submissionResponse, len(submissions))
	for i := range submissions {
		out[i] = toSubmissionResponse(&submissions[i])
	}
	return httputil.NoCacheJSON(c, http.StatusOK, listMineResponse{Submissions: out})
}

func (h *Handler) Coverage(c *fiber.Ctx) error {
	banks, provErr := h.service.Coverage(c.UserContext())
	if provErr != nil {
		return httputil.WriteProviderError(c, provErr)
	}
	out := make([]bankCoverageResponse, len(banks))
	for i, b := range banks {
		taken := make([]takenTypeResponse, len(b.Taken))
		for j, t := range b.Taken {
			taken[j] = takenTypeResponse{Type: t.Type, Status: t.Status}
		}
		out[i] = bankCoverageResponse{BankName: b.BankName, LogoURL: b.LogoURL, Taken: taken}
	}
	return httputil.NoCacheJSON(c, http.StatusOK, coverageResponse{Banks: out})
}
