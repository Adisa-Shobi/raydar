package social

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// IdentityRecord represents a persisted social identity link.
type IdentityRecord struct {
	ID       string
	UserID   string
	Provider string
	Subject  string
}

// IdentityStore manages social identity records.
type IdentityStore interface {
	FindByProviderSubject(ctx context.Context, provider, subject string) (*IdentityRecord, error)
	Insert(ctx context.Context, userID, provider, subject string) error
	// SetRefreshToken stores an encrypted provider refresh token for the user.
	// Called at SocialLogin time when the provider returns a refresh token.
	SetRefreshToken(ctx context.Context, userID, provider string, enc []byte) error
	// FindRefreshToken returns the encrypted refresh token for the user and
	// provider, or nil if none is stored.
	FindRefreshToken(ctx context.Context, userID, provider string) ([]byte, error)
}

type pgIdentityStore struct {
	db *pgxpool.Pool
}

func NewPgIdentityStore(db *pgxpool.Pool) *pgIdentityStore {
	return &pgIdentityStore{db: db}
}

func (s *pgIdentityStore) FindByProviderSubject(ctx context.Context, provider, subject string) (*IdentityRecord, error) {
	row := s.db.QueryRow(ctx, `
		SELECT id, user_id, provider, subject
		FROM social_identities
		WHERE provider = $1 AND subject = $2`, provider, subject)

	var r IdentityRecord
	err := row.Scan(&r.ID, &r.UserID, &r.Provider, &r.Subject)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}
		return nil, fmt.Errorf("querying social identity: %w", err)
	}
	return &r, nil
}

func (s *pgIdentityStore) Insert(ctx context.Context, userID, provider, subject string) error {
	_, err := s.db.Exec(ctx, `
		INSERT INTO social_identities (user_id, provider, subject)
		VALUES ($1, $2, $3)
		ON CONFLICT (provider, subject) DO NOTHING`, userID, provider, subject)
	if err != nil {
		return fmt.Errorf("inserting social identity: %w", err)
	}
	return nil
}

func (s *pgIdentityStore) SetRefreshToken(ctx context.Context, userID, provider string, enc []byte) error {
	_, err := s.db.Exec(ctx, `
		UPDATE social_identities
		SET refresh_token_enc = $3
		WHERE user_id = $1 AND provider = $2`, userID, provider, enc)
	if err != nil {
		return fmt.Errorf("storing refresh token for provider %s: %w", provider, err)
	}
	return nil
}

func (s *pgIdentityStore) FindRefreshToken(ctx context.Context, userID, provider string) ([]byte, error) {
	var tok []byte
	err := s.db.QueryRow(ctx, `
		SELECT refresh_token_enc FROM social_identities
		WHERE user_id = $1 AND provider = $2 AND refresh_token_enc IS NOT NULL
		LIMIT 1`, userID, provider).Scan(&tok)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}
		return nil, fmt.Errorf("querying refresh token for provider %s: %w", provider, err)
	}
	return tok, nil
}
