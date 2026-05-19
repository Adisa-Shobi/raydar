// Package templatesubmission exposes the forward-based bank template intake.
// Endpoints (all behind auth):
//
//	POST   /templates/submissions/intents      — create intent (rate-limited)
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
func (h *Handler) RegisterRoutes(router fiber.Router, requireAuth, intentRL fiber.Handler) {
	g := router.Group("/templates/submissions", requireAuth)
	g.Post("/intents", intentRL, h.CreateIntent)
	// /mine MUST precede /:id — fiber matches in registration order.
	g.Get("/mine", h.ListMine)
	g.Get("/:id", h.Get)
	g.Post("/:id/confirm", h.Confirm)
	g.Delete("/:id", h.Discard)
}

// --- Request / Response DTOs ---

type createIntentRequest struct {
	BankName string `json:"bank_name" validate:"required,min=1,max=200"`
	// Country where the bank operates (ISO 3166-1 alpha-2).
	Country string `json:"country" validate:"required,iso3166_1_alpha2"`
}

type sampleEmailResponse struct {
	ID                string                   `json:"id"`
	Subject           string                   `json:"subject"`
	Body              string                   `json:"body"`
	SenderEmail       string                   `json:"sender_email,omitempty"`
	ReceivedAt        *time.Time               `json:"received_at,omitempty"`
	RedactionMetadata domain.RedactionMetadata `json:"redaction_metadata"`
}

type submissionResponse struct {
	ID             string                `json:"id"`
	BankName       string                `json:"bank_name"`
	Country        string                `json:"country"`
	Status         string                `json:"status"`
	Token          string                `json:"submission_token"`
	TokenExpiresAt time.Time             `json:"token_expires_at"`
	SubmittedAt    time.Time             `json:"submitted_at"`
	ReviewedAt     *time.Time            `json:"reviewed_at,omitempty"`
	SampleEmails   []sampleEmailResponse `json:"sample_emails"`
}

type listMineResponse struct {
	Submissions []submissionResponse `json:"submissions"`
}

func toSampleEmailResponses(emails []domain.TemplateSubmissionEmail) []sampleEmailResponse {
	out := make([]sampleEmailResponse, len(emails))
	for i, e := range emails {
		out[i] = sampleEmailResponse{
			ID:                e.ID,
			Subject:           e.Subject,
			Body:              e.Body,
			SenderEmail:       e.SenderEmail,
			ReceivedAt:        e.ReceivedAt,
			RedactionMetadata: e.RedactionMetadata,
		}
	}
	return out
}

func toSubmissionResponse(s *domain.TemplateSubmission) submissionResponse {
	return submissionResponse{
		ID:             s.ID,
		BankName:       s.BankName,
		Country:        s.Country,
		Status:         s.Status,
		Token:          s.Token,
		TokenExpiresAt: s.TokenExpiresAt,
		SubmittedAt:    s.SubmittedAt,
		ReviewedAt:     s.ReviewedAt,
		SampleEmails:   toSampleEmailResponses(s.Emails),
	}
}

// --- Handlers ---

func (h *Handler) CreateIntent(c *fiber.Ctx) error {
	req, err := httputil.BindAndValidate[createIntentRequest](c)
	if err != nil {
		return nil
	}
	user := c.Locals("user").(*domain.AuthUser)

	sub, provErr := h.service.CreateIntent(c.Context(), user.ID, domain.CreateIntentParams{
		BankName: req.BankName,
		Country:  req.Country,
	})
	if provErr != nil {
		status, body := httputil.MapProviderError(provErr)
		return httputil.NoCacheJSON(c, status, body)
	}
	return httputil.NoCacheJSON(c, http.StatusCreated, toSubmissionResponse(sub))
}

func (h *Handler) Get(c *fiber.Ctx) error {
	user := c.Locals("user").(*domain.AuthUser)
	sub, provErr := h.service.Get(c.Context(), user.ID, c.Params("id"))
	if provErr != nil {
		status, body := httputil.MapProviderError(provErr)
		return httputil.NoCacheJSON(c, status, body)
	}
	return httputil.NoCacheJSON(c, http.StatusOK, toSubmissionResponse(sub))
}

func (h *Handler) Confirm(c *fiber.Ctx) error {
	user := c.Locals("user").(*domain.AuthUser)
	sub, provErr := h.service.Confirm(c.Context(), user.ID, c.Params("id"))
	if provErr != nil {
		status, body := httputil.MapProviderError(provErr)
		return httputil.NoCacheJSON(c, status, body)
	}
	return httputil.NoCacheJSON(c, http.StatusOK, toSubmissionResponse(sub))
}

func (h *Handler) Discard(c *fiber.Ctx) error {
	user := c.Locals("user").(*domain.AuthUser)
	if provErr := h.service.Discard(c.Context(), user.ID, c.Params("id")); provErr != nil {
		status, body := httputil.MapProviderError(provErr)
		return httputil.NoCacheJSON(c, status, body)
	}
	return c.SendStatus(http.StatusNoContent)
}

func (h *Handler) ListMine(c *fiber.Ctx) error {
	user := c.Locals("user").(*domain.AuthUser)
	submissions, provErr := h.service.ListMine(c.Context(), user.ID)
	if provErr != nil {
		status, body := httputil.MapProviderError(provErr)
		return httputil.NoCacheJSON(c, status, body)
	}
	out := make([]submissionResponse, len(submissions))
	for i := range submissions {
		out[i] = toSubmissionResponse(&submissions[i])
	}
	return httputil.NoCacheJSON(c, http.StatusOK, listMineResponse{Submissions: out})
}
