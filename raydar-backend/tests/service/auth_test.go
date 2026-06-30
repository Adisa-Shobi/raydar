package service_test

import (
	"context"
	"log/slog"
	"strings"
	"testing"
	"time"

	"github.com/shobi/raydar-backend/internal/domain"
	"github.com/shobi/raydar-backend/internal/mailer"
	"github.com/shobi/raydar-backend/internal/service"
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

	resetEmail string
	resetErr   *domain.ProviderError

	requestVerificationCode string
	requestVerificationErr  *domain.ProviderError

	verifyEmailErr *domain.ProviderError

	resendVerificationCode string
	resendVerificationErr  *domain.ProviderError
}

func (m *mockAuthProvider) Name() string { return m.name }

func (m *mockAuthProvider) Signup(_ context.Context, _, _, _ string) (*domain.AuthUser, *domain.AuthToken, *domain.ProviderError) {
	return m.signupUser, m.signupToken, m.signupErr
}

func (m *mockAuthProvider) Login(_ context.Context, _, _ string) (*domain.AuthUser, *domain.AuthToken, *domain.ProviderError) {
	return m.loginUser, m.loginToken, m.loginErr
}

func (m *mockAuthProvider) SocialLogin(_ context.Context, _ domain.SocialProvider, _ string, _ string, _ string, _ bool) (*domain.AuthUser, *domain.AuthToken, *domain.ProviderError) {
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

func (m *mockAuthProvider) ValidateScopedToken(_ context.Context, _ string, _ string) (*domain.AuthUser, *domain.ProviderError) {
	return m.validateUser, m.validateErr
}

func (m *mockAuthProvider) ForgotPassword(_ context.Context, _ string) (string, *domain.ProviderError) {
	return m.forgotToken, m.forgotErr
}

func (m *mockAuthProvider) VerifyResetPIN(_ context.Context, _, _ string) (string, *domain.ProviderError) {
	return "", nil
}

func (m *mockAuthProvider) ResetPassword(_ context.Context, _, _, _ string) (string, *domain.ProviderError) {
	return m.resetEmail, m.resetErr
}

func (m *mockAuthProvider) RequestEmailVerification(_ context.Context, _ string) (string, *domain.ProviderError) {
	return m.requestVerificationCode, m.requestVerificationErr
}

func (m *mockAuthProvider) VerifyEmail(_ context.Context, _, _ string) *domain.ProviderError {
	return m.verifyEmailErr
}

func (m *mockAuthProvider) ResendEmailVerification(_ context.Context, _ string) (string, *domain.ProviderError) {
	return m.resendVerificationCode, m.resendVerificationErr
}

func (m *mockAuthProvider) IssueScoped(_ context.Context, _, _ string, _ time.Duration) (string, time.Time, *domain.ProviderError) {
	return "", time.Time{}, nil
}

func (m *mockAuthProvider) RevokeAllUserSessions(_ context.Context, _ string) *domain.ProviderError {
	return nil
}

func (m *mockAuthProvider) RevokeSocialGrants(_ context.Context, _ string) *domain.ProviderError {
	return nil
}

func (m *mockAuthProvider) Reactivate(_ context.Context, _, _ string) (*domain.AuthUser, *domain.AuthToken, *domain.ProviderError) {
	return nil, nil, nil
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
		return
	}
}

// --- Tests ---

func discardLogger() *slog.Logger {
	return slog.New(slog.DiscardHandler)
}

// nilMail returns a no-op mail service for tests that don't exercise email dispatch.
func nilMail() *mailer.Service {
	return mailer.NewService(nil, nil, discardLogger(), mailer.Senders{
		Accounts: "test@raydarhq.com",
		Team:     "test@raydarhq.com",
		Updates:  "test@raydarhq.com",
	})
}

// mockMail wraps a mock MailerProvider in a mailer.Service for email-dispatch tests.
func mockMail(p *mockMailerProvider) *mailer.Service {
	return mailer.NewService(p, mailer.NewRenderer("test.raydarhq.com"), discardLogger(), mailer.Senders{
		Accounts: "test@raydarhq.com",
		Team:     "test@raydarhq.com",
		Updates:  "test@raydarhq.com",
	})
}

func TestSignupDelegates(t *testing.T) {
	want := &domain.AuthUser{ID: "u1", Email: "a@b.com", Provider: "custom"}

	mock := &mockAuthProvider{
		signupUser:              want,
		requestVerificationCode: "123456",
	}
	svc := service.NewAuthService(mock, nilMail(), discardLogger())

	user, tok, provErr := svc.Signup(context.Background(), "Test User", "a@b.com", "password123")
	if provErr != nil {
		t.Fatalf("unexpected error: %v", provErr)
	}
	if user.ID != want.ID {
		t.Errorf("user.ID = %q, want %q", user.ID, want.ID)
	}
	if tok != nil {
		t.Errorf("token should be nil, got %+v", tok)
	}
}

func TestSignupPropagatesError(t *testing.T) {
	wantErr := domain.NewValidationError("custom", "Signup", "password too short", nil)
	mock := &mockAuthProvider{signupErr: wantErr}
	svc := service.NewAuthService(mock, nilMail(), discardLogger())

	_, _, provErr := svc.Signup(context.Background(), "Test User", "a@b.com", "short")
	if provErr == nil {
		t.Fatal("expected error, got nil")
		return
	}
	if provErr.Kind != domain.ErrValidation {
		t.Errorf("Kind = %v, want ErrValidation", provErr.Kind)
	}
}

func TestLoginDelegates(t *testing.T) {
	want := &domain.AuthUser{ID: "u2", Email: "b@c.com", Provider: "custom"}
	wantTok := &domain.AuthToken{AccessToken: "at2", RefreshToken: "rt2", ExpiresAt: time.Now(), TokenType: "Bearer"}

	mock := &mockAuthProvider{loginUser: want, loginToken: wantTok}
	svc := service.NewAuthService(mock, nilMail(), discardLogger())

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
	svc := service.NewAuthService(mock, nilMail(), discardLogger())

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
	svc := service.NewAuthService(mock, nilMail(), discardLogger())

	tok, provErr := svc.RefreshToken(context.Background(), "old-refresh")
	if provErr != nil {
		t.Fatalf("unexpected error: %v", provErr)
	}
	if tok.AccessToken != wantTok.AccessToken {
		t.Errorf("AccessToken = %q, want %q", tok.AccessToken, wantTok.AccessToken)
	}
}

func TestSignupSendsVerificationEmail(t *testing.T) {
	want := &domain.AuthUser{ID: "u1", Email: "a@b.com", Provider: "custom"}

	authMock := &mockAuthProvider{
		signupUser:              want,
		requestVerificationCode: "654321",
	}
	mailerMock := newMockMailerProvider(
		&domain.MailReceipt{ID: "msg-1", Provider: "mock-mailer"}, nil,
	)
	svc := service.NewAuthService(authMock, mockMail(mailerMock), discardLogger())

	user, tok, provErr := svc.Signup(context.Background(), "Test User", "a@b.com", "password123")
	if provErr != nil {
		t.Fatalf("unexpected error: %v", provErr)
	}
	if user.ID != want.ID {
		t.Errorf("user.ID = %q, want %q", user.ID, want.ID)
	}
	if tok != nil {
		t.Errorf("token should be nil, got %+v", tok)
	}

	mailerMock.waitSend(t)
	if mailerMock.lastMsg.To != "a@b.com" {
		t.Errorf("To = %q, want %q", mailerMock.lastMsg.To, "a@b.com")
	}
	if mailerMock.lastMsg.Subject != "Verify your Raydar email" {
		t.Errorf("Subject = %q, want %q", mailerMock.lastMsg.Subject, "Verify your Raydar email")
	}
	if !strings.Contains(mailerMock.lastMsg.HTMLBody, "654321") {
		t.Error("HTML body should contain the verification code")
	}
}

func TestSignupSucceedsWhenMailerNil(t *testing.T) {
	want := &domain.AuthUser{ID: "u1", Email: "a@b.com", Provider: "custom"}

	authMock := &mockAuthProvider{
		signupUser:              want,
		requestVerificationCode: "123456",
	}
	svc := service.NewAuthService(authMock, nilMail(), discardLogger())

	user, tok, provErr := svc.Signup(context.Background(), "Test User", "a@b.com", "password123")
	if provErr != nil {
		t.Fatalf("unexpected error: %v", provErr)
	}
	if user.ID != want.ID {
		t.Errorf("user.ID = %q, want %q", user.ID, want.ID)
	}
	if tok != nil {
		t.Errorf("token should be nil, got %+v", tok)
	}
}

func TestSignupSucceedsWhenMailerFails(t *testing.T) {
	want := &domain.AuthUser{ID: "u1", Email: "a@b.com", Provider: "custom"}

	authMock := &mockAuthProvider{
		signupUser:              want,
		requestVerificationCode: "123456",
	}
	mailerMock := newMockMailerProvider(
		nil, domain.NewUnavailableError("mock-mailer", "Send", nil),
	)
	svc := service.NewAuthService(authMock, mockMail(mailerMock), discardLogger())

	user, tok, provErr := svc.Signup(context.Background(), "Test User", "a@b.com", "password123")
	if provErr != nil {
		t.Fatalf("signup should succeed even when mailer fails: %v", provErr)
	}
	if user.ID != want.ID {
		t.Errorf("user.ID = %q, want %q", user.ID, want.ID)
	}
	if tok != nil {
		t.Errorf("token should be nil, got %+v", tok)
	}

	mailerMock.waitSend(t)
}

func TestSignupReturnsUserWhenVerificationFails(t *testing.T) {
	want := &domain.AuthUser{ID: "u1", Email: "a@b.com", Provider: "custom"}

	mock := &mockAuthProvider{
		signupUser:             want,
		requestVerificationErr: domain.NewInternalError("custom", "RequestEmailVerification", nil),
	}
	svc := service.NewAuthService(mock, nilMail(), discardLogger())

	user, tok, provErr := svc.Signup(context.Background(), "Test User", "a@b.com", "password123")
	if provErr == nil {
		t.Fatal("expected error, got nil")
		return
	}
	if user == nil {
		t.Fatal("expected user to be returned alongside verification error")
		return
	}
	if user.ID != want.ID {
		t.Errorf("user.ID = %q, want %q", user.ID, want.ID)
	}
	if tok != nil {
		t.Errorf("token should be nil, got %+v", tok)
	}
}

func TestVerifyEmailDelegates(t *testing.T) {
	mock := &mockAuthProvider{}
	svc := service.NewAuthService(mock, nilMail(), discardLogger())

	provErr := svc.VerifyEmail(context.Background(), "a@b.com", "123456")
	if provErr != nil {
		t.Fatalf("unexpected error: %v", provErr)
	}
}

func TestResendVerificationSendsEmail(t *testing.T) {
	authMock := &mockAuthProvider{resendVerificationCode: "999888"}
	mailerMock := newMockMailerProvider(
		&domain.MailReceipt{ID: "msg-v", Provider: "mock-mailer"}, nil,
	)
	svc := service.NewAuthService(authMock, mockMail(mailerMock), discardLogger())

	provErr := svc.ResendEmailVerification(context.Background(), "a@b.com")
	if provErr != nil {
		t.Fatalf("unexpected error: %v", provErr)
	}

	mailerMock.waitSend(t)
	if mailerMock.lastMsg.To != "a@b.com" {
		t.Errorf("To = %q, want %q", mailerMock.lastMsg.To, "a@b.com")
	}
	if !strings.Contains(mailerMock.lastMsg.Subject, "Verify") {
		t.Errorf("Subject = %q, want it to contain 'Verify'", mailerMock.lastMsg.Subject)
	}
	if !strings.Contains(mailerMock.lastMsg.HTMLBody, "999888") {
		t.Error("HTML body should contain the verification code")
	}
}

func TestResendVerificationNoEmailWhenNotFound(t *testing.T) {
	authMock := &mockAuthProvider{resendVerificationCode: ""}
	mailerMock := newMockMailerProvider(
		&domain.MailReceipt{ID: "msg-3", Provider: "mock-mailer"}, nil,
	)
	svc := service.NewAuthService(authMock, mockMail(mailerMock), discardLogger())

	provErr := svc.ResendEmailVerification(context.Background(), "unknown@b.com")
	if provErr != nil {
		t.Fatalf("unexpected error: %v", provErr)
	}

	time.Sleep(100 * time.Millisecond)
	if mailerMock.sendCalled {
		t.Error("mailer.Send should not be called when code is empty")
	}
}

func TestForgotPasswordSendsResetEmail(t *testing.T) {
	authMock := &mockAuthProvider{forgotToken: "reset-tok-123"}
	mailerMock := newMockMailerProvider(
		&domain.MailReceipt{ID: "msg-2", Provider: "mock-mailer"}, nil,
	)
	svc := service.NewAuthService(authMock, mockMail(mailerMock), discardLogger())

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
	svc := service.NewAuthService(authMock, mockMail(mailerMock), discardLogger())

	provErr := svc.ForgotPassword(context.Background(), "unknown@b.com")
	if provErr != nil {
		t.Fatalf("unexpected error: %v", provErr)
	}

	time.Sleep(100 * time.Millisecond)
	if mailerMock.sendCalled {
		t.Error("mailer.Send should not be called when token is empty")
	}
}
