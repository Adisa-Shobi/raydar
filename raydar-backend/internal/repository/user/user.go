package user

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/shobi/raydar-backend/internal/core/database"
	"github.com/shobi/raydar-backend/internal/domain"
)

type User struct {
	ID                      string
	Name                    *string
	Email                   string
	AuthProvider            string
	AuthProviderID          string
	BaseCurrency            *string
	Timezone                *string
	DateFormat              *string
	PasswordHash            *string
	EmailVerified           bool
	OnboardingComplete      bool
	CreatedAt               time.Time
	UpdatedAt               time.Time
	NotificationPreferences []byte
	DeletedAt               *time.Time
}

type Repository interface {
	FindByEmail(ctx context.Context, email string) (*User, error)
	FindByID(ctx context.Context, id string) (*User, error)
	Insert(ctx context.Context, name, email, passwordHash string) (string, error)
	InsertSocialUser(ctx context.Context, name, email, provider, providerID string) (string, error)
	UpdatePasswordHash(ctx context.Context, userID, hash string) error
	SetEmailVerified(ctx context.Context, userID string, verified bool) error
	SetOnboardingComplete(ctx context.Context, userID string, complete bool) error
	GetSettings(ctx context.Context, userID string) (*domain.UserSettings, error)
	UpdateSettings(ctx context.Context, userID string, params domain.UpdateSettingsParams) (*domain.UserSettings, error)
	SoftDelete(ctx context.Context, userID string) error
	Reactivate(ctx context.Context, userID string) error
	// PurgeDeletedBefore returns the IDs of users whose deleted_at is before
	// cutoff. The caller is responsible for revoking OAuth grants per user
	// and then issuing the hard-delete via the raw pool.
	PurgeDeletedBefore(ctx context.Context, cutoff time.Time) ([]string, error)
	// ListActiveTimezones returns (id, timezone) for every non-deleted user, for batch jobs like the weekly digest.
	ListActiveTimezones(ctx context.Context) ([]UserTimezone, error)
}

// UserTimezone is a minimal (id, timezone) pair for batch scans over all active users.
type UserTimezone struct {
	UserID   string
	Timezone string
}

var _ Repository = (*pgRepository)(nil)

type pgRepository struct {
	db *pgxpool.Pool
}

func NewPgRepository(db *pgxpool.Pool) Repository {
	return &pgRepository{db: db}
}

func (r *pgRepository) FindByEmail(ctx context.Context, email string) (*User, error) {
	row := database.From(ctx, r.db).QueryRow(ctx, `
		SELECT id, name, email, auth_provider, auth_provider_id,
		       base_currency, timezone, date_format, password_hash,
		       email_verified, onboarding_complete, created_at, updated_at, notification_preferences,
		       deleted_at
		FROM users WHERE email = $1`, email)

	var u User
	err := row.Scan(
		&u.ID, &u.Name, &u.Email, &u.AuthProvider, &u.AuthProviderID,
		&u.BaseCurrency, &u.Timezone, &u.DateFormat, &u.PasswordHash,
		&u.EmailVerified, &u.OnboardingComplete, &u.CreatedAt, &u.UpdatedAt, &u.NotificationPreferences,
		&u.DeletedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}
		return nil, fmt.Errorf("querying user by email: %w", err)
	}
	return &u, nil
}

func (r *pgRepository) FindByID(ctx context.Context, id string) (*User, error) {
	row := database.From(ctx, r.db).QueryRow(ctx, `
		SELECT id, name, email, auth_provider, auth_provider_id,
		       base_currency, timezone, date_format, password_hash,
		       email_verified, onboarding_complete, created_at, updated_at, notification_preferences,
		       deleted_at
		FROM users WHERE id = $1`, id)

	var u User
	err := row.Scan(
		&u.ID, &u.Name, &u.Email, &u.AuthProvider, &u.AuthProviderID,
		&u.BaseCurrency, &u.Timezone, &u.DateFormat, &u.PasswordHash,
		&u.EmailVerified, &u.OnboardingComplete, &u.CreatedAt, &u.UpdatedAt, &u.NotificationPreferences,
		&u.DeletedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}
		return nil, fmt.Errorf("querying user by id: %w", err)
	}
	return &u, nil
}

func (r *pgRepository) Insert(ctx context.Context, name, email, passwordHash string) (string, error) {
	var nameArg *string
	if name != "" {
		nameArg = &name
	}

	var id string
	err := database.From(ctx, r.db).QueryRow(ctx, `
		INSERT INTO users (name, email, auth_provider, auth_provider_id, password_hash)
		VALUES ($1, $2, 'custom', $2, $3)
		RETURNING id`, nameArg, email, passwordHash).Scan(&id)
	if err != nil {
		return "", fmt.Errorf("inserting user: %w", err)
	}
	return id, nil
}

func (r *pgRepository) InsertSocialUser(ctx context.Context, name, email, provider, providerID string) (string, error) {
	var nameArg *string
	if name != "" {
		nameArg = &name
	}

	var id string
	err := database.From(ctx, r.db).QueryRow(ctx, `
		INSERT INTO users (name, email, auth_provider, auth_provider_id, email_verified)
		VALUES ($1, $2, $3, $4, true)
		RETURNING id`, nameArg, email, provider, providerID).Scan(&id)
	if err != nil {
		return "", fmt.Errorf("inserting social user: %w", err)
	}
	return id, nil
}

func (r *pgRepository) UpdatePasswordHash(ctx context.Context, userID, hash string) error {
	_, err := database.From(ctx, r.db).Exec(ctx, `
		UPDATE users SET password_hash = $1 WHERE id = $2`, hash, userID)
	if err != nil {
		return fmt.Errorf("updating password hash: %w", err)
	}
	return nil
}

func (r *pgRepository) SetEmailVerified(ctx context.Context, userID string, verified bool) error {
	_, err := database.From(ctx, r.db).Exec(ctx, `
		UPDATE users SET email_verified = $1 WHERE id = $2`, verified, userID)
	if err != nil {
		return fmt.Errorf("setting email verified: %w", err)
	}
	return nil
}

func (r *pgRepository) SetOnboardingComplete(ctx context.Context, userID string, complete bool) error {
	_, err := database.From(ctx, r.db).Exec(ctx, `
		UPDATE users SET onboarding_complete = $1 WHERE id = $2`, complete, userID)
	if err != nil {
		return fmt.Errorf("setting onboarding complete: %w", err)
	}
	return nil
}

func (r *pgRepository) GetSettings(ctx context.Context, userID string) (*domain.UserSettings, error) {
	var timezone, dateFormat, baseCurrency string
	var countryOfResidence *string
	var countriesOfBanking []string
	var notifJSON []byte

	err := database.From(ctx, r.db).QueryRow(ctx, `
		SELECT timezone, date_format, base_currency,
		       country_of_residence, countries_of_banking,
		       notification_preferences
		FROM users WHERE id = $1`, userID).Scan(
		&timezone, &dateFormat, &baseCurrency,
		&countryOfResidence, &countriesOfBanking,
		&notifJSON,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}
		return nil, fmt.Errorf("querying user settings: %w", err)
	}

	var notif domain.NotificationPreferences
	if err := json.Unmarshal(notifJSON, &notif); err != nil {
		return nil, fmt.Errorf("unmarshalling notification preferences: %w", err)
	}

	country := ""
	if countryOfResidence != nil {
		country = *countryOfResidence
	}

	return &domain.UserSettings{
		Timezone:                timezone,
		DateFormat:              dateFormat,
		BaseCurrency:            baseCurrency,
		CountryOfResidence:      country,
		CountriesOfBanking:      countriesOfBanking,
		NotificationPreferences: notif,
	}, nil
}

func (r *pgRepository) UpdateSettings(ctx context.Context, userID string, params domain.UpdateSettingsParams) (*domain.UserSettings, error) {
	// Encode notification_preferences as a *string so pgx sends it as text,
	// which PostgreSQL accepts for JSONB columns. A nil *string lets COALESCE
	// preserve the existing value. (pgx v5 encodes []byte as bytea, which
	// would cause a type mismatch against the JSONB column.)
	var notifStr *string
	if params.NotificationPreferences != nil {
		b, err := json.Marshal(params.NotificationPreferences)
		if err != nil {
			return nil, fmt.Errorf("marshalling notification preferences: %w", err)
		}
		s := string(b)
		notifStr = &s
	}

	var bankingArg []string
	if params.CountriesOfBanking != nil {
		bankingArg = *params.CountriesOfBanking
	}

	var timezone, dateFormat, baseCurrency string
	var countryOfResidence *string
	var countriesOfBanking []string
	var resultNotifJSON []byte

	err := database.From(ctx, r.db).QueryRow(ctx, `
		UPDATE users
		SET timezone                 = COALESCE($2, timezone),
		    date_format              = COALESCE($3, date_format),
		    base_currency            = COALESCE($4, base_currency),
		    country_of_residence     = NULLIF(COALESCE($5, country_of_residence), ''),
		    countries_of_banking     = COALESCE($6::text[], countries_of_banking),
		    notification_preferences = COALESCE($7, notification_preferences)
		WHERE id = $1
		RETURNING timezone, date_format, base_currency,
		          country_of_residence, countries_of_banking,
		          notification_preferences`,
		userID,
		params.Timezone, params.DateFormat, params.BaseCurrency,
		params.CountryOfResidence, bankingArg,
		notifStr,
	).Scan(
		&timezone, &dateFormat, &baseCurrency,
		&countryOfResidence, &countriesOfBanking,
		&resultNotifJSON,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}
		return nil, fmt.Errorf("updating user settings: %w", err)
	}

	var notif domain.NotificationPreferences
	if err := json.Unmarshal(resultNotifJSON, &notif); err != nil {
		return nil, fmt.Errorf("unmarshalling notification preferences: %w", err)
	}

	country := ""
	if countryOfResidence != nil {
		country = *countryOfResidence
	}

	return &domain.UserSettings{
		Timezone:                timezone,
		DateFormat:              dateFormat,
		BaseCurrency:            baseCurrency,
		CountryOfResidence:      country,
		CountriesOfBanking:      countriesOfBanking,
		NotificationPreferences: notif,
	}, nil
}

func (r *pgRepository) SoftDelete(ctx context.Context, userID string) error {
	_, err := database.From(ctx, r.db).Exec(ctx,
		`UPDATE users SET deleted_at = now() WHERE id = $1 AND deleted_at IS NULL`, userID)
	if err != nil {
		return fmt.Errorf("soft-deleting user: %w", err)
	}
	return nil
}

func (r *pgRepository) Reactivate(ctx context.Context, userID string) error {
	_, err := database.From(ctx, r.db).Exec(ctx,
		`UPDATE users SET deleted_at = NULL WHERE id = $1`, userID)
	if err != nil {
		return fmt.Errorf("reactivating user: %w", err)
	}
	return nil
}

func (r *pgRepository) PurgeDeletedBefore(ctx context.Context, cutoff time.Time) ([]string, error) {
	rows, err := database.From(ctx, r.db).Query(ctx,
		`SELECT id FROM users WHERE deleted_at < $1`, cutoff)
	if err != nil {
		return nil, fmt.Errorf("querying users for purge: %w", err)
	}
	defer rows.Close()

	var ids []string
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			return nil, fmt.Errorf("scanning purge user id: %w", err)
		}
		ids = append(ids, id)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterating purge users: %w", err)
	}
	return ids, nil
}

func (r *pgRepository) ListActiveTimezones(ctx context.Context) ([]UserTimezone, error) {
	rows, err := database.From(ctx, r.db).Query(ctx,
		`SELECT id, timezone FROM users WHERE deleted_at IS NULL`)
	if err != nil {
		return nil, fmt.Errorf("querying active user timezones: %w", err)
	}
	defer rows.Close()

	var users []UserTimezone
	for rows.Next() {
		var u UserTimezone
		if err := rows.Scan(&u.UserID, &u.Timezone); err != nil {
			return nil, fmt.Errorf("scanning user timezone: %w", err)
		}
		users = append(users, u)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterating active user timezones: %w", err)
	}
	return users, nil
}
