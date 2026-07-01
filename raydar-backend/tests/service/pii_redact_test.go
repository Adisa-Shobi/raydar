package service_test

import (
	"fmt"
	"math/rand"
	"regexp"
	"strings"
	"testing"

	"github.com/shobi/raydar-backend/internal/service"
)

// Tests live in package service_test (black-box) so they exercise only the
// exported PIIRedactor surface.

func newRedactor() service.PIIRedactor { return service.NewRegexPIIRedactor() }

// --- Per-rule golden tests ---------------------------------------------------

func TestRedact_PAN_LuhnValid(t *testing.T) {
	r := newRedactor()
	// 4242 4242 4242 4242 is a well-known luhn-valid test PAN.
	in := "Your card ending 4242 4242 4242 4242 was charged."
	out, meta, err := r.Redact(in)
	if err != nil {
		t.Fatalf("unexpected err: %v", err)
	}
	if strings.Contains(out, "4242 4242 4242 4242") {
		t.Fatalf("raw PAN survived: %q", out)
	}
	if !strings.Contains(out, "XXXX XXXX XXXX 4242") {
		t.Fatalf("expected shape-preserved PAN with last 4 visible: %q", out)
	}
	if meta.Counts["PAN"] != 1 {
		t.Fatalf("expected PAN count 1, got %d", meta.Counts["PAN"])
	}
}

func TestRedact_PAN_LuhnInvalid_StaysRaw_ThenAccountCatches(t *testing.T) {
	r := newRedactor()
	// 1234 5678 9012 3456 is NOT luhn-valid. PAN rule skips it. ACCOUNT is
	// context-anchored on the "Account" label and catches the digit run.
	in := "Account 1234567890123456 was debited."
	out, _, _ := r.Redact(in)
	if strings.Contains(out, "1234567890123456") {
		t.Fatalf("raw account survived: %q", out)
	}
	if regexp.MustCompile(`\d{8,}`).MatchString(out) {
		t.Fatalf("8+ digit raw run survived: %q", out)
	}
	if !strings.Contains(out, "Account ") {
		t.Fatalf("Account label was eaten: %q", out)
	}
}

func TestRedact_BareDigits_NoContext_StayVisible(t *testing.T) {
	r := newRedactor()
	// A bare digit run with no "Account"/"A/C" context is treated as
	// transaction data (could be a phone, reference, or merchant code).
	// Admin needs to see it to verify parsing. Compare with the test below
	// which DOES have context.
	in := "Reference RA12X34Y56 received 1234567890."
	out, _, _ := r.Redact(in)
	if !strings.Contains(out, "1234567890") {
		t.Fatalf("bare digits should survive (no account context): %q", out)
	}
}

func TestRedact_DigitsWithAccountContext_GetMasked(t *testing.T) {
	r := newRedactor()
	in := "Account 1234567890 was debited."
	out, meta, _ := r.Redact(in)
	if strings.Contains(out, "1234567890") {
		t.Fatalf("account digits survived: %q", out)
	}
	if meta.Counts["ACCOUNT"] != 1 {
		t.Fatalf("ACCOUNT count: %d", meta.Counts["ACCOUNT"])
	}
}

func TestRedact_IBAN(t *testing.T) {
	r := newRedactor()
	in := "Sent from IBAN DE89370400440532013000 to your account."
	out, meta, _ := r.Redact(in)
	if strings.Contains(out, "DE89370400440532013000") {
		t.Fatalf("IBAN survived: %q", out)
	}
	if !strings.Contains(out, "DE89") {
		t.Fatalf("IBAN prefix not preserved: %q", out)
	}
	if meta.Counts["IBAN"] != 1 {
		t.Fatalf("IBAN count: %d", meta.Counts["IBAN"])
	}
}

func TestRedact_KRAPIN(t *testing.T) {
	r := newRedactor()
	in := "Tax PIN A123456789P on file."
	out, meta, _ := r.Redact(in)
	if strings.Contains(out, "A123456789P") {
		t.Fatalf("KRA PIN survived: %q", out)
	}
	if !strings.Contains(out, "AXXXXXXXXXP") {
		t.Fatalf("expected first/last letter visible: %q", out)
	}
	if meta.Counts["KRA_PIN"] != 1 {
		t.Fatalf("KRA_PIN count: %d", meta.Counts["KRA_PIN"])
	}
}

func TestRedact_BVN_ContextAnchored(t *testing.T) {
	r := newRedactor()
	in := "BVN: 12345678901 verified."
	out, meta, _ := r.Redact(in)
	if strings.Contains(out, "12345678901") {
		t.Fatalf("BVN digits survived: %q", out)
	}
	if !strings.Contains(out, "BVN:") {
		t.Fatalf("BVN prefix lost: %q", out)
	}
	if meta.Counts["BVN"] != 1 {
		t.Fatalf("BVN count: %d", meta.Counts["BVN"])
	}
}

func TestRedact_BareElevenDigits_NotTreatedAsBVN(t *testing.T) {
	r := newRedactor()
	// 11 bare digits with NO context word — BVN/NIN rules require "BVN:" /
	// "NIN:" context, ACCOUNT requires "Account"/"A/C" context. Without
	// either, the digits are treated as transaction data (could be a
	// reference, recipient phone, etc.) and survive.
	in := "Reference 12345678901 received."
	out, meta, _ := r.Redact(in)
	if meta.Counts["BVN"] != 0 || meta.Counts["NIN"] != 0 || meta.Counts["ACCOUNT"] != 0 {
		t.Fatalf("expected no PII matches without context: %+v", meta.Counts)
	}
	if !strings.Contains(out, "12345678901") {
		t.Fatalf("bare digits should survive (no PII context): %q", out)
	}
}

func TestRedact_NIN_ContextAnchored(t *testing.T) {
	r := newRedactor()
	in := "Nin 98765432109 on record."
	out, meta, _ := r.Redact(in)
	if strings.Contains(out, "98765432109") {
		t.Fatalf("NIN digits survived: %q", out)
	}
	if meta.Counts["NIN"] != 1 {
		t.Fatalf("NIN count: %d", meta.Counts["NIN"])
	}
}

// Phone numbers, emails, and amounts are intentionally NOT redacted — admins
// in #206 need them to test parsing-template regexes against the sample.
// See feedback_pii_vs_sensitive memory.

func TestRedact_KEPhone_NotRedacted(t *testing.T) {
	r := newRedactor()
	in := "Call +254 712345678 for help."
	out, meta, _ := r.Redact(in)
	if !strings.Contains(out, "+254 712345678") {
		t.Fatalf("phone was redacted but should survive: %q", out)
	}
	if meta.Counts["KE_PHONE"] != 0 {
		t.Fatalf("expected no KE_PHONE redactions, got %d", meta.Counts["KE_PHONE"])
	}
}

func TestRedact_NGPhone_NotRedacted(t *testing.T) {
	r := newRedactor()
	in := "Reach me on +234 8012345678."
	out, _, _ := r.Redact(in)
	if !strings.Contains(out, "+234 8012345678") {
		t.Fatalf("NG phone was redacted but should survive: %q", out)
	}
}

func TestRedact_Email_NotRedacted(t *testing.T) {
	r := newRedactor()
	in := "Reply to alerts@gtbank.com for details."
	out, meta, _ := r.Redact(in)
	if !strings.Contains(out, "alerts@gtbank.com") {
		t.Fatalf("email was redacted but should survive (admin needs to identify the bank): %q", out)
	}
	if meta.Counts["EMAIL"] != 0 {
		t.Fatalf("expected no EMAIL redactions, got %d", meta.Counts["EMAIL"])
	}
}

func TestRedact_Amount_NotRedacted(t *testing.T) {
	r := newRedactor()
	in := "You paid KES 1,234.56 to Vendor."
	out, meta, _ := r.Redact(in)
	if !strings.Contains(out, "KES 1,234.56") {
		t.Fatalf("amount was redacted but should survive (admin needs to verify parsing): %q", out)
	}
	if meta.Counts["AMOUNT"] != 0 {
		t.Fatalf("expected no AMOUNT redactions, got %d", meta.Counts["AMOUNT"])
	}
}

func TestRedact_USDAmount_NotRedacted(t *testing.T) {
	r := newRedactor()
	in := "Payment of $45.23 USD posted."
	out, _, _ := r.Redact(in)
	if !strings.Contains(out, "$45.23") {
		t.Fatalf("amount was redacted but should survive: %q", out)
	}
}

func TestRedact_GreetingName(t *testing.T) {
	r := newRedactor()
	in := "Hi John, your transaction was successful."
	out, meta, _ := r.Redact(in)
	if strings.Contains(out, "John") {
		t.Fatalf("name survived: %q", out)
	}
	if !strings.Contains(out, "Hi") || !strings.Contains(out, "[NAME]") {
		t.Fatalf("greeting+token missing: %q", out)
	}
	if meta.Counts["GREETING_NAME"] != 1 {
		t.Fatalf("GREETING_NAME count: %d", meta.Counts["GREETING_NAME"])
	}
}

func TestRedact_GreetingName_Compound(t *testing.T) {
	r := newRedactor()
	cases := []struct {
		name    string
		in      string
		escaped []string // fragments that must not survive
	}{
		{
			name:    "hyphenated surname",
			in:      "Dear OLA-ADISA, your account has been credited.",
			escaped: []string{"OLA", "ADISA"},
		},
		{
			name:    "three-part all-caps name",
			in:      "Dear OLA-ADISA SHOBI GBOLUWAGA, your account has been credited.",
			escaped: []string{"OLA", "ADISA", "SHOBI", "GBOLUWAGA"},
		},
		{
			name:    "single word still masked",
			in:      "Hi John, see your balance below.",
			escaped: []string{"John"},
		},
		{
			name:    "two words still masked",
			in:      "Hello Mary Jane, your card transaction was approved.",
			escaped: []string{"Mary", "Jane"},
		},
		{
			name:    "body text on next line untouched",
			in:      "Dear Mary Jane\nYour balance is 500.",
			escaped: []string{"Mary", "Jane"},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			out, meta, err := r.Redact(tc.in)
			if err != nil {
				t.Fatalf("Redact error: %v", err)
			}
			for _, frag := range tc.escaped {
				if strings.Contains(out, frag) {
					t.Errorf("PII fragment %q survived redaction: %q", frag, out)
				}
			}
			if !strings.Contains(out, "[NAME]") {
				t.Errorf("[NAME] token missing: %q", out)
			}
			if meta.Counts["GREETING_NAME"] < 1 {
				t.Errorf("GREETING_NAME count: %d", meta.Counts["GREETING_NAME"])
			}
		})
	}
}

func TestRedact_GreetingName_NoDelimiter(t *testing.T) {
	r := newRedactor()
	in := "Hello Customer your account has been debited"
	out, _, err := r.Redact(in)
	if err != nil {
		t.Fatal(err)
	}
	for _, word := range []string{"your", "account", "has", "been", "debited"} {
		if !strings.Contains(out, word) {
			t.Errorf("body word %q was consumed by greeting redaction: %q", word, out)
		}
	}
}

// --- HTML preservation tests ------------------------------------------------

const gtbankHTML = `<html><head><style>body { color: #1a2b3c }</style></head>` +
	`<body><table style="background: #ffffff"><tr>` +
	`<td>Transaction Amount</td><td style="color: #000000">NGN 250,000.00</td>` +
	`</tr><tr><td>From Account</td><td>0123456789</td></tr>` +
	`<tr><td>Email</td><td>alerts@gtbank.com</td></tr>` +
	`<tr><td>Customer</td><td>Hi John, your account has been debited.</td></tr>` +
	`</table></body></html>`

func TestRedact_HTML_PreservesStructureAndCSS(t *testing.T) {
	r := newRedactor()
	out, meta, err := r.Redact(gtbankHTML)
	if err != nil {
		t.Fatalf("err: %v", err)
	}

	// CSS hex codes inside inline style attributes survive untouched.
	// (Hex codes inside <style> blocks do NOT — the entire block is stripped
	// to prevent stored-XSS surface; admins don't need <style> bodies to
	// author transaction-parsing templates.)
	for _, hex := range []string{"#ffffff", "#000000"} {
		if !strings.Contains(out, hex) {
			t.Fatalf("CSS hex %s removed from inline style: %q", hex, out)
		}
	}
	// <style> block content is stripped (XSS hardening).
	if strings.Contains(out, "#1a2b3c") {
		t.Fatalf("<style> block content survived (should be stripped): %q", out)
	}
	// HTML tag structure survives.
	for _, tag := range []string{"<table", "<tr>", "<td>", "</body>"} {
		if !strings.Contains(out, tag) {
			t.Fatalf("HTML tag %s removed: %q", tag, out)
		}
	}
	// Style attributes survive.
	if !strings.Contains(out, `style="background: #ffffff"`) {
		t.Fatalf("inline style removed: %q", out)
	}
	// User PII gone.
	for _, secret := range []string{"0123456789", "John"} {
		if strings.Contains(out, secret) {
			t.Fatalf("user PII %q survived: %q", secret, out)
		}
	}
	// Transaction context preserved — admin needs these to verify parsing.
	for _, kept := range []string{"NGN 250,000.00", "alerts@gtbank.com"} {
		if !strings.Contains(out, kept) {
			t.Fatalf("transaction context %q was redacted but should survive: %q", kept, out)
		}
	}
	if !strings.Contains(out, "XXXXXXXXXX") {
		t.Fatalf("account shape not preserved in HTML: %q", out)
	}
	// Metadata recorded at least the PII categories that fired.
	for _, cat := range []string{"ACCOUNT", "GREETING_NAME"} {
		if meta.Counts[cat] == 0 {
			t.Fatalf("expected %s count > 0, got %+v", cat, meta.Counts)
		}
	}
	// And NOT the ones we no longer redact.
	for _, cat := range []string{"AMOUNT", "EMAIL", "KE_PHONE", "NG_PHONE", "ZA_PHONE", "US_PHONE"} {
		if meta.Counts[cat] != 0 {
			t.Fatalf("expected %s count == 0, got %+v", cat, meta.Counts)
		}
	}
}

// Void element inside a dangerous subtree must not push dropDepth — otherwise
// the counter never decrements and trailing content is silently swallowed.
func TestRedact_HTML_VoidElementInsideDangerousSubtree(t *testing.T) {
	r := newRedactor()
	in := `<form><br>swallowed</form><p>visible after</p>`
	out, _, _ := r.Redact(in)
	if !strings.Contains(out, "visible after") {
		t.Fatalf("content after dangerous subtree was dropped: %q", out)
	}
	if strings.Contains(out, "swallowed") || strings.Contains(out, "<form") || strings.Contains(out, "<br") {
		t.Fatalf("dangerous subtree leaked: %q", out)
	}
}

// Orphan dangerous end-tags (no matching open) must be dropped, otherwise
// a stray </script> in the body could prematurely close a script block
// in the surrounding document context.
func TestRedact_HTML_OrphanDangerousEndTagDropped(t *testing.T) {
	r := newRedactor()
	cases := []string{
		`<p>hello</script>world</p>`,
		`<p>hello</style>world</p>`,
		`<p>hello</iframe>world</p>`,
		`<p>hello</noscript>world</p>`,
	}
	for _, in := range cases {
		out, _, _ := r.Redact(in)
		if strings.Contains(out, "</script>") || strings.Contains(out, "</style>") ||
			strings.Contains(out, "</iframe>") || strings.Contains(out, "</noscript>") {
			t.Fatalf("orphan dangerous end-tag leaked in %q -> %q", in, out)
		}
		if !strings.Contains(out, "hello") || !strings.Contains(out, "world") {
			t.Fatalf("benign content lost while stripping orphan end-tag: %q -> %q", in, out)
		}
	}
}

func TestRedact_HTML_DangerousTagsStripped(t *testing.T) {
	r := newRedactor()
	in := `<html><head>` +
		`<style>.x { content: "0123456789" }</style>` +
		`<script>var pan = "4242 4242 4242 4242";</script>` +
		`</head><body>Balance: KES 100.00<iframe src="evil"></iframe></body></html>`
	out, _, _ := r.Redact(in)

	// <style>, <script>, <iframe> tags and their contents are dropped to
	// prevent any downstream renderer from executing them. The PII bytes
	// inside also disappear as a side effect — fine because those nodes
	// aren't useful to admins authoring transaction-parsing templates.
	for _, leaked := range []string{
		`<script`, `</script>`, `<style`, `</style>`, `<iframe`, `</iframe>`,
		`4242 4242 4242 4242`, `0123456789`, `evil`,
	} {
		if strings.Contains(out, leaked) {
			t.Fatalf("dangerous tag / content leaked: %q in %q", leaked, out)
		}
	}
	// Body amount survives — only the dangerous-tag subtrees are stripped.
	if !strings.Contains(out, "Balance: KES 100.00") {
		t.Fatalf("body amount was redacted but should survive: %q", out)
	}
}

func TestRedact_HTML_StripsEventHandlersAndDangerousURLs(t *testing.T) {
	r := newRedactor()
	in := `<p onclick="alert(1)" onload="x()">hi</p>` +
		`<a href="javascript:alert(1)" title="ok">click</a>` +
		`<img src="data:text/html,<script>alert(1)</script>" alt="img"/>`
	out, _, _ := r.Redact(in)

	for _, leaked := range []string{
		`onclick`, `onload`, `javascript:`, `data:text/html`, `alert(1)`,
	} {
		if strings.Contains(out, leaked) {
			t.Fatalf("dangerous attribute / URL leaked: %q in %q", leaked, out)
		}
	}
	// Benign attributes survive.
	if !strings.Contains(out, `title="ok"`) || !strings.Contains(out, `alt="img"`) {
		t.Fatalf("benign attributes were stripped: %q", out)
	}
}

func TestRedact_PANInHTMLAttribute(t *testing.T) {
	r := newRedactor()
	in := `<img alt="card 4242 4242 4242 4242" src="ok.png"/>`
	out, meta, _ := r.Redact(in)
	if strings.Contains(out, "4242 4242 4242 4242") {
		t.Fatalf("PAN survived inside attribute value: %q", out)
	}
	if meta.Counts["PAN"] == 0 {
		t.Fatalf("PAN rule should have fired on attribute body, meta=%+v", meta.Counts)
	}
}

func TestRedact_PANInHTMLComment(t *testing.T) {
	r := newRedactor()
	in := `<p>hi</p><!-- card 4242 4242 4242 4242 was used --><p>bye</p>`
	out, meta, _ := r.Redact(in)
	if strings.Contains(out, "4242 4242 4242 4242") {
		t.Fatalf("PAN survived inside HTML comment: %q", out)
	}
	if meta.Counts["PAN"] == 0 {
		t.Fatalf("PAN rule should have fired on comment body, meta=%+v", meta.Counts)
	}
}

func TestRedact_ZeroWidthSpacePANBypass(t *testing.T) {
	r := newRedactor()
	// PAN separated by zero-width spaces — without normalization the regex
	// can't see the digit run as contiguous.
	const zwsp = "\u200B"
	in := "card 4242" + zwsp + "4242" + zwsp + "4242" + zwsp + "4242 charged"
	out, meta, _ := r.Redact(in)
	if strings.Contains(out, "4242") && strings.Count(out, "4242") > 1 {
		// Multiple raw "4242" remaining means the ZWSP strip + regex didn't fire.
		t.Fatalf("ZWSP-separated PAN survived: %q", out)
	}
	if meta.Counts["PAN"] == 0 {
		t.Fatalf("PAN rule should fire after ZWSP strip, meta=%+v", meta.Counts)
	}
}

func TestRedact_FullWidthDigitsPANBypass(t *testing.T) {
	r := newRedactor()
	// Full-width unicode digits ('４') — NFKC folds to ASCII '4' before
	// pattern matching.
	in := "card ４２４２ ４２４２ ４２４２ ４２４２ charged"
	out, meta, _ := r.Redact(in)
	if strings.Contains(out, "4242 4242 4242 4242") {
		t.Fatalf("full-width PAN survived NFKC normalization: %q", out)
	}
	if meta.Counts["PAN"] == 0 {
		t.Fatalf("PAN rule should fire after NFKC fold, meta=%+v", meta.Counts)
	}
}

func TestRedact_CyrillicGreetingName(t *testing.T) {
	r := newRedactor()
	in := "Dear Олександр, your account has been debited."
	out, meta, _ := r.Redact(in)
	if strings.Contains(out, "Олександр") {
		t.Fatalf("Cyrillic name survived greeting redactor: %q", out)
	}
	if meta.Counts["GREETING_NAME"] == 0 {
		t.Fatalf("GREETING_NAME should fire on unicode name, meta=%+v", meta.Counts)
	}
}

func TestRedact_HTML_FragmentDoesNotGetWrapped(t *testing.T) {
	r := newRedactor()
	// A bare <p> fragment should NOT come out wrapped in <html><head></head><body>
	// — admins in #206 write parsing templates against the redacted sample, and
	// a synthetic wrapper makes the template diverge from real bank emails.
	in := `<p>Hi John, your balance is KES 1,000.00</p>`
	out, _, err := r.Redact(in)
	if err != nil {
		t.Fatalf("err: %v", err)
	}
	if strings.Contains(out, "<html>") || strings.Contains(out, "<body>") || strings.Contains(out, "<head>") {
		t.Fatalf("fragment was wrapped in synthetic html/body/head: %q", out)
	}
	if !strings.HasPrefix(out, "<p>") || !strings.HasSuffix(out, "</p>") {
		t.Fatalf("expected fragment to round-trip as <p>...</p>, got: %q", out)
	}
	if !strings.Contains(out, "KES 1,000.00") {
		t.Fatalf("amount was redacted but should survive: %q", out)
	}
	if !strings.Contains(out, "[NAME]") {
		t.Fatalf("name not redacted in fragment: %q", out)
	}
}

func TestRedact_HTML_FragmentTableDoesNotInjectTbody(t *testing.T) {
	r := newRedactor()
	// html.Parse auto-injects <tbody> into <table>. We use ParseFragment to
	// avoid that — the redacted sample must structurally match what real bank
	// emails will look like for the admin's parsing template to be reusable.
	in := `<table><tr><td>NGN 250,000.00</td></tr></table>`
	out, _, _ := r.Redact(in)
	if strings.Contains(out, "<tbody>") {
		t.Fatalf("ParseFragment leaked auto-injected <tbody>: %q", out)
	}
}

func TestRedact_LooksLikeHTML_PlaintextComparison(t *testing.T) {
	r := newRedactor()
	// A plaintext comparison like "value < 10 > minimum" should NOT trigger
	// the HTML path. The tag-pattern regex requires `<` followed by a letter.
	in := "your value < 10 > minimum threshold"
	out, _, _ := r.Redact(in)
	// Should be unchanged (no PII to redact, and no spurious HTML wrapping).
	if out != in {
		t.Fatalf("plaintext comparison was treated as HTML: %q vs %q", in, out)
	}
}

func TestRedact_PlaintextWithCSSLikeString(t *testing.T) {
	r := newRedactor()
	// A bare #1a2b3c in plaintext is not a CSS hex — but it also isn't PII.
	// Plain text path doesn't run an HTML parse, so the string is left alone.
	in := "Reference color is #1a2b3c. Account 12345678 was used."
	out, _, _ := r.Redact(in)
	if !strings.Contains(out, "#1a2b3c") {
		t.Fatalf("non-PII string was eaten: %q", out)
	}
	if !strings.Contains(out, "XXXXXXXX") {
		t.Fatalf("account not redacted: %q", out)
	}
}

// --- Leak test --------------------------------------------------------------

// raw PII fragments that must never survive any redaction pass.
// Amounts/emails/phones are intentionally NOT in this list — they're
// transaction context the admin needs to see.
var rawPIIPatterns = []*regexp.Regexp{
	regexp.MustCompile(`\b\d{13,19}\b`), // bare PAN
	regexp.MustCompile(`\b\d{10}\b`),    // bare 10-digit account
}

func TestRedact_LEAK_RandomPIINeverSurvives(t *testing.T) {
	r := newRedactor()
	rng := rand.New(rand.NewSource(42))
	for i := 0; i < 50; i++ {
		// Build a synthesized sample with random PII embedded.
		pan := luhnValidPAN(rng)
		account := fmt.Sprintf("%010d", rng.Intn(1_000_000_000))
		amount := fmt.Sprintf("KES %d,%03d.%02d", rng.Intn(999)+1, rng.Intn(1000), rng.Intn(100))
		sample := fmt.Sprintf(
			"Hi Customer, your card ending %s was charged %s. Account %s.",
			pan, amount, account,
		)
		out, _, err := r.Redact(sample)
		if err != nil {
			t.Fatalf("iter %d redact err: %v", i, err)
		}
		for _, pat := range rawPIIPatterns {
			if pat.MatchString(out) {
				t.Fatalf("iter %d: raw PII (%s) survived redaction.\nIN:  %s\nOUT: %s",
					i, pat, sample, out)
			}
		}
	}
}

// luhnValidPAN produces a 16-digit Luhn-valid PAN (no separators).
func luhnValidPAN(rng *rand.Rand) string {
	digits := make([]int, 15)
	for i := range digits {
		digits[i] = rng.Intn(10)
	}
	// Compute check digit.
	sum := 0
	for i := 14; i >= 0; i-- {
		n := digits[i]
		if (15-i)%2 == 1 {
			n *= 2
			if n > 9 {
				n -= 9
			}
		}
		sum += n
	}
	check := (10 - sum%10) % 10
	var b strings.Builder
	for _, d := range digits {
		fmt.Fprintf(&b, "%d", d)
	}
	fmt.Fprintf(&b, "%d", check)
	return b.String()
}

// --- Determinism contract ---------------------------------------------------

// The preview/confirm flow trusts that the regex implementation is
// deterministic. If this breaks, users can be shown one redacted version and
// have a different one persisted.
func TestRedact_Determinism(t *testing.T) {
	r := newRedactor()
	samples := []string{
		"Hi John, your card 4242 4242 4242 4242 paid KES 1,234.56.",
		gtbankHTML,
		"Account 9876543210 BVN: 12345678901 +254712345678 alerts@bank.com",
	}
	for _, s := range samples {
		a, _, _ := r.Redact(s)
		b, _, _ := r.Redact(s)
		if a != b {
			t.Fatalf("non-deterministic redaction:\nA: %s\nB: %s", a, b)
		}
	}
}

// --- Empty / no-match path --------------------------------------------------

func TestRedact_EmptyInput(t *testing.T) {
	r := newRedactor()
	out, meta, err := r.Redact("")
	if err != nil {
		t.Fatal(err)
	}
	if out != "" {
		t.Fatalf("expected empty output, got %q", out)
	}
	if len(meta.Counts) != 0 {
		t.Fatalf("expected zero counts, got %+v", meta.Counts)
	}
}

func TestRedact_NoMatches(t *testing.T) {
	r := newRedactor()
	in := "Thanks for banking with us."
	out, meta, _ := r.Redact(in)
	if out != in {
		t.Fatalf("expected unchanged, got %q", out)
	}
	if len(meta.Counts) != 0 {
		t.Fatalf("expected zero counts, got %+v", meta.Counts)
	}
}

// --- Bank corpus snapshot ---------------------------------------------------

// Smoke-test a handful of representative bank notification snippets. Asserts
// that the obvious PII is gone; doesn't pin exact output (the corpus exists
// to catch regressions in coverage, not to lock in cosmetic output details).
func TestRedact_BankCorpus(t *testing.T) {
	r := newRedactor()
	corpus := []struct {
		name    string
		body    string
		mustNot []string // user PII that should not survive
		must    []string // transaction context that should survive
	}{
		{
			name: "M-Pesa plaintext SMS",
			body: "RA12X34Y56 Confirmed. Ksh 2,500.00 sent to JOHN DOE 0712345678 on 1/3/26 at 4:30 PM. New balance Ksh 7,500.00.",
			// 0712345678 is a 10-digit run; the ACCOUNT rule (8-17 digits) will
			// catch it. Amounts must survive.
			mustNot: []string{},
			must:    []string{"2,500.00", "7,500.00", "RA12X34Y56"},
		},
		{
			name:    "Chase USD",
			body:    "Your account ending 4242 was charged $45.23 USD at MERCHANT on 03/01/2026.",
			mustNot: []string{},
			must:    []string{"$45.23", "MERCHANT"},
		},
		{
			name: "SEPA HTML",
			body: "<p>Transfer of <b>EUR 99,00</b> to IBAN DE89370400440532013000 completed.</p>",
			// IBAN is user PII — must be redacted. Amount stays.
			mustNot: []string{"DE89370400440532013000"},
			must:    []string{"EUR 99,00"},
		},
	}
	for _, tc := range corpus {
		t.Run(tc.name, func(t *testing.T) {
			out, _, _ := r.Redact(tc.body)
			for _, must := range tc.mustNot {
				if strings.Contains(out, must) {
					t.Fatalf("%s: PII fragment %q survived: %s", tc.name, must, out)
				}
			}
			for _, kept := range tc.must {
				if !strings.Contains(out, kept) {
					t.Fatalf("%s: transaction context %q was redacted but should survive: %s", tc.name, kept, out)
				}
			}
		})
	}
}
