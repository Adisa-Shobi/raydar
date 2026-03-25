package currency

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/shobi/raydar-backend/internal/domain"
)

// Repository owns read access to the supported_currencies table.
type Repository interface {
	List(ctx context.Context) ([]domain.Currency, error)
}

var _ Repository = (*pgRepository)(nil)

type pgRepository struct {
	db *pgxpool.Pool
}

func NewPgRepository(db *pgxpool.Pool) Repository {
	return &pgRepository{db: db}
}

func (r *pgRepository) List(ctx context.Context) ([]domain.Currency, error) {
	rows, err := r.db.Query(ctx, `
		SELECT code, name, symbol, decimal_places
		FROM supported_currencies
		WHERE is_active = true
		ORDER BY name`)
	if err != nil {
		return nil, fmt.Errorf("listing currencies: %w", err)
	}
	defer rows.Close()

	var results []domain.Currency
	for rows.Next() {
		var c domain.Currency
		if err := rows.Scan(&c.Code, &c.Name, &c.Symbol, &c.DecimalPlaces); err != nil {
			return nil, fmt.Errorf("scanning currency: %w", err)
		}
		results = append(results, c)
	}
	return results, rows.Err()
}
