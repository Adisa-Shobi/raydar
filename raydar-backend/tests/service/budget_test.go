package service_test

import (
	"context"
	"testing"

	"github.com/shopspring/decimal"

	"github.com/shobi/raydar-backend/internal/domain"
)

func TestGetBudgetPace_OnTrack(t *testing.T) {
	txnRepo := &mockTxnRepo{
		monthsWithSpend: 3,
		baselineByDay:   []domain.DayCurrencySum{{Day: 1, Currency: "USD", Total: decimal.NewFromInt(300)}},
		currentByDay:    []domain.DayCurrencySum{{Day: 1, Currency: "USD", Total: decimal.NewFromInt(105)}},
	}
	svc := newTestTransactionService(&mockNotificationProvider{}, defaultSettings(), nil, nil, txnRepo, newMockSpendingTracker())

	pace, provErr := svc.GetBudgetPace(context.Background(), "user-1")
	if provErr != nil {
		t.Fatalf("GetBudgetPace: %v", provErr)
	}
	if pace.Status != domain.BudgetStatusOnTrack {
		t.Fatalf("Status = %s, want on_track", pace.Status)
	}
	if !pace.ExpectedMTD.Equal(decimal.NewFromInt(100)) {
		t.Fatalf("ExpectedMTD = %s, want 100", pace.ExpectedMTD)
	}
	if !pace.ActualMTD.Equal(decimal.NewFromInt(105)) {
		t.Fatalf("ActualMTD = %s, want 105", pace.ActualMTD)
	}
	if pace.PaceRatio < 1.04 || pace.PaceRatio > 1.06 {
		t.Fatalf("PaceRatio = %v, want ~1.05", pace.PaceRatio)
	}
}

func TestGetBudgetPace_Ahead(t *testing.T) {
	txnRepo := &mockTxnRepo{
		monthsWithSpend: 3,
		baselineByDay:   []domain.DayCurrencySum{{Day: 1, Currency: "USD", Total: decimal.NewFromInt(300)}},
		currentByDay:    []domain.DayCurrencySum{{Day: 1, Currency: "USD", Total: decimal.NewFromInt(130)}},
	}
	svc := newTestTransactionService(&mockNotificationProvider{}, defaultSettings(), nil, nil, txnRepo, newMockSpendingTracker())

	pace, provErr := svc.GetBudgetPace(context.Background(), "user-1")
	if provErr != nil {
		t.Fatalf("GetBudgetPace: %v", provErr)
	}
	if pace.Status != domain.BudgetStatusAhead {
		t.Fatalf("Status = %s, want ahead", pace.Status)
	}
	if pace.PaceRatio < 1.29 || pace.PaceRatio > 1.31 {
		t.Fatalf("PaceRatio = %v, want ~1.30", pace.PaceRatio)
	}
}

func TestGetBudgetPace_BuildingBaseline_ShortHistory(t *testing.T) {
	txnRepo := &mockTxnRepo{
		monthsWithSpend: 1,
		baselineByDay:   []domain.DayCurrencySum{{Day: 1, Currency: "USD", Total: decimal.NewFromInt(100)}},
		currentByDay:    []domain.DayCurrencySum{{Day: 1, Currency: "USD", Total: decimal.NewFromInt(50)}},
	}
	svc := newTestTransactionService(&mockNotificationProvider{}, defaultSettings(), nil, nil, txnRepo, newMockSpendingTracker())

	pace, provErr := svc.GetBudgetPace(context.Background(), "user-1")
	if provErr != nil {
		t.Fatalf("GetBudgetPace: %v", provErr)
	}
	if pace.Status != domain.BudgetStatusBuildingBaseline {
		t.Fatalf("Status = %s, want building_baseline", pace.Status)
	}
	if pace.PaceRatio != 0 {
		t.Fatalf("PaceRatio = %v, want 0 (baseline never queried with <2 months history)", pace.PaceRatio)
	}
	if !pace.ActualMTD.Equal(decimal.NewFromInt(50)) {
		t.Fatalf("ActualMTD = %s, want 50 (actual spend still shown while building baseline)", pace.ActualMTD)
	}
}

func TestGetBudgetPace_BuildingBaseline_ZeroPriorSpend(t *testing.T) {
	// monthsWithSpend >= 2 but the baseline query itself came back empty (e.g. two
	// months with only credits/rejected transactions) — must not divide by zero.
	txnRepo := &mockTxnRepo{
		monthsWithSpend: 2,
		baselineByDay:   nil,
		currentByDay:    []domain.DayCurrencySum{{Day: 1, Currency: "USD", Total: decimal.NewFromInt(50)}},
	}
	svc := newTestTransactionService(&mockNotificationProvider{}, defaultSettings(), nil, nil, txnRepo, newMockSpendingTracker())

	pace, provErr := svc.GetBudgetPace(context.Background(), "user-1")
	if provErr != nil {
		t.Fatalf("GetBudgetPace: %v", provErr)
	}
	if pace.Status != domain.BudgetStatusBuildingBaseline {
		t.Fatalf("Status = %s, want building_baseline", pace.Status)
	}
}

func TestGetBudgetPace_MultiCurrency(t *testing.T) {
	// Base currency USD; baseline mixes USD and NGN, converted via defaultRates()
	// (USD->NGN 780). NGN 7800 baseline -> USD 10.
	txnRepo := &mockTxnRepo{
		monthsWithSpend: 3,
		baselineByDay: []domain.DayCurrencySum{
			{Day: 1, Currency: "USD", Total: decimal.NewFromInt(50)},
			{Day: 1, Currency: "NGN", Total: decimal.NewFromInt(7800)},
		},
		currentByDay: []domain.DayCurrencySum{{Day: 1, Currency: "USD", Total: decimal.NewFromInt(25)}},
	}
	erProv := &mockExchangeRateProvider{fetchAllRates: defaultRates()}
	svc := newTestTransactionService(&mockNotificationProvider{}, defaultSettings(), erProv, newMockRateCache(), txnRepo, newMockSpendingTracker())

	pace, provErr := svc.GetBudgetPace(context.Background(), "user-1")
	if provErr != nil {
		t.Fatalf("GetBudgetPace: %v", provErr)
	}
	// expected = (50 + 10) / 3 = 20
	if !pace.ExpectedMTD.Equal(decimal.NewFromInt(20)) {
		t.Fatalf("ExpectedMTD = %s, want 20", pace.ExpectedMTD)
	}
	if pace.Status != domain.BudgetStatusAhead {
		t.Fatalf("Status = %s, want ahead (25/20 = 1.25)", pace.Status)
	}
}
