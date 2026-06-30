package oauth

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/shobi/raydar-backend/internal/core/database"
)

// ErrNotFound is returned when an oauth connection does not exist or is already disconnected.
var ErrNotFound = errors.New("oauth connection not found")

type Connection struct {
	ID                 string
	UserID             string
	Provider           string
	IsConnected        bool
	AccessToken        []byte // encrypted
	RefreshToken       []byte // encrypted
	ExpiresAt          *time.Time
	LastSync           *time.Time
	PushSubscriptionID *string
	Email              *string
	CreatedAt          time.Time
	UpdatedAt          time.Time
}

type ConnectedEmail struct {
	Provider string
	Email    string
}

type Repository interface {
	Upsert(ctx context.Context, userID, provider string, accessToken, refreshToken []byte, expiresAt *time.Time, email *string) error
	FindByUserAndProvider(ctx context.Context, userID, provider string) (*Connection, error)
	FindUserIDByConnectedEmail(ctx context.Context, email string) (string, error)
	Delete(ctx context.Context, userID, provider string) error
	ListProviders(ctx context.Context, userID string) ([]ConnectedEmail, error)
	UpdateSubscription(ctx context.Context, userID, provider, subscriptionID string) error
	UpdateLastSync(ctx context.Context, userID, provider string) error
	UpdateLastSyncTo(ctx context.Context, userID, provider string, t time.Time) error
	GetLastSync(ctx context.Context, userID, provider string) (*time.Time, error)
	ListConnected(ctx context.Context) ([]Connection, error)
	ListConnectedEmails(ctx context.Context) ([]ConnectedEmail, error)
}

var _ Repository = (*pgRepository)(nil)

type pgRepository struct {
	db *pgxpool.Pool
}

func NewPgRepository(db *pgxpool.Pool) Repository {
	return &pgRepository{db: db}
}

func (r *pgRepository) Upsert(ctx context.Context, userID, provider string, accessToken, refreshToken []byte, expiresAt *time.Time, email *string) error {
	_, err := database.From(ctx, r.db).Exec(ctx, `
		INSERT INTO user_oauth_connections (user_id, provider, is_connected, access_token_enc, refresh_token_enc, token_expires_at, email)
		VALUES ($1, $2, true, $3, $4, $5, $6)
		ON CONFLICT (user_id, provider) DO UPDATE SET
			is_connected = true,
			access_token_enc = EXCLUDED.access_token_enc,
			refresh_token_enc = EXCLUDED.refresh_token_enc,
			token_expires_at = EXCLUDED.token_expires_at,
			email = COALESCE(EXCLUDED.email, user_oauth_connections.email),
			updated_at = now()`,
		userID, provider, accessToken, refreshToken, expiresAt, email)
	if err != nil {
		return fmt.Errorf("upserting oauth connection: %w", err)
	}
	return nil
}

func (r *pgRepository) FindByUserAndProvider(ctx context.Context, userID, provider string) (*Connection, error) {
	row := database.From(ctx, r.db).QueryRow(ctx, `
		SELECT id, user_id, provider, is_connected, access_token_enc, refresh_token_enc,
		       token_expires_at, email, created_at, updated_at
		FROM user_oauth_connections
		WHERE user_id = $1 AND provider = $2 AND is_connected = true`, userID, provider)

	var c Connection
	err := row.Scan(&c.ID, &c.UserID, &c.Provider, &c.IsConnected,
		&c.AccessToken, &c.RefreshToken, &c.ExpiresAt, &c.Email, &c.CreatedAt, &c.UpdatedAt)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}
		return nil, fmt.Errorf("querying oauth connection: %w", err)
	}
	return &c, nil
}

func (r *pgRepository) FindUserIDByConnectedEmail(ctx context.Context, email string) (string, error) {
	var userID string
	err := database.From(ctx, r.db).QueryRow(ctx, `
		SELECT c.user_id FROM user_oauth_connections c
		JOIN users u ON u.id = c.user_id AND u.deleted_at IS NULL
		WHERE c.email = $1 AND c.is_connected = true`, email).Scan(&userID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return "", nil
		}
		return "", fmt.Errorf("finding user by connected email: %w", err)
	}
	return userID, nil
}

func (r *pgRepository) Delete(ctx context.Context, userID, provider string) error {
	result, err := database.From(ctx, r.db).Exec(ctx, `
		UPDATE user_oauth_connections
		SET is_connected = false, access_token_enc = NULL, refresh_token_enc = NULL, updated_at = now()
		WHERE user_id = $1 AND provider = $2 AND is_connected = true`, userID, provider)
	if err != nil {
		return fmt.Errorf("deleting oauth connection: %w", err)
	}
	if result.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

func (r *pgRepository) ListProviders(ctx context.Context, userID string) ([]ConnectedEmail, error) {
	rows, err := database.From(ctx, r.db).Query(ctx, `
		SELECT provider, email FROM user_oauth_connections
		WHERE user_id = $1 AND is_connected = true AND email IS NOT NULL
		ORDER BY provider`, userID)
	if err != nil {
		return nil, fmt.Errorf("listing oauth connections: %w", err)
	}
	defer rows.Close()

	var result []ConnectedEmail
	for rows.Next() {
		var ce ConnectedEmail
		if err := rows.Scan(&ce.Provider, &ce.Email); err != nil {
			return nil, fmt.Errorf("scanning provider: %w", err)
		}
		result = append(result, ce)
	}
	return result, rows.Err()
}

func (r *pgRepository) UpdateSubscription(ctx context.Context, userID, provider, subscriptionID string) error {
	_, err := database.From(ctx, r.db).Exec(ctx, `
		UPDATE user_oauth_connections
		SET push_subscription_id = $3, updated_at = now()
		WHERE user_id = $1 AND provider = $2`,
		userID, provider, subscriptionID)
	if err != nil {
		return fmt.Errorf("updating subscription: %w", err)
	}
	return nil
}

func (r *pgRepository) UpdateLastSync(ctx context.Context, userID, provider string) error {
	_, err := database.From(ctx, r.db).Exec(ctx, `
		UPDATE user_oauth_connections
		SET last_sync = now(), updated_at = now()
		WHERE user_id = $1 AND provider = $2`,
		userID, provider)
	if err != nil {
		return fmt.Errorf("updating last sync: %w", err)
	}
	return nil
}

func (r *pgRepository) UpdateLastSyncTo(ctx context.Context, userID, provider string, t time.Time) error {
	_, err := database.From(ctx, r.db).Exec(ctx, `
		UPDATE user_oauth_connections
		SET last_sync = $3, updated_at = now()
		WHERE user_id = $1 AND provider = $2
		  AND (last_sync IS NULL OR last_sync < $3)`,
		userID, provider, t)
	if err != nil {
		return fmt.Errorf("updating last sync to: %w", err)
	}
	return nil
}

func (r *pgRepository) GetLastSync(ctx context.Context, userID, provider string) (*time.Time, error) {
	var lastSync *time.Time
	err := database.From(ctx, r.db).QueryRow(ctx, `
		SELECT last_sync FROM user_oauth_connections
		WHERE user_id = $1 AND provider = $2 AND is_connected = true`,
		userID, provider).Scan(&lastSync)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}
		return nil, fmt.Errorf("querying last sync: %w", err)
	}
	return lastSync, nil
}

func (r *pgRepository) ListConnectedEmails(ctx context.Context) ([]ConnectedEmail, error) {
	rows, err := database.From(ctx, r.db).Query(ctx, `
		SELECT c.provider, c.email
		FROM user_oauth_connections c
		JOIN users u ON u.id = c.user_id AND u.deleted_at IS NULL
		WHERE c.is_connected = true AND c.email IS NOT NULL`)
	if err != nil {
		return nil, fmt.Errorf("listing connected emails: %w", err)
	}
	defer rows.Close()

	var result []ConnectedEmail
	for rows.Next() {
		var ce ConnectedEmail
		if err := rows.Scan(&ce.Provider, &ce.Email); err != nil {
			return nil, fmt.Errorf("scanning connected email: %w", err)
		}
		result = append(result, ce)
	}
	return result, rows.Err()
}

func (r *pgRepository) ListConnected(ctx context.Context) ([]Connection, error) {
	rows, err := database.From(ctx, r.db).Query(ctx, `
		SELECT c.id, c.user_id, c.provider, c.is_connected, c.access_token_enc, c.refresh_token_enc,
		       c.token_expires_at, c.email, c.created_at, c.updated_at
		FROM user_oauth_connections c
		JOIN users u ON u.id = c.user_id AND u.deleted_at IS NULL
		WHERE c.is_connected = true`)
	if err != nil {
		return nil, fmt.Errorf("listing connected: %w", err)
	}
	defer rows.Close()

	var connections []Connection
	for rows.Next() {
		var c Connection
		if err := rows.Scan(&c.ID, &c.UserID, &c.Provider, &c.IsConnected,
			&c.AccessToken, &c.RefreshToken, &c.ExpiresAt, &c.Email, &c.CreatedAt, &c.UpdatedAt); err != nil {
			return nil, fmt.Errorf("scanning connection: %w", err)
		}
		connections = append(connections, c)
	}
	return connections, rows.Err()
}
