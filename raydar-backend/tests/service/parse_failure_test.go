package service_test

import (
	"context"
	"errors"
	"log/slog"
	"testing"
	"time"

	"github.com/shobi/raydar-backend/internal/repository/parsingfailure"
	"github.com/shobi/raydar-backend/internal/service"
)

// --- Mock ---

type mockParseFailureRepo struct {
	stats    parsingfailure.Stats
	statsErr error
}

func (m *mockParseFailureRepo) Insert(_ context.Context, _ parsingfailure.Failure) error {
	return nil
}

func (m *mockParseFailureRepo) StatsForTemplate(_ context.Context, _ string) (parsingfailure.Stats, error) {
	return m.stats, m.statsErr
}

func (m *mockParseFailureRepo) CountByMessage(_ context.Context, _, _ string) (int, error) {
	return 0, nil
}

func (m *mockParseFailureRepo) PermanentlyFailedMessageIDs(_ context.Context, _ []string, _ int) (map[string]struct{}, error) {
	return nil, nil
}

// --- Tests ---

func TestParseFailureService_StatsForTemplate_ReturnsRepoStats(t *testing.T) {
	now := time.Now()
	want := parsingfailure.Stats{
		TotalParsed: 100,
		Corrected:   12,
		Rejected:    5,
		Failures7d:  3,
		Failures30d: 8,
		RecentFailures: []parsingfailure.Failure{
			{ID: "f-1", EmailMessageID: "msg-1", ErrorType: "amount", ErrorMessage: "no match", CreatedAt: now},
		},
	}

	svc := service.NewParseFailureService(&mockParseFailureRepo{stats: want}, slog.New(slog.DiscardHandler))

	got, err := svc.StatsForTemplate(context.Background(), "tpl-1")

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got.TotalParsed != want.TotalParsed {
		t.Errorf("TotalParsed = %d, want %d", got.TotalParsed, want.TotalParsed)
	}
	if got.Corrected != want.Corrected {
		t.Errorf("Corrected = %d, want %d", got.Corrected, want.Corrected)
	}
	if got.Rejected != want.Rejected {
		t.Errorf("Rejected = %d, want %d", got.Rejected, want.Rejected)
	}
	if got.Failures7d != want.Failures7d {
		t.Errorf("Failures7d = %d, want %d", got.Failures7d, want.Failures7d)
	}
	if got.Failures30d != want.Failures30d {
		t.Errorf("Failures30d = %d, want %d", got.Failures30d, want.Failures30d)
	}
	if len(got.RecentFailures) != 1 {
		t.Fatalf("len(RecentFailures) = %d, want 1", len(got.RecentFailures))
	}
	if got.RecentFailures[0].ID != "f-1" {
		t.Errorf("RecentFailures[0].ID = %q, want %q", got.RecentFailures[0].ID, "f-1")
	}
}

func TestParseFailureService_StatsForTemplate_EmptyStats(t *testing.T) {
	svc := service.NewParseFailureService(&mockParseFailureRepo{}, slog.New(slog.DiscardHandler))

	got, err := svc.StatsForTemplate(context.Background(), "tpl-empty")

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got.TotalParsed != 0 {
		t.Errorf("TotalParsed = %d, want 0", got.TotalParsed)
	}
	if len(got.RecentFailures) != 0 {
		t.Errorf("len(RecentFailures) = %d, want 0", len(got.RecentFailures))
	}
}

func TestParseFailureService_StatsForTemplate_PropagatesRepoError(t *testing.T) {
	repoErr := errors.New("database unavailable")
	svc := service.NewParseFailureService(&mockParseFailureRepo{statsErr: repoErr}, slog.New(slog.DiscardHandler))

	_, err := svc.StatsForTemplate(context.Background(), "tpl-1")

	if err == nil {
		t.Fatal("expected error, got nil")
	}
	if !errors.Is(err, repoErr) {
		t.Errorf("error = %v, want to wrap %v", err, repoErr)
	}
}
