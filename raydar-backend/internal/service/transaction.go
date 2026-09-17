package service

import (
	"context"
	"fmt"
	"log/slog"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/shopspring/decimal"

	"github.com/shobi/raydar-backend/internal/core/access"
	"github.com/shobi/raydar-backend/internal/core/database"
	"github.com/shobi/raydar-backend/internal/domain"
	"github.com/shobi/raydar-backend/internal/middleware/rls"
	"github.com/shobi/raydar-backend/internal/money"
	"github.com/shobi/raydar-backend/internal/repository/currency"
	"github.com/shobi/raydar-backend/internal/repository/merchant"
	"github.com/shobi/raydar-backend/internal/repository/transaction"
	"golang.org/x/sync/singleflight"
)

var spaceCollapser = regexp.MustCompile(`\s+`)

func normalizeMerchantName(name string) string {
	name = strings.ToLower(strings.TrimSpace(name))
	name = spaceCollapser.ReplaceAllString(name, " ")
	name = strings.Trim(name, "-_/\\@#*.,;:!?()[]{}\"'")
	return name
}

type TransactionService struct {
	repo            transaction.Repository
	accessGate      *access.AccessGate
	merchantRepo    merchant.Repository
	currencyRepo    currency.Repository
	exchangeRateSvc *ExchangeRateService
	userSettingsSvc *UserSettingsService
	notificationSvc *NotificationService
	spendingTracker SpendingTracker
	// pool lets background goroutines reopen a user-scoped RLS tx after the
	// request's tx commits. Nil in tests — runAsUserIfPool then just calls fn.
	pool          *pgxpool.Pool
	logger        *slog.Logger
	seedSF        singleflight.Group
	currencyCache sync.Map // code → currencyMeta
}

func NewTransactionService(repo transaction.Repository, merchantRepo merchant.Repository, curRepo currency.Repository, erSvc *ExchangeRateService, usSvc *UserSettingsService, notificationSvc *NotificationService, spendingTracker SpendingTracker, pool *pgxpool.Pool, logger *slog.Logger) *TransactionService {
	return &TransactionService{
		repo:            repo,
		merchantRepo:    merchantRepo,
		currencyRepo:    curRepo,
		exchangeRateSvc: erSvc,
		userSettingsSvc: usSvc,
		notificationSvc: notificationSvc,
		spendingTracker: spendingTracker,
		pool:            pool,
		logger:          logger,
	}
}

func (s *TransactionService) WithAccessGate(gate *access.AccessGate) {
	s.accessGate = gate
}

// runAsUserIfPool reopens a user-scoped RLS tx when pool is configured and
// ctx doesn't already carry one. Mirrors the worker's helper — used by
// background goroutines whose parent tx has already committed.
func (s *TransactionService) runAsUserIfPool(ctx context.Context, userID string, fn func(context.Context) error) error {
	return rls.RunAsUserIfPool(ctx, s.pool, userID, fn)
}

// currencyMeta holds display metadata for a currency code.
type currencyMeta struct {
	Symbol        string
	DecimalPlaces int
}

// lookupCurrencyMeta resolves the display symbol and decimal places for a currency code.
// Results are cached in memory since supported currencies don't change at runtime.
// Falls back to the code itself as the symbol and 2 decimal places.
func (s *TransactionService) lookupCurrencyMeta(ctx context.Context, code string) currencyMeta {
	if cached, ok := s.currencyCache.Load(code); ok {
		return cached.(currencyMeta)
	}

	m := currencyMeta{Symbol: code, DecimalPlaces: 2}
	if s.currencyRepo != nil {
		cur, err := s.currencyRepo.FindByCode(ctx, code)
		if err != nil {
			s.logger.WarnContext(ctx, "failed to look up currency", "currency", code, "error", err)
			return m
		}
		if cur != nil {
			m.Symbol = cur.Symbol
			m.DecimalPlaces = cur.DecimalPlaces
		}
	}

	s.currencyCache.Store(code, m)
	return m
}

// applyConversion fills in base-currency conversion; pass settings if already fetched.
func (s *TransactionService) applyConversion(ctx context.Context, userID string, txns []domain.Transaction, settings *domain.UserSettings) {
	for i := range txns {
		meta := s.lookupCurrencyMeta(ctx, txns[i].OriginalCurrency)
		txns[i].CurrencySymbol = meta.Symbol
		txns[i].DecimalPlaces = meta.DecimalPlaces
	}

	if s.exchangeRateSvc == nil || s.userSettingsSvc == nil {
		return
	}

	if settings == nil {
		fetched, provErr := s.userSettingsSvc.Get(ctx, userID)
		if provErr != nil {
			s.logger.WarnContext(ctx, "failed to fetch user settings for conversion", "user_id", userID, "error", provErr.Message)
			return
		}
		settings = fetched
	}
	if settings.BaseCurrency == "" {
		return
	}

	baseMeta := s.lookupCurrencyMeta(ctx, settings.BaseCurrency)

	items := make([]ConvertBatchItem, len(txns))
	for i := range txns {
		items[i] = ConvertBatchItem{Amount: txns[i].Amount, Currency: txns[i].OriginalCurrency}
	}

	results := s.exchangeRateSvc.ConvertBatch(ctx, items, settings.BaseCurrency, int32(baseMeta.DecimalPlaces))
	for i, r := range results {
		if r != nil {
			txns[i].ConvertedAmount = decimal.NullDecimal{Decimal: r.ConvertedAmount, Valid: true}
			txns[i].ConvertedCurrency = &settings.BaseCurrency
			txns[i].ConvertedSymbol = baseMeta.Symbol
			txns[i].ConvertedDecimalPlaces = baseMeta.DecimalPlaces
			txns[i].ExchangeRate = &r.Rate
		}
	}
}

func (s *TransactionService) Get(ctx context.Context, userID, id string) (*domain.Transaction, *domain.ProviderError) {
	txn, err := s.repo.FindByID(ctx, id)
	if err != nil {
		return nil, domain.NewInternalError("transaction", "Get", err)
	}
	if txn == nil || txn.UserID != userID {
		return nil, domain.NewNotFoundError("transaction", "Get",
			fmt.Errorf("transaction %s not found", id))
	}

	batch := []domain.Transaction{*txn}
	s.applyConversion(ctx, userID, batch, nil)
	*txn = batch[0]

	return txn, nil
}

// CreateManual records a hand-entered transaction (iOS Shortcut, in-app
// quick-add). A repost with the same ClientEntryID returns the existing row.
func (s *TransactionService) CreateManual(ctx context.Context, params domain.CreateManualTransactionParams) (*domain.Transaction, *domain.ProviderError) {
	if !params.Amount.IsPositive() {
		return nil, domain.NewValidationError("transaction", "CreateManual", "amount must be positive", nil)
	}
	// Absent currency means the user's base currency; clients never guess one.
	if params.Currency == "" {
		settings, provErr := s.userSettingsSvc.Get(ctx, params.UserID)
		if provErr != nil {
			return nil, provErr
		}
		params.Currency = settings.BaseCurrency
	}
	if s.currencyRepo != nil {
		cur, err := s.currencyRepo.FindByCode(ctx, params.Currency)
		if err != nil {
			return nil, domain.NewInternalError("transaction", "CreateManual", err)
		}
		if cur == nil {
			return nil, domain.NewValidationError("transaction", "CreateManual", "unsupported currency", nil)
		}
	}

	txn, inserted, err := s.repo.CreateManual(ctx, params)
	if err != nil {
		return nil, domain.NewInternalError("transaction", "CreateManual", err)
	}

	// The spending tracker is a cumulative counter, so it must only ever see a
	// row once. A repost of the same client_entry_id already counted.
	if inserted {
		bgCtx := database.WithoutTx(context.WithoutCancel(ctx))
		snapshot := *txn // applyConversion mutates *txn.
		go func() {
			if err := s.runAsUserIfPool(bgCtx, params.UserID, func(c context.Context) error {
				s.CheckMonthlySpending(c, params.UserID, &snapshot, false)
				return nil
			}); err != nil {
				s.logger.ErrorContext(bgCtx, "monthly spending check failed to open tx",
					"transaction_id", snapshot.ID, "error", err)
			}
		}()
	}

	batch := []domain.Transaction{*txn}
	s.applyConversion(ctx, params.UserID, batch, nil)
	*txn = batch[0]

	return txn, nil
}

func (s *TransactionService) List(ctx context.Context, userID, cursor string, limit int, filters domain.TransactionFilters) ([]domain.Transaction, bool, *domain.ProviderError) {
	var settings *domain.UserSettings
	var conv transaction.ConversionRates
	if (filters.MinAmount.Valid || filters.MaxAmount.Valid) && s.userSettingsSvc != nil && s.exchangeRateSvc != nil {
		fetched, provErr := s.userSettingsSvc.Get(ctx, userID)
		if provErr != nil {
			s.logger.WarnContext(ctx, "failed to fetch user settings for amount filter", "user_id", userID, "error", provErr.Message)
		} else {
			settings = fetched
			codes, err := s.repo.DistinctCurrencies(ctx, userID)
			if err != nil {
				s.logger.WarnContext(ctx, "failed to list currencies for amount filter", "user_id", userID, "error", err)
			} else {
				conv = transaction.ConversionRates{
					Rates:         s.exchangeRateSvc.RatesTo(ctx, settings.BaseCurrency, codes),
					DecimalPlaces: int32(s.lookupCurrencyMeta(ctx, settings.BaseCurrency).DecimalPlaces),
				}
			}
		}
	}

	items, err := s.repo.List(ctx, userID, cursor, limit, filters, conv)
	if err != nil {
		return nil, false, domain.NewInternalError("transaction", "List", err)
	}

	hasMore := len(items) > limit
	if hasMore {
		items = items[:limit]
	}

	s.applyConversion(ctx, userID, items, settings)

	return items, hasMore, nil
}

func (s *TransactionService) Review(ctx context.Context, userID, id string, params domain.ReviewTransactionParams) (*domain.Transaction, *domain.ProviderError) {
	txn, err := s.repo.FindByID(ctx, id)
	if err != nil {
		return nil, domain.NewInternalError("transaction", "Review", err)
	}
	if txn == nil || txn.UserID != userID {
		return nil, domain.NewNotFoundError("transaction", "Review",
			fmt.Errorf("transaction %s not found", id))
	}

	if params.Action == domain.ReviewActionCorrect && params.CorrectedCategory == nil && !params.CorrectedAmount.Valid && params.CorrectedMerchant == nil {
		return nil, domain.NewValidationError("transaction", "Review",
			"correct action requires at least one of corrected_category, corrected_amount, or corrected_merchant", nil)
	}

	updated, err := s.repo.UpdateReview(ctx, id, string(params.Action.ReviewStatus()), params.CorrectedCategory, params.CorrectedAmount, params.CorrectedMerchant)
	if err != nil {
		return nil, domain.NewInternalError("transaction", "Review", err)
	}

	batch := []domain.Transaction{*updated}
	s.applyConversion(ctx, userID, batch, nil)
	*updated = batch[0]

	// Re-check spending alerts after amount correction. The request's RLS tx
	// commits when the handler returns, so the goroutine must detach and
	// reopen its own user-scoped tx — otherwise the spending lookups race the
	// commit and fail against FORCE-RLS tables.
	if params.CorrectedAmount.Valid && s.notificationSvc != nil {
		bgCtx := database.WithoutTx(context.WithoutCancel(ctx))
		go func() {
			_ = s.runAsUserIfPool(bgCtx, userID, func(c context.Context) error {
				s.CheckMonthlySpending(c, userID, nil, true)
				return nil
			})
		}()
	}

	// Best-effort merchant category lookup upsert on correction with category
	if params.Action == domain.ReviewActionCorrect && params.CorrectedCategory != nil && s.merchantRepo != nil {
		merchantName := ""
		if params.CorrectedMerchant != nil {
			merchantName = *params.CorrectedMerchant
		} else if txn.MerchantName != nil {
			merchantName = *txn.MerchantName
		}
		normalized := normalizeMerchantName(merchantName)
		if normalized != "" {
			if _, upsertErr := s.merchantRepo.Upsert(ctx, normalized, *params.CorrectedCategory, nil, "user_correction"); upsertErr != nil {
				s.logger.Warn("failed to upsert merchant category lookup",
					"merchant", normalized,
					"category", *params.CorrectedCategory,
					"error", upsertErr,
				)
			}
		}
	}

	return updated, nil
}

func (s *TransactionService) ListTransactionReview(ctx context.Context, userID, cursor string, limit int) ([]domain.Transaction, bool, int, *domain.ProviderError) {
	type listResult struct {
		items []domain.Transaction
		err   error
	}
	type countResult struct {
		count int
		err   error
	}

	listCh := make(chan listResult, 1)
	countCh := make(chan countResult, 1)

	go func() {
		items, err := s.repo.ListTransactionReview(ctx, userID, cursor, limit)
		listCh <- listResult{items, err}
	}()

	go func() {
		count, err := s.repo.CountTransactionReview(ctx, userID)
		countCh <- countResult{count, err}
	}()

	lr := <-listCh
	if lr.err != nil {
		return nil, false, 0, domain.NewInternalError("transaction", "ListTransactionReview", lr.err)
	}

	cr := <-countCh
	if cr.err != nil {
		return nil, false, 0, domain.NewInternalError("transaction", "CountTransactionReview", cr.err)
	}

	hasMore := len(lr.items) > limit
	if hasMore {
		lr.items = lr.items[:limit]
	}

	s.applyConversion(ctx, userID, lr.items, nil)

	return lr.items, hasMore, cr.count, nil
}

// largeTransactionMaxAge bounds how old a transaction can be and still
// trigger a large-txn alert. Live sync and the fallback sweep can surface a
// delayed email days after the fact; without this guard, that stale message
// reads as "a transaction was just recorded" about spending the user already
// knows about, which breaks the "this just happened" contract the alert makes.
const largeTransactionMaxAge = 72 * time.Hour

// CheckLargeTransaction sends a push notification if the transaction amount
// exceeds the user's configured threshold. Best-effort: errors are logged, never returned.
// Debit-only: a large credit (salary, refund, transfer in) isn't spending,
// so it doesn't belong in a spend alert.
func (s *TransactionService) CheckLargeTransaction(ctx context.Context, userID string, txn *domain.Transaction) {
	if s.notificationSvc == nil {
		return
	}
	log := s.logger.With("user_id", userID, "txn_id", txn.ID)

	if txn.TransactionType != domain.TxTypeDebit {
		return
	}

	if time.Since(txn.TransactionDate) > largeTransactionMaxAge {
		return
	}

	if s.accessGate != nil && !s.accessGate.CanAccess(ctx, userID, access.PlusBudgetAlerts) {
		return
	}

	settings, provErr := s.userSettingsSvc.Get(ctx, userID)
	if provErr != nil {
		log.WarnContext(ctx, "failed to get user settings for large txn check", "error", provErr)
		return
	}

	prefs := settings.NotificationPreferences
	if prefs.Thresholds.LargeTransactionThreshold <= 0 {
		return
	}

	convertedAmount := s.convertToBase(ctx, txn.Amount, txn.OriginalCurrency, settings.BaseCurrency)
	if convertedAmount == nil {
		return
	}

	if convertedAmount.LessThan(decimal.NewFromFloat(prefs.Thresholds.LargeTransactionThreshold)) {
		return
	}

	body := fmt.Sprintf("A transaction of %s was recorded", money.FormatDisplay(*convertedAmount, settings.BaseCurrency))
	if txn.MerchantName != nil && *txn.MerchantName != "" {
		body += " at " + *txn.MerchantName
	}
	// Channel selection + dedup happen in Dispatch; this is best-effort.
	if err := s.notificationSvc.Dispatch(ctx, domain.DispatchParams{
		UserID:   userID,
		Category: domain.CategoryLargeTransaction,
		Title:    "Large Transaction Alert",
		Body:     body,
		Data: map[string]string{
			"type":           "large_transaction",
			"transaction_id": txn.ID,
			"amount":         convertedAmount.StringFixed(2),
			"route":          "/transactions",
		},
		DedupKey: fmt.Sprintf("raydar:txn_alert:%s:%s", userID, txn.ID),
	}); err != nil {
		s.logger.WarnContext(ctx, "large transaction notification dispatch failed", "user_id", userID, "txn_id", txn.ID, "error", err)
	}
}

// CheckMonthlySpending sends a push notification if the user's monthly spending
// approaches (80%) or exceeds their configured limit. Best-effort.
func (s *TransactionService) CheckMonthlySpending(ctx context.Context, userID string, txn *domain.Transaction, forceColdStart bool) {
	if s.notificationSvc == nil || s.spendingTracker == nil {
		return
	}
	log := s.logger.With("user_id", userID)
	if txn != nil {
		log = log.With("txn_id", txn.ID)
	}

	if s.accessGate != nil && !s.accessGate.CanAccess(ctx, userID, access.PlusBudgetAlerts) {
		return
	}

	settings, provErr := s.userSettingsSvc.Get(ctx, userID)
	if provErr != nil {
		log.WarnContext(ctx, "failed to get user settings for monthly spending check", "error", provErr)
		return
	}

	prefs := settings.NotificationPreferences
	if prefs.Thresholds.MonthlySpendingLimit <= 0 {
		return
	}

	var convertedAmount *decimal.Decimal
	if !forceColdStart {
		// Mirrors SumByCurrency's SQL CASE (debit +amount, reversal -amount,
		// credit excluded): a credit is money in, not spending, so it neither
		// moves the monthly total nor can trigger a spend alert.
		if txn.TransactionType != domain.TxTypeDebit && txn.TransactionType != domain.TxTypeReversal {
			return
		}
		convertedAmount = s.convertToBase(ctx, txn.Amount, txn.OriginalCurrency, settings.BaseCurrency)
		if convertedAmount == nil {
			return
		}
	}

	loc, err := time.LoadLocation(settings.Timezone)
	if err != nil {
		loc = time.UTC
	}
	now := time.Now().In(loc)
	month := now.Format("2006-01")
	monthStart := time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, loc)
	monthEnd := monthStart.AddDate(0, 1, 0)
	ttlToEndOfMonth := time.Until(monthEnd.Add(24 * time.Hour))

	baseCurrency := settings.BaseCurrency
	dp := int32(s.lookupCurrencyMeta(ctx, baseCurrency).DecimalPlaces)

	if forceColdStart {
		if delErr := s.spendingTracker.Delete(ctx, userID, baseCurrency, month); delErr != nil {
			log.WarnContext(ctx, "failed to delete spending cache for recheck", "error", delErr)
		}
	}

	cachedTotal, found, getErr := s.spendingTracker.Get(ctx, userID, baseCurrency, month, dp)
	if getErr != nil {
		log.WarnContext(ctx, "failed to get spending total", "error", getErr)
		return
	}

	var newTotal decimal.Decimal

	if !found {
		sfKey := fmt.Sprintf("seed_spend:%s:%s:%s", userID, baseCurrency, month)
		result, sfErr, _ := s.seedSF.Do(sfKey, func() (interface{}, error) {
			if cachedTotal, ok, err := s.spendingTracker.Get(ctx, userID, baseCurrency, month, dp); err == nil && ok {
				return cachedTotal, nil
			}

			sums, sumErr := s.repo.SumByCurrency(ctx, userID, monthStart, monthEnd)
			if sumErr != nil {
				return nil, sumErr
			}

			seedTotal := decimal.Zero
			if len(sums) > 0 {
				items := make([]ConvertBatchItem, 0, len(sums))
				for currency, amount := range sums {
					items = append(items, ConvertBatchItem{Amount: amount, Currency: currency})
				}
				if s.exchangeRateSvc == nil {
					return nil, fmt.Errorf("exchange rate service unavailable")
				}
				results := s.exchangeRateSvc.ConvertBatch(ctx, items, baseCurrency, dp)
				for _, r := range results {
					if r != nil {
						seedTotal = seedTotal.Add(r.ConvertedAmount)
					}
				}
			}

			if setErr := s.spendingTracker.Set(ctx, userID, baseCurrency, month, seedTotal, dp, ttlToEndOfMonth); setErr != nil {
				log.WarnContext(ctx, "failed to cache seeded spending total", "error", setErr)
			}
			return seedTotal, nil
		})
		if sfErr != nil {
			log.WarnContext(ctx, "failed to seed monthly spending", "error", sfErr)
			return
		}
		newTotal = result.(decimal.Decimal)
	} else if forceColdStart {
		// Concurrent process re-seeded after our Delete — use fresh total directly.
		newTotal = cachedTotal
	} else {
		delta := *convertedAmount
		if txn.TransactionType == domain.TxTypeReversal {
			delta = delta.Neg()
		}
		var addErr error
		newTotal, addErr = s.spendingTracker.Add(ctx, userID, baseCurrency, month, delta, dp)
		if addErr != nil {
			log.WarnContext(ctx, "failed to add to spending total", "error", addErr)
			return
		}
	}

	limit := decimal.NewFromFloat(prefs.Thresholds.MonthlySpendingLimit)
	var level string
	switch {
	case newTotal.GreaterThanOrEqual(limit):
		level = "exceeded"
	case newTotal.GreaterThanOrEqual(limit.Mul(decimal.NewFromFloat(0.80))):
		level = "approaching"
	default:
		return
	}

	// ponytail: reframed to pace language (#346). Trigger stays the
	// monthlySpendingLimit threshold; only copy + deep-link change.
	body := "You're spending a bit faster than usual this month."
	if level == "exceeded" {
		body = "You're spending faster than usual this month."
	}
	if err := s.notificationSvc.Dispatch(ctx, domain.DispatchParams{
		UserID:   userID,
		Category: domain.CategoryMonthlySpending,
		Title:    "Spending pace",
		Body:     body,
		Data: map[string]string{
			"type":  "monthly_spending",
			"level": level,
			"route": "/budget",
		},
		DedupKey: fmt.Sprintf("raydar:monthly_alert:%s:%s:%s", userID, month, level),
	}); err != nil {
		s.logger.WarnContext(ctx, "monthly spending notification dispatch failed", "user_id", userID, "error", err)
	}
}

// WeeklySpendingSummary sums a user's spending, converted to their base currency, over [from, to).
// complete is false if conversion couldn't cover every currency in the sum.
func (s *TransactionService) WeeklySpendingSummary(ctx context.Context, userID string, from, to time.Time) (total decimal.Decimal, baseCurrency string, complete bool, err error) {
	err = s.runAsUserIfPool(ctx, userID, func(ctx context.Context) error {
		sums, sumErr := s.repo.SumByCurrency(ctx, userID, from, to)
		if sumErr != nil {
			return sumErr
		}
		settings, provErr := s.userSettingsSvc.Get(ctx, userID)
		if provErr != nil {
			return fmt.Errorf("%s", provErr.Message)
		}
		baseCurrency = settings.BaseCurrency
		total, complete = s.sumToBaseCurrency(ctx, sums, baseCurrency)
		return nil
	})
	return total, baseCurrency, complete, err
}

// dispatchNewTransactions is the shared "N transactions imported" push used by NotifyScanComplete and NotifyNewTransactions.
func (s *TransactionService) dispatchNewTransactions(ctx context.Context, userID, category, title, eventType, dedupKey string, count int, deliverAt *time.Time) {
	body := "No new transactions found."
	if count > 0 {
		noun := "transaction"
		if count != 1 {
			noun = "transactions"
		}
		body = fmt.Sprintf("Imported %d %s", count, noun)
	}
	if err := s.notificationSvc.Dispatch(ctx, domain.DispatchParams{
		UserID:   userID,
		Category: category,
		Title:    title,
		Body:     body,
		Data: map[string]string{
			"type":  eventType,
			"count": strconv.Itoa(count),
			"route": "/dashboard",
		},
		DedupKey:  dedupKey,
		DeliverAt: deliverAt,
	}); err != nil {
		s.logger.WarnContext(ctx, "new transactions notification dispatch failed", "user_id", userID, "category", category, "error", err)
	}
}

// NotifyScanComplete sends the single post-scan notification that replaces
// the per-transaction alerts suppressed during a backfill scan (onboarding /
// adding a new datasource): a light summary, not an alarm, since everything
// it describes already happened. jobID makes the DedupKey stable per scan so
// an asynq retry can't double-send.
func (s *TransactionService) NotifyScanComplete(ctx context.Context, userID, jobID string, count int) {
	if s.notificationSvc == nil {
		return
	}
	s.dispatchNewTransactions(ctx, userID, domain.CategoryUpdates, "Scan complete", "scan_complete",
		fmt.Sprintf("raydar:scan_complete:%s", jobID), count, nil)
}

// newTransactionsCapWindow caps the background "new transactions" alert to at most one per user per window.
const newTransactionsCapWindow = 24 * time.Hour

// ponytail: fixed quiet-hours window + UTC fallback, not per-user configurable yet.
const (
	newTransactionsQuietStartHour = 22 // 10pm
	newTransactionsQuietEndHour   = 7  // 7am
)

// inQuietHours reports whether hour falls in the quiet window, which wraps
// past midnight (22:00 -> 07:00).
func inQuietHours(hour int) bool {
	return hour >= newTransactionsQuietStartHour || hour < newTransactionsQuietEndHour
}

// newTransactionsQuietHoursDeliverAt returns the UTC delivery time if now (in loc) falls in quiet hours, else nil.
func newTransactionsQuietHoursDeliverAt(now time.Time, loc *time.Location) *time.Time {
	local := now.In(loc)
	hour := local.Hour()
	if !inQuietHours(hour) {
		return nil
	}
	next := time.Date(local.Year(), local.Month(), local.Day(), newTransactionsQuietEndHour, 0, 0, 0, loc)
	if hour >= newTransactionsQuietStartHour {
		next = next.AddDate(0, 0, 1)
	}
	at := next.UTC()
	return &at
}

// NotifyNewTransactions is the capped, quiet-hours-aware alert for the background ingestion path.
func (s *TransactionService) NotifyNewTransactions(ctx context.Context, userID string, count int) {
	if s.notificationSvc == nil || count == 0 {
		return
	}
	log := s.logger.With("user_id", userID)

	lastSent, err := s.notificationSvc.LastNotifiedAt(ctx, userID, domain.CategoryNewTransactions)
	if err != nil {
		log.WarnContext(ctx, "failed to check new-transactions cap, skipping alert", "error", err)
		return
	}
	now := time.Now()
	if lastSent != nil && now.Sub(*lastSent) < newTransactionsCapWindow {
		return
	}

	settings, provErr := s.userSettingsSvc.Get(ctx, userID)
	if provErr != nil {
		log.WarnContext(ctx, "failed to get user settings for new-transactions alert", "error", provErr)
		return
	}
	loc, locErr := time.LoadLocation(settings.Timezone)
	if locErr != nil {
		loc = time.UTC
	}
	deliverAt := newTransactionsQuietHoursDeliverAt(now, loc)

	dedupKey := fmt.Sprintf("raydar:new_transactions:%s:%s", userID, now.UTC().Format("2006-01-02"))
	s.dispatchNewTransactions(ctx, userID, domain.CategoryNewTransactions, "New transactions", "new_transactions_detected",
		dedupKey, count, deliverAt)
}

// InvalidateCurrentMonthSpend clears the cached current-month spending total
// so the next live transaction reseeds it from SQL (via SumByCurrency, which
// will now include any current-month transactions the scan just imported).
// Deliberately doesn't reuse CheckMonthlySpending(forceColdStart=true): that
// reseeds AND evaluates the threshold, which would fire a spend alert about
// spending the user already knows about.
func (s *TransactionService) InvalidateCurrentMonthSpend(ctx context.Context, userID string) {
	if s.spendingTracker == nil {
		return
	}
	settings, provErr := s.userSettingsSvc.Get(ctx, userID)
	if provErr != nil {
		s.logger.WarnContext(ctx, "failed to get user settings for spend cache invalidation", "user_id", userID, "error", provErr)
		return
	}
	loc, locErr := time.LoadLocation(settings.Timezone)
	if locErr != nil {
		loc = time.UTC
	}
	month := time.Now().In(loc).Format("2006-01")
	if err := s.spendingTracker.Delete(ctx, userID, settings.BaseCurrency, month); err != nil {
		s.logger.WarnContext(ctx, "failed to invalidate spending cache", "user_id", userID, "error", err)
	}
}

// convertToBase converts an amount to the user's base currency.
// Returns nil if conversion is unavailable.
func (s *TransactionService) convertToBase(ctx context.Context, amount decimal.Decimal, from, to string) *decimal.Decimal {
	targetDP := int32(s.lookupCurrencyMeta(ctx, to).DecimalPlaces)
	if from == to {
		rounded := amount.Round(targetDP)
		return &rounded
	}
	if s.exchangeRateSvc == nil {
		return nil
	}
	result := s.exchangeRateSvc.Convert(ctx, amount, from, to, targetDP)
	if result == nil {
		return nil
	}
	return &result.ConvertedAmount
}

const dashboardRecentLimit = 10

// GetDashboardOverview returns the aggregate dashboard data: current/previous
// month spending, category breakdown with percentages, and recent transactions.
func (s *TransactionService) GetDashboardOverview(ctx context.Context, userID string) (*domain.DashboardOverview, *domain.ProviderError) {
	settings, provErr := s.userSettingsSvc.Get(ctx, userID)
	if provErr != nil {
		return nil, provErr
	}
	baseCurrency := settings.BaseCurrency

	loc, err := time.LoadLocation(settings.Timezone)
	if err != nil {
		loc = time.UTC
	}
	now := time.Now().In(loc)
	curStart := time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, loc)
	curEnd := curStart.AddDate(0, 1, 0)
	prevStart := curStart.AddDate(0, -1, 0)

	// Run independent queries concurrently.
	type prevResult struct {
		sums map[string]decimal.Decimal
		err  error
	}
	type catResult struct {
		sums []domain.CategoryCurrencySum
		err  error
	}
	type txnResult struct {
		txns    []domain.Transaction
		hasMore bool
		provErr *domain.ProviderError
	}

	type reviewCountResult struct {
		count int
		err   error
	}

	prevCh := make(chan prevResult, 1)
	catCh := make(chan catResult, 1)
	txnCh := make(chan txnResult, 1)
	reviewCh := make(chan reviewCountResult, 1)

	go func() {
		sums, err := s.repo.SumByCurrency(ctx, userID, prevStart, curStart)
		prevCh <- prevResult{sums, err}
	}()

	go func() {
		sums, err := s.repo.SumByCategoryAndCurrency(ctx, userID, curStart, curEnd)
		catCh <- catResult{sums, err}
	}()

	go func() {
		txns, hasMore, provErr := s.List(ctx, userID, "", dashboardRecentLimit, domain.TransactionFilters{})
		txnCh <- txnResult{txns, hasMore, provErr}
	}()

	go func() {
		count, err := s.repo.CountTransactionReview(ctx, userID)
		reviewCh <- reviewCountResult{count, err}
	}()

	prev := <-prevCh
	if prev.err != nil {
		return nil, domain.NewInternalError("dashboard", "GetOverview", prev.err)
	}

	cat := <-catCh
	if cat.err != nil {
		return nil, domain.NewInternalError("dashboard", "GetOverview", cat.err)
	}

	txn := <-txnCh
	if txn.provErr != nil {
		return nil, txn.provErr
	}

	review := <-reviewCh
	if review.err != nil {
		return nil, domain.NewInternalError("dashboard", "GetOverview", review.err)
	}

	meta := s.lookupCurrencyMeta(ctx, baseCurrency)
	currencySymbol := meta.Symbol
	decimalPlaces := meta.DecimalPlaces

	// Convert previous month totals to base currency (best-effort: incomplete
	// conversion is acceptable — the dashboard shows approximate totals).
	prevTotal, _ := s.sumToBaseCurrency(ctx, prev.sums, baseCurrency)

	// Convert category breakdown to base currency and compute current month total
	// (no separate SumByCurrency call for current month — the category breakdown
	// already contains all the data to derive it).
	categoryTotals := make(map[string]decimal.Decimal)
	for _, cs := range cat.sums {
		converted := s.convertToBase(ctx, cs.Total, cs.Currency, baseCurrency)
		if converted != nil {
			categoryTotals[cs.Category] = categoryTotals[cs.Category].Add(*converted)
		}
	}

	curTotal := decimal.Zero
	for _, amount := range categoryTotals {
		curTotal = curTotal.Add(amount)
	}

	// Compute month-over-month change
	var changePercent float64
	if prevTotal.IsPositive() {
		changePercent, _ = curTotal.Sub(prevTotal).Div(prevTotal).Mul(decimal.NewFromInt(100)).Float64()
	}

	// Build category breakdown with percentages
	breakdown := make([]domain.CategoryBreakdown, 0, len(categoryTotals))
	for cat, amount := range categoryTotals {
		var pct float64
		if curTotal.IsPositive() {
			pct, _ = amount.Div(curTotal).Mul(decimal.NewFromInt(100)).Float64()
		}
		breakdown = append(breakdown, domain.CategoryBreakdown{
			Category:       cat,
			Amount:         amount,
			Percentage:     pct,
			Currency:       baseCurrency,
			CurrencySymbol: currencySymbol,
			DecimalPlaces:  decimalPlaces,
		})
	}

	return &domain.DashboardOverview{
		CurrentMonthSpending:        domain.MonthSpending{Total: curTotal, Currency: baseCurrency, CurrencySymbol: currencySymbol, DecimalPlaces: decimalPlaces},
		PreviousMonthSpending:       domain.MonthSpending{Total: prevTotal, Currency: baseCurrency, CurrencySymbol: currencySymbol, DecimalPlaces: decimalPlaces},
		MonthOverMonthChangePercent: changePercent,
		CategoryBreakdown:           breakdown,
		RecentTransactions:          txn.txns,
		PendingReviewCount:          review.count,
	}, nil
}

// sumToBaseCurrency converts a currency → total map to one base-currency total.
// complete is false if a rate was missing (nil exchangeRateSvc, or any currency unconverted).
func (s *TransactionService) sumToBaseCurrency(ctx context.Context, sums map[string]decimal.Decimal, baseCurrency string) (decimal.Decimal, bool) {
	if len(sums) == 0 {
		return decimal.Zero, true
	}
	items := make([]ConvertBatchItem, 0, len(sums))
	for currency, amount := range sums {
		items = append(items, ConvertBatchItem{Amount: amount, Currency: currency})
	}
	if s.exchangeRateSvc == nil {
		total := decimal.Zero
		for _, amount := range sums {
			total = total.Add(amount)
		}
		return total, false
	}
	targetDP := int32(s.lookupCurrencyMeta(ctx, baseCurrency).DecimalPlaces)
	results := s.exchangeRateSvc.ConvertBatch(ctx, items, baseCurrency, targetDP)
	total := decimal.Zero
	complete := true
	for _, r := range results {
		if r != nil {
			total = total.Add(r.ConvertedAmount)
		} else {
			complete = false
		}
	}
	return total, complete
}
