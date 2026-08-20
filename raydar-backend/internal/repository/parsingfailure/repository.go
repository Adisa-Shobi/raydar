package parsingfailure

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/shobi/raydar-backend/internal/core/database"
)

// ErrorTypeTransient marks a failure caused by a retryable provider error
// (e.g. ml-worker timeout/unavailable), not a permanent rejection.
const ErrorTypeTransient = "transient"

// Failure represents a single parse failure event.
type Failure struct {
	ID                    string
	TemplateID            *string
	SenderConfigurationID string
	EmailMessageID        string
	ErrorType             string
	ErrorMessage          string
	CreatedAt             time.Time
}

// Stats holds aggregate health metrics for a single template.
type Stats struct {
	TotalParsed    int
	Corrected      int
	Rejected       int
	Failures7d     int
	Failures30d    int
	RecentFailures []Failure
}

type Repository interface {
	Insert(ctx context.Context, f Failure) error
	StatsForTemplate(ctx context.Context, templateID string) (Stats, error)
	// CountByMessage returns how many failures of errorType are already
	// recorded for a message, so callers can cap retries on a message that
	// fails the same way every attempt.
	CountByMessage(ctx context.Context, emailMessageID, errorType string) (int, error)
	// PermanentlyFailedMessageIDs returns the subset of ids with at least
	// minFailures non-transient failures recorded, so a batch of messages can
	// be filtered before spending a fetch + ML call on ones known to be duds.
	PermanentlyFailedMessageIDs(ctx context.Context, ids []string, minFailures int) (map[string]struct{}, error)
}

var _ Repository = (*pgRepository)(nil)

type pgRepository struct {
	db *pgxpool.Pool
}

func NewPgRepository(db *pgxpool.Pool) Repository {
	return &pgRepository{db: db}
}

func (r *pgRepository) Insert(ctx context.Context, f Failure) error {
	_, err := database.From(ctx, r.db).Exec(ctx, `
		INSERT INTO parsing_failures (template_id, sender_configuration_id, email_message_id, error_type, error_message)
		VALUES ($1, $2, $3, $4, $5)`,
		f.TemplateID, f.SenderConfigurationID, f.EmailMessageID, f.ErrorType, f.ErrorMessage,
	)
	if err != nil {
		return fmt.Errorf("inserting parsing failure: %w", err)
	}
	return nil
}

func (r *pgRepository) CountByMessage(ctx context.Context, emailMessageID, errorType string) (int, error) {
	var count int
	err := database.From(ctx, r.db).QueryRow(ctx, `
		SELECT COUNT(*) FROM parsing_failures
		WHERE email_message_id = $1 AND error_type = $2`,
		emailMessageID, errorType,
	).Scan(&count)
	if err != nil {
		return 0, fmt.Errorf("counting parsing failures for message: %w", err)
	}
	return count, nil
}

func (r *pgRepository) PermanentlyFailedMessageIDs(ctx context.Context, ids []string, minFailures int) (map[string]struct{}, error) {
	if len(ids) == 0 {
		return nil, nil
	}
	rows, err := database.From(ctx, r.db).Query(ctx, `
		SELECT email_message_id FROM parsing_failures
		WHERE email_message_id = ANY($1) AND error_type <> $2
		GROUP BY email_message_id
		HAVING COUNT(*) >= $3`,
		ids, ErrorTypeTransient, minFailures,
	)
	if err != nil {
		return nil, fmt.Errorf("querying permanently failed messages: %w", err)
	}
	defer rows.Close()

	failed := make(map[string]struct{})
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			return nil, fmt.Errorf("scanning permanently failed message id: %w", err)
		}
		failed[id] = struct{}{}
	}
	return failed, rows.Err()
}

func (r *pgRepository) StatsForTemplate(ctx context.Context, templateID string) (Stats, error) {
	var s Stats

	// Aggregate stats: transaction review counts + failure counts in a single round-trip.
	now := time.Now().UTC()
	err := database.From(ctx, r.db).QueryRow(ctx, `
		WITH txn_stats AS (
		    SELECT
		        COUNT(*)                                                         AS total_parsed,
		        COUNT(*) FILTER (WHERE review_status = 'corrected')             AS corrected,
		        COUNT(*) FILTER (WHERE review_status = 'rejected')              AS rejected
		    FROM transactions
		    WHERE template_id = $1
		),
		failure_counts AS (
		    SELECT
		        COUNT(*) FILTER (WHERE created_at >= $2) AS failures_7d,
		        COUNT(*) FILTER (WHERE created_at >= $3) AS failures_30d
		    FROM parsing_failures
		    WHERE template_id = $1
		)
		SELECT ts.total_parsed, ts.corrected, ts.rejected, fc.failures_7d, fc.failures_30d
		FROM txn_stats ts, failure_counts fc`,
		templateID,
		now.AddDate(0, 0, -7),
		now.AddDate(0, 0, -30),
	).Scan(&s.TotalParsed, &s.Corrected, &s.Rejected, &s.Failures7d, &s.Failures30d)
	if err != nil {
		return Stats{}, fmt.Errorf("querying template stats: %w", err)
	}

	// Most recent failures (last 20).
	rows, err := database.From(ctx, r.db).Query(ctx, `
		SELECT id, template_id, sender_configuration_id, email_message_id, error_type, error_message, created_at
		FROM parsing_failures
		WHERE template_id = $1
		ORDER BY created_at DESC
		LIMIT 20`, templateID,
	)
	if err != nil {
		return Stats{}, fmt.Errorf("querying recent parsing failures: %w", err)
	}
	defer rows.Close()

	s.RecentFailures = make([]Failure, 0, 20)
	for rows.Next() {
		var f Failure
		if err := rows.Scan(&f.ID, &f.TemplateID, &f.SenderConfigurationID,
			&f.EmailMessageID, &f.ErrorType, &f.ErrorMessage, &f.CreatedAt); err != nil {
			return Stats{}, fmt.Errorf("scanning parsing failure: %w", err)
		}
		s.RecentFailures = append(s.RecentFailures, f)
	}
	return s, rows.Err()
}
