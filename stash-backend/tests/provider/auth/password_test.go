package auth_test

import (
	"strings"
	"testing"

	"github.com/shobi/stash-backend/internal/provider/auth"
)

var testParams = auth.Argon2Params{
	Memory:      19456,
	Iterations:  2,
	Parallelism: 1,
}

func newTestHasher(t *testing.T) *auth.PasswordHasher {
	t.Helper()
	h, err := auth.NewPasswordHasher([]byte("test-pepper-32-bytes-minimum!!!!"), testParams)
	if err != nil {
		t.Fatalf("NewPasswordHasher: %v", err)
	}
	return h
}

func TestNewPasswordHasherRejectsEmptyPepper(t *testing.T) {
	_, err := auth.NewPasswordHasher([]byte{}, testParams)
	if err == nil {
		t.Fatal("expected error for empty pepper")
	}
}

func TestHashRoundTrip(t *testing.T) {
	h := newTestHasher(t)
	password := "correct-horse-battery"

	encoded, err := h.Hash(password)
	if err != nil {
		t.Fatalf("Hash: %v", err)
	}

	match, err := h.Compare(password, encoded)
	if err != nil {
		t.Fatalf("Compare: %v", err)
	}
	if !match {
		t.Error("Compare should return true for correct password")
	}
}

func TestHashProducesUniqueOutputs(t *testing.T) {
	h := newTestHasher(t)
	password := "same-password"

	h1, _ := h.Hash(password)
	h2, _ := h.Hash(password)

	if h1 == h2 {
		t.Error("two hashes of the same password should differ (unique salts)")
	}
}

func TestCompareRejectsWrongPassword(t *testing.T) {
	h := newTestHasher(t)

	encoded, _ := h.Hash("right-password")

	match, err := h.Compare("wrong-password", encoded)
	if err != nil {
		t.Fatalf("Compare: %v", err)
	}
	if match {
		t.Error("Compare should return false for wrong password")
	}
}

func TestPepperChangesHash(t *testing.T) {
	password := "same-password"

	h1, _ := auth.NewPasswordHasher([]byte("pepper-one-32-bytes-minimum!!!!!"), testParams)
	h2, _ := auth.NewPasswordHasher([]byte("pepper-two-32-bytes-minimum!!!!!"), testParams)

	encoded, _ := h1.Hash(password)

	match, _ := h2.Compare(password, encoded)
	if match {
		t.Error("hash created with pepper-one should not verify with pepper-two")
	}
}

func TestHashEncodingFormat(t *testing.T) {
	h := newTestHasher(t)
	encoded, _ := h.Hash("test-password")

	if !strings.HasPrefix(encoded, "$argon2id$v=") {
		t.Errorf("hash should start with $argon2id$v=, got: %s", encoded)
	}

	parts := strings.Split(encoded, "$")
	if len(parts) != 6 {
		t.Errorf("hash should have 6 $-delimited parts, got %d", len(parts))
	}
}

func TestCompareRejectsInvalidHash(t *testing.T) {
	h := newTestHasher(t)

	tests := []struct {
		name string
		hash string
	}{
		{"empty", ""},
		{"garbage", "not-a-hash"},
		{"wrong algorithm", "$bcrypt$v=19$m=19456,t=2,p=1$c2FsdA$aGFzaA"},
		{"wrong version", "$argon2id$v=99$m=19456,t=2,p=1$c2FsdA$aGFzaA"},
		{"missing parts", "$argon2id$v=19$m=19456,t=2,p=1$c2FsdA"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := h.Compare("password", tt.hash)
			if err == nil {
				t.Error("expected error for invalid hash")
			}
		})
	}
}

func TestCompareDummyDoesNotPanic(t *testing.T) {
	h := newTestHasher(t)
	h.CompareDummy("any-password")
}

func TestValidatePassword(t *testing.T) {
	tests := []struct {
		name     string
		password string
		wantErr  bool
	}{
		{"valid 8 chars", "abcdefgh", false},
		{"valid long", strings.Repeat("a", 72), false},
		{"too short", "abc", true},
		{"empty", "", true},
		{"7 chars", "abcdefg", true},
		{"too long", strings.Repeat("a", 73), true},
		{"unicode counted as runes", "日本語のパスワード", false}, // 8 runes
		{"unicode too short", "日本語", true},                     // 3 runes
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := auth.ValidatePassword(tt.password)
			if (err != nil) != tt.wantErr {
				t.Errorf("ValidatePassword(%q) error = %v, wantErr %v", tt.password, err, tt.wantErr)
			}
		})
	}
}
