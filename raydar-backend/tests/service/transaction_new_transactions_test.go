package service_test

import (
	"testing"
	"time"

	"github.com/shobi/raydar-backend/internal/domain"
)

func TestNotifyNewTransactions_ZeroCount_NoDispatch(t *testing.T) {
	prov := &mockNotificationProvider{}
	svc := newTestTransactionService(prov, defaultSettings(), nil, nil, &mockTxnRepo{}, newMockSpendingTracker())

	svc.NotifyNewTransactions(t.Context(), "user-1", 0)

	if prov.sentCount() != 0 {
		t.Errorf("expected no alert for zero count, got %d", prov.sentCount())
	}
}

func TestNotifyNewTransactions_WithinCapWindow_Skipped(t *testing.T) {
	prov := &mockNotificationProvider{}
	prov.setLastNotified(domain.CategoryNewTransactions, time.Now().Add(-23*time.Hour))
	svc := newTestTransactionService(prov, defaultSettings(), nil, nil, &mockTxnRepo{}, newMockSpendingTracker())

	svc.NotifyNewTransactions(t.Context(), "user-1", 3)

	if prov.sentCount() != 0 {
		t.Errorf("expected no alert within 24h cap, got %d", prov.sentCount())
	}
}

func TestNotifyNewTransactions_CapEdge_WindowElapsed_Sends(t *testing.T) {
	prov := &mockNotificationProvider{}
	prov.setLastNotified(domain.CategoryNewTransactions, time.Now().Add(-24*time.Hour-time.Second))
	svc := newTestTransactionService(prov, defaultSettings(), nil, nil, &mockTxnRepo{}, newMockSpendingTracker())

	svc.NotifyNewTransactions(t.Context(), "user-1", 3)

	if prov.sentCount() != 1 {
		t.Fatalf("expected 1 alert once the cap window has elapsed, got %d", prov.sentCount())
	}
}

func TestNotifyNewTransactions_NormalCase_GroupedDispatch(t *testing.T) {
	prov := &mockNotificationProvider{}
	svc := newTestTransactionService(prov, defaultSettings(), nil, nil, &mockTxnRepo{}, newMockSpendingTracker())

	svc.NotifyNewTransactions(t.Context(), "user-1", 3)

	if prov.sentCount() != 1 {
		t.Fatalf("expected exactly one grouped dispatch, got %d", prov.sentCount())
	}
	sent := prov.lastSent()
	if prov.lastInserted.Category != domain.CategoryNewTransactions {
		t.Errorf("expected category %q, got %q", domain.CategoryNewTransactions, prov.lastInserted.Category)
	}
	if sent.Body != "Imported 3 transactions" {
		t.Errorf("unexpected body: %q", sent.Body)
	}
}

func TestNotifyNewTransactions_SingleTransaction_SingularNoun(t *testing.T) {
	prov := &mockNotificationProvider{}
	svc := newTestTransactionService(prov, defaultSettings(), nil, nil, &mockTxnRepo{}, newMockSpendingTracker())

	svc.NotifyNewTransactions(t.Context(), "user-1", 1)

	if prov.lastSent().Body != "Imported 1 transaction" {
		t.Errorf("unexpected body: %q", prov.lastSent().Body)
	}
}
