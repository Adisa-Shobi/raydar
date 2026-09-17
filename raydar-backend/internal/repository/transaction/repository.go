package transaction

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/shopspring/decimal"

	"github.com/shobi/raydar-backend/internal/core/database"
	"github.com/shobi/raydar-backend/internal/domain"
	"github.com/shobi/raydar-backend/internal/httputil"
)

type Repository interface {
	Create(ctx context.Context, params domain.CreateTransactionParams) (*domain.Transaction, error)
	// CreateManual inserts a hand-entered transaction (no email, no sender
	// configuration). A repost with the same client_entry_id returns the
	// existing row rather than creating a duplicate.
	// The bool reports whether a row was actually inserted; false means a
	// repost of the same client_entry_id returned the existing row.
	CreateManual(ctx context.Context, params domain.CreateManualTransactionParams) (*domain.Transaction, bool, error)
	FindByID(ctx context.Context, id string) (*domain.Transaction, error)
	ExistsByEmailMessageID(ctx context.Context, userID, emailMessageID string) (bool, error)
	// ExistingEmailMessageIDs returns the subset of ids that already have a
	// transaction, in one round-trip instead of one query per id.
	ExistingEmailMessageIDs(ctx context.Context, userID string, ids []string) (map[string]struct{}, error)
	// DistinctCurrencies returns the set of original_currency codes a user has
	// transactions in, used to scope rate maps for amount filtering.
	DistinctCurrencies(ctx context.Context, userID string) ([]string, error)
	List(ctx context.Context, userID, cursor string, limit int, filters domain.TransactionFilters, conv ConversionRates) ([]domain.Transaction, error)
	UpdateReview(ctx context.Context, id, reviewStatus string, correctedCategory *string, correctedAmount decimal.NullDecimal, correctedMerchant *string) (*domain.Transaction, error)
	ListTransactionReview(ctx context.Context, userID, cursor string, limit int) ([]domain.Transaction, error)
	CountTransactionReview(ctx context.Context, userID string) (int, error)
	SumByCurrency(ctx context.Context, userID string, from, to time.Time) (map[string]decimal.Decimal, error)
	SumByCategoryAndCurrency(ctx context.Context, userID string, from, to time.Time) ([]domain.CategoryCurrencySum, error)
	BaselineSpendByDay(ctx context.Context, userID string, months int, asOf time.Time) ([]domain.DayCurrencySum, error)
	CurrentMonthSpendByDay(ctx context.Context, userID string, asOf time.Time) ([]domain.DayCurrencySum, error)
	MonthsWithSpend(ctx context.Context, userID string, months int, asOf time.Time) (int, error)
}

var _ Repository = (*pgRepository)(nil)

type pgRepository struct {
	db *pgxpool.Pool
}

func NewPgRepository(db *pgxpool.Pool) Repository {
	return &pgRepository{db: db}
}

const txnColumns = `
	id, user_id, COALESCE(sender_configuration_id::text, '') AS sender_configuration_id, template_id,
	COALESCE(email_message_id, '') AS email_message_id,
	COALESCE(corrected_amount, amount) AS amount, original_currency,
	converted_amount, converted_currency, exchange_rate, exchange_rate_source, rate_timestamp,
	raw_merchant_name, COALESCE(corrected_merchant, merchant_name) AS merchant_name, description,
	transaction_date, COALESCE(corrected_category, category) AS category, subcategory,
	payment_method, is_recurring, transaction_type,
	confidence_score, parsing_method,
	review_status, reviewed_at,
	created_at, updated_at`

// scanner is satisfied by both pgx.Row and pgx.Rows.
type scanner interface {
	Scan(dest ...any) error
}

// tailScanner lets scanTransaction read a row that carries extra trailing
// columns beyond txnColumns.
type tailScanner struct {
	s    scanner
	tail []any
}

func (t tailScanner) Scan(dest ...any) error { return t.s.Scan(append(dest, t.tail...)...) }

func scanTransaction(s scanner) (*domain.Transaction, error) {
	var txn domain.Transaction
	err := s.Scan(
		&txn.ID, &txn.UserID, &txn.SenderConfigurationID, &txn.TemplateID, &txn.EmailMessageID,
		&txn.Amount, &txn.OriginalCurrency,
		&txn.ConvertedAmount, &txn.ConvertedCurrency, &txn.ExchangeRate, &txn.ExchangeRateSource, &txn.RateTimestamp,
		&txn.RawMerchantName, &txn.MerchantName, &txn.Description,
		&txn.TransactionDate, &txn.Category, &txn.Subcategory,
		&txn.PaymentMethod, &txn.IsRecurring, &txn.TransactionType,
		&txn.ConfidenceScore, &txn.ParsingMethod,
		&txn.ReviewStatus, &txn.ReviewedAt,
		&txn.CreatedAt, &txn.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	return &txn, nil
}

func (r *pgRepository) Create(ctx context.Context, params domain.CreateTransactionParams) (*domain.Transaction, error) {
	row := database.From(ctx, r.db).QueryRow(ctx, `
		INSERT INTO transactions (
			user_id, sender_configuration_id, template_id, email_message_id,
			amount, original_currency,
			raw_merchant_name, merchant_name, description,
			transaction_date, payment_method, is_recurring, transaction_type,
			confidence_score, parsing_method, category
		) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, $16)
		ON CONFLICT (user_id, email_message_id) WHERE email_message_id IS NOT NULL DO NOTHING
		RETURNING `+txnColumns,
		params.UserID, params.SenderConfigurationID, params.TemplateID, params.EmailMessageID,
		params.Amount, params.OriginalCurrency,
		params.RawMerchantName, params.MerchantName, params.Description,
		params.TransactionDate, params.PaymentMethod, params.IsRecurring, params.TransactionType,
		params.ConfidenceScore, params.ParsingMethod, params.Category,
	)

	txn, err := scanTransaction(row)
	if err != nil {
		// ON CONFLICT DO NOTHING returns no rows — pgx returns ErrNoRows
		if err.Error() == "no rows in result set" {
			return nil, nil
		}
		return nil, fmt.Errorf("creating transaction: %w", err)
	}
	return txn, nil
}

func (r *pgRepository) CreateManual(ctx context.Context, params domain.CreateManualTransactionParams) (*domain.Transaction, bool, error) {
	var inserted bool
	row := database.From(ctx, r.db).QueryRow(ctx, `
		INSERT INTO transactions (
			user_id, client_entry_id, amount, original_currency,
			merchant_name, transaction_date,
			confidence_score, parsing_method, review_status, category, transaction_type
		) VALUES ($1, $2, $3, $4, $5, $6, 1.0, 'manual', $7,
			-- Unknown names would violate fk_txn_category.
			COALESCE((SELECT name FROM transaction_categories WHERE name = $8), 'Other'),
			-- Empty would violate fk_txn_transaction_type; fall back to the default.
			COALESCE(NULLIF($9, ''), 'debit'))
		ON CONFLICT (user_id, client_entry_id) WHERE client_entry_id IS NOT NULL
		DO UPDATE SET updated_at = now()
		-- xmax = 0 only for a freshly inserted row; a repost of the same
		-- client_entry_id lands in DO UPDATE and reports false, so callers can
		-- skip side effects that must not run twice.
		RETURNING `+txnColumns+`, (xmax = 0) AS inserted`,
		params.UserID, params.ClientEntryID, params.Amount, params.Currency,
		params.MerchantName, params.OccurredAt,
		// Hand-entered means the user already said what it was — nothing to review.
		string(domain.ReviewStatusApproved), params.Category,
		params.TransactionType,
	)

	txn, err := scanTransaction(tailScanner{s: row, tail: []any{&inserted}})
	if err != nil {
		return nil, false, fmt.Errorf("creating manual transaction: %w", err)
	}
	return txn, inserted, nil
}

func (r *pgRepository) FindByID(ctx context.Context, id string) (*domain.Transaction, error) {
	row := database.From(ctx, r.db).QueryRow(ctx, `SELECT `+txnColumns+` FROM transactions WHERE id = $1`, id)
	txn, err := scanTransaction(row)
	if err == pgx.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("finding transaction: %w", err)
	}
	return txn, nil
}

func (r *pgRepository) ExistsByEmailMessageID(ctx context.Context, userID, emailMessageID string) (bool, error) {
	var exists bool
	err := database.From(ctx, r.db).QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM transactions WHERE user_id = $1 AND email_message_id = $2)`, userID, emailMessageID).Scan(&exists)
	if err != nil {
		return false, fmt.Errorf("checking transaction existence: %w", err)
	}
	return exists, nil
}

func (r *pgRepository) ExistingEmailMessageIDs(ctx context.Context, userID string, ids []string) (map[string]struct{}, error) {
	if len(ids) == 0 {
		return nil, nil
	}
	rows, err := database.From(ctx, r.db).Query(ctx,
		`SELECT email_message_id FROM transactions WHERE user_id = $1 AND email_message_id = ANY($2)`,
		userID, ids,
	)
	if err != nil {
		return nil, fmt.Errorf("checking batch transaction existence: %w", err)
	}
	defer rows.Close()

	existing := make(map[string]struct{})
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			return nil, fmt.Errorf("scanning existing email message id: %w", err)
		}
		existing[id] = struct{}{}
	}
	return existing, rows.Err()
}

func (r *pgRepository) DistinctCurrencies(ctx context.Context, userID string) ([]string, error) {
	rows, err := database.From(ctx, r.db).Query(ctx,
		`SELECT DISTINCT original_currency FROM transactions WHERE user_id = $1`, userID)
	if err != nil {
		return nil, fmt.Errorf("listing distinct currencies: %w", err)
	}
	defer rows.Close()

	var codes []string
	for rows.Next() {
		var code string
		if err := rows.Scan(&code); err != nil {
			return nil, fmt.Errorf("scanning currency code: %w", err)
		}
		codes = append(codes, code)
	}
	return codes, rows.Err()
}

// ConversionRates carries from-currency multipliers plus the base currency's
// decimal places. Zero value (nil Rates) skips conversion.
type ConversionRates struct {
	Rates         map[string]decimal.Decimal
	DecimalPlaces int32
}

// baseCurrencyAmountExpr mirrors money.Convert: multiply, then round.
func baseCurrencyAmountExpr(conv ConversionRates, nextArg func(any) string) string {
	amount := `COALESCE(corrected_amount, amount)`
	if len(conv.Rates) == 0 {
		return amount
	}
	var sb strings.Builder
	sb.WriteString(`ROUND(`)
	sb.WriteString(amount)
	sb.WriteString(` * CASE original_currency`)
	for currency, rate := range conv.Rates {
		sb.WriteString(` WHEN ` + nextArg(currency) + ` THEN ` + nextArg(rate) + `::numeric`)
	}
	sb.WriteString(` ELSE 1 END, ` + nextArg(conv.DecimalPlaces) + `)`)
	return sb.String()
}

func escapeLike(s string) string {
	s = strings.ReplaceAll(s, `\`, `\\`)
	s = strings.ReplaceAll(s, `%`, `\%`)
	s = strings.ReplaceAll(s, `_`, `\_`)
	return s
}

func (r *pgRepository) List(ctx context.Context, userID, cursor string, limit int, filters domain.TransactionFilters, conv ConversionRates) ([]domain.Transaction, error) {
	var args []any
	argIdx := 0

	nextArg := func(v any) string {
		argIdx++
		args = append(args, v)
		return fmt.Sprintf("$%d", argIdx)
	}

	query := `SELECT ` + txnColumns + ` FROM transactions WHERE user_id = ` + nextArg(userID) + ` AND review_status != 'rejected'`

	if filters.SenderConfigurationID != "" {
		query += ` AND sender_configuration_id = ` + nextArg(filters.SenderConfigurationID)
	}
	if filters.Category != "" {
		query += ` AND COALESCE(corrected_category, category) = ` + nextArg(filters.Category)
	}
	if filters.DateFrom != nil {
		query += ` AND transaction_date >= ` + nextArg(*filters.DateFrom)
	}
	if filters.DateTo != nil {
		query += ` AND transaction_date <= ` + nextArg(*filters.DateTo)
	}
	if filters.MinAmount.Valid || filters.MaxAmount.Valid {
		amountExpr := baseCurrencyAmountExpr(conv, nextArg)
		if filters.MinAmount.Valid {
			query += ` AND ` + amountExpr + ` >= ` + nextArg(filters.MinAmount.Decimal)
		}
		if filters.MaxAmount.Valid {
			query += ` AND ` + amountExpr + ` <= ` + nextArg(filters.MaxAmount.Decimal)
		}
	}
	if filters.Query != "" {
		pattern := "%" + escapeLike(filters.Query) + "%"
		arg := nextArg(pattern)
		query += ` AND (merchant_name ILIKE ` + arg + ` ESCAPE '\' OR description ILIKE ` + arg + ` ESCAPE '\')`
	}

	if cursor != "" {
		cursorTime, cursorID, err := httputil.DecodeCursorFields(cursor)
		if err != nil {
			return nil, err
		}
		timeArg := nextArg(cursorTime)
		idArg := nextArg(cursorID)
		query += ` AND (transaction_date, id) < (` + timeArg + `, ` + idArg + `)`
	}

	query += ` ORDER BY transaction_date DESC, id DESC LIMIT ` + nextArg(limit+1)

	rows, err := database.From(ctx, r.db).Query(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("listing transactions: %w", err)
	}
	defer rows.Close()

	var results []domain.Transaction
	for rows.Next() {
		txn, err := scanTransaction(rows)
		if err != nil {
			return nil, fmt.Errorf("scanning transaction: %w", err)
		}
		results = append(results, *txn)
	}
	return results, rows.Err()
}

func (r *pgRepository) UpdateReview(ctx context.Context, id, reviewStatus string, correctedCategory *string, correctedAmount decimal.NullDecimal, correctedMerchant *string) (*domain.Transaction, error) {
	// pgx encodes decimal.Decimal via the registered codec, but not the sql.Null
	// wrapper directly — pass nil explicitly for "no correction" instead.
	var amountArg any
	if correctedAmount.Valid {
		amountArg = correctedAmount.Decimal
	}
	row := database.From(ctx, r.db).QueryRow(ctx, `
		UPDATE transactions
		SET review_status = $2,
		    corrected_category = NULLIF(COALESCE($3, corrected_category), ''),
		    corrected_amount = COALESCE($4, corrected_amount),
		    corrected_merchant = NULLIF(COALESCE($5, corrected_merchant), ''),
		    reviewed_at = NOW()
		WHERE id = $1
		RETURNING `+txnColumns,
		id, reviewStatus, correctedCategory, amountArg, correctedMerchant,
	)
	txn, err := scanTransaction(row)
	if err == pgx.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("updating transaction review: %w", err)
	}
	return txn, nil
}

const transactionReviewThreshold = 0.70

func (r *pgRepository) ListTransactionReview(ctx context.Context, userID, cursor string, limit int) ([]domain.Transaction, error) {
	var args []any
	argIdx := 0

	nextArg := func(v any) string {
		argIdx++
		args = append(args, v)
		return fmt.Sprintf("$%d", argIdx)
	}

	query := `SELECT ` + txnColumns + ` FROM transactions WHERE user_id = ` + nextArg(userID) +
		` AND review_status = ` + nextArg(string(domain.ReviewStatusPending)) +
		` AND confidence_score < ` + nextArg(transactionReviewThreshold)

	if cursor != "" {
		cursorScore, cursorID, err := httputil.DecodeCursorScoreFields(cursor)
		if err != nil {
			return nil, err
		}
		scoreArg := nextArg(cursorScore)
		idArg := nextArg(cursorID)
		query += ` AND (confidence_score, id) > (` + scoreArg + `, ` + idArg + `)`
	}

	query += ` ORDER BY confidence_score ASC, id ASC LIMIT ` + nextArg(limit+1)

	rows, err := database.From(ctx, r.db).Query(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("listing transaction review: %w", err)
	}
	defer rows.Close()

	var results []domain.Transaction
	for rows.Next() {
		txn, err := scanTransaction(rows)
		if err != nil {
			return nil, fmt.Errorf("scanning transaction review item: %w", err)
		}
		results = append(results, *txn)
	}
	return results, rows.Err()
}

func (r *pgRepository) CountTransactionReview(ctx context.Context, userID string) (int, error) {
	var count int
	err := database.From(ctx, r.db).QueryRow(ctx,
		`SELECT COUNT(*) FROM transactions
		 WHERE user_id = $1 AND review_status = $2 AND confidence_score < $3`,
		userID, string(domain.ReviewStatusPending), transactionReviewThreshold,
	).Scan(&count)
	if err != nil {
		return 0, fmt.Errorf("counting transaction review: %w", err)
	}
	return count, nil
}

func (r *pgRepository) SumByCurrency(ctx context.Context, userID string, from, to time.Time) (map[string]decimal.Decimal, error) {
	rows, err := database.From(ctx, r.db).Query(ctx, `
		SELECT original_currency, COALESCE(SUM(
			CASE 
				WHEN transaction_type = 'reversal' THEN -COALESCE(corrected_amount, amount)
				ELSE COALESCE(corrected_amount, amount)
			END
		), 0)
		FROM transactions
		WHERE user_id = $1
		  AND transaction_date >= $2
		  AND transaction_date < $3
		  AND review_status != 'rejected'
		  AND transaction_type IN ('debit', 'reversal')
		GROUP BY original_currency`, userID, from, to)
	if err != nil {
		return nil, fmt.Errorf("summing transactions by currency: %w", err)
	}
	defer rows.Close()

	result := make(map[string]decimal.Decimal)
	for rows.Next() {
		var currency string
		var total decimal.Decimal
		if err := rows.Scan(&currency, &total); err != nil {
			return nil, fmt.Errorf("scanning currency sum: %w", err)
		}
		result[currency] = total
	}
	return result, rows.Err()
}

func (r *pgRepository) SumByCategoryAndCurrency(ctx context.Context, userID string, from, to time.Time) ([]domain.CategoryCurrencySum, error) {
	rows, err := database.From(ctx, r.db).Query(ctx, `
		SELECT COALESCE(corrected_category, category), original_currency, COALESCE(SUM(
			CASE 
				WHEN transaction_type = 'reversal' THEN -COALESCE(corrected_amount, amount)
				ELSE COALESCE(corrected_amount, amount)
			END
		), 0)
		FROM transactions
		WHERE user_id = $1
		  AND transaction_date >= $2
		  AND transaction_date < $3
		  AND review_status != 'rejected'
		  AND transaction_type IN ('debit', 'reversal')
		GROUP BY COALESCE(corrected_category, category), original_currency`, userID, from, to)
	if err != nil {
		return nil, fmt.Errorf("summing transactions by category and currency: %w", err)
	}
	defer rows.Close()

	var results []domain.CategoryCurrencySum
	for rows.Next() {
		var s domain.CategoryCurrencySum
		if err := rows.Scan(&s.Category, &s.Currency, &s.Total); err != nil {
			return nil, fmt.Errorf("scanning category currency sum: %w", err)
		}
		results = append(results, s)
	}
	return results, rows.Err()
}

// BaselineSpendByDay returns spend grouped by day-of-month, summed across the trailing
// `months` complete months before asOf's month (the in-progress current month is excluded so
// partial data doesn't skew the baseline). Day-of-month is computed in asOf's timezone.
func (r *pgRepository) BaselineSpendByDay(ctx context.Context, userID string, months int, asOf time.Time) ([]domain.DayCurrencySum, error) {
	start := monthStart(asOf)
	return r.sumByDayOfMonth(ctx, userID, start.AddDate(0, -months, 0), start, asOf.Location().String())
}

// CurrentMonthSpendByDay returns the current month's spend grouped by day-of-month, in asOf's
// timezone. Only elapsed days carry data.
func (r *pgRepository) CurrentMonthSpendByDay(ctx context.Context, userID string, asOf time.Time) ([]domain.DayCurrencySum, error) {
	start := monthStart(asOf)
	return r.sumByDayOfMonth(ctx, userID, start, start.AddDate(0, 1, 0), asOf.Location().String())
}

// monthStart returns midnight on the first of asOf's month, in asOf's location.
func monthStart(asOf time.Time) time.Time {
	y, m, _ := asOf.Date()
	return time.Date(y, m, 1, 0, 0, 0, 0, asOf.Location())
}

// sumByDayOfMonth backs BaselineSpendByDay and CurrentMonthSpendByDay.
func (r *pgRepository) sumByDayOfMonth(ctx context.Context, userID string, from, to time.Time, tz string) ([]domain.DayCurrencySum, error) {
	rows, err := database.From(ctx, r.db).Query(ctx, `
		SELECT EXTRACT(DAY FROM transaction_date AT TIME ZONE $4::text)::int, original_currency, COALESCE(SUM(
			CASE
				WHEN transaction_type = 'reversal' THEN -COALESCE(corrected_amount, amount)
				ELSE COALESCE(corrected_amount, amount)
			END
		), 0)
		FROM transactions
		WHERE user_id = $1
		  AND transaction_date >= $2
		  AND transaction_date < $3
		  AND review_status != 'rejected'
		  AND transaction_type IN ('debit', 'reversal')
		GROUP BY EXTRACT(DAY FROM transaction_date AT TIME ZONE $4::text), original_currency`, userID, from, to, tz)
	if err != nil {
		return nil, fmt.Errorf("summing transactions by day and currency: %w", err)
	}
	defer rows.Close()

	var results []domain.DayCurrencySum
	for rows.Next() {
		var s domain.DayCurrencySum
		if err := rows.Scan(&s.Day, &s.Currency, &s.Total); err != nil {
			return nil, fmt.Errorf("scanning day currency sum: %w", err)
		}
		results = append(results, s)
	}
	return results, rows.Err()
}

// MonthsWithSpend counts distinct calendar months, in asOf's timezone, with at least one
// debit/reversal transaction in the trailing `months` complete months before asOf's month.
// Used to detect when there isn't enough history yet to trust the baseline.
func (r *pgRepository) MonthsWithSpend(ctx context.Context, userID string, months int, asOf time.Time) (int, error) {
	start := monthStart(asOf)
	tz := asOf.Location().String()
	var count int
	err := database.From(ctx, r.db).QueryRow(ctx, `
		SELECT COUNT(DISTINCT date_trunc('month', transaction_date AT TIME ZONE $4::text))
		FROM transactions
		WHERE user_id = $1
		  AND transaction_date >= $2
		  AND transaction_date < $3
		  AND review_status != 'rejected'
		  AND transaction_type IN ('debit', 'reversal')`,
		userID, start.AddDate(0, -months, 0), start, tz).Scan(&count)
	if err != nil {
		return 0, fmt.Errorf("counting months with spend: %w", err)
	}
	return count, nil
}
