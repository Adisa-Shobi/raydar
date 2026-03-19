package mailer_test

import (
	"strings"
	"testing"

	"github.com/shobi/raydar-backend/internal/mailer"
)

func TestRenderPasswordReset(t *testing.T) {
	r := mailer.NewRenderer()

	html, text, err := r.RenderPasswordReset(mailer.PasswordResetData{Code: "123456"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if html == "" {
		t.Error("HTML output should not be empty")
	}
	if text == "" {
		t.Error("text output should not be empty")
	}
	if !strings.Contains(html, "123456") {
		t.Error("HTML should contain the OTP code")
	}
	if !strings.Contains(text, "123456") {
		t.Error("text should contain the OTP code")
	}
	if !strings.Contains(html, "Reset Your Password") {
		t.Error("HTML should contain the password reset heading")
	}
}

func TestRenderWelcome(t *testing.T) {
	r := mailer.NewRenderer()

	html, text, err := r.RenderWelcome(mailer.WelcomeData{Email: "user@example.com"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if html == "" {
		t.Error("HTML output should not be empty")
	}
	if text == "" {
		t.Error("text output should not be empty")
	}
	if !strings.Contains(html, "user@example.com") {
		t.Error("HTML should contain the email address")
	}
	if !strings.Contains(text, "user@example.com") {
		t.Error("text should contain the email address")
	}
	if !strings.Contains(html, "Welcome to Raydar") {
		t.Error("HTML should contain the welcome heading")
	}
}

func TestRenderEmailVerification(t *testing.T) {
	r := mailer.NewRenderer()

	html, text, err := r.RenderEmailVerification(mailer.EmailVerificationData{Code: "654321"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if html == "" {
		t.Error("HTML output should not be empty")
	}
	if text == "" {
		t.Error("text output should not be empty")
	}
	if !strings.Contains(html, "654321") {
		t.Error("HTML should contain the OTP code")
	}
	if !strings.Contains(text, "654321") {
		t.Error("text should contain the OTP code")
	}
	if !strings.Contains(html, "Verify Your Email") {
		t.Error("HTML should contain the email verification heading")
	}
}
