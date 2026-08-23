package mailer_test

import (
	"strings"
	"testing"

	"github.com/shobi/raydar-backend/internal/mailer"
)

func TestRenderPasswordReset(t *testing.T) {
	r := mailer.NewRenderer("test.raydarhq.com")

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
	r := mailer.NewRenderer("test.raydarhq.com")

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
	r := mailer.NewRenderer("test.raydarhq.com")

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

func TestRenderTrialEmail_AllTypes(t *testing.T) {
	r := mailer.NewRenderer("test.raydarhq.com")

	types := []string{"welcome", "halfway", "threedays", "ended"}
	for _, emailType := range types {
		t.Run(emailType, func(t *testing.T) {
			html, text, err := r.RenderTrialEmail(emailType, mailer.TrialEmailData{TrialEndDate: "June 30"})
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if html == "" {
				t.Error("HTML output should not be empty")
			}
			if text == "" {
				t.Error("text output should not be empty")
			}
			if !strings.Contains(html, "<!DOCTYPE") {
				t.Error("HTML should be a full email document from the base template")
			}
		})
	}
}

func TestRenderTrialEmail_CardlessThreeDays_NoStoreBillingCopy(t *testing.T) {
	// Card-less trials have no card on file and no App Store/Google Play
	// subscription to cancel; the three-day warning must not claim otherwise.
	r := mailer.NewRenderer("test.raydarhq.com")

	html, text, err := r.RenderTrialEmail("threedays", mailer.TrialEmailData{TrialEndDate: "July 14", IsCardless: true})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	for _, body := range []string{html, text} {
		if strings.Contains(body, "App Store") || strings.Contains(body, "charged") {
			t.Errorf("card-less threedays email must not mention store billing: %s", body)
		}
	}

	html, text, err = r.RenderTrialEmail("threedays", mailer.TrialEmailData{TrialEndDate: "July 14", IsCardless: false})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	for _, body := range []string{html, text} {
		if !strings.Contains(body, "App Store") {
			t.Errorf("store threedays email should still mention App Store/Google Play cancellation: %s", body)
		}
	}
}

func TestRenderTrialEmail_TrialEndDate_Interpolated(t *testing.T) {
	r := mailer.NewRenderer("test.raydarhq.com")

	for _, emailType := range []string{"welcome", "threedays"} {
		t.Run(emailType, func(t *testing.T) {
			html, _, err := r.RenderTrialEmail(emailType, mailer.TrialEmailData{TrialEndDate: "July 14"})
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if !strings.Contains(html, "July 14") {
				t.Errorf("HTML should contain the TrialEndDate for %s email", emailType)
			}
		})
	}
}

func TestRenderTrialEmail_PriceFields_Interpolated(t *testing.T) {
	r := mailer.NewRenderer("test.raydarhq.com")

	// threedays uses AnnualPrice; ended uses both AnnualPrice and MonthlyPrice.
	cases := []struct {
		emailType    string
		wantContains []string
	}{
		{"threedays", []string{"$49"}},
		{"ended", []string{"$49", "$4.99/mo"}},
	}
	for _, tc := range cases {
		t.Run(tc.emailType, func(t *testing.T) {
			html, _, err := r.RenderTrialEmail(tc.emailType, mailer.TrialEmailData{
				TrialEndDate: "June 30",
				AnnualPrice:  "$49",
				MonthlyPrice: "$4.99/mo",
			})
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			for _, want := range tc.wantContains {
				if !strings.Contains(html, want) {
					t.Errorf("HTML should contain %q", want)
				}
			}
		})
	}
}

func TestRenderTrialEmail_PriceFields_FallbackDefaults(t *testing.T) {
	r := mailer.NewRenderer("test.raydarhq.com")

	// Empty price strings — renderer should fall back to its built-in defaults.
	// ended template uses both fields; verify fallback for each.
	html, _, err := r.RenderTrialEmail("ended", mailer.TrialEmailData{
		TrialEndDate: "June 30",
		AnnualPrice:  "",
		MonthlyPrice: "",
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !strings.Contains(html, "$29") {
		t.Error("HTML should contain the default AnnualPrice ($29) when field is empty")
	}
	if !strings.Contains(html, "$3.99/mo") {
		t.Error("HTML should contain the default MonthlyPrice ($3.99/mo) when field is empty")
	}
}

func TestRenderTrialEmail_UnknownType_ReturnsError(t *testing.T) {
	r := mailer.NewRenderer("test.raydarhq.com")

	_, _, err := r.RenderTrialEmail("not-a-real-type", mailer.TrialEmailData{TrialEndDate: "June 30"})
	if err == nil {
		t.Fatal("expected an error for unknown email type, got nil")
	}
}

func TestRenderTemplateRejected(t *testing.T) {
	r := mailer.NewRenderer("test.raydarhq.com")

	html, text, err := r.RenderTemplateRejected(mailer.TemplateRejectedData{BankName: "GTBank"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !strings.Contains(html, "GTBank") {
		t.Error("HTML should contain the bank name")
	}
	if !strings.Contains(text, "GTBank") {
		t.Error("text should contain the bank name")
	}
}

func TestRenderScanComplete(t *testing.T) {
	r := mailer.NewRenderer("test.raydarhq.com")

	html, text, err := r.RenderScanComplete(mailer.ScanCompleteData{Body: "Imported 12 transactions"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !strings.Contains(html, "Imported 12 transactions") {
		t.Error("HTML should contain the scan summary")
	}
	if text != "Imported 12 transactions" {
		t.Error("text should be the scan summary")
	}
}

func TestRenderLargeTransaction(t *testing.T) {
	r := mailer.NewRenderer("test.raydarhq.com")

	html, text, err := r.RenderLargeTransaction(mailer.LargeTransactionData{Body: "A transaction of $500.00 was recorded at Amazon"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !strings.Contains(html, "Amazon") {
		t.Error("HTML should contain the merchant name")
	}
	if text != "A transaction of $500.00 was recorded at Amazon" {
		t.Error("text should be the alert summary")
	}
}

func TestRenderMonthlySpending(t *testing.T) {
	r := mailer.NewRenderer("test.raydarhq.com")

	html, text, err := r.RenderMonthlySpending(mailer.MonthlySpendingData{Body: "You're spending faster than usual this month."})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !strings.Contains(html, "spending faster") {
		t.Error("HTML should contain the spending pace copy")
	}
	if text != "You're spending faster than usual this month." {
		t.Error("text should be the spending pace copy")
	}
}

func TestRenderWeeklyBrief(t *testing.T) {
	r := mailer.NewRenderer("test.raydarhq.com")

	html, text, err := r.RenderWeeklyBrief(mailer.WeeklyBriefData{Body: "You spent $340 this week."})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !strings.Contains(html, "You spent $340 this week.") {
		t.Error("HTML should contain the digest body")
	}
	if text != "You spent $340 this week." {
		t.Error("text should be the digest body")
	}
}
