package service_test

import (
	"context"
	"log/slog"
	"strings"
	"testing"
	"time"

	"github.com/shobi/stash-backend/internal/domain"
	"github.com/shobi/stash-backend/internal/mailer"
	"github.com/shobi/stash-backend/internal/service"
)

// --- Mock AuthProvider ---

type mockAuthProvider struct {
	name string

	signupUser  *domain.AuthUser
	signupToken *domain.AuthToken
	signupErr   *domain.ProviderError

	loginUser  *domain.AuthUser
	loginToken *domain.AuthToken
	loginErr   *domain.ProviderError

	socialLoginUser  *domain.AuthUser
	socialLoginToken *domain.AuthToken
	socialLoginErr   *domain.ProviderError

	validateUser *domain.AuthUser
	validateErr  *domain.ProviderError

	refreshToken *domain.AuthToken
	refreshErr   *domain.ProviderError

	logoutErr *domain.ProviderError

	forgotToken string
	forgotErr   *domain.ProviderError

	resetErr *domain.ProviderError
}

func (m *mockAuthProvider) Name() string { return m.name }

func (m *mockAuthProvider) Signup(_ context.Context, _, _ string) (*domain.AuthUser, *domain.AuthToken, *domain.ProviderError) {
	return m.signupUser, m.signupToken, m.signupErr
}

func (m *mockAuthProvider) Login(_ context.Context, _, _ string) (*domain.AuthUser, *domain.AuthToken, *domain.ProviderError) {
	return m.loginUser, m.loginToken, m.loginErr
}

func (m *mockAuthProvider) SocialLogin(_ context.Context, _ domain.SocialProvider, _ string) (*domain.AuthUser, *domain.AuthToken, *domain.ProviderError) {
	return m.socialLoginUser, m.socialLoginToken, m.socialLoginErr
}

func (m *mockAuthProvider) ValidateToken(_ context.Context, _ string) (*domain.AuthUser, *domain.ProviderError) {
	return m.validateUser, m.validateErr
}

func (m *mockAuthProvider) RefreshToken(_ context.Context, _ string) (*domain.AuthToken, *domain.ProviderError) {
	return m.refreshToken, m.refreshErr
}

func (m *mockAuthProvider) Logout(_ context.Context, _ string) *domain.ProviderError {
	return m.logoutErr
}

func (m *mockAuthProvider) ForgotPassword(_ context.Context, _ string) (string, *domain.ProviderError) {
	return m.forgotToken, m.forgotErr
}

func (m *mockAuthProvider) ResetPassword(_ context.Context, _, _ string) *domain.ProviderError {
	return m.resetErr
}

// --- Mock MailerProvider ---

type mockMailerProvider struct {
	sendReceipt *domain.MailReceipt
	sendErr     *domain.ProviderError
	lastMsg     *domain.MailMessage
	sendCalled  bool
	sendDone    chan struct{}
}

func newMockMailerProvider(receipt *domain.MailReceipt, err *domain.ProviderError) *mockMailerProvider {
	return &mockMailerProvider{
		sendReceipt: receipt,
		sendErr:     err,
		sendDone:    make(chan struct{}),
	}
}

func (m *mockMailerProvider) Name() string { return "mock-mailer" }

func (m *mockMailerProvider) Send(_ context.Context, msg domain.MailMessage) (*domain.MailReceipt, *domain.ProviderError) {
	m.sendCalled = true
	m.lastMsg = &msg
	close(m.sendDone)
	return m.sendReceipt, m.sendErr
}

func (m *mockMailerProvider) waitSend(t *testing.T) {
	t.Helper()
	select {
	case <-m.sendDone:
	case <-time.After(2 * time.Second):
		t.Fatal("timed out waiting for mailer.Send to be called")
	}
}

// --- Tests ---

func discardLogger() *slog.Logger {
	return slog.New(slog.DiscardHandler)
}

func TestSignupDelegates(t *testing.T) {
	want := &domain.AuthUser{ID: "u1", Email: "a@b.com", Provider: "custom"}
	wantTok := &domain.AuthToken{AccessToken: "at", RefreshToken: "rt", ExpiresAt: time.Now(), TokenType: "Bearer"}

	mock := &mockAuthProvider{signupUser: want, signupToken: wantTok}
	svc := service.NewAuthService(mock, nil, nil, discardLogger())

	user, tok, provErr := svc.Signup(context.Background(), "a@b.com", "password123")
	if provErr != nil {
		t.Fatalf("unexpected error: %v", provErr)
	}
	if user.ID != want.ID {
		t.Errorf("user.ID = %q, want %q", user.ID, want.ID)
	}
	if tok.AccessToken != wantTok.AccessToken {
		t.Errorf("token.AccessToken = %q, want %q", tok.AccessToken, wantTok.AccessToken)
	}
}

func TestSignupPropagatesError(t *testing.T) {
	wantErr := domain.NewValidationError("custom", "Signup", "password too short", nil)
	mock := &mockAuthProvider{signupErr: wantErr}
	svc := service.NewAuthService(mock, nil, nil, discardLogger())

	_, _, provErr := svc.Signup(context.Background(), "a@b.com", "short")
	if provErr == nil {
		t.Fatal("expected error, got nil")
	}
	if provErr.Kind != domain.ErrValidation {
		t.Errorf("Kind = %v, want ErrValidation", provErr.Kind)
	}
}

func TestLoginDelegates(t *testing.T) {
	want := &domain.AuthUser{ID: "u2", Email: "b@c.com", Provider: "custom"}
	wantTok := &domain.AuthToken{AccessToken: "at2", RefreshToken: "rt2", ExpiresAt: time.Now(), TokenType: "Bearer"}

	mock := &mockAuthProvider{loginUser: want, loginToken: wantTok}
	svc := service.NewAuthService(mock, nil, nil, discardLogger())

	user, tok, provErr := svc.Login(context.Background(), "b@c.com", "password123")
	if provErr != nil {
		t.Fatalf("unexpected error: %v", provErr)
	}
	if user.ID != want.ID {
		t.Errorf("user.ID = %q, want %q", user.ID, want.ID)
	}
	if tok.AccessToken != wantTok.AccessToken {
		t.Errorf("token.AccessToken = %q, want %q", tok.AccessToken, wantTok.AccessToken)
	}
}

func TestValidateTokenDelegates(t *testing.T) {
	want := &domain.AuthUser{ID: "u3", Email: "c@d.com", Provider: "custom"}

	mock := &mockAuthProvider{validateUser: want}
	svc := service.NewAuthService(mock, nil, nil, discardLogger())

	user, provErr := svc.ValidateToken(context.Background(), "valid-token")
	if provErr != nil {
		t.Fatalf("unexpected error: %v", provErr)
	}
	if user.ID != want.ID {
		t.Errorf("user.ID = %q, want %q", user.ID, want.ID)
	}
}

func TestRefreshTokenDelegates(t *testing.T) {
	wantTok := &domain.AuthToken{AccessToken: "new-at", RefreshToken: "new-rt", ExpiresAt: time.Now(), TokenType: "Bearer"}

	mock := &mockAuthProvider{refreshToken: wantTok}
	svc := service.NewAuthService(mock, nil, nil, discardLogger())

	tok, provErr := svc.RefreshToken(context.Background(), "old-refresh")
	if provErr != nil {
		t.Fatalf("unexpected error: %v", provErr)
	}
	if tok.AccessToken != wantTok.AccessToken {
		t.Errorf("AccessToken = %q, want %q", tok.AccessToken, wantTok.AccessToken)
	}
}

func TestSignupSendsWelcomeEmail(t *testing.T) {
	want := &domain.AuthUser{ID: "u1", Email: "a@b.com", Provider: "custom"}
	wantTok := &domain.AuthToken{AccessToken: "at", RefreshToken: "rt", ExpiresAt: time.Now(), TokenType: "Bearer"}

	authMock := &mockAuthProvider{signupUser: want, signupToken: wantTok}
	mailerMock := newMockMailerProvider(
		&domain.MailReceipt{ID: "msg-1", Provider: "mock-mailer"}, nil,
	)
	renderer := mailer.NewRenderer()
	svc := service.NewAuthService(authMock, mailerMock, renderer, discardLogger())

	user, tok, provErr := svc.Signup(context.Background(), "a@b.com", "password123")
	if provErr != nil {
		t.Fatalf("unexpected error: %v", provErr)
	}
	if user.ID != want.ID {
		t.Errorf("user.ID = %q, want %q", user.ID, want.ID)
	}
	if tok.AccessToken != wantTok.AccessToken {
		t.Errorf("token.AccessToken = %q, want %q", tok.AccessToken, wantTok.AccessToken)
	}

	mailerMock.waitSend(t)
	if mailerMock.lastMsg.To != "a@b.com" {
		t.Errorf("To = %q, want %q", mailerMock.lastMsg.To, "a@b.com")
	}
	if mailerMock.lastMsg.Subject != "Welcome to Stash" {
		t.Errorf("Subject = %q, want %q", mailerMock.lastMsg.Subject, "Welcome to Stash")
	}
	if !strings.Contains(mailerMock.lastMsg.HTMLBody, "a@b.com") {
		t.Error("HTML body should contain the email address")
	}
}

func TestSignupSucceedsWhenMailerNil(t *testing.T) {
	want := &domain.AuthUser{ID: "u1", Email: "a@b.com", Provider: "custom"}
	wantTok := &domain.AuthToken{AccessToken: "at", RefreshToken: "rt", ExpiresAt: time.Now(), TokenType: "Bearer"}

	authMock := &mockAuthProvider{signupUser: want, signupToken: wantTok}
	svc := service.NewAuthService(authMock, nil, nil, discardLogger())

	user, tok, provErr := svc.Signup(context.Background(), "a@b.com", "password123")
	if provErr != nil {
		t.Fatalf("unexpected error: %v", provErr)
	}
	if user.ID != want.ID {
		t.Errorf("user.ID = %q, want %q", user.ID, want.ID)
	}
	if tok.AccessToken != wantTok.AccessToken {
		t.Errorf("token.AccessToken = %q, want %q", tok.AccessToken, wantTok.AccessToken)
	}
}

func TestSignupSucceedsWhenMailerFails(t *testing.T) {
	want := &domain.AuthUser{ID: "u1", Email: "a@b.com", Provider: "custom"}
	wantTok := &domain.AuthToken{AccessToken: "at", RefreshToken: "rt", ExpiresAt: time.Now(), TokenType: "Bearer"}

	authMock := &mockAuthProvider{signupUser: want, signupToken: wantTok}
	mailerMock := newMockMailerProvider(
		nil, domain.NewUnavailableError("mock-mailer", "Send", nil),
	)
	renderer := mailer.NewRenderer()
	svc := service.NewAuthService(authMock, mailerMock, renderer, discardLogger())

	user, tok, provErr := svc.Signup(context.Background(), "a@b.com", "password123")
	if provErr != nil {
		t.Fatalf("signup should succeed even when mailer fails: %v", provErr)
	}
	if user.ID != want.ID {
		t.Errorf("user.ID = %q, want %q", user.ID, want.ID)
	}
	if tok.AccessToken != wantTok.AccessToken {
		t.Errorf("token.AccessToken = %q, want %q", tok.AccessToken, wantTok.AccessToken)
	}

	mailerMock.waitSend(t)
}

func TestForgotPasswordSendsResetEmail(t *testing.T) {
	authMock := &mockAuthProvider{forgotToken: "reset-tok-123"}
	mailerMock := newMockMailerProvider(
		&domain.MailReceipt{ID: "msg-2", Provider: "mock-mailer"}, nil,
	)
	renderer := mailer.NewRenderer()
	svc := service.NewAuthService(authMock, mailerMock, renderer, discardLogger())

	provErr := svc.ForgotPassword(context.Background(), "a@b.com")
	if provErr != nil {
		t.Fatalf("unexpected error: %v", provErr)
	}

	mailerMock.waitSend(t)
	if mailerMock.lastMsg.To != "a@b.com" {
		t.Errorf("To = %q, want %q", mailerMock.lastMsg.To, "a@b.com")
	}
	if !strings.Contains(mailerMock.lastMsg.Subject, "Reset") {
		t.Errorf("Subject = %q, want it to contain 'Reset'", mailerMock.lastMsg.Subject)
	}
	if !strings.Contains(mailerMock.lastMsg.HTMLBody, "reset-tok-123") {
		t.Error("HTML body should contain the reset code")
	}
}

func TestForgotPasswordNoEmailWhenUserNotFound(t *testing.T) {
	authMock := &mockAuthProvider{forgotToken: ""}
	mailerMock := newMockMailerProvider(
		&domain.MailReceipt{ID: "msg-3", Provider: "mock-mailer"}, nil,
	)
	renderer := mailer.NewRenderer()
	svc := service.NewAuthService(authMock, mailerMock, renderer, discardLogger())

	provErr := svc.ForgotPassword(context.Background(), "unknown@b.com")
	if provErr != nil {
		t.Fatalf("unexpected error: %v", provErr)
	}

	time.Sleep(100 * time.Millisecond)
	if mailerMock.sendCalled {
		t.Error("mailer.Send should not be called when token is empty")
	}
}
