package mailer

import (
	"bytes"
	"embed"
	"fmt"
	"html/template"
	"strings"
)

//go:embed templates/*.html
var templateFS embed.FS

type Renderer struct {
	passwordReset     *template.Template
	welcome           *template.Template
	emailVerification *template.Template
}

type PasswordResetData struct {
	Code string
}

type WelcomeData struct {
	Email string
}

type EmailVerificationData struct {
	Code string
}

func NewRenderer() *Renderer {
	base := template.Must(template.ParseFS(templateFS, "templates/base.html"))

	parse := func(name string) *template.Template {
		t := template.Must(base.Clone())
		return template.Must(t.ParseFS(templateFS, fmt.Sprintf("templates/%s.html", name)))
	}

	return &Renderer{
		passwordReset:     parse("password_reset"),
		welcome:           parse("welcome"),
		emailVerification: parse("email_verification"),
	}
}

func (r *Renderer) RenderPasswordReset(data PasswordResetData) (html string, text string, err error) {
	html, err = execute(r.passwordReset, data)
	if err != nil {
		return "", "", err
	}
	text = fmt.Sprintf("Your password reset code is: %s\n\nThis code will expire in 10 minutes. If you did not request a password reset, you can safely ignore this email.", data.Code)
	return html, text, nil
}

func (r *Renderer) RenderWelcome(data WelcomeData) (html string, text string, err error) {
	html, err = execute(r.welcome, data)
	if err != nil {
		return "", "", err
	}
	text = fmt.Sprintf("Welcome to Raydar!\n\nYour account has been created with %s. You can now start tracking your transactions and managing your finances.", data.Email)
	return html, text, nil
}

func (r *Renderer) RenderEmailVerification(data EmailVerificationData) (html string, text string, err error) {
	html, err = execute(r.emailVerification, data)
	if err != nil {
		return "", "", err
	}
	text = fmt.Sprintf("Your email verification code is: %s\n\nIf you did not create an account, you can safely ignore this email.", data.Code)
	return html, text, nil
}

func execute(t *template.Template, data any) (string, error) {
	var buf bytes.Buffer
	if err := t.ExecuteTemplate(&buf, "base", data); err != nil {
		return "", fmt.Errorf("executing template: %w", err)
	}
	return strings.TrimSpace(buf.String()), nil
}
