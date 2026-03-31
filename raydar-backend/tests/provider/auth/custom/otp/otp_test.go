package otp_test

import (
	"testing"
	"unicode"

	"github.com/shobi/raydar-backend/internal/provider/auth/custom/otp"
)

func TestGenerate_6Digits(t *testing.T) {
	code, err := otp.Generate()
	if err != nil {
		t.Fatalf("Generate: %v", err)
	}
	if len(code) != 6 {
		t.Fatalf("len = %d, want 6", len(code))
	}
	for _, r := range code {
		if !unicode.IsDigit(r) {
			t.Fatalf("non-digit character %q in code %q", r, code)
		}
	}
}

func TestGenerate_Unique(t *testing.T) {
	a, err := otp.Generate()
	if err != nil {
		t.Fatalf("Generate: %v", err)
	}
	b, err := otp.Generate()
	if err != nil {
		t.Fatalf("Generate: %v", err)
	}
	if a == b {
		t.Errorf("two generated codes should differ, both = %q", a)
	}
}

func TestHash_Deterministic(t *testing.T) {
	h1 := otp.Hash("123456")
	h2 := otp.Hash("123456")
	if string(h1) != string(h2) {
		t.Error("hashing the same code twice should produce the same result")
	}
}

func TestHash_Different(t *testing.T) {
	h1 := otp.Hash("123456")
	h2 := otp.Hash("654321")
	if string(h1) == string(h2) {
		t.Error("hashing different codes should produce different results")
	}
}
