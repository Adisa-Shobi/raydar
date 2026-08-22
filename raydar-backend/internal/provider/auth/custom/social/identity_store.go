package social

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/shobi/raydar-backend/internal/core/database"
	"github.com/shobi/raydar-backend/internal/middleware/rls"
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
	pool *pgxpool.Pool
}

func NewPgIdentityStore(pool *pgxpool.Pool) *pgIdentityStore {
	return &pgIdentityStore{pool: pool}
}

func (s *pgIdentityStore) FindByProviderSubject(ctx context.Context, provider, subject string) (*IdentityRecord, error) {
	var r IdentityRecord
	err := rls.RunInTx(ctx, s.pool, "", func(ctx context.Context) error {
		row := database.From(ctx, s.pool).QueryRow(ctx, `
			SELECT id, user_id, provider, subject
			FROM social_identities
			WHERE provider = $1 AND subject = $2`, provider, subject)
		return row.Scan(&r.ID, &r.UserID, &r.Provider, &r.Subject)
	})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}
		return nil, fmt.Errorf("querying social identity: %w", err)
	}
	return &r, nil
}

func (s *pgIdentityStore) Insert(ctx context.Context, userID, provider, subject string) error {
	err := rls.RunInTx(ctx, s.pool, "", func(ctx context.Context) error {
		_, err := database.From(ctx, s.pool).Exec(ctx, `
			INSERT INTO social_identities (user_id, provider, subject)
			VALUES ($1, $2, $3)
			ON CONFLICT (provider, subject) DO NOTHING`, userID, provider, subject)
		return err
	})
	if err != nil {
		return fmt.Errorf("inserting social identity: %w", err)
	}
	return nil
}

func (s *pgIdentityStore) SetRefreshToken(ctx context.Context, userID, provider string, enc []byte) error {
	err := rls.RunInTx(ctx, s.pool, "", func(ctx context.Context) error {
		_, err := database.From(ctx, s.pool).Exec(ctx, `
			UPDATE social_identities
			SET refresh_token_enc = $3
			WHERE user_id = $1 AND provider = $2`, userID, provider, enc)
		return err
	})
	if err != nil {
		return fmt.Errorf("storing refresh token for provider %s: %w", provider, err)
	}
	return nil
}

func (s *pgIdentityStore) FindRefreshToken(ctx context.Context, userID, provider string) ([]byte, error) {
	var tok []byte
	err := rls.RunInTx(ctx, s.pool, "", func(ctx context.Context) error {
		return database.From(ctx, s.pool).QueryRow(ctx, `
			SELECT refresh_token_enc FROM social_identities
			WHERE user_id = $1 AND provider = $2 AND refresh_token_enc IS NOT NULL
			LIMIT 1`, userID, provider).Scan(&tok)
	})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}
		return nil, fmt.Errorf("querying refresh token for provider %s: %w", provider, err)
	}
	return tok, nil
}
