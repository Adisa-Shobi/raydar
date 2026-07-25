package domain

import "github.com/shopspring/decimal"

// CategoryOther is the default category for uncategorized transactions.
const CategoryOther = "Other"

// CategoryOrDefault returns the category string or CategoryOther if nil/empty.
func CategoryOrDefault(c *string) string {
	if c == nil || *c == "" {
		return CategoryOther
	}
	return *c
}

// CategoryCurrencySum holds the result of a GROUP BY category, original_currency aggregation.
type CategoryCurrencySum struct {
	Category string
	Currency string
	Total    decimal.Decimal
}

// DayCurrencySum holds the result of a GROUP BY day-of-month, original_currency aggregation.
type DayCurrencySum struct {
	Day      int // day-of-month, 1..31, in the timezone the query was run with
	Currency string
	Total    decimal.Decimal
}

// Budget pace status values.
const (
	BudgetStatusBuildingBaseline = "building_baseline"
	BudgetStatusOnTrack          = "on_track"
	BudgetStatusAhead            = "ahead"
)

// BudgetPace is the Budget tab's pace signal: how fast the user is spending this
// month versus their trailing baseline, both in base currency.
type BudgetPace struct {
	Status        string // Budget status const above
	PaceRatio     float64
	ExpectedMTD   decimal.Decimal
	ActualMTD     decimal.Decimal
	DaysLeft      int
	Currency      string
	DecimalPlaces int // base currency's decimal places, for formatting ExpectedMTD/ActualMTD/Series
	Series        []BudgetSeriesPoint
}

// BudgetSeriesPoint is one day's cumulative spend, in base currency, for the
// month's trend chart. Actual is nil past today (nothing to plot yet); Expected
// is nil on every point when there isn't enough history for a baseline.
type BudgetSeriesPoint struct {
	Day      int
	Actual   *decimal.Decimal
	Expected *decimal.Decimal
}

// MonthSpending holds the total spending for a month in a single currency.
type MonthSpending struct {
	Total          decimal.Decimal
	Currency       string
	CurrencySymbol string
	DecimalPlaces  int
}

// CategoryBreakdown holds a category's spending amount and its percentage of the total.
type CategoryBreakdown struct {
	Category       string
	Amount         decimal.Decimal
	Percentage     float64
	Currency       string
	CurrencySymbol string
	DecimalPlaces  int
}

// DashboardOverview is the aggregate data returned by the dashboard overview endpoint.
type DashboardOverview struct {
	CurrentMonthSpending        MonthSpending
	PreviousMonthSpending       MonthSpending
	MonthOverMonthChangePercent float64
	CategoryBreakdown           []CategoryBreakdown
	RecentTransactions          []Transaction
	PendingReviewCount          int
}
