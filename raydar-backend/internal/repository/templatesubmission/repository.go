package templatesubmission

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/shobi/raydar-backend/internal/core/database"
	"github.com/shobi/raydar-backend/internal/core/pgerr"
	"github.com/shobi/raydar-backend/internal/domain"
)

var (
	ErrNotFound            = errors.New("template submission not found")
	ErrWrongState          = errors.New("template submission is not in a valid state for this transition")
	ErrBankAlreadyApproved = errors.New("an approved submission already exists for this bank")
	ErrTokenCollision      = errors.New("submission token collision")
)

// Must match the CREATE UNIQUE INDEX in migration 000003.
const oneApprovedPerBankIndex = "template_submissions_one_approved_per_bank"

// Repository persists submissions through awaiting_forward → redacted_preview
// → pending → approved | rejected.
type Repository interface {
	CreateIntent(ctx context.Context, params CreateIntentParams) (*domain.TemplateSubmission, error)
	// FindActiveByToken's user_id filter prevents cross-user binding via a
	// guessed or shoulder-surfed token.
	FindActiveByToken(ctx context.Context, userID, token string) (*domain.TemplateSubmission, error)
	// HasActiveAwaitingForward reports whether the user has any awaiting_forward
	// intent with a live token — gates the worker's submission scan.
	HasActiveAwaitingForward(ctx context.Context, userID string) (bool, error)
	AttachRedactedEmail(ctx context.Context, intentID string, email AttachEmailParams) (*domain.TemplateSubmission, error)
	Confirm(ctx context.Context, userID, intentID string) (*domain.TemplateSubmission, error)
	Discard(ctx context.Context, userID, intentID string) error
	Get(ctx context.Context, userID, intentID string) (*domain.TemplateSubmission, error)
	ListByUser(ctx context.Context, userID string) ([]domain.TemplateSubmission, error)
	DeleteExpired(ctx context.Context) (int64, error)

	// SystemReject flips an awaiting_forward submission to rejected (dedup gate).
	// No admin_email is required; the audit log is skipped.
	SystemReject(ctx context.Context, submissionID, reason string) error

	// ListInReview returns bank identity + transaction type for submissions in
	// redacted_preview or pending — the states that block a duplicate
	// bank+type (mirrors the partial unique index in migration 000013).
	ListInReview(ctx context.Context) ([]InReviewBank, error)

	// Admin-only methods (no user_id filter).
	ListPending(ctx context.Context, sort, order string, limit, offset int) ([]domain.TemplateSubmission, int, error)
	GetForAdmin(ctx context.Context, submissionID string) (*domain.TemplateSubmission, error)
	GetApprovedContributorIDsForBankTemplate(ctx context.Context, templateID string) ([]string, error)
	Approve(ctx context.Context, submissionID, adminEmail string, templateIDs []string) error
	Reject(ctx context.Context, submissionID, adminEmail, reason string) error
}

type CreateIntentParams struct {
	UserID          string
	BankName        string
	Country         string
	TransactionType string
	Token           string
	TokenExpiresAt  time.Time
}

type AttachEmailParams struct {
	Subject           string
	Body              string  // redacted
	BankEmail         *string // nil when extraction failed; stored as NULL so dedup index ignores it
	ReceivedAt        *time.Time
	RedactionMetadata domain.RedactionMetadata
}

// InReviewBank is the bank identity + type claimed by a submission in review.
type InReviewBank struct {
	BankName        string
	BankEmail       *string
	TransactionType string
}

var _ Repository = (*pgRepository)(nil)

type pgRepository struct {
	db *pgxpool.Pool
}

func NewPgRepository(db *pgxpool.Pool) Repository {
	return &pgRepository{db: db}
}

const baseSubmissionColumns = `
	id, user_id, bank_name, country, bank_email, transaction_type, status, submission_token, token_expires_at,
	submitted_at, reviewed_by, reviewed_at, rejection_reason, reviewed_by_email,
	created_at, updated_at`

func scanSubmission(row pgx.Row) (*domain.TemplateSubmission, error) {
	var s domain.TemplateSubmission
	err := row.Scan(&s.ID, &s.UserID, &s.BankName, &s.Country, &s.BankEmail, &s.TransactionType, &s.Status,
		&s.Token, &s.TokenExpiresAt, &s.SubmittedAt,
		&s.ReviewedBy, &s.ReviewedAt, &s.RejectionReason, &s.ReviewedByEmail,
		&s.CreatedAt, &s.UpdatedAt)
	if err != nil {
		return nil, err
	}
	return &s, nil
}

func (r *pgRepository) CreateIntent(ctx context.Context, p CreateIntentParams) (*domain.TemplateSubmission, error) {
	row := database.From(ctx, r.db).QueryRow(ctx, `
		INSERT INTO template_submissions
		    (user_id, bank_name, country, transaction_type, status, submission_token, token_expires_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
		RETURNING `+baseSubmissionColumns,
		p.UserID, p.BankName, p.Country, p.TransactionType, domain.SubmissionStatusAwaitingForward,
		p.Token, p.TokenExpiresAt,
	)
	sub, err := scanSubmission(row)
	if err != nil {
		// Partial bank index → BANK_ALREADY_APPROVED; per-token UNIQUE → retry.
		if pgerr.IsUniqueViolationOn(err, oneApprovedPerBankIndex) {
			return nil, ErrBankAlreadyApproved
		}
		if pgerr.IsUniqueViolation(err) {
			return nil, ErrTokenCollision
		}
		return nil, fmt.Errorf("creating intent: %w", err)
	}
	return sub, nil
}

func (r *pgRepository) FindActiveByToken(ctx context.Context, userID, token string) (*domain.TemplateSubmission, error) {
	row := database.From(ctx, r.db).QueryRow(ctx, `
		SELECT `+baseSubmissionColumns+`
		FROM template_submissions
		WHERE user_id = $1
		  AND submission_token = $2
		  AND status = $3
		  AND token_expires_at > now()
		LIMIT 1`, userID, token, domain.SubmissionStatusAwaitingForward)

	sub, err := scanSubmission(row)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("finding active intent by token: %w", err)
	}
	return sub, nil
}

func (r *pgRepository) HasActiveAwaitingForward(ctx context.Context, userID string) (bool, error) {
	var exists bool
	err := database.From(ctx, r.db).QueryRow(ctx, `
		SELECT EXISTS (
			SELECT 1 FROM template_submissions
			WHERE user_id = $1
			  AND status = $2
			  AND token_expires_at > now()
		)`, userID, domain.SubmissionStatusAwaitingForward).Scan(&exists)
	if err != nil {
		return false, fmt.Errorf("checking active awaiting_forward intent: %w", err)
	}
	return exists, nil
}

func (r *pgRepository) AttachRedactedEmail(ctx context.Context, intentID string, email AttachEmailParams) (*domain.TemplateSubmission, error) {
	tx, err := database.From(ctx, r.db).Begin(ctx)
	if err != nil {
		return nil, fmt.Errorf("beginning attach-email tx: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()

	// Status guard prevents double-attach via repeated forwards of the same token.
	// bank_email is denormalized here so the global dedup index can use it.
	sub, err := scanSubmission(tx.QueryRow(ctx, `
		UPDATE template_submissions
		   SET status = $1, bank_email = $2, updated_at = now()
		 WHERE id = $3 AND status = $4
		 RETURNING `+baseSubmissionColumns,
		domain.SubmissionStatusRedactedPreview, email.BankEmail, intentID, domain.SubmissionStatusAwaitingForward,
	))
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		if pgerr.IsUniqueViolationOn(err, oneApprovedPerBankIndex) {
			return nil, ErrBankAlreadyApproved
		}
		return nil, fmt.Errorf("flipping intent to redacted_preview: %w", err)
	}

	metaJSON, err := json.Marshal(email.RedactionMetadata)
	if err != nil {
		return nil, fmt.Errorf("marshaling redaction metadata: %w", err)
	}

	emailRow, err := scanSubmissionEmail(tx.QueryRow(ctx, `
		INSERT INTO template_submission_emails
		    (submission_id, subject, body, bank_email, received_at, redaction_metadata)
		VALUES ($1, $2, $3, COALESCE($4, ''), $5, $6)
		RETURNING id, submission_id, subject, body, bank_email, received_at,
		          redaction_metadata, created_at`,
		sub.ID, email.Subject, email.Body, email.BankEmail, email.ReceivedAt, metaJSON,
	))
	if err != nil {
		return nil, fmt.Errorf("inserting redacted email: %w", err)
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, fmt.Errorf("committing attach-email tx: %w", err)
	}

	sub.Emails = []domain.TemplateSubmissionEmail{*emailRow}
	return sub, nil
}

func (r *pgRepository) Confirm(ctx context.Context, userID, intentID string) (*domain.TemplateSubmission, error) {
	return r.transition(ctx, userID, intentID,
		[]string{domain.SubmissionStatusRedactedPreview},
		domain.SubmissionStatusPending,
	)
}

func (r *pgRepository) Discard(ctx context.Context, userID, intentID string) error {
	tx, err := database.From(ctx, r.db).Begin(ctx)
	if err != nil {
		return fmt.Errorf("beginning discard tx: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()

	var status string
	err = tx.QueryRow(ctx, `
		SELECT status FROM template_submissions
		 WHERE id = $1 AND user_id = $2 FOR UPDATE`,
		intentID, userID,
	).Scan(&status)
	if errors.Is(err, pgx.ErrNoRows) {
		return ErrNotFound
	}
	if err != nil {
		return fmt.Errorf("locking intent for discard: %w", err)
	}
	if status != domain.SubmissionStatusAwaitingForward && status != domain.SubmissionStatusRedactedPreview {
		return ErrWrongState
	}
	if _, err := tx.Exec(ctx,
		`DELETE FROM template_submissions WHERE id = $1`, intentID,
	); err != nil {
		return fmt.Errorf("discarding intent: %w", err)
	}
	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("committing discard tx: %w", err)
	}
	return nil
}

// transition locks the row, checks status against allowedFrom, then flips to
// `to` — all in one tx so concurrent writers can't race the state check.
func (r *pgRepository) transition(
	ctx context.Context,
	userID, intentID string,
	allowedFrom []string,
	to string,
) (*domain.TemplateSubmission, error) {
	tx, err := database.From(ctx, r.db).Begin(ctx)
	if err != nil {
		return nil, fmt.Errorf("beginning transition tx: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()

	var current string
	err = tx.QueryRow(ctx, `
		SELECT status FROM template_submissions
		 WHERE id = $1 AND user_id = $2 FOR UPDATE`,
		intentID, userID,
	).Scan(&current)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("locking intent for transition: %w", err)
	}
	if !slices.Contains(allowedFrom, current) {
		return nil, ErrWrongState
	}

	sub, err := scanSubmission(tx.QueryRow(ctx, `
		UPDATE template_submissions
		   SET status = $1, updated_at = now()
		 WHERE id = $2
		 RETURNING `+baseSubmissionColumns, to, intentID,
	))
	if err != nil {
		return nil, fmt.Errorf("applying transition: %w", err)
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, fmt.Errorf("committing transition tx: %w", err)
	}

	emails, err := r.fetchEmailsForSubmissions(ctx, []string{sub.ID})
	if err != nil {
		return nil, err
	}
	sub.Emails = emails[sub.ID]
	return sub, nil
}

func (r *pgRepository) Get(ctx context.Context, userID, intentID string) (*domain.TemplateSubmission, error) {
	sub, err := scanSubmission(database.From(ctx, r.db).QueryRow(ctx, `
		SELECT `+baseSubmissionColumns+`
		FROM template_submissions
		WHERE id = $1 AND user_id = $2
		LIMIT 1`, intentID, userID,
	))
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("getting submission: %w", err)
	}
	emails, err := r.fetchEmailsForSubmissions(ctx, []string{sub.ID})
	if err != nil {
		return nil, err
	}
	sub.Emails = emails[sub.ID]
	return sub, nil
}

// ListByUser returns submissions newest-first. Expired awaiting_forward rows
// drop out; redacted_preview survives expiry so the user can still confirm.
func (r *pgRepository) ListByUser(ctx context.Context, userID string) ([]domain.TemplateSubmission, error) {
	rows, err := database.From(ctx, r.db).Query(ctx, `
		SELECT `+baseSubmissionColumns+`
		FROM template_submissions
		WHERE user_id = $1
		  AND (
		      status != $2
		      OR token_expires_at > now()
		  )
		ORDER BY submitted_at DESC`,
		userID,
		domain.SubmissionStatusAwaitingForward,
	)
	if err != nil {
		return nil, fmt.Errorf("listing submissions by user: %w", err)
	}
	defer rows.Close()

	var submissions []domain.TemplateSubmission
	var ids []string
	for rows.Next() {
		sub, err := scanSubmission(rows)
		if err != nil {
			return nil, fmt.Errorf("scanning submission row: %w", err)
		}
		submissions = append(submissions, *sub)
		ids = append(ids, sub.ID)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterating submissions: %w", err)
	}
	if len(submissions) == 0 {
		return submissions, nil
	}
	emails, err := r.fetchEmailsForSubmissions(ctx, ids)
	if err != nil {
		return nil, err
	}
	for i := range submissions {
		submissions[i].Emails = emails[submissions[i].ID]
	}
	return submissions, nil
}

// DeleteExpired removes abandoned awaiting_forward rows. Redacted previews
// are preserved — the user may still confirm or discard.
func (r *pgRepository) DeleteExpired(ctx context.Context) (int64, error) {
	tag, err := database.From(ctx, r.db).Exec(ctx, `
		DELETE FROM template_submissions
		 WHERE status = $1
		   AND token_expires_at <= now()`,
		domain.SubmissionStatusAwaitingForward,
	)
	if err != nil {
		return 0, fmt.Errorf("deleting expired intents: %w", err)
	}
	return tag.RowsAffected(), nil
}

func (r *pgRepository) fetchEmailsForSubmissions(ctx context.Context, submissionIDs []string) (map[string][]domain.TemplateSubmissionEmail, error) {
	out := make(map[string][]domain.TemplateSubmissionEmail, len(submissionIDs))
	if len(submissionIDs) == 0 {
		return out, nil
	}
	rows, err := database.From(ctx, r.db).Query(ctx, `
		SELECT id, submission_id, subject, body, bank_email, received_at,
		       redaction_metadata, created_at
		FROM template_submission_emails
		WHERE submission_id = ANY($1::uuid[])
		ORDER BY created_at ASC`, submissionIDs)
	if err != nil {
		return nil, fmt.Errorf("fetching submission emails: %w", err)
	}
	defer rows.Close()

	for rows.Next() {
		e, err := scanSubmissionEmail(rows)
		if err != nil {
			return nil, err
		}
		out[e.SubmissionID] = append(out[e.SubmissionID], *e)
	}
	return out, rows.Err()
}

func scanSubmissionEmail(row pgx.Row) (*domain.TemplateSubmissionEmail, error) {
	var e domain.TemplateSubmissionEmail
	var metaJSON []byte
	if err := row.Scan(&e.ID, &e.SubmissionID, &e.Subject, &e.Body, &e.BankEmail,
		&e.ReceivedAt, &metaJSON, &e.CreatedAt,
	); err != nil {
		return nil, fmt.Errorf("scanning submission email: %w", err)
	}
	if len(metaJSON) > 0 {
		if err := json.Unmarshal(metaJSON, &e.RedactionMetadata); err != nil {
			return nil, fmt.Errorf("unmarshaling redaction metadata: %w", err)
		}
	}
	return &e, nil
}

// --- Admin methods ---

// ListPending returns all pending submissions without loading emails (no JOIN).
func (r *pgRepository) ListInReview(ctx context.Context) ([]InReviewBank, error) {
	rows, err := database.From(ctx, r.db).Query(ctx,
		`SELECT bank_name, bank_email, transaction_type
		 FROM template_submissions
		 WHERE status IN ($1, $2)`,
		domain.SubmissionStatusRedactedPreview, domain.SubmissionStatusPending,
	)
	if err != nil {
		return nil, fmt.Errorf("listing in-review submissions: %w", err)
	}
	defer rows.Close()

	var banks []InReviewBank
	for rows.Next() {
		var b InReviewBank
		if err := rows.Scan(&b.BankName, &b.BankEmail, &b.TransactionType); err != nil {
			return nil, fmt.Errorf("scanning in-review submission: %w", err)
		}
		banks = append(banks, b)
	}
	return banks, rows.Err()
}

func (r *pgRepository) ListPending(ctx context.Context, sort, order string, limit, offset int) ([]domain.TemplateSubmission, int, error) {
	allowedSort := map[string]string{
		"submitted_at":     "submitted_at",
		"bank_name":        "bank_name",
		"transaction_type": "transaction_type",
	}
	col, ok := allowedSort[sort]
	if !ok {
		col = "submitted_at"
	}
	if order != "asc" {
		order = "desc"
	}

	var total int
	if err := database.From(ctx, r.db).QueryRow(ctx,
		`SELECT COUNT(*) FROM template_submissions WHERE status = $1`,
		domain.SubmissionStatusPending,
	).Scan(&total); err != nil {
		return nil, 0, fmt.Errorf("counting pending submissions: %w", err)
	}
	if total == 0 {
		return nil, 0, nil
	}

	//nolint:gosec // col and order are validated above.
	rows, err := database.From(ctx, r.db).Query(ctx,
		`SELECT `+baseSubmissionColumns+`
		 FROM template_submissions
		 WHERE status = $1
		 ORDER BY `+col+` `+order+`
		 LIMIT $2 OFFSET $3`,
		domain.SubmissionStatusPending, limit, offset,
	)
	if err != nil {
		return nil, 0, fmt.Errorf("listing pending submissions: %w", err)
	}
	defer rows.Close()

	var subs []domain.TemplateSubmission
	for rows.Next() {
		s, err := scanSubmission(rows)
		if err != nil {
			return nil, 0, fmt.Errorf("scanning pending submission: %w", err)
		}
		subs = append(subs, *s)
	}
	return subs, total, rows.Err()
}

// GetForAdmin returns a single submission by ID with all emails. No user_id filter.
func (r *pgRepository) GetForAdmin(ctx context.Context, submissionID string) (*domain.TemplateSubmission, error) {
	sub, err := scanSubmission(database.From(ctx, r.db).QueryRow(ctx,
		`SELECT `+baseSubmissionColumns+`
		 FROM template_submissions
		 WHERE id = $1`, submissionID,
	))
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("getting submission for admin: %w", err)
	}
	emails, err := r.fetchEmailsForSubmissions(ctx, []string{sub.ID})
	if err != nil {
		return nil, err
	}
	sub.Emails = emails[sub.ID]
	return sub, nil
}

// GetApprovedContributorIDsForBankTemplate fetches all distinct user IDs that contributed
// to any version of a given bank's template.
func (r *pgRepository) GetApprovedContributorIDsForBankTemplate(ctx context.Context, templateID string) ([]string, error) {
	rows, err := database.From(ctx, r.db).Query(ctx, `
		WITH target_bank AS (
			SELECT lower(trim(bank_email)) AS email FROM parsing_templates WHERE id = $1
		)
		SELECT DISTINCT ts.user_id
		FROM submission_audit_log sal
		JOIN parsing_templates pt ON pt.id = sal.template_id
		JOIN template_submissions ts ON ts.id = sal.submission_id
		JOIN target_bank tb ON lower(trim(pt.bank_email)) = tb.email
		WHERE sal.action = 'approved'`,
		templateID,
	)
	if err != nil {
		return nil, fmt.Errorf("querying approved contributor IDs: %w", err)
	}
	defer rows.Close()

	var ids []string
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			return nil, fmt.Errorf("scanning contributor ID: %w", err)
		}
		ids = append(ids, id)
	}
	return ids, rows.Err()
}

// Approve atomically flips the submission to approved and writes one audit log
// row per template created. Returns ErrWrongState if status ≠ pending (lost race).
func (r *pgRepository) Approve(ctx context.Context, submissionID, adminEmail string, templateIDs []string) error {
	tx, err := database.From(ctx, r.db).Begin(ctx)
	if err != nil {
		return fmt.Errorf("beginning approve tx: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()

	tag, err := tx.Exec(ctx, `
		UPDATE template_submissions
		   SET status = $1, reviewed_by_email = $2, reviewed_at = now(), updated_at = now()
		 WHERE id = $3 AND status = $4`,
		domain.SubmissionStatusApproved, adminEmail, submissionID, domain.SubmissionStatusPending,
	)
	if err != nil {
		return fmt.Errorf("updating submission to approved: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return ErrWrongState
	}

	for _, tplID := range templateIDs {
		if _, err := tx.Exec(ctx, `
			INSERT INTO submission_audit_log (submission_id, action, admin_email, template_id)
			VALUES ($1, 'approved', $2, $3)`,
			submissionID, adminEmail, tplID,
		); err != nil {
			return fmt.Errorf("inserting audit log row: %w", err)
		}
	}

	return tx.Commit(ctx)
}

// SystemReject flips an awaiting_forward submission to rejected (dedup gate).
// Returns ErrWrongState if the submission is no longer awaiting_forward.
func (r *pgRepository) SystemReject(ctx context.Context, submissionID, reason string) error {
	tag, err := database.From(ctx, r.db).Exec(ctx, `
		UPDATE template_submissions
		   SET status = $1, rejection_reason = $2, reviewed_at = now(), updated_at = now()
		 WHERE id = $3 AND status = $4`,
		domain.SubmissionStatusRejected, reason, submissionID, domain.SubmissionStatusAwaitingForward,
	)
	if err != nil {
		return fmt.Errorf("system-rejecting submission: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return ErrWrongState
	}
	return nil
}

// Reject atomically flips the submission to rejected. Returns ErrWrongState if
// status ≠ pending (lost race).
func (r *pgRepository) Reject(ctx context.Context, submissionID, adminEmail, reason string) error {
	tx, err := database.From(ctx, r.db).Begin(ctx)
	if err != nil {
		return fmt.Errorf("beginning reject tx: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()

	tag, err := tx.Exec(ctx, `
		UPDATE template_submissions
		   SET status = $1, reviewed_by_email = $2, rejection_reason = $3,
		       reviewed_at = now(), updated_at = now()
		 WHERE id = $4 AND status = $5`,
		domain.SubmissionStatusRejected, adminEmail, reason, submissionID, domain.SubmissionStatusPending,
	)
	if err != nil {
		return fmt.Errorf("updating submission to rejected: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return ErrWrongState
	}

	if _, err := tx.Exec(ctx, `
		INSERT INTO submission_audit_log (submission_id, action, admin_email, reason)
		VALUES ($1, 'rejected', $2, $3)`,
		submissionID, adminEmail, reason,
	); err != nil {
		return fmt.Errorf("inserting audit log row for rejection: %w", err)
	}

	return tx.Commit(ctx)
}
