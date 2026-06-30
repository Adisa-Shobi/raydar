package emailprovider

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/shobi/raydar-backend/internal/core/database"
)

type EmailProvider struct {
	Code    string
	Name    string
	LogoURL string
}

type Repository interface {
	ListActive(ctx context.Context) ([]EmailProvider, error)
}

var _ Repository = (*pgRepository)(nil)

type pgRepository struct {
	db *pgxpool.Pool
}

func NewPgRepository(db *pgxpool.Pool) Repository {
	return &pgRepository{db: db}
}

func (r *pgRepository) ListActive(ctx context.Context) ([]EmailProvider, error) {
	rows, err := database.From(ctx, r.db).Query(ctx, `
		SELECT code, name, logo_url
		FROM email_providers
		WHERE is_active = true
		ORDER BY name`)
	if err != nil {
		return nil, fmt.Errorf("querying active email providers: %w", err)
	}
	defer rows.Close()

	var providers []EmailProvider
	for rows.Next() {
		var p EmailProvider
		if err := rows.Scan(&p.Code, &p.Name, &p.LogoURL); err != nil {
			return nil, fmt.Errorf("scanning email provider: %w", err)
		}
		providers = append(providers, p)
	}
	return providers, rows.Err()
}
