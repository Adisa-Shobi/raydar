package senderconfig

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/shobi/raydar-backend/internal/core/pgerr"
	"github.com/shobi/raydar-backend/internal/core/database"
	"github.com/shobi/raydar-backend/internal/domain"
	"github.com/shobi/raydar-backend/internal/httputil"
)

var ErrNotFound = errors.New("sender configuration not found")

var ErrInvalidProvider = errors.New("invalid email provider")

type BulkItem struct {
	ProviderName  string
	EmailProvider string
	EmailPattern  string
}

type Repository interface {
	ListActiveAddresses(ctx context.Context, userID, emailProvider string) ([]string, error)
	ListActiveConfigs(ctx context.Context, userID, emailProvider string) ([]domain.SenderConfiguration, error)
	Create(ctx context.Context, userID, providerName, emailProvider, emailPattern string) (*domain.SenderConfiguration, error)
	FindByID(ctx context.Context, id string) (*domain.SenderConfiguration, error)
	FindByUserAndEmail(ctx context.Context, userID, emailPattern string) (*domain.SenderConfiguration, error)
	List(ctx context.Context, userID, cursor string, limit int) ([]domain.SenderConfiguration, error)
	Update(ctx context.Context, id string, providerName, emailProvider, emailPattern *string, isActive *bool) (*domain.SenderConfiguration, error)
	Delete(ctx context.Context, id string) error
	BulkCreate(ctx context.Context, userID string, items []BulkItem) ([]domain.SenderConfiguration, error)
	CreateWithTemplate(ctx context.Context, userID, providerName, emailProvider, emailPattern, templateID string, templateVersion int) (*domain.SenderConfiguration, error)
}

var _ Repository = (*pgRepository)(nil)

type pgRepository struct {
	db *pgxpool.Pool
}

func NewPgRepository(db *pgxpool.Pool) Repository {
	return &pgRepository{db: db}
}

func (r *pgRepository) ListActiveAddresses(ctx context.Context, userID, emailProvider string) ([]string, error) {
	rows, err := database.From(ctx, r.db).Query(ctx, `
		SELECT email_pattern FROM sender_configurations
		WHERE user_id = $1 AND email_provider = $2 AND is_active = true
		ORDER BY email_pattern`, userID, emailProvider)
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

func (r *pgRepository) ListActiveConfigs(ctx context.Context, userID, emailProvider string) ([]domain.SenderConfiguration, error) {
	rows, err := database.From(ctx, r.db).Query(ctx, `
		SELECT id, user_id, provider_name, email_provider, email_pattern, is_active,
		       template_id, template_version, created_at, updated_at
		FROM sender_configurations
		WHERE user_id = $1 AND email_provider = $2 AND is_active = true
		ORDER BY email_pattern`, userID, emailProvider)
	if err != nil {
		return nil, fmt.Errorf("listing active sender configs: %w", err)
	}
	defer rows.Close()

	var configs []domain.SenderConfiguration
	for rows.Next() {
		var sc domain.SenderConfiguration
		if err := rows.Scan(&sc.ID, &sc.UserID, &sc.ProviderName, &sc.EmailProvider, &sc.EmailPattern, &sc.IsActive,
			&sc.TemplateID, &sc.TemplateVersion, &sc.CreatedAt, &sc.UpdatedAt); err != nil {
			return nil, fmt.Errorf("scanning sender config: %w", err)
		}
		configs = append(configs, sc)
	}
	return configs, rows.Err()
}

func (r *pgRepository) Create(ctx context.Context, userID, providerName, emailProvider, emailPattern string) (*domain.SenderConfiguration, error) {
	var sc domain.SenderConfiguration
	err := database.From(ctx, r.db).QueryRow(ctx, `
		INSERT INTO sender_configurations (user_id, provider_name, email_provider, email_pattern)
		VALUES ($1, $2, $3, $4)
		RETURNING id, user_id, provider_name, email_provider, email_pattern, is_active,
		          template_id, template_version, created_at, updated_at`,
		userID, providerName, emailProvider, emailPattern,
	).Scan(&sc.ID, &sc.UserID, &sc.ProviderName, &sc.EmailProvider, &sc.EmailPattern, &sc.IsActive,
		&sc.TemplateID, &sc.TemplateVersion, &sc.CreatedAt, &sc.UpdatedAt)
	if err != nil {
		if pgerr.IsForeignKeyViolation(err) {
			return nil, ErrInvalidProvider
		}
		return nil, fmt.Errorf("creating sender configuration: %w", err)
	}
	return &sc, nil
}

func (r *pgRepository) FindByID(ctx context.Context, id string) (*domain.SenderConfiguration, error) {
	var sc domain.SenderConfiguration
	err := database.From(ctx, r.db).QueryRow(ctx, `
		SELECT id, user_id, provider_name, email_provider, email_pattern, is_active,
		       template_id, template_version, created_at, updated_at
		FROM sender_configurations WHERE id = $1`, id,
	).Scan(&sc.ID, &sc.UserID, &sc.ProviderName, &sc.EmailProvider, &sc.EmailPattern, &sc.IsActive,
		&sc.TemplateID, &sc.TemplateVersion, &sc.CreatedAt, &sc.UpdatedAt)
	if err == pgx.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("finding sender configuration: %w", err)
	}
	return &sc, nil
}

func (r *pgRepository) FindByUserAndEmail(ctx context.Context, userID, emailPattern string) (*domain.SenderConfiguration, error) {
	var sc domain.SenderConfiguration
	err := database.From(ctx, r.db).QueryRow(ctx, `
		SELECT id, user_id, provider_name, email_provider, email_pattern, is_active,
		       template_id, template_version, created_at, updated_at
		FROM sender_configurations
		WHERE user_id = $1 AND email_pattern = $2`, userID, emailPattern,
	).Scan(&sc.ID, &sc.UserID, &sc.ProviderName, &sc.EmailProvider, &sc.EmailPattern, &sc.IsActive,
		&sc.TemplateID, &sc.TemplateVersion, &sc.CreatedAt, &sc.UpdatedAt)
	if err == pgx.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("finding sender by user and email: %w", err)
	}
	return &sc, nil
}

func (r *pgRepository) List(ctx context.Context, userID, cursor string, limit int) ([]domain.SenderConfiguration, error) {
	var rows pgx.Rows
	var err error

	if cursor != "" {
		cursorTime, cursorID, parseErr := httputil.DecodeCursorFields(cursor)
		if parseErr != nil {
			return nil, parseErr
		}

		rows, err = database.From(ctx, r.db).Query(ctx, `
			SELECT id, user_id, provider_name, email_provider, email_pattern, is_active,
			       template_id, template_version, created_at, updated_at
			FROM sender_configurations
			WHERE user_id = $1 AND (created_at, id) < ($2, $3)
			ORDER BY created_at DESC, id DESC
			LIMIT $4`,
			userID, cursorTime, cursorID, limit+1)
	} else {
		rows, err = database.From(ctx, r.db).Query(ctx, `
			SELECT id, user_id, provider_name, email_provider, email_pattern, is_active,
			       template_id, template_version, created_at, updated_at
			FROM sender_configurations
			WHERE user_id = $1
			ORDER BY created_at DESC, id DESC
			LIMIT $2`,
			userID, limit+1)
	}
	if err != nil {
		return nil, fmt.Errorf("listing sender configurations: %w", err)
	}
	defer rows.Close()

	var results []domain.SenderConfiguration
	for rows.Next() {
		var sc domain.SenderConfiguration
		if err := rows.Scan(&sc.ID, &sc.UserID, &sc.ProviderName, &sc.EmailProvider, &sc.EmailPattern, &sc.IsActive,
			&sc.TemplateID, &sc.TemplateVersion, &sc.CreatedAt, &sc.UpdatedAt); err != nil {
			return nil, fmt.Errorf("scanning sender configuration: %w", err)
		}
		results = append(results, sc)
	}
	return results, rows.Err()
}

func (r *pgRepository) Update(ctx context.Context, id string, providerName, emailProvider, emailPattern *string, isActive *bool) (*domain.SenderConfiguration, error) {
	var sc domain.SenderConfiguration
	err := database.From(ctx, r.db).QueryRow(ctx, `
		UPDATE sender_configurations
		SET provider_name  = COALESCE($2, provider_name),
		    email_provider = COALESCE($3, email_provider),
		    email_pattern  = COALESCE($4, email_pattern),
		    is_active      = COALESCE($5, is_active),
		    updated_at     = NOW()
		WHERE id = $1
		RETURNING id, user_id, provider_name, email_provider, email_pattern, is_active,
		          template_id, template_version, created_at, updated_at`,
		id, providerName, emailProvider, emailPattern, isActive,
	).Scan(&sc.ID, &sc.UserID, &sc.ProviderName, &sc.EmailProvider, &sc.EmailPattern, &sc.IsActive,
		&sc.TemplateID, &sc.TemplateVersion, &sc.CreatedAt, &sc.UpdatedAt)
	if err == pgx.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		if pgerr.IsForeignKeyViolation(err) {
			return nil, ErrInvalidProvider
		}
		return nil, fmt.Errorf("updating sender configuration: %w", err)
	}
	return &sc, nil
}

func (r *pgRepository) Delete(ctx context.Context, id string) error {
	result, err := database.From(ctx, r.db).Exec(ctx, `DELETE FROM sender_configurations WHERE id = $1`, id)
	if err != nil {
		return fmt.Errorf("deleting sender configuration: %w", err)
	}
	if result.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

func (r *pgRepository) BulkCreate(ctx context.Context, userID string, items []BulkItem) ([]domain.SenderConfiguration, error) {
	tx, err := database.From(ctx, r.db).Begin(ctx)
	if err != nil {
		return nil, fmt.Errorf("beginning bulk create transaction: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()

	var results []domain.SenderConfiguration
	for _, item := range items {
		var sc domain.SenderConfiguration
		err := tx.QueryRow(ctx, `
			INSERT INTO sender_configurations (user_id, provider_name, email_provider, email_pattern)
			VALUES ($1, $2, $3, $4)
			ON CONFLICT (user_id, email_pattern) DO UPDATE SET updated_at = sender_configurations.updated_at
			RETURNING id, user_id, provider_name, email_provider, email_pattern, is_active,
			          template_id, template_version, created_at, updated_at`,
			userID, item.ProviderName, item.EmailProvider, item.EmailPattern,
		).Scan(&sc.ID, &sc.UserID, &sc.ProviderName, &sc.EmailProvider, &sc.EmailPattern, &sc.IsActive,
			&sc.TemplateID, &sc.TemplateVersion, &sc.CreatedAt, &sc.UpdatedAt)
		if err != nil {
			if pgerr.IsForeignKeyViolation(err) {
				return nil, ErrInvalidProvider
			}
			return nil, fmt.Errorf("bulk creating sender configuration: %w", err)
		}
		results = append(results, sc)
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, fmt.Errorf("committing bulk create: %w", err)
	}
	return results, nil
}

func (r *pgRepository) CreateWithTemplate(ctx context.Context, userID, providerName, emailProvider, emailPattern, templateID string, templateVersion int) (*domain.SenderConfiguration, error) {
	var sc domain.SenderConfiguration
	err := database.From(ctx, r.db).QueryRow(ctx, `
		INSERT INTO sender_configurations (user_id, provider_name, email_provider, email_pattern, template_id, template_version)
		VALUES ($1, $2, $3, $4, $5, $6)
		ON CONFLICT (user_id, email_pattern) DO UPDATE
		SET provider_name    = EXCLUDED.provider_name,
		    email_provider   = EXCLUDED.email_provider,
		    template_id      = EXCLUDED.template_id,
		    template_version = EXCLUDED.template_version,
		    updated_at       = NOW()
		RETURNING id, user_id, provider_name, email_provider, email_pattern, is_active,
		          template_id, template_version, created_at, updated_at`,
		userID, providerName, emailProvider, emailPattern, templateID, templateVersion,
	).Scan(&sc.ID, &sc.UserID, &sc.ProviderName, &sc.EmailProvider, &sc.EmailPattern, &sc.IsActive,
		&sc.TemplateID, &sc.TemplateVersion, &sc.CreatedAt, &sc.UpdatedAt)
	if err != nil {
		if pgerr.IsForeignKeyViolation(err) {
			return nil, ErrInvalidProvider
		}
		return nil, fmt.Errorf("creating sender configuration with template: %w", err)
	}
	return &sc, nil
}
