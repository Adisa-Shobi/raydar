package transaction

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"
)

// Repository owns the transactions table.
type Repository interface {
	ExistsByMessageID(ctx context.Context, userID, emailMessageID string) (bool, error)
}

var _ Repository = (*pgRepository)(nil)

type pgRepository struct {
	db *pgxpool.Pool
}

func NewPgRepository(db *pgxpool.Pool) Repository {
	return &pgRepository{db: db}
}

func (r *pgRepository) ExistsByMessageID(ctx context.Context, userID, emailMessageID string) (bool, error) {
	var exists bool
	err := r.db.QueryRow(ctx, `
		SELECT EXISTS(
			SELECT 1 FROM transactions
			WHERE user_id = $1 AND email_message_id = $2
		)`, userID, emailMessageID).Scan(&exists)
	if err != nil {
		return false, fmt.Errorf("checking message existence: %w", err)
	}
	return exists, nil
}
