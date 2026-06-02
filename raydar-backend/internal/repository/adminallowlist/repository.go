package adminallowlist

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/shobi/raydar-backend/internal/core/database"
)

type Repository interface {
	Contains(ctx context.Context, email string) (bool, error)
}

type pgRepository struct {
	db *pgxpool.Pool
}

func NewPgRepository(db *pgxpool.Pool) Repository {
	return &pgRepository{db: db}
}

func (r *pgRepository) Contains(ctx context.Context, email string) (bool, error) {
	var exists bool
	err := database.From(ctx, r.db).QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM admin_allowlist WHERE email = $1)`, email).Scan(&exists)
	if err != nil {
		return false, fmt.Errorf("checking admin allowlist: %w", err)
	}
	return exists, nil
}
