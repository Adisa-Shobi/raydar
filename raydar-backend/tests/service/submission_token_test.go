package service_test

import (
	"regexp"
	"strings"
	"testing"

	"github.com/shobi/raydar-backend/internal/service"
)

// tokenForm is the displayed form generation and extraction must both
// produce — matches the RFC 4648 base32 alphabet (A-Z + 2-7). Three groups
// of 4 chars = 60 bits of entropy.
var tokenForm = regexp.MustCompile(`^RDR-[A-Z2-7]{4}-[A-Z2-7]{4}-[A-Z2-7]{4}$`)

func TestGenerateSubmissionToken_FormatAndAlphabet(t *testing.T) {
	tok, err := service.GenerateSubmissionToken()
	if err != nil {
		t.Fatal(err)
	}
	if !tokenForm.MatchString(tok) {
		t.Fatalf("token %q does not match the expected RDR-XXXX-XXXX format", tok)
	}
}

func TestGenerateSubmissionToken_NoTrivialCollisions(t *testing.T) {
	seen := make(map[string]struct{}, 1000)
	for i := 0; i < 1000; i++ {
		tok, err := service.GenerateSubmissionToken()
		if err != nil {
			t.Fatal(err)
		}
		if _, dup := seen[tok]; dup {
			t.Fatalf("duplicate token in 1000 generations: %q", tok)
		}
		seen[tok] = struct{}{}
	}
}

func TestExtractSubmissionToken(t *testing.T) {
	tok, err := service.GenerateSubmissionToken()
	if err != nil {
		t.Fatal(err)
	}
	cases := []struct {
		name    string
		subject string
		want    string
	}{
		{"bare token", tok, tok},
		{"with Fwd prefix", "Fwd: " + tok + " Receipt", tok},
		{"in brackets", "[" + tok + "] Confirmed", tok},
		{"lowercase echo", "fwd: " + strings.ToLower(tok), tok},
		{"between words", "Your token is " + tok + " — keep safe", tok},
		{"no match", "Just an ordinary subject", ""},
		{"malformed", "RDR-ABC-DEFG-WXYZ", ""},                // wrong segment lengths
		{"forbidden char in token", "RDR-AAA1-AAAA-AAAA", ""}, // 1 is not in base32 alphabet
		{"too short (old 2-group format)", "RDR-AAAA-AAAA", ""},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := service.ExtractSubmissionToken(tc.subject)
			if got != tc.want {
				t.Fatalf("Extract(%q) = %q, want %q", tc.subject, got, tc.want)
			}
		})
	}
}
