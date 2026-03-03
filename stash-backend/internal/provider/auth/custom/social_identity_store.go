package custom

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"
)

type socialIdentityRecord struct {
	ID       string
	UserID   string
	Provider string
	Subject  string
}

type socialIdentityStore interface {
	findByProviderSubject(ctx context.Context, provider, subject string) (*socialIdentityRecord, error)
	insert(ctx context.Context, userID, provider, subject string) error
}

type pgSocialIdentityStore struct {
	db *pgxpool.Pool
}

func newPgSocialIdentityStore(db *pgxpool.Pool) *pgSocialIdentityStore {
	return &pgSocialIdentityStore{db: db}
}

func (s *pgSocialIdentityStore) findByProviderSubject(ctx context.Context, provider, subject string) (*socialIdentityRecord, error) {
	row := s.db.QueryRow(ctx, `
		SELECT id, user_id, provider, subject
		FROM social_identities
		WHERE provider = $1 AND subject = $2`, provider, subject)

	var r socialIdentityRecord
	err := row.Scan(&r.ID, &r.UserID, &r.Provider, &r.Subject)
	if err != nil {
		if err.Error() == "no rows in result set" {
			return nil, nil
		}
		return nil, fmt.Errorf("querying social identity: %w", err)
	}
	return &r, nil
}

func (s *pgSocialIdentityStore) insert(ctx context.Context, userID, provider, subject string) error {
	_, err := s.db.Exec(ctx, `
		INSERT INTO social_identities (user_id, provider, subject)
		VALUES ($1, $2, $3)
		ON CONFLICT (provider, subject) DO NOTHING`, userID, provider, subject)
	if err != nil {
		return fmt.Errorf("inserting social identity: %w", err)
	}
	return nil
}
