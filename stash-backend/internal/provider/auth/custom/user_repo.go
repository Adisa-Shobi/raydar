package custom

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

type userRecord struct {
	ID           string
	Email        string
	PasswordHash *string
	CreatedAt    time.Time
}

type userRepository interface {
	findByEmail(ctx context.Context, email string) (*userRecord, error)
	findByID(ctx context.Context, id string) (*userRecord, error)
	insert(ctx context.Context, email, passwordHash string) (id string, err error)
	insertSocialUser(ctx context.Context, email, provider, providerID string) (id string, err error)
	updatePasswordHash(ctx context.Context, userID, hash string) error
}

type pgUserRepo struct {
	db *pgxpool.Pool
}

func newPgUserRepo(db *pgxpool.Pool) *pgUserRepo {
	return &pgUserRepo{db: db}
}

// findByEmail returns the user with the given email, or (nil, nil) if not found.
func (r *pgUserRepo) findByEmail(ctx context.Context, email string) (*userRecord, error) {
	row := r.db.QueryRow(ctx, `
		SELECT id, email, password_hash, created_at
		FROM users WHERE email = $1`, email)

	var u userRecord
	err := row.Scan(&u.ID, &u.Email, &u.PasswordHash, &u.CreatedAt)
	if err != nil {
		if err.Error() == "no rows in result set" {
			return nil, nil
		}
		return nil, fmt.Errorf("querying user by email: %w", err)
	}
	return &u, nil
}

// findByID returns the user with the given ID, or (nil, nil) if not found.
func (r *pgUserRepo) findByID(ctx context.Context, id string) (*userRecord, error) {
	row := r.db.QueryRow(ctx, `
		SELECT id, email, password_hash, created_at
		FROM users WHERE id = $1`, id)

	var u userRecord
	err := row.Scan(&u.ID, &u.Email, &u.PasswordHash, &u.CreatedAt)
	if err != nil {
		if err.Error() == "no rows in result set" {
			return nil, nil
		}
		return nil, fmt.Errorf("querying user by id: %w", err)
	}
	return &u, nil
}

// insert creates a new user and returns the generated UUID.
func (r *pgUserRepo) insert(ctx context.Context, email, passwordHash string) (string, error) {
	var id string
	err := r.db.QueryRow(ctx, `
		INSERT INTO users (email, auth_provider, auth_provider_id, password_hash)
		VALUES ($1, 'custom', $1, $2)
		RETURNING id`, email, passwordHash).Scan(&id)
	if err != nil {
		return "", fmt.Errorf("inserting user: %w", err)
	}
	return id, nil
}

// insertSocialUser creates a new user via social login (no password hash).
func (r *pgUserRepo) insertSocialUser(ctx context.Context, email, provider, providerID string) (string, error) {
	var id string
	err := r.db.QueryRow(ctx, `
		INSERT INTO users (email, auth_provider, auth_provider_id)
		VALUES ($1, $2, $3)
		RETURNING id`, email, provider, providerID).Scan(&id)
	if err != nil {
		return "", fmt.Errorf("inserting social user: %w", err)
	}
	return id, nil
}

// updatePasswordHash updates the password hash for a user.
func (r *pgUserRepo) updatePasswordHash(ctx context.Context, userID, hash string) error {
	_, err := r.db.Exec(ctx, `
		UPDATE users SET password_hash = $1 WHERE id = $2`, hash, userID)
	if err != nil {
		return fmt.Errorf("updating password hash: %w", err)
	}
	return nil
}
