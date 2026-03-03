package custom

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

// Compile-time interface check.
var _ RefreshStore = (*pgRefreshStore)(nil)

type pgRefreshStore struct {
	db *pgxpool.Pool
}

func newPgRefreshStore(db *pgxpool.Pool) *pgRefreshStore {
	return &pgRefreshStore{db: db}
}

func (s *pgRefreshStore) Insert(ctx context.Context, token *RefreshToken) error {
	_, err := s.db.Exec(ctx, `
		INSERT INTO refresh_tokens (id, user_id, family_id, token_hash, expires_at, created_at)
		VALUES ($1, $2, $3, $4, $5, $6)`,
		token.ID, token.UserID, token.FamilyID, token.TokenHash, token.ExpiresAt, token.CreatedAt,
	)
	if err != nil {
		return fmt.Errorf("inserting refresh token: %w", err)
	}
	return nil
}

func (s *pgRefreshStore) GetByHash(ctx context.Context, hash []byte) (*RefreshToken, error) {
	row := s.db.QueryRow(ctx, `
		SELECT id, user_id, family_id, token_hash, expires_at, used_at, replaced_by, created_at
		FROM refresh_tokens
		WHERE token_hash = $1`, hash)

	var t RefreshToken
	err := row.Scan(&t.ID, &t.UserID, &t.FamilyID, &t.TokenHash, &t.ExpiresAt, &t.UsedAt, &t.ReplacedBy, &t.CreatedAt)
	if err != nil {
		if err.Error() == "no rows in result set" {
			return nil, nil
		}
		return nil, fmt.Errorf("querying refresh token by hash: %w", err)
	}
	return &t, nil
}

func (s *pgRefreshStore) MarkUsed(ctx context.Context, id string, usedAt time.Time, replacedBy string) error {
	_, err := s.db.Exec(ctx, `
		UPDATE refresh_tokens SET used_at = $1, replaced_by = $2 WHERE id = $3`,
		usedAt, replacedBy, id,
	)
	if err != nil {
		return fmt.Errorf("marking refresh token used: %w", err)
	}
	return nil
}

func (s *pgRefreshStore) RevokeFamily(ctx context.Context, familyID string) error {
	_, err := s.db.Exec(ctx, `
		UPDATE refresh_tokens SET used_at = now() WHERE family_id = $1 AND used_at IS NULL`,
		familyID,
	)
	if err != nil {
		return fmt.Errorf("revoking refresh token family: %w", err)
	}
	return nil
}

func (s *pgRefreshStore) RevokeAllForUser(ctx context.Context, userID string) error {
	_, err := s.db.Exec(ctx, `
		UPDATE refresh_tokens SET used_at = now() WHERE user_id = $1 AND used_at IS NULL`,
		userID,
	)
	if err != nil {
		return fmt.Errorf("revoking all refresh tokens for user: %w", err)
	}
	return nil
}
