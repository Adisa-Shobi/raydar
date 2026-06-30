package mailer_test

import (
	"context"
	"log/slog"
	"testing"

	"github.com/shobi/raydar-backend/internal/domain"
	"github.com/shobi/raydar-backend/internal/mailer"
)

type mockProvider struct {
	lastMsg domain.MailMessage
}

func (m *mockProvider) Name() string { return "mock" }

func (m *mockProvider) Send(ctx context.Context, msg domain.MailMessage) (*domain.MailReceipt, *domain.ProviderError) {
	m.lastMsg = msg
	return &domain.MailReceipt{
		ID:       "mock-id",
		Provider: "mock",
	}, nil
}

func TestServiceRouting(t *testing.T) {
	prov := &mockProvider{}
	renderer := mailer.NewRenderer("test.raydarhq.com")
	logger := slog.New(slog.DiscardHandler)

	senders := mailer.Senders{
		Accounts: "accounts@test.com",
		Team:     "team@test.com",
		Updates:  "updates@test.com",
	}

	svc := mailer.NewService(prov, renderer, logger, senders)
	ctx := context.Background()

	tests := []struct {
		name     string
		action   func()
		wantFrom string
		wantSubj string
	}{
		{
			name: "EmailVerification",
			action: func() {
				svc.SendEmailVerification(ctx, "user@test.com", "123456")
			},
			wantFrom: senders.Accounts,
			wantSubj: "Verify your Raydar email",
		},
		{
			name: "PasswordReset",
			action: func() {
				svc.SendPasswordReset(ctx, "user@test.com", "123456")
			},
			wantFrom: senders.Accounts,
			wantSubj: "Reset your Raydar password",
		},
		{
			name: "Welcome",
			action: func() {
				svc.SendWelcome(ctx, "user@test.com")
			},
			wantFrom: senders.Team,
			wantSubj: "Welcome to Raydar",
		},
		{
			name: "PasswordResetConfirmation",
			action: func() {
				svc.SendPasswordResetConfirmation(ctx, "user@test.com")
			},
			wantFrom: senders.Accounts,
			wantSubj: "Your Raydar password was changed",
		},
		{
			name: "AccountDeletion",
			action: func() {
				svc.SendAccountDeletion(ctx, "user@test.com", "123456")
			},
			wantFrom: senders.Accounts,
			wantSubj: "Your Raydar account deletion code",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			prov.lastMsg = domain.MailMessage{} // reset
			tt.action()

			if prov.lastMsg.From != tt.wantFrom {
				t.Errorf("From = %q, want %q", prov.lastMsg.From, tt.wantFrom)
			}
			if prov.lastMsg.Subject != tt.wantSubj {
				t.Errorf("Subject = %q, want %q", prov.lastMsg.Subject, tt.wantSubj)
			}
			if prov.lastMsg.To != "user@test.com" {
				t.Errorf("To = %q, want %q", prov.lastMsg.To, "user@test.com")
			}
			if prov.lastMsg.HTMLBody == "" {
				t.Error("expected HTMLBody to be generated, got empty")
			}
		})
	}
}
