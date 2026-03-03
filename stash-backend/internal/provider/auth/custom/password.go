package custom

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"fmt"
	"strings"
	"unicode/utf8"

	"golang.org/x/crypto/argon2"
)

const (
	argon2KeyLen  = 32
	argon2SaltLen = 16
	argon2Version = argon2.Version
)

type Argon2Params struct {
	Memory      uint32 // KiB (default: 19456 = 19 MiB)
	Iterations  uint32
	Parallelism uint8
}

type PasswordHasher struct {
	pepper    []byte
	params    Argon2Params
	dummyHash string
}

func NewPasswordHasher(pepper []byte, params Argon2Params) (*PasswordHasher, error) {
	if len(pepper) == 0 {
		return nil, fmt.Errorf("password pepper must not be empty")
	}

	h := &PasswordHasher{
		pepper: pepper,
		params: params,
	}

	dummy, err := h.Hash("dummypassword!1")
	if err != nil {
		return nil, fmt.Errorf("pre-computing dummy hash: %w", err)
	}
	h.dummyHash = dummy

	return h, nil
}

// Hash produces an encoded Argon2id hash string.
// Format: $argon2id$v=<version>$m=<memory>,t=<iterations>,p=<parallelism>$<salt>$<hash>
func (h *PasswordHasher) Hash(password string) (string, error) {
	salt := make([]byte, argon2SaltLen)
	if _, err := rand.Read(salt); err != nil {
		return "", fmt.Errorf("generating salt: %w", err)
	}

	peppered := h.applyPepper([]byte(password))
	key := argon2.IDKey(peppered, salt, h.params.Iterations, h.params.Memory, h.params.Parallelism, argon2KeyLen)

	return encode(key, salt, h.params), nil
}

func (h *PasswordHasher) Compare(password, encodedHash string) (bool, error) {
	key, salt, params, err := decode(encodedHash)
	if err != nil {
		return false, err
	}

	peppered := h.applyPepper([]byte(password))
	candidate := argon2.IDKey(peppered, salt, params.Iterations, params.Memory, params.Parallelism, uint32(len(key)))

	return subtle.ConstantTimeCompare(key, candidate) == 1, nil
}

// CompareDummy burns CPU time equivalent to a real comparison, preventing
// timing oracles from revealing account existence.
func (h *PasswordHasher) CompareDummy(password string) {
	_, _ = h.Compare(password, h.dummyHash)
}

func (h *PasswordHasher) applyPepper(password []byte) []byte {
	mac := hmac.New(sha256.New, h.pepper)
	mac.Write(password)
	return mac.Sum(nil)
}

const (
	minPasswordLen = 8
	maxPasswordLen = 72
)

func ValidatePassword(password string) error {
	n := utf8.RuneCountInString(password)
	if n < minPasswordLen {
		return fmt.Errorf("password must be at least %d characters", minPasswordLen)
	}
	if n > maxPasswordLen {
		return fmt.Errorf("password must be at most %d characters", maxPasswordLen)
	}
	return nil
}

// Format: $argon2id$v=19$m=<memory>,t=<iterations>,p=<parallelism>$<base64-salt>$<base64-hash>

func encode(key, salt []byte, params Argon2Params) string {
	b64Salt := base64.RawStdEncoding.EncodeToString(salt)
	b64Key := base64.RawStdEncoding.EncodeToString(key)
	return fmt.Sprintf("$argon2id$v=%d$m=%d,t=%d,p=%d$%s$%s",
		argon2Version, params.Memory, params.Iterations, params.Parallelism, b64Salt, b64Key)
}

func decode(encoded string) (key, salt []byte, params Argon2Params, err error) {
	parts := strings.Split(encoded, "$")
	if len(parts) != 6 {
		return nil, nil, params, fmt.Errorf("invalid hash format: expected 6 parts, got %d", len(parts))
	}

	if parts[1] != "argon2id" {
		return nil, nil, params, fmt.Errorf("unsupported algorithm: %s", parts[1])
	}

	var version int
	if _, err := fmt.Sscanf(parts[2], "v=%d", &version); err != nil {
		return nil, nil, params, fmt.Errorf("parsing version: %w", err)
	}
	if version != argon2Version {
		return nil, nil, params, fmt.Errorf("unsupported argon2 version: %d", version)
	}

	if _, err := fmt.Sscanf(parts[3], "m=%d,t=%d,p=%d", &params.Memory, &params.Iterations, &params.Parallelism); err != nil {
		return nil, nil, params, fmt.Errorf("parsing parameters: %w", err)
	}

	salt, err = base64.RawStdEncoding.DecodeString(parts[4])
	if err != nil {
		return nil, nil, params, fmt.Errorf("decoding salt: %w", err)
	}

	key, err = base64.RawStdEncoding.DecodeString(parts[5])
	if err != nil {
		return nil, nil, params, fmt.Errorf("decoding hash: %w", err)
	}

	return key, salt, params, nil
}
