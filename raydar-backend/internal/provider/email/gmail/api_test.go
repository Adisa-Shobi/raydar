package gmail

import (
	"encoding/base64"
	"testing"
)

func enc(s string) string { return base64.URLEncoding.EncodeToString([]byte(s)) }

func TestExtractBody(t *testing.T) {
	t.Run("nested multipart", func(t *testing.T) {
		parts := []gmailPart{
			{
				MimeType: "multipart/alternative",
				Parts: []gmailPart{
					{MimeType: "text/plain", Body: struct {
						Data string `json:"data"`
					}{Data: enc("plain text")}},
					{MimeType: "text/html", Body: struct {
						Data string `json:"data"`
					}{Data: enc("<p>html</p>")}},
				},
			},
		}
		plain, html := extractBody(parts, "", "multipart/mixed")
		if plain != "plain text" {
			t.Errorf("plain = %q, want %q", plain, "plain text")
		}
		if html != "<p>html</p>" {
			t.Errorf("html = %q, want %q", html, "<p>html</p>")
		}
	})

	t.Run("flat single-part plain fallback", func(t *testing.T) {
		plain, html := extractBody(nil, enc("fallback plain"), "text/plain")
		if plain != "fallback plain" {
			t.Errorf("plain = %q, want %q", plain, "fallback plain")
		}
		if html != "" {
			t.Errorf("html = %q, want empty", html)
		}
	})

	t.Run("html-only backfills plain", func(t *testing.T) {
		parts := []gmailPart{
			{MimeType: "text/html", Body: struct {
				Data string `json:"data"`
			}{Data: enc("<p>only html</p>")}},
		}
		plain, html := extractBody(parts, "", "multipart/alternative")
		if html != "<p>only html</p>" {
			t.Errorf("html = %q, want %q", html, "<p>only html</p>")
		}
		if plain != "<p>only html</p>" {
			t.Errorf("plain backfill = %q, want %q", plain, "<p>only html</p>")
		}
	})
}
