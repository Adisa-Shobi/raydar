package merchant

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/shobi/raydar-backend/internal/core/database"
	"github.com/shobi/raydar-backend/internal/domain"
)

type Repository interface {
	Upsert(ctx context.Context, merchantNameNormalized, category string, subcategory *string, source string) (*domain.MerchantCategoryLookup, error)
}

var _ Repository = (*pgRepository)(nil)

type pgRepository struct {
	db *pgxpool.Pool
}

func NewPgRepository(db *pgxpool.Pool) Repository {
	return &pgRepository{db: db}
}

func (r *pgRepository) Upsert(ctx context.Context, merchantNameNormalized, category string, subcategory *string, source string) (*domain.MerchantCategoryLookup, error) {
	row := database.From(ctx, r.db).QueryRow(ctx, `
		INSERT INTO merchant_category_lookup (
			merchant_name_normalized, category, subcategory, source,
			correction_count, confidence
		) VALUES ($1, $2, $3, $4, 1, 0.60)
		ON CONFLICT (merchant_name_normalized) DO UPDATE SET
			category = EXCLUDED.category,
			subcategory = EXCLUDED.subcategory,
			source = EXCLUDED.source,
			correction_count = merchant_category_lookup.correction_count + 1,
			confidence = LEAST(1.00, 0.50 + ((merchant_category_lookup.correction_count + 1) * 0.10)),
			updated_at = NOW()
		RETURNING id, merchant_name_normalized, category, subcategory, source,
			correction_count, confidence, created_at, updated_at`,
		merchantNameNormalized, category, subcategory, source,
	)

	var m domain.MerchantCategoryLookup
	err := row.Scan(
		&m.ID, &m.MerchantNameNormalized, &m.Category, &m.Subcategory,
		&m.Source, &m.CorrectionCount, &m.Confidence,
		&m.CreatedAt, &m.UpdatedAt,
	)
	if err != nil {
		return nil, fmt.Errorf("upserting merchant category lookup: %w", err)
	}
	return &m, nil
}
