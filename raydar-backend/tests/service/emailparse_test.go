package service_test

import (
	"testing"

	"github.com/shobi/raydar-backend/internal/service"
)

func TestExtractForwardedFrom(t *testing.T) {
	cases := []struct {
		name  string
		plain string
		want  string
	}{
		{
			name:  "gmail_marker",
			plain: "---------- Forwarded message ---------\nFrom: Bank Name <bank@example.com>\nSubject: Transaction\n",
			want:  "bank@example.com",
		},
		{
			name:  "apple_mail_marker",
			plain: "Begin forwarded message:\nFrom: bank@example.com\nSubject: Your alert\n",
			want:  "bank@example.com",
		},
		{
			name:  "no_marker_fallback",
			plain: "From: bank@example.com\nSubject: Transaction",
			want:  "bank@example.com",
		},
		{
			name:  "malformed_address",
			plain: "---------- Forwarded message ---------\nFrom: not-an-email\nSubject: hi\n",
			want:  "",
		},
		{
			name:  "empty_input",
			plain: "",
			want:  "",
		},
		{
			name:  "uppercase_normalized",
			plain: "---------- Forwarded message ---------\nFrom: BANK <ALERTS@BANK.KE>\n",
			want:  "alerts@bank.ke",
		},
		{
			name:  "malformed_then_valid",
			plain: "---------- Forwarded message ---------\nFrom: broken-not-an-email\nFrom: alerts@bank.ke\n",
			want:  "alerts@bank.ke",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := service.ExtractForwardedFrom(tc.plain)
			if got != tc.want {
				t.Errorf("ExtractForwardedFrom() = %q, want %q", got, tc.want)
			}
		})
	}
}

func TestExtractForwardedRecipients(t *testing.T) {
	cases := []struct {
		name  string
		plain string
		want  []string
	}{
		{
			name:  "english",
			plain: "---------- Forwarded message ---------\nFrom: Bank <bank@example.com>\nTo: John Doe <john@personal.com>\nSubject: Transaction\n",
			want:  []string{"john@personal.com"},
		},
		{
			name:  "german_an",
			plain: "Begin forwarded message:\nVon: bank@example.com\nAn: john@personal.com\n",
			want:  []string{"john@personal.com"},
		},
		{
			name:  "french_a_accent",
			plain: "---------- Message transféré ---------\nDe : bank@example.com\nÀ : john@personal.com\n",
			want:  []string{"john@personal.com"},
		},
		{
			name:  "russian_komu",
			plain: "---------- Forwarded message ---------\nОт: bank@example.com\nКому: john@personal.com\n",
			want:  []string{"john@personal.com"},
		},
		{
			name:  "japanese",
			plain: "---------- Forwarded message ---------\n差出人: bank@example.com\n送信先: john@personal.com\n",
			want:  []string{"john@personal.com"},
		},
		{
			name:  "swedish_till_not_shadowed_by_til",
			plain: "---------- Vidarebefordrat meddelande ---------\nFrån: bank@example.com\nTill: john@personal.com\n",
			want:  []string{"john@personal.com"},
		},
		{
			name:  "multiple_recipients",
			plain: "---------- Forwarded message ---------\nFrom: bank@example.com\nTo: john@personal.com, jane@personal.com\n",
			want:  []string{"john@personal.com", "jane@personal.com"},
		},
		{
			name:  "uppercase_normalized",
			plain: "---------- Forwarded message ---------\nFrom: bank@example.com\nTo: <JOHN@PERSONAL.COM>\n",
			want:  []string{"john@personal.com"},
		},
		{
			name:  "no_marker_fallback",
			plain: "To: john@personal.com\nSubject: Transaction",
			want:  []string{"john@personal.com"},
		},
		{
			name:  "no_to_line",
			plain: "---------- Forwarded message ---------\nFrom: bank@example.com\nSubject: hi\n",
			want:  nil,
		},
		{
			name:  "empty_input",
			plain: "",
			want:  nil,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := service.ExtractForwardedRecipients(tc.plain)
			if len(got) != len(tc.want) {
				t.Fatalf("ExtractForwardedRecipients() = %v, want %v", got, tc.want)
			}
			for i := range got {
				if got[i] != tc.want[i] {
					t.Errorf("ExtractForwardedRecipients()[%d] = %q, want %q", i, got[i], tc.want[i])
				}
			}
		})
	}
}
