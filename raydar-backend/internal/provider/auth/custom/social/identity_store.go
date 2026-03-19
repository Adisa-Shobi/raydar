package social

import (
	"context"
	"fmt"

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
		if err.Error() == "no rows in result set" {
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
