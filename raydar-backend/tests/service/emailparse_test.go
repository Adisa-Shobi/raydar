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
