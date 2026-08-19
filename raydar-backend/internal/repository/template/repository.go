package template

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/shobi/raydar-backend/internal/core/database"
	"github.com/shobi/raydar-backend/internal/core/pgerr"
	"github.com/shobi/raydar-backend/internal/domain"
	"github.com/shobi/raydar-backend/internal/httputil"
)

// ErrNotFound is returned when a parsing template does not exist.
var ErrNotFound = errors.New("parsing template not found")

// ErrInUse is returned when a template cannot be deleted because it is still
// referenced by one or more sender configurations or transactions.
var ErrInUse = errors.New("template is referenced by active records")

// ErrTemplateVersionExists is returned when Create is called for a bank_email that
// already has at least one template version in the database.
var ErrTemplateVersionExists = errors.New("a template version already exists for this bank email")

// ErrSenderTypeExists is returned when Create would violate the
// uq_template_current_per_bank index — there is already an active template
// for this bank_email.
var ErrSenderTypeExists = errors.New("an active template already exists for this bank")

const senderTypeCurrentIndex = "uq_template_current_per_bank"

type Repository interface {
	FindByID(ctx context.Context, id string) (*domain.ParsingTemplate, error)
	FindByBankEmail(ctx context.Context, bankEmail string) (*domain.ParsingTemplate, error)
	// FindCurrentIDsByBankEmails resolves many bank emails to their current
	// template ID in one query, keyed by the same normalization FindByBankEmail
	// applies (lower+trim). Missing keys mean no current template.
	FindCurrentIDsByBankEmails(ctx context.Context, bankEmails []string) (map[string]string, error)
	List(ctx context.Context, regionCode, cursor string, limit int, publishedOnly bool) ([]domain.ParsingTemplate, error)
	ListRegions(ctx context.Context) ([]domain.Region, error)
	Create(ctx context.Context, t domain.ParsingTemplate, regions []string) (*domain.ParsingTemplate, error)
	UpdateRules(ctx context.Context, id string, t domain.ParsingTemplate, regions []string) (*domain.ParsingTemplate, error)
	Publish(ctx context.Context, id string) (*domain.ParsingTemplate, bool, error)
	Delete(ctx context.Context, id string) error
	DeleteByID(ctx context.Context, id string) error
	RevertVersion(ctx context.Context, oldID, newID string) error
}

var _ Repository = (*pgRepository)(nil)

type pgRepository struct {
	db *pgxpool.Pool
}

func NewPgRepository(db *pgxpool.Pool) Repository {
	return &pgRepository{db: db}
}

func (r *pgRepository) FindByID(ctx context.Context, id string) (*domain.ParsingTemplate, error) {
	var t domain.ParsingTemplate
	err := database.From(ctx, r.db).QueryRow(ctx, `
		SELECT t.id, t.provider_name, t.bank_email, t.version, t.is_current, t.is_published,
		       t.category_default, t.logo_url, t.parsing_rules,
		       t.source_submission_id, t.created_at,
		       COALESCE(array_agg(ptr.region_code) FILTER (WHERE ptr.region_code IS NOT NULL), '{}')
		FROM parsing_templates t
		LEFT JOIN parsing_template_regions ptr ON ptr.template_id = t.id
		WHERE t.id = $1
		GROUP BY t.id`, id,
	).Scan(&t.ID, &t.ProviderName, &t.BankEmail, &t.Version, &t.IsCurrent, &t.IsPublished,
		&t.CategoryDefault, &t.LogoURL, &t.ParsingRules,
		&t.SourceSubmissionID, &t.CreatedAt, &t.Regions)
	if err == pgx.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("finding parsing template: %w", err)
	}
	return &t, nil
}

func (r *pgRepository) FindByBankEmail(ctx context.Context, bankEmail string) (*domain.ParsingTemplate, error) {
	var t domain.ParsingTemplate
	err := database.From(ctx, r.db).QueryRow(ctx, `
		SELECT t.id, t.provider_name, t.bank_email, t.version, t.is_current, t.is_published,
		       t.category_default, t.logo_url, t.parsing_rules,
		       t.source_submission_id, t.created_at,
		       COALESCE(array_agg(ptr.region_code) FILTER (WHERE ptr.region_code IS NOT NULL), '{}')
		FROM parsing_templates t
		LEFT JOIN parsing_template_regions ptr ON ptr.template_id = t.id
		WHERE lower(trim(t.bank_email)) = lower(trim($1)) AND t.is_current = true
		GROUP BY t.id`, bankEmail,
	).Scan(&t.ID, &t.ProviderName, &t.BankEmail, &t.Version, &t.IsCurrent, &t.IsPublished,
		&t.CategoryDefault, &t.LogoURL, &t.ParsingRules,
		&t.SourceSubmissionID, &t.CreatedAt, &t.Regions)
	if err == pgx.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("finding parsing template by bank email %s: %w", bankEmail, err)
	}
	return &t, nil
}

// FindCurrentIDsByBankEmails resolves many bank emails to their current
// template ID in a single query — no JOIN, no parsing_rules payload — for
// callers (like sender discovery) that only need to know which of a batch
// of addresses are already covered.
func (r *pgRepository) FindCurrentIDsByBankEmails(ctx context.Context, bankEmails []string) (map[string]string, error) {
	if len(bankEmails) == 0 {
		return nil, nil
	}
	rows, err := database.From(ctx, r.db).Query(ctx, `
		SELECT id, lower(trim(bank_email))
		FROM parsing_templates
		WHERE lower(trim(bank_email)) = ANY($1) AND is_current = true`, bankEmails,
	)
	if err != nil {
		return nil, fmt.Errorf("finding current template ids by bank emails: %w", err)
	}
	defer rows.Close()

	ids := make(map[string]string)
	for rows.Next() {
		var id, bankEmail string
		if err := rows.Scan(&id, &bankEmail); err != nil {
			return nil, fmt.Errorf("scanning template id by bank email: %w", err)
		}
		ids[bankEmail] = id
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterating template ids by bank email: %w", err)
	}
	return ids, nil
}

func (r *pgRepository) List(ctx context.Context, regionCode, cursor string, limit int, publishedOnly bool) ([]domain.ParsingTemplate, error) {
	// Build the query dynamically based on optional region filter and cursor.
	var args []any
	argIdx := 0

	nextArg := func(v any) string {
		argIdx++
		args = append(args, v)
		return fmt.Sprintf("$%d", argIdx)
	}

	// Base SELECT with region aggregation.
	// When filtering by region, use INNER JOIN to filter + LEFT JOIN to aggregate all regions.
	var query string
	if regionCode != "" {
		regionArg := nextArg(regionCode)
		query = `
		SELECT t.id, t.provider_name, t.bank_email, t.version, t.is_current, t.is_published,
		       t.category_default, t.logo_url, t.parsing_rules,
		       t.source_submission_id, t.created_at,
		       COALESCE(array_agg(all_ptr.region_code) FILTER (WHERE all_ptr.region_code IS NOT NULL), '{}')
		FROM parsing_templates t
		INNER JOIN parsing_template_regions ptr ON ptr.template_id = t.id AND ptr.region_code = ` + regionArg + `
		LEFT JOIN parsing_template_regions all_ptr ON all_ptr.template_id = t.id
		WHERE t.is_current = true`
	} else {
		query = `
		SELECT t.id, t.provider_name, t.bank_email, t.version, t.is_current, t.is_published,
		       t.category_default, t.logo_url, t.parsing_rules,
		       t.source_submission_id, t.created_at,
		       COALESCE(array_agg(ptr.region_code) FILTER (WHERE ptr.region_code IS NOT NULL), '{}')
		FROM parsing_templates t
		LEFT JOIN parsing_template_regions ptr ON ptr.template_id = t.id
		WHERE t.is_current = true`
	}

	if publishedOnly {
		query += ` AND t.is_published = true`
	}

	// Keyset cursor.
	if cursor != "" {
		cursorTime, cursorID, err := httputil.DecodeCursorFields(cursor)
		if err != nil {
			return nil, err
		}

		timeArg := nextArg(cursorTime)
		idArg := nextArg(cursorID)
		query += ` AND (t.created_at, t.id) < (` + timeArg + `, ` + idArg + `)`
	}

	query += ` GROUP BY t.id ORDER BY t.created_at DESC, t.id DESC LIMIT ` + nextArg(limit+1)

	rows, err := database.From(ctx, r.db).Query(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("listing parsing templates: %w", err)
	}
	defer rows.Close()

	var results []domain.ParsingTemplate
	for rows.Next() {
		var t domain.ParsingTemplate
		if err := rows.Scan(&t.ID, &t.ProviderName, &t.BankEmail, &t.Version, &t.IsCurrent, &t.IsPublished,
			&t.CategoryDefault, &t.LogoURL, &t.ParsingRules,
			&t.SourceSubmissionID, &t.CreatedAt, &t.Regions); err != nil {
			return nil, fmt.Errorf("scanning parsing template: %w", err)
		}
		results = append(results, t)
	}
	return results, rows.Err()
}

func (r *pgRepository) ListRegions(ctx context.Context) ([]domain.Region, error) {
	rows, err := database.From(ctx, r.db).Query(ctx, `SELECT code, name FROM regions ORDER BY name`)
	if err != nil {
		return nil, fmt.Errorf("listing regions: %w", err)
	}
	defer rows.Close()

	var results []domain.Region
	for rows.Next() {
		var reg domain.Region
		if err := rows.Scan(&reg.Code, &reg.Name); err != nil {
			return nil, fmt.Errorf("scanning region: %w", err)
		}
		results = append(results, reg)
	}
	return results, rows.Err()
}

func (r *pgRepository) Create(ctx context.Context, t domain.ParsingTemplate, regions []string) (*domain.ParsingTemplate, error) {
	tx, err := database.From(ctx, r.db).Begin(ctx)
	if err != nil {
		return nil, fmt.Errorf("beginning create template transaction: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()

	var created domain.ParsingTemplate
	err = tx.QueryRow(ctx, `
		INSERT INTO parsing_templates
		    (provider_name, bank_email, version, is_current, is_published, category_default, logo_url,
		     parsing_rules, source_submission_id)
		VALUES ($1, $2, 1, true, $3, $4, $5, $6, $7)
		RETURNING id, provider_name, bank_email, version, is_current, is_published,
		          category_default, logo_url, parsing_rules,
		          source_submission_id, created_at`,
		t.ProviderName, t.BankEmail, t.IsPublished, t.CategoryDefault, t.LogoURL, t.ParsingRules,
		t.SourceSubmissionID,
	).Scan(&created.ID, &created.ProviderName, &created.BankEmail, &created.Version, &created.IsCurrent, &created.IsPublished,
		&created.CategoryDefault, &created.LogoURL, &created.ParsingRules,
		&created.SourceSubmissionID, &created.CreatedAt)
	if err != nil {
		if pgerr.IsUniqueViolationOn(err, senderTypeCurrentIndex) {
			return nil, ErrSenderTypeExists
		}
		if pgerr.IsUniqueViolation(err) {
			return nil, ErrTemplateVersionExists
		}
		return nil, fmt.Errorf("inserting parsing template: %w", err)
	}

	if err := insertRegions(ctx, tx, created.ID, regions); err != nil {
		return nil, err
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, fmt.Errorf("committing create template: %w", err)
	}

	created.Regions = regions
	return &created, nil
}

func (r *pgRepository) UpdateRules(ctx context.Context, id string, t domain.ParsingTemplate, regions []string) (*domain.ParsingTemplate, error) {
	tx, err := database.From(ctx, r.db).Begin(ctx)
	if err != nil {
		return nil, fmt.Errorf("beginning update template transaction: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()

	// Fetch current template to get bank_email, version, is_published,
	// and source_submission_id.
	var bankEmail string
	var currentVersion int
	var currentIsPublished bool
	var currentSourceSubmissionID *string
	err = tx.QueryRow(ctx,
		`SELECT bank_email, version, is_published, source_submission_id FROM parsing_templates WHERE id = $1 AND is_current = true`,
		id,
	).Scan(&bankEmail, &currentVersion, &currentIsPublished, &currentSourceSubmissionID)
	if err == pgx.ErrNoRows {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("fetching current template for update: %w", err)
	}

	// Mark existing version as no longer current.
	if _, err := tx.Exec(ctx,
		`UPDATE parsing_templates SET is_current = false WHERE id = $1`, id,
	); err != nil {
		return nil, fmt.Errorf("marking old template version inactive: %w", err)
	}

	// Insert new version, preserving is_published, and source_submission_id of the old template.
	var updated domain.ParsingTemplate
	err = tx.QueryRow(ctx, `
		INSERT INTO parsing_templates
		    (provider_name, bank_email, version, is_current, is_published, category_default, logo_url,
		     parsing_rules, source_submission_id)
		VALUES ($1, $2, $3, true, $4, $5, $6, $7, $8)
		RETURNING id, provider_name, bank_email, version, is_current, is_published,
		          category_default, logo_url, parsing_rules,
		          source_submission_id, created_at`,
		t.ProviderName, bankEmail, currentVersion+1, currentIsPublished, t.CategoryDefault, t.LogoURL, t.ParsingRules,
		currentSourceSubmissionID,
	).Scan(&updated.ID, &updated.ProviderName, &updated.BankEmail, &updated.Version, &updated.IsCurrent, &updated.IsPublished,
		&updated.CategoryDefault, &updated.LogoURL, &updated.ParsingRules,
		&updated.SourceSubmissionID, &updated.CreatedAt)
	if err != nil {
		return nil, fmt.Errorf("inserting new template version: %w", err)
	}

	// Migrate all sender configurations that reference the old version to the new one
	// so the ingestion worker picks up the updated parsing rules immediately.
	if _, err := tx.Exec(ctx,
		`UPDATE sender_configurations
		    SET template_id = $1, template_version = $2
		  WHERE template_id = $3`,
		updated.ID, updated.Version, id,
	); err != nil {
		return nil, fmt.Errorf("migrating sender configurations to new template version: %w", err)
	}

	if err := insertRegions(ctx, tx, updated.ID, regions); err != nil {
		return nil, err
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, fmt.Errorf("committing update template: %w", err)
	}

	updated.Regions = regions
	return &updated, nil
}

func (r *pgRepository) Delete(ctx context.Context, id string) error {
	// Delete ALL versions for this bank_email atomically. Archived versions
	// (is_current=false) are invisible in the admin dashboard and must not be left
	// as orphans. If the id doesn't exist, the subquery returns NULL, the WHERE
	// clause matches nothing, and RowsAffected()==0 returns ErrNotFound.
	result, err := database.From(ctx, r.db).Exec(ctx, `
		DELETE FROM parsing_templates
		WHERE bank_email = (SELECT bank_email FROM parsing_templates WHERE id = $1)`,
		id,
	)
	if err != nil {
		if pgerr.IsForeignKeyViolation(err) {
			return ErrInUse
		}
		return fmt.Errorf("deleting parsing template: %w", err)
	}
	if result.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

// DeleteByID removes exactly one template row by its primary key.
// Used for rollback of freshly created templates; unlike Delete it does not
// touch other rows sharing the same bank_email.
func (r *pgRepository) DeleteByID(ctx context.Context, id string) error {
	result, err := database.From(ctx, r.db).Exec(ctx,
		`DELETE FROM parsing_templates WHERE id = $1`, id,
	)
	if err != nil {
		if pgerr.IsForeignKeyViolation(err) {
			return ErrInUse
		}
		return fmt.Errorf("deleting parsing template by id: %w", err)
	}
	if result.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

// RevertVersion undoes an UpdateRules call whose caller failed a step after
// it: restores oldID as the current version, retires newID, and repoints
// sender_configurations back to oldID. newID is retired (is_current = false)
// first so the two rows are never both current at once, which would trip
// uq_template_current_per_bank.
func (r *pgRepository) RevertVersion(ctx context.Context, oldID, newID string) error {
	tx, err := database.From(ctx, r.db).Begin(ctx)
	if err != nil {
		return fmt.Errorf("beginning revert template version transaction: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()

	if _, err := tx.Exec(ctx,
		`UPDATE parsing_templates SET is_current = false WHERE id = $1`, newID,
	); err != nil {
		return fmt.Errorf("retiring reverted template version: %w", err)
	}

	var oldVersion int
	if err := tx.QueryRow(ctx,
		`UPDATE parsing_templates SET is_current = true WHERE id = $1 RETURNING version`, oldID,
	).Scan(&oldVersion); err != nil {
		return fmt.Errorf("restoring old template version as current: %w", err)
	}

	if _, err := tx.Exec(ctx,
		`UPDATE sender_configurations SET template_id = $1, template_version = $2 WHERE template_id = $3`,
		oldID, oldVersion, newID,
	); err != nil {
		return fmt.Errorf("reverting sender configurations to old template version: %w", err)
	}

	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("committing revert template version: %w", err)
	}
	return nil
}

func (r *pgRepository) Publish(ctx context.Context, id string) (*domain.ParsingTemplate, bool, error) {
	tx, err := r.db.BeginTx(ctx, pgx.TxOptions{IsoLevel: pgx.RepeatableRead})
	if err != nil {
		return nil, false, fmt.Errorf("beginning publish transaction: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()

	result, err := tx.Exec(ctx,
		`UPDATE parsing_templates SET is_published = true
		 WHERE id = $1 AND is_current = true AND is_published = false`,
		id,
	)
	if err != nil {
		return nil, false, fmt.Errorf("publishing parsing template: %w", err)
	}
	justPublished := result.RowsAffected() == 1

	var t domain.ParsingTemplate
	err = tx.QueryRow(ctx, `
		SELECT t.id, t.provider_name, t.bank_email, t.version, t.is_current, t.is_published,
		       t.category_default, t.logo_url, t.parsing_rules,
		       t.source_submission_id, t.created_at,
		       COALESCE(array_agg(ptr.region_code) FILTER (WHERE ptr.region_code IS NOT NULL), '{}')
		FROM parsing_templates t
		LEFT JOIN parsing_template_regions ptr ON ptr.template_id = t.id
		WHERE t.id = $1
		GROUP BY t.id`, id,
	).Scan(&t.ID, &t.ProviderName, &t.BankEmail, &t.Version, &t.IsCurrent, &t.IsPublished,
		&t.CategoryDefault, &t.LogoURL, &t.ParsingRules,
		&t.SourceSubmissionID, &t.CreatedAt, &t.Regions)
	if err == pgx.ErrNoRows {
		return nil, false, ErrNotFound
	}
	if err != nil {
		return nil, false, fmt.Errorf("reading published template: %w", err)
	}
	if !t.IsCurrent {
		return nil, false, ErrNotFound
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, false, fmt.Errorf("committing publish: %w", err)
	}
	return &t, justPublished, nil
}

// insertRegions bulk-inserts region associations for a template inside an existing transaction.
func insertRegions(ctx context.Context, tx pgx.Tx, templateID string, regions []string) error {
	if len(regions) == 0 {
		return nil
	}
	_, err := tx.Exec(ctx,
		`INSERT INTO parsing_template_regions (template_id, region_code)
		 SELECT $1, UNNEST($2::text[])`,
		templateID, regions,
	)
	if err != nil {
		return fmt.Errorf("inserting template regions: %w", err)
	}
	return nil
}
