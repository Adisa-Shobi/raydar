package service

import (
	"context"
	"time"

	"github.com/shopspring/decimal"

	"github.com/shobi/raydar-backend/internal/domain"
	"github.com/shobi/raydar-backend/internal/middleware/rls"
)

const (
	budgetBaselineMonths = 3
	// ponytail: backtest-tunable knob (#344 acceptance criteria); starting value from the issue.
	budgetAheadThreshold = 1.15
)

// GetBudgetPace computes the Budget tab's pace signal: expected spend at today's
// day-of-month (from the trailing baseline), actual spend so far, the resulting
// status, and the cumulative actual-vs-expected series for the trend chart.
// Timezone/month-boundary handling mirrors GetDashboardOverview.
func (s *TransactionService) GetBudgetPace(ctx context.Context, userID string) (*domain.BudgetPace, *domain.ProviderError) {
	settings, provErr := s.userSettingsSvc.Get(ctx, userID)
	if provErr != nil {
		return nil, provErr
	}
	baseCurrency := settings.BaseCurrency
	decimalPlaces := s.lookupCurrencyMeta(ctx, baseCurrency).DecimalPlaces

	loc, err := time.LoadLocation(settings.Timezone)
	if err != nil {
		loc = time.UTC
	}
	now := time.Now().In(loc)
	today := now.Day()
	daysInMonth := time.Date(now.Year(), now.Month()+1, 0, 0, 0, 0, 0, loc).Day()
	daysLeft := daysInMonth - today

	var current []domain.DayCurrencySum
	err = rls.Do(ctx, func(ctx context.Context) error {
		var err error
		current, err = s.repo.CurrentMonthSpendByDay(ctx, userID, now)
		return err
	})
	if err != nil {
		return nil, domain.NewInternalError("budget", "GetPace", err)
	}
	actualCumulative := cumulativeByDay(s.sumsByDayToBaseCurrency(ctx, current, baseCurrency, daysInMonth))
	actualMTD := actualCumulative[today]

	var monthsWithSpend int
	err = rls.Do(ctx, func(ctx context.Context) error {
		var err error
		monthsWithSpend, err = s.repo.MonthsWithSpend(ctx, userID, budgetBaselineMonths, now)
		return err
	})
	if err != nil {
		return nil, domain.NewInternalError("budget", "GetPace", err)
	}
	if monthsWithSpend < 2 {
		return &domain.BudgetPace{
			Status:        domain.BudgetStatusBuildingBaseline,
			ActualMTD:     actualMTD,
			DaysLeft:      daysLeft,
			Currency:      baseCurrency,
			DecimalPlaces: decimalPlaces,
			Series:        buildSeries(actualCumulative, nil, today, today),
		}, nil
	}

	var baseline []domain.DayCurrencySum
	err = rls.Do(ctx, func(ctx context.Context) error {
		var err error
		baseline, err = s.repo.BaselineSpendByDay(ctx, userID, budgetBaselineMonths, now)
		return err
	})
	if err != nil {
		return nil, domain.NewInternalError("budget", "GetPace", err)
	}
	monthsDiv := decimal.NewFromInt(int64(monthsWithSpend))
	baselineCumulative := cumulativeByDay(s.sumsByDayToBaseCurrency(ctx, baseline, baseCurrency, daysInMonth))
	expectedCumulative := make([]decimal.Decimal, len(baselineCumulative))
	for d := 1; d < len(baselineCumulative); d++ {
		expectedCumulative[d] = baselineCumulative[d].Div(monthsDiv)
	}
	expectedMTD := expectedCumulative[today]

	if !expectedMTD.IsPositive() {
		return &domain.BudgetPace{
			Status:        domain.BudgetStatusBuildingBaseline,
			ExpectedMTD:   expectedMTD,
			ActualMTD:     actualMTD,
			DaysLeft:      daysLeft,
			Currency:      baseCurrency,
			DecimalPlaces: decimalPlaces,
			Series:        buildSeries(actualCumulative, nil, today, today),
		}, nil
	}

	ratio, _ := actualMTD.Div(expectedMTD).Float64()
	status := domain.BudgetStatusOnTrack
	if ratio >= budgetAheadThreshold {
		status = domain.BudgetStatusAhead
	}

	return &domain.BudgetPace{
		Status:        status,
		PaceRatio:     ratio,
		ExpectedMTD:   expectedMTD,
		ActualMTD:     actualMTD,
		DaysLeft:      daysLeft,
		Currency:      baseCurrency,
		DecimalPlaces: decimalPlaces,
		Series:        buildSeries(actualCumulative, expectedCumulative, today, daysInMonth),
	}, nil
}

// sumsByDayToBaseCurrency converts per-day, per-currency rows into a per-day base-currency
// total (1-indexed by day-of-month; index 0 unused, days beyond daysInMonth dropped as
// defensive future-dated-row handling). Every row across the whole range is folded into a
// single batched rate lookup instead of one call per day, so a full month costs one
// exchange-rate round trip regardless of how many days have spend.
func (s *TransactionService) sumsByDayToBaseCurrency(ctx context.Context, rows []domain.DayCurrencySum, baseCurrency string, daysInMonth int) []decimal.Decimal {
	byDay := make([]decimal.Decimal, daysInMonth+1)
	if len(rows) == 0 {
		return byDay
	}
	if s.exchangeRateSvc == nil {
		for _, row := range rows {
			if row.Day >= 1 && row.Day <= daysInMonth {
				byDay[row.Day] = byDay[row.Day].Add(row.Total)
			}
		}
		return byDay
	}
	items := make([]ConvertBatchItem, len(rows))
	for i, row := range rows {
		items[i] = ConvertBatchItem{Amount: row.Total, Currency: row.Currency}
	}
	targetDP := int32(s.lookupCurrencyMeta(ctx, baseCurrency).DecimalPlaces)
	results := s.exchangeRateSvc.ConvertBatch(ctx, items, baseCurrency, targetDP)
	for i, r := range results {
		if r == nil {
			continue
		}
		if day := rows[i].Day; day >= 1 && day <= daysInMonth {
			byDay[day] = byDay[day].Add(r.ConvertedAmount)
		}
	}
	return byDay
}

// cumulativeByDay turns per-day totals into a running sum through each day, same
// 1-indexed shape as sumsByDayToBaseCurrency.
func cumulativeByDay(byDay []decimal.Decimal) []decimal.Decimal {
	out := make([]decimal.Decimal, len(byDay))
	running := decimal.Zero
	for d := 1; d < len(byDay); d++ {
		running = running.Add(byDay[d])
		out[d] = running
	}
	return out
}

// buildSeries zips cumulative actual/expected arrays into the trend chart's per-day
// points, 1..length. Actual is only plotted through today (nothing to show past it);
// expected is nil for every point when there's no baseline (expected == nil).
func buildSeries(actual, expected []decimal.Decimal, today, length int) []domain.BudgetSeriesPoint {
	points := make([]domain.BudgetSeriesPoint, 0, length)
	for d := 1; d <= length; d++ {
		point := domain.BudgetSeriesPoint{Day: d}
		if d <= today {
			v := actual[d]
			point.Actual = &v
		}
		if expected != nil {
			v := expected[d]
			point.Expected = &v
		}
		points = append(points, point)
	}
	return points
}
