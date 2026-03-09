package transaction

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/shobi/stash-backend/internal/domain"
)

type Repository interface {
	ExistsByMessageID(ctx context.Context, userID, emailMessageID string) (bool, error)
	Create(ctx context.Context, params domain.CreateTransactionParams) (*domain.Transaction, error)
}

var _ Repository = (*pgRepository)(nil)

type pgRepository struct {
	db *pgxpool.Pool
}

func NewPgRepository(db *pgxpool.Pool) Repository {
	return &pgRepository{db: db}
}

func (r *pgRepository) ExistsByMessageID(ctx context.Context, userID, emailMessageID string) (bool, error) {
	var exists bool
	err := r.db.QueryRow(ctx, `
		SELECT EXISTS(
			SELECT 1 FROM transactions
			WHERE user_id = $1 AND email_message_id = $2
		)`, userID, emailMessageID).Scan(&exists)
	if err != nil {
		return false, fmt.Errorf("checking message existence: %w", err)
	}
	return exists, nil
}

func (r *pgRepository) Create(ctx context.Context, params domain.CreateTransactionParams) (*domain.Transaction, error) {
	var txn domain.Transaction
	err := r.db.QueryRow(ctx, `
		INSERT INTO transactions (
			user_id, sender_configuration_id, email_message_id,
			amount, original_currency,
			raw_merchant_name, merchant_name, description,
			transaction_date, payment_method, is_recurring,
			confidence_score, parsing_method, category
		) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14)
		ON CONFLICT (user_id, email_message_id) DO NOTHING
		RETURNING id, user_id, sender_configuration_id, email_message_id,
		          amount, original_currency,
		          raw_merchant_name, merchant_name, description,
		          transaction_date, category, subcategory,
		          payment_method, is_recurring,
		          confidence_score, parsing_method, review_status,
		          created_at, updated_at`,
		params.UserID, params.SenderConfigurationID, params.EmailMessageID,
		params.Amount, params.OriginalCurrency,
		params.RawMerchantName, params.MerchantName, params.Description,
		params.TransactionDate, params.PaymentMethod, params.IsRecurring,
		params.ConfidenceScore, params.ParsingMethod, params.Category,
	).Scan(
		&txn.ID, &txn.UserID, &txn.SenderConfigurationID, &txn.EmailMessageID,
		&txn.Amount, &txn.OriginalCurrency,
		&txn.RawMerchantName, &txn.MerchantName, &txn.Description,
		&txn.TransactionDate, &txn.Category, &txn.Subcategory,
		&txn.PaymentMethod, &txn.IsRecurring,
		&txn.ConfidenceScore, &txn.ParsingMethod, &txn.ReviewStatus,
		&txn.CreatedAt, &txn.UpdatedAt,
	)
	if err != nil {
		// ON CONFLICT DO NOTHING returns no rows — pgx returns ErrNoRows
		if err.Error() == "no rows in result set" {
			return nil, nil
		}
		return nil, fmt.Errorf("creating transaction: %w", err)
	}
	return &txn, nil
}
