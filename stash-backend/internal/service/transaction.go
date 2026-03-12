package service

import (
	"context"
	"fmt"
	"log/slog"
	"regexp"
	"strings"

	"github.com/shobi/stash-backend/internal/domain"
	"github.com/shobi/stash-backend/internal/repository/merchant"
	"github.com/shobi/stash-backend/internal/repository/transaction"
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
	merchantRepo    merchant.Repository
	exchangeRateSvc *ExchangeRateService
	userSettingsSvc *UserSettingsService
	logger          *slog.Logger
}

func NewTransactionService(repo transaction.Repository, merchantRepo merchant.Repository, erSvc *ExchangeRateService, usSvc *UserSettingsService, logger *slog.Logger) *TransactionService {
	return &TransactionService{repo: repo, merchantRepo: merchantRepo, exchangeRateSvc: erSvc, userSettingsSvc: usSvc, logger: logger}
}

func (s *TransactionService) applyConversion(ctx context.Context, userID string, txns []domain.Transaction) {
	if s.exchangeRateSvc == nil || s.userSettingsSvc == nil {
		return
	}

	settings, provErr := s.userSettingsSvc.Get(ctx, userID)
	if provErr != nil {
		s.logger.Warn("failed to fetch user settings for conversion", "user_id", userID, "error", provErr.Message)
		return
	}
	if settings.BaseCurrency == "" {
		return
	}

	items := make([]ConvertBatchItem, len(txns))
	for i := range txns {
		items[i] = ConvertBatchItem{Amount: txns[i].Amount, Currency: txns[i].OriginalCurrency}
	}

	results := s.exchangeRateSvc.ConvertBatch(ctx, items, settings.BaseCurrency)
	for i, r := range results {
		if r != nil {
			txns[i].ConvertedAmount = &r.ConvertedAmount
			txns[i].ConvertedCurrency = &settings.BaseCurrency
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
	s.applyConversion(ctx, userID, batch)
	*txn = batch[0]

	return txn, nil
}

func (s *TransactionService) List(ctx context.Context, userID, cursor string, limit int, filters domain.TransactionFilters) ([]domain.Transaction, bool, *domain.ProviderError) {
	items, err := s.repo.List(ctx, userID, cursor, limit, filters)
	if err != nil {
		return nil, false, domain.NewInternalError("transaction", "List", err)
	}

	hasMore := len(items) > limit
	if hasMore {
		items = items[:limit]
	}

	s.applyConversion(ctx, userID, items)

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

	if params.Action == domain.ReviewActionCorrect && params.CorrectedCategory == nil && params.CorrectedAmount == nil {
		return nil, domain.NewValidationError("transaction", "Review",
			"correct action requires at least one of corrected_category or corrected_amount", nil)
	}

	updated, err := s.repo.UpdateReview(ctx, id, string(params.Action.ReviewStatus()), params.CorrectedCategory, params.CorrectedAmount)
	if err != nil {
		return nil, domain.NewInternalError("transaction", "Review", err)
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

func (s *TransactionService) ListReviewQueue(ctx context.Context, userID, cursor string, limit int) ([]domain.Transaction, bool, *domain.ProviderError) {
	items, err := s.repo.ListReviewQueue(ctx, userID, cursor, limit)
	if err != nil {
		return nil, false, domain.NewInternalError("transaction", "ListReviewQueue", err)
	}

	hasMore := len(items) > limit
	if hasMore {
		items = items[:limit]
	}

	s.applyConversion(ctx, userID, items)

	return items, hasMore, nil
}
