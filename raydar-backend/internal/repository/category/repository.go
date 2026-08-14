package category

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/shobi/raydar-backend/internal/core/database"
	"github.com/shobi/raydar-backend/internal/domain"
)

// Repository owns read access to the transaction_categories table.
type Repository interface {
	List(ctx context.Context) ([]domain.TransactionCategory, error)
}

var _ Repository = (*pgRepository)(nil)

type pgRepository struct {
	db *pgxpool.Pool
}

func NewPgRepository(db *pgxpool.Pool) Repository {
	return &pgRepository{db: db}
}

func (r *pgRepository) List(ctx context.Context) ([]domain.TransactionCategory, error) {
	rows, err := database.From(ctx, r.db).Query(ctx, `
		SELECT id, name, description
		FROM transaction_categories
		ORDER BY name`)
	if err != nil {
		return nil, fmt.Errorf("listing transaction categories: %w", err)
	}
	defer rows.Close()

	var results []domain.TransactionCategory
	for rows.Next() {
		var c domain.TransactionCategory
		if err := rows.Scan(&c.ID, &c.Name, &c.Description); err != nil {
			return nil, fmt.Errorf("scanning transaction category: %w", err)
		}
		results = append(results, c)
	}
	return results, rows.Err()
}
