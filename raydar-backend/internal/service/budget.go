package service

import (
	"context"
	"time"

	"github.com/shopspring/decimal"

	"github.com/shobi/raydar-backend/internal/domain"
)

const (
	budgetBaselineMonths = 3
	// ponytail: backtest-tunable knob (#344 acceptance criteria); starting value from the issue.
	budgetAheadThreshold = 1.15
)

// GetBudgetPace computes the Budget tab's pace signal: expected spend at today's
// day-of-month (from the trailing baseline), actual spend so far, and the resulting
// status. Timezone/month-boundary handling mirrors GetDashboardOverview.
func (s *TransactionService) GetBudgetPace(ctx context.Context, userID string) (*domain.BudgetPace, *domain.ProviderError) {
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
	today := now.Day()
	daysInMonth := time.Date(now.Year(), now.Month()+1, 0, 0, 0, 0, 0, loc).Day()
	daysLeft := daysInMonth - today

	monthsWithSpend, err := s.repo.MonthsWithSpend(ctx, userID, budgetBaselineMonths, now)
	if err != nil {
		return nil, domain.NewInternalError("budget", "GetPace", err)
	}
	if monthsWithSpend < 2 {
		return &domain.BudgetPace{
			Status:   domain.BudgetStatusBuildingBaseline,
			DaysLeft: daysLeft,
			Currency: baseCurrency,
		}, nil
	}

	baseline, err := s.repo.BaselineSpendByDay(ctx, userID, budgetBaselineMonths, now)
	if err != nil {
		return nil, domain.NewInternalError("budget", "GetPace", err)
	}
	current, err := s.repo.CurrentMonthSpendByDay(ctx, userID, now)
	if err != nil {
		return nil, domain.NewInternalError("budget", "GetPace", err)
	}

	expectedMTD := s.sumToBaseCurrency(ctx, sumsThroughDay(baseline, today), baseCurrency).
		Div(decimal.NewFromInt(int64(monthsWithSpend)))
	actualMTD := s.sumToBaseCurrency(ctx, sumsThroughDay(current, today), baseCurrency)

	if !expectedMTD.IsPositive() {
		return &domain.BudgetPace{
			Status:      domain.BudgetStatusBuildingBaseline,
			ExpectedMTD: expectedMTD,
			ActualMTD:   actualMTD,
			DaysLeft:    daysLeft,
			Currency:    baseCurrency,
		}, nil
	}

	ratio, _ := actualMTD.Div(expectedMTD).Float64()
	status := domain.BudgetStatusOnTrack
	if ratio >= budgetAheadThreshold {
		status = domain.BudgetStatusAhead
	}

	return &domain.BudgetPace{
		Status:      status,
		PaceRatio:   ratio,
		ExpectedMTD: expectedMTD,
		ActualMTD:   actualMTD,
		DaysLeft:    daysLeft,
		Currency:    baseCurrency,
	}, nil
}

// sumsThroughDay collapses day-of-month rows into a per-currency total, counting
// only days up to and including today (defends against future-dated rows).
func sumsThroughDay(rows []domain.DayCurrencySum, today int) map[string]decimal.Decimal {
	sums := make(map[string]decimal.Decimal)
	for _, row := range rows {
		if row.Day > today {
			continue
		}
		sums[row.Currency] = sums[row.Currency].Add(row.Total)
	}
	return sums
}
