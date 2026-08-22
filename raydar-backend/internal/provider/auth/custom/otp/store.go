package otp

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/shobi/raydar-backend/internal/core/database"
	"github.com/shobi/raydar-backend/internal/middleware/rls"
)

var ErrInvalidCode = errors.New("invalid or expired code")

type Store interface {
	Issue(ctx context.Context, userID string, purpose string, expiry time.Duration) (code string, err error)
	Consume(ctx context.Context, userID string, code string, purpose string) error
}

type pgStore struct {
	pool *pgxpool.Pool
}

func NewPgStore(pool *pgxpool.Pool) Store {
	return &pgStore{pool: pool}
}

func (s *pgStore) Issue(ctx context.Context, userID string, purpose string, expiry time.Duration) (string, error) {
	code, err := Generate()
	if err != nil {
		return "", err
	}
	hash := Hash(code)
	expiresAt := time.Now().Add(expiry)

	err = rls.RunInTx(ctx, s.pool, "", func(ctx context.Context) error {
		q := database.From(ctx, s.pool)
		if _, err := q.Exec(ctx, `
			UPDATE otp_codes SET used_at = now()
			WHERE user_id = $1 AND purpose = $2 AND used_at IS NULL`, userID, purpose,
		); err != nil {
			return fmt.Errorf("invalidating old OTP codes: %w", err)
		}
		if _, err := q.Exec(ctx, `
			INSERT INTO otp_codes (user_id, purpose, token_hash, expires_at)
			VALUES ($1, $2, $3, $4)`, userID, purpose, hash, expiresAt,
		); err != nil {
			return fmt.Errorf("inserting OTP code: %w", err)
		}
		return nil
	})
	if err != nil {
		return "", err
	}
	return code, nil
}

func (s *pgStore) Consume(ctx context.Context, userID string, code string, purpose string) error {
	hash := Hash(code)

	var matched bool
	var expired bool
	err := rls.RunInTx(ctx, s.pool, "", func(ctx context.Context) error {
		return database.From(ctx, s.pool).QueryRow(ctx, `
			UPDATE otp_codes
			SET attempts = attempts + 1,
			    used_at = CASE
			        WHEN token_hash = $3 THEN now()
			        WHEN attempts + 1 >= $4 THEN now()
			        ELSE used_at
			    END
			WHERE id = (
			    SELECT id FROM otp_codes
			    WHERE user_id = $1 AND purpose = $2 AND used_at IS NULL
			    ORDER BY created_at DESC
			    LIMIT 1
			    FOR UPDATE
			)
			RETURNING (token_hash = $3), (expires_at < now())`,
			userID, purpose, hash, MaxAttempts,
		).Scan(&matched, &expired)
	})

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrInvalidCode
		}
		return fmt.Errorf("consuming OTP code: %w", err)
	}

	if !matched || expired {
		return ErrInvalidCode
	}

	return nil
}
