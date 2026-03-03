package user

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

// User models a full row from the users table.
type User struct {
	ID                      string
	Email                   string
	AuthProvider            string
	AuthProviderID          string
	BaseCurrency            *string
	Timezone                *string
	DateFormat              *string
	PasswordHash            *string
	CreatedAt               time.Time
	UpdatedAt               time.Time
	NotificationPreferences []byte // raw JSONB
}

// Repository abstracts user persistence.
type Repository interface {
	FindByEmail(ctx context.Context, email string) (*User, error)
	FindByID(ctx context.Context, id string) (*User, error)
	Insert(ctx context.Context, email, passwordHash string) (string, error)
	InsertSocialUser(ctx context.Context, email, provider, providerID string) (string, error)
	UpdatePasswordHash(ctx context.Context, userID, hash string) error
}

// Compile-time interface check.
var _ Repository = (*pgRepository)(nil)

type pgRepository struct {
	db *pgxpool.Pool
}

// NewPgRepository returns a Repository backed by PostgreSQL.
func NewPgRepository(db *pgxpool.Pool) Repository {
	return &pgRepository{db: db}
}

// FindByEmail returns the user with the given email, or (nil, nil) if not found.
func (r *pgRepository) FindByEmail(ctx context.Context, email string) (*User, error) {
	row := r.db.QueryRow(ctx, `
		SELECT id, email, auth_provider, auth_provider_id,
		       base_currency, timezone, date_format, password_hash,
		       created_at, updated_at, notification_preferences
		FROM users WHERE email = $1`, email)

	var u User
	err := row.Scan(
		&u.ID, &u.Email, &u.AuthProvider, &u.AuthProviderID,
		&u.BaseCurrency, &u.Timezone, &u.DateFormat, &u.PasswordHash,
		&u.CreatedAt, &u.UpdatedAt, &u.NotificationPreferences,
	)
	if err != nil {
		if err.Error() == "no rows in result set" {
			return nil, nil
		}
		return nil, fmt.Errorf("querying user by email: %w", err)
	}
	return &u, nil
}

// FindByID returns the user with the given ID, or (nil, nil) if not found.
func (r *pgRepository) FindByID(ctx context.Context, id string) (*User, error) {
	row := r.db.QueryRow(ctx, `
		SELECT id, email, auth_provider, auth_provider_id,
		       base_currency, timezone, date_format, password_hash,
		       created_at, updated_at, notification_preferences
		FROM users WHERE id = $1`, id)

	var u User
	err := row.Scan(
		&u.ID, &u.Email, &u.AuthProvider, &u.AuthProviderID,
		&u.BaseCurrency, &u.Timezone, &u.DateFormat, &u.PasswordHash,
		&u.CreatedAt, &u.UpdatedAt, &u.NotificationPreferences,
	)
	if err != nil {
		if err.Error() == "no rows in result set" {
			return nil, nil
		}
		return nil, fmt.Errorf("querying user by id: %w", err)
	}
	return &u, nil
}

// Insert creates a new user and returns the generated UUID.
func (r *pgRepository) Insert(ctx context.Context, email, passwordHash string) (string, error) {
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

// InsertSocialUser creates a new user via social login (no password hash).
func (r *pgRepository) InsertSocialUser(ctx context.Context, email, provider, providerID string) (string, error) {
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

// UpdatePasswordHash updates the password hash for a user.
func (r *pgRepository) UpdatePasswordHash(ctx context.Context, userID, hash string) error {
	_, err := r.db.Exec(ctx, `
		UPDATE users SET password_hash = $1 WHERE id = $2`, hash, userID)
	if err != nil {
		return fmt.Errorf("updating password hash: %w", err)
	}
	return nil
}
