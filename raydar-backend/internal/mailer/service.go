package mailer

import (
	"context"
	"log/slog"

	"github.com/shobi/raydar-backend/internal/domain"
	provmailer "github.com/shobi/raydar-backend/internal/provider/mailer"
)

// Senders defines the role-based from addresses used by the mailer.
type Senders struct {
	Accounts string
	Team     string
	Updates  string
}

// Service sends transactional emails. It self-guards when email is unconfigured
// (nil provider or renderer): all methods become no-ops, matching the
// pre-facade behaviour of the per-method nil checks in the old senders.
type Service struct {
	provider provmailer.MailerProvider
	renderer *Renderer
	logger   *slog.Logger
	senders  Senders
}

// NewService constructs a Service. provider and renderer may be nil when email
// is not configured; the Service is always safe to call.
func NewService(provider provmailer.MailerProvider, renderer *Renderer, logger *slog.Logger, senders Senders) *Service {
	return &Service{provider: provider, renderer: renderer, logger: logger, senders: senders}
}

// send is the single nil-guard → render → send → log path for all senders.
func (s *Service) send(ctx context.Context, from, to, subject string, render func() (string, string, error)) {
	if s.provider == nil || s.renderer == nil {
		return
	}
	if from == "" {
		s.logger.ErrorContext(ctx, "failed to send email: missing from address", "subject", subject)
		return
	}
	html, text, err := render()
	if err != nil {
		s.logger.ErrorContext(ctx, "failed to render email", "subject", subject, "error", err)
		return
	}
	if _, provErr := s.provider.Send(ctx, domain.MailMessage{
		From:     from,
		To:       to,
		Subject:  subject,
		HTMLBody: html,
		TextBody: text,
	}); provErr != nil {
		s.logger.ErrorContext(ctx, "failed to send email", "subject", subject, "error", provErr)
	}
}

func (s *Service) SendEmailVerification(ctx context.Context, email, code string) {
	s.send(ctx, s.senders.Accounts, email, "Verify your Raydar email", func() (string, string, error) {
		return s.renderer.RenderEmailVerification(EmailVerificationData{Code: code})
	})
}

func (s *Service) SendPasswordReset(ctx context.Context, email, code string) {
	s.send(ctx, s.senders.Accounts, email, "Reset your Raydar password", func() (string, string, error) {
		return s.renderer.RenderPasswordReset(PasswordResetData{Code: code})
	})
}

func (s *Service) SendWelcome(ctx context.Context, email string) {
	s.send(ctx, s.senders.Team, email, "Welcome to Raydar", func() (string, string, error) {
		return s.renderer.RenderWelcome(WelcomeData{Email: email})
	})
}

func (s *Service) SendPasswordResetConfirmation(ctx context.Context, email string) {
	s.send(ctx, s.senders.Accounts, email, "Your Raydar password was changed", func() (string, string, error) {
		return s.renderer.RenderPasswordResetConfirmation(PasswordResetConfirmationData{Email: email})
	})
}

func (s *Service) SendAccountDeletion(ctx context.Context, email, code string) {
	s.send(ctx, s.senders.Accounts, email, "Your Raydar account deletion code", func() (string, string, error) {
		return s.renderer.RenderAccountDeletion(AccountDeletionData{Code: code})
	})
}
