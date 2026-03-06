package senderconfig

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"
)

// Repository owns the sender_configurations table.
type Repository interface {
	ListActiveAddresses(ctx context.Context, userID, providerName string) ([]string, error)
}

var _ Repository = (*pgRepository)(nil)

type pgRepository struct {
	db *pgxpool.Pool
}

func NewPgRepository(db *pgxpool.Pool) Repository {
	return &pgRepository{db: db}
}

func (r *pgRepository) ListActiveAddresses(ctx context.Context, userID, providerName string) ([]string, error) {
	rows, err := r.db.Query(ctx, `
		SELECT email_pattern FROM sender_configurations
		WHERE user_id = $1 AND provider_name = $2 AND is_active = true
		ORDER BY email_pattern`, userID, providerName)
	if err != nil {
		return nil, fmt.Errorf("listing sender addresses: %w", err)
	}
	defer rows.Close()

	var addresses []string
	for rows.Next() {
		var addr string
		if err := rows.Scan(&addr); err != nil {
			return nil, fmt.Errorf("scanning sender address: %w", err)
		}
		addresses = append(addresses, addr)
	}
	return addresses, rows.Err()
}
