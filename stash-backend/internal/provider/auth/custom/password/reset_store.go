package password

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

const resetTokenBytes = 16 // 128-bit

// ResetStore manages password reset tokens.
type ResetStore interface {
	// Issue invalidates existing unused resets for the user, generates a new
	// 128-bit token, stores its SHA-256 hash, and returns the raw token.
	Issue(ctx context.Context, userID string, expiry time.Duration) (rawToken string, err error)

	// Consume validates a raw reset token, marks it as used, and returns the
	// associated user ID. Returns an error if the token is invalid or expired.
	Consume(ctx context.Context, rawToken string) (userID string, err error)
}

type pgResetStore struct {
	db *pgxpool.Pool
}

func NewPgResetStore(db *pgxpool.Pool) *pgResetStore {
	return &pgResetStore{db: db}
}

func (s *pgResetStore) Issue(ctx context.Context, userID string, expiry time.Duration) (string, error) {
	// Invalidate any existing unused resets for this user.
	_, err := s.db.Exec(ctx, `
		UPDATE password_resets SET used_at = now()
		WHERE user_id = $1 AND used_at IS NULL`, userID)
	if err != nil {
		return "", fmt.Errorf("invalidating old resets: %w", err)
	}

	raw, err := generateResetToken()
	if err != nil {
		return "", err
	}

	hash := hashResetToken(raw)
	expiresAt := time.Now().Add(expiry)

	_, err = s.db.Exec(ctx, `
		INSERT INTO password_resets (user_id, token_hash, expires_at)
		VALUES ($1, $2, $3)`, userID, hash, expiresAt)
	if err != nil {
		return "", fmt.Errorf("inserting reset token: %w", err)
	}

	return raw, nil
}

func (s *pgResetStore) Consume(ctx context.Context, rawToken string) (string, error) {
	hash := hashResetToken(rawToken)

	var userID string
	var expiresAt time.Time
	var id string

	err := s.db.QueryRow(ctx, `
		SELECT id, user_id, expires_at
		FROM password_resets
		WHERE token_hash = $1 AND used_at IS NULL`, hash).Scan(&id, &userID, &expiresAt)
	if err != nil {
		if err.Error() == "no rows in result set" {
			return "", fmt.Errorf("invalid or already used reset token")
		}
		return "", fmt.Errorf("querying reset token: %w", err)
	}

	if time.Now().After(expiresAt) {
		return "", fmt.Errorf("reset token expired")
	}

	_, err = s.db.Exec(ctx, `
		UPDATE password_resets SET used_at = now() WHERE id = $1`, id)
	if err != nil {
		return "", fmt.Errorf("marking reset token used: %w", err)
	}

	return userID, nil
}

func generateResetToken() (string, error) {
	b := make([]byte, resetTokenBytes)
	if _, err := rand.Read(b); err != nil {
		return "", fmt.Errorf("generating reset token: %w", err)
	}
	return base64.RawURLEncoding.EncodeToString(b), nil
}

func hashResetToken(raw string) []byte {
	h := sha256.Sum256([]byte(raw))
	return h[:]
}
