package social_test

import (
	"encoding/json"
	"testing"

	"github.com/shobi/raydar-backend/internal/provider/auth/custom/social"
)

func TestParseAppleEmailVerified(t *testing.T) {
	tests := []struct {
		name string
		raw  json.RawMessage
		want bool
	}{
		{"bool true", json.RawMessage(`true`), true},
		{"bool false", json.RawMessage(`false`), false},
		{"string true", json.RawMessage(`"true"`), true},
		{"string false", json.RawMessage(`"false"`), false},
		{"nil", nil, false},
		{"number", json.RawMessage(`1`), false},
		{"empty object", json.RawMessage(`{}`), false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := social.ParseEmailVerified(tt.raw)
			if got != tt.want {
				t.Errorf("ParseEmailVerified(%s) = %v, want %v", tt.raw, got, tt.want)
			}
		})
	}
}
