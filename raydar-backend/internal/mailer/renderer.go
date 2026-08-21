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
	deepLinkDomain            string
	passwordReset             *template.Template
	passwordResetConfirmation *template.Template
	welcome                   *template.Template
	emailVerification         *template.Template
	accountDeletion           *template.Template
	trialWelcome              *template.Template
	trialHalfway              *template.Template
	trialThreeDays            *template.Template
	trialEnded                *template.Template
	templateLive              *template.Template
	templateRejected          *template.Template
	scanComplete              *template.Template
	largeTransaction          *template.Template
	monthlySpending           *template.Template
	weeklyBrief               *template.Template
}

// TemplateLiveData is the template data for the contributor "template now live" email.
type TemplateLiveData struct {
	BankName       string
	DeepLinkDomain string
}

// TemplateRejectedData is the template data for the contributor "submission
// wasn't approved" email.
type TemplateRejectedData struct {
	BankName       string
	DeepLinkDomain string
}

// ScanCompleteData is the template data for the post-onboarding-scan "new
// transactions" email. Body is the sentence the dispatcher already composed
// ("Imported N transactions"); reused here rather than re-derived.
type ScanCompleteData struct {
	Body           string
	DeepLinkDomain string
}

// LargeTransactionData is the template data for the large-transaction alert
// email. Body is the sentence the dispatcher already composed (formatted
// amount + merchant name); reused here rather than re-derived in the template.
type LargeTransactionData struct {
	Body           string
	DeepLinkDomain string
}

// MonthlySpendingData is the template data for the monthly-spending-pace email.
// Body is the sentence the dispatcher already composed (level-specific copy);
// reused here rather than re-derived in the template.
type MonthlySpendingData struct {
	Body           string
	DeepLinkDomain string
}

// WeeklyBriefData is the template data for the weekly spending digest email.
// Body is the digest sentence the worker already composed.
type WeeklyBriefData struct {
	Body           string
	DeepLinkDomain string
}

// Trial email type constants — referenced by billing service and the cmd QA tool.
const (
	TrialTypeWelcome   = "welcome"
	TrialTypeHalfway   = "halfway"
	TrialTypeThreeDays = "threedays"
	TrialTypeEnded     = "ended"
)

// TrialEmailData is the template data for trial lifecycle emails.
type TrialEmailData struct {
	TrialEndDate   string // e.g. "June 30"
	AnnualPrice    string // e.g. "$29" — injected at render time, defaults to "$29"
	MonthlyPrice   string // e.g. "$3.99/mo" — injected at render time, defaults to "$3.99/mo"
	DeepLinkDomain string
	IsCardless     bool // card-less trial: no auto-charge, no store subscription to cancel
}

type PasswordResetData struct {
	Code           string
	DeepLinkDomain string
}

type WelcomeData struct {
	Email          string
	DeepLinkDomain string
}

type EmailVerificationData struct {
	Code           string
	DeepLinkDomain string
}

type PasswordResetConfirmationData struct {
	Email          string
	DeepLinkDomain string
}

type AccountDeletionData struct {
	Code           string
	DeepLinkDomain string
}

func NewRenderer(deepLinkDomain string) *Renderer {
	base := template.Must(template.ParseFS(templateFS, "templates/base.html"))

	parse := func(name string) *template.Template {
		t := template.Must(base.Clone())
		return template.Must(t.ParseFS(templateFS, fmt.Sprintf("templates/%s.html", name)))
	}

	return &Renderer{
		deepLinkDomain:            deepLinkDomain,
		passwordReset:             parse("password_reset"),
		passwordResetConfirmation: parse("password_reset_confirmation"),
		welcome:                   parse("welcome"),
		emailVerification:         parse("email_verification"),
		accountDeletion:           parse("account_deletion"),
		trialWelcome:              parse("trial_welcome"),
		trialHalfway:              parse("trial_halfway"),
		trialThreeDays:            parse("trial_threedays"),
		trialEnded:                parse("trial_ended"),
		templateLive:              parse("template_live"),
		templateRejected:          parse("template_rejected"),
		scanComplete:              parse("scan_complete"),
		largeTransaction:          parse("large_transaction"),
		monthlySpending:           parse("monthly_spending"),
		weeklyBrief:               parse("weekly_brief"),
	}
}

func (r *Renderer) RenderPasswordReset(data PasswordResetData) (html string, text string, err error) {
	data.DeepLinkDomain = r.deepLinkDomain
	html, err = execute(r.passwordReset, data)
	if err != nil {
		return "", "", err
	}
	text = fmt.Sprintf("Your password reset code is: %s\n\nThis code will expire in 10 minutes. If you did not request a password reset, you can safely ignore this email.", data.Code)
	return html, text, nil
}

func (r *Renderer) RenderWelcome(data WelcomeData) (html string, text string, err error) {
	data.DeepLinkDomain = r.deepLinkDomain
	html, err = execute(r.welcome, data)
	if err != nil {
		return "", "", err
	}
	text = fmt.Sprintf("Welcome to Raydar!\n\nYour account has been created with %s. You can now start tracking your transactions and managing your finances.", data.Email)
	return html, text, nil
}

func (r *Renderer) RenderAccountDeletion(data AccountDeletionData) (html string, text string, err error) {
	data.DeepLinkDomain = r.deepLinkDomain
	html, err = execute(r.accountDeletion, data)
	if err != nil {
		return "", "", err
	}
	text = fmt.Sprintf("Your account deletion code is: %s\n\nThis code expires in 10 minutes. If you did not request account deletion, you can safely ignore this email.", data.Code)
	return html, text, nil
}

func (r *Renderer) RenderEmailVerification(data EmailVerificationData) (html string, text string, err error) {
	data.DeepLinkDomain = r.deepLinkDomain
	html, err = execute(r.emailVerification, data)
	if err != nil {
		return "", "", err
	}
	text = fmt.Sprintf("Your email verification code is: %s\n\nIf you did not create an account, you can safely ignore this email.", data.Code)
	return html, text, nil
}

func (r *Renderer) RenderPasswordResetConfirmation(data PasswordResetConfirmationData) (html string, text string, err error) {
	data.DeepLinkDomain = r.deepLinkDomain
	html, err = execute(r.passwordResetConfirmation, data)
	if err != nil {
		return "", "", err
	}
	text = fmt.Sprintf("The password for your Raydar account (%s) was successfully changed.\n\nIf you did not make this change, please contact support immediately.", data.Email)
	return html, text, nil
}

func (r *Renderer) RenderTemplateLive(data TemplateLiveData) (html string, text string, err error) {
	data.DeepLinkDomain = r.deepLinkDomain
	html, err = execute(r.templateLive, data)
	if err != nil {
		return "", "", err
	}
	text = fmt.Sprintf("Your %s template has been approved and is now live on Raydar. Transactions from this bank will be automatically tracked.\n\nThank you for contributing to the Raydar community.", data.BankName)
	return html, text, nil
}

func (r *Renderer) RenderTemplateRejected(data TemplateRejectedData) (html string, text string, err error) {
	data.DeepLinkDomain = r.deepLinkDomain
	html, err = execute(r.templateRejected, data)
	if err != nil {
		return "", "", err
	}
	text = fmt.Sprintf("Your %s submission wasn't approved. Tap to see why.", data.BankName)
	return html, text, nil
}

func (r *Renderer) RenderScanComplete(data ScanCompleteData) (html string, text string, err error) {
	data.DeepLinkDomain = r.deepLinkDomain
	html, err = execute(r.scanComplete, data)
	if err != nil {
		return "", "", err
	}
	return html, data.Body, nil
}

func (r *Renderer) RenderLargeTransaction(data LargeTransactionData) (html string, text string, err error) {
	data.DeepLinkDomain = r.deepLinkDomain
	html, err = execute(r.largeTransaction, data)
	if err != nil {
		return "", "", err
	}
	return html, data.Body, nil
}

func (r *Renderer) RenderMonthlySpending(data MonthlySpendingData) (html string, text string, err error) {
	data.DeepLinkDomain = r.deepLinkDomain
	html, err = execute(r.monthlySpending, data)
	if err != nil {
		return "", "", err
	}
	return html, data.Body, nil
}

func (r *Renderer) RenderWeeklyBrief(data WeeklyBriefData) (html string, text string, err error) {
	data.DeepLinkDomain = r.deepLinkDomain
	html, err = execute(r.weeklyBrief, data)
	if err != nil {
		return "", "", err
	}
	return html, data.Body, nil
}

// RenderTrialEmail renders the trial lifecycle email for the given emailType.
// emailType must be one of the TrialType* constants defined above.
// Returns html, text, and any render error.
func (r *Renderer) RenderTrialEmail(emailType string, data TrialEmailData) (html string, text string, err error) {
	if data.AnnualPrice == "" {
		data.AnnualPrice = "$29"
	}
	if data.MonthlyPrice == "" {
		data.MonthlyPrice = "$3.99/mo"
	}
	data.DeepLinkDomain = r.deepLinkDomain

	var t *template.Template
	switch emailType {
	case TrialTypeWelcome:
		t = r.trialWelcome
	case TrialTypeHalfway:
		t = r.trialHalfway
	case TrialTypeThreeDays:
		t = r.trialThreeDays
	case TrialTypeEnded:
		t = r.trialEnded
	default:
		return "", "", fmt.Errorf("unknown trial email type: %s", emailType)
	}
	html, err = execute(t, data)
	if err != nil {
		return "", "", err
	}
	text = trialEmailText(emailType, data.TrialEndDate, data.IsCardless)
	return html, text, nil
}

func trialEmailText(emailType, trialEndDate string, isCardless bool) string {
	switch emailType {
	case TrialTypeWelcome:
		return fmt.Sprintf("Your Raydar Plus trial is active. It ends on %s. No charge until then.", trialEndDate)
	case TrialTypeHalfway:
		return fmt.Sprintf("You're halfway through your Plus trial — it ends on %s. Plus has been sorting your transactions, watching for subscriptions, and keeping an eye on your budgets.", trialEndDate)
	case TrialTypeThreeDays:
		if isCardless {
			return fmt.Sprintf("3 days left in your Plus trial. On %s, your trial ends and Raydar goes back to Free. Upgrade before then to keep everything unlocked.", trialEndDate)
		}
		return fmt.Sprintf("3 days left in your Plus trial. On %s, your trial ends and your Plus subscription begins automatically. To avoid being charged, cancel before then in your App Store or Google Play subscription settings.", trialEndDate)
	case TrialTypeEnded:
		return "Your Plus trial has ended. Your data is still here. To pick up where you left off, reactivate Plus at raydarhq.com/plus."
	default:
		return fmt.Sprintf("Your Raydar Plus trial ends on %s.", trialEndDate)
	}
}

// TrialEmailSubject returns the email subject for a given trial email type.
// Kept alongside the constants so subject and type stay in sync.
func TrialEmailSubject(emailType string) string {
	switch emailType {
	case TrialTypeWelcome:
		return "Your Raydar Plus trial has started"
	case TrialTypeHalfway:
		return "You're halfway through Raydar Plus"
	case TrialTypeThreeDays:
		return "3 days left in your Plus trial"
	case TrialTypeEnded:
		return "Your Plus trial has ended"
	default:
		return ""
	}
}

func execute(t *template.Template, data any) (string, error) {
	var buf bytes.Buffer
	if err := t.ExecuteTemplate(&buf, "base", data); err != nil {
		return "", fmt.Errorf("executing template: %w", err)
	}
	return strings.TrimSpace(buf.String()), nil
}
