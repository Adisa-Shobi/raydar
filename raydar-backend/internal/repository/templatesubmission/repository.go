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
}

type CreateIntentParams struct {
	UserID         string
	BankName       string
	Country        string
	Token          string
	TokenExpiresAt time.Time
}

type AttachEmailParams struct {
	Subject           string
	Body              string // redacted
	SenderEmail       string
	ReceivedAt        *time.Time
	RedactionMetadata domain.RedactionMetadata
}

var _ Repository = (*pgRepository)(nil)

type pgRepository struct {
	db *pgxpool.Pool
}

func NewPgRepository(db *pgxpool.Pool) Repository {
	return &pgRepository{db: db}
}

const baseSubmissionColumns = `
	id, user_id, bank_name, country, status, submission_token, token_expires_at,
	submitted_at, reviewed_by, reviewed_at, created_at, updated_at`

func scanSubmission(row pgx.Row) (*domain.TemplateSubmission, error) {
	var s domain.TemplateSubmission
	err := row.Scan(&s.ID, &s.UserID, &s.BankName, &s.Country, &s.Status,
		&s.Token, &s.TokenExpiresAt, &s.SubmittedAt,
		&s.ReviewedBy, &s.ReviewedAt, &s.CreatedAt, &s.UpdatedAt)
	if err != nil {
		return nil, err
	}
	return &s, nil
}

func (r *pgRepository) CreateIntent(ctx context.Context, p CreateIntentParams) (*domain.TemplateSubmission, error) {
	row := database.From(ctx, r.db).QueryRow(ctx, `
		INSERT INTO template_submissions
		    (user_id, bank_name, country, status, submission_token, token_expires_at)
		VALUES ($1, $2, $3, $4, $5, $6)
		RETURNING `+baseSubmissionColumns,
		p.UserID, p.BankName, p.Country, domain.SubmissionStatusAwaitingForward,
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
	sub, err := scanSubmission(tx.QueryRow(ctx, `
		UPDATE template_submissions
		   SET status = $1, updated_at = now()
		 WHERE id = $2 AND status = $3
		 RETURNING `+baseSubmissionColumns,
		domain.SubmissionStatusRedactedPreview, intentID, domain.SubmissionStatusAwaitingForward,
	))
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("flipping intent to redacted_preview: %w", err)
	}

	metaJSON, err := json.Marshal(email.RedactionMetadata)
	if err != nil {
		return nil, fmt.Errorf("marshaling redaction metadata: %w", err)
	}

	emailRow, err := scanSubmissionEmail(tx.QueryRow(ctx, `
		INSERT INTO template_submission_emails
		    (submission_id, subject, body, sender_email, received_at, redaction_metadata)
		VALUES ($1, $2, $3, $4, $5, $6)
		RETURNING id, submission_id, subject, body, sender_email, received_at,
		          redaction_metadata, created_at`,
		sub.ID, email.Subject, email.Body, email.SenderEmail, email.ReceivedAt, metaJSON,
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
		SELECT id, submission_id, subject, body, sender_email, received_at,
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
	if err := row.Scan(&e.ID, &e.SubmissionID, &e.Subject, &e.Body, &e.SenderEmail,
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
