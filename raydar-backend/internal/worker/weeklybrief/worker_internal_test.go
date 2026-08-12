package weeklybrief

import (
	"testing"
	"time"

	"github.com/shopspring/decimal"
)

func TestIsDigestDue(t *testing.T) {
	utc := time.UTC
	tests := []struct {
		name string
		at   time.Time
		want bool
	}{
		{name: "sunday 6pm is due", at: time.Date(2026, 8, 9, 18, 0, 0, 0, utc), want: true},
		{name: "sunday 5pm, before the slot, not due", at: time.Date(2026, 8, 9, 17, 0, 0, 0, utc), want: false},
		{name: "sunday 7pm, a delayed tick, still due", at: time.Date(2026, 8, 9, 19, 0, 0, 0, utc), want: true},
		{name: "sunday 11pm, last hour of the day, still due", at: time.Date(2026, 8, 9, 23, 0, 0, 0, utc), want: true},
		{name: "saturday 6pm not due", at: time.Date(2026, 8, 8, 18, 0, 0, 0, utc), want: false},
		{name: "monday 6pm not due", at: time.Date(2026, 8, 10, 18, 0, 0, 0, utc), want: false},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := isDigestDue(tc.at); got != tc.want {
				t.Errorf("isDigestDue(%v) = %v, want %v", tc.at, got, tc.want)
			}
		})
	}
}

func TestDigestWindow(t *testing.T) {
	local := time.Date(2026, 8, 9, 18, 0, 0, 0, time.UTC)
	from, to := digestWindow(local)

	wantFrom := time.Date(2026, 8, 2, 18, 0, 0, 0, time.UTC)
	if !from.Equal(wantFrom) {
		t.Errorf("from = %v, want %v", from, wantFrom)
	}
	if !to.Equal(local) {
		t.Errorf("to = %v, want %v", to, local)
	}

	nextWeek := local.AddDate(0, 0, 7)
	nextFrom, _ := digestWindow(nextWeek)
	if !nextFrom.Equal(to) {
		t.Errorf("next window's from = %v, want it to tile exactly with this window's to = %v", nextFrom, to)
	}
}

func TestDigestBody(t *testing.T) {
	tests := []struct {
		name string
		sums map[string]decimal.Decimal
		want string
	}{
		{name: "no spending", sums: nil, want: "No spending logged this week."},
		{name: "single currency", sums: map[string]decimal.Decimal{"USD": decimal.NewFromFloat(12.5)}, want: "You spent 12.50 USD this week."},
		{
			// Parts sort as formatted "amount currency" strings, not by currency
			// code — matches existing behavior, not asserting it's ideal.
			name: "multiple currencies sorted",
			sums: map[string]decimal.Decimal{
				"USD": decimal.NewFromFloat(12.5),
				"EUR": decimal.NewFromFloat(3),
			},
			want: "You spent 12.50 USD, 3.00 EUR this week.",
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := digestBody(tc.sums); got != tc.want {
				t.Errorf("digestBody(%v) = %q, want %q", tc.sums, got, tc.want)
			}
		})
	}
}

func TestWeeklyBriefDedupKey(t *testing.T) {
	utc := time.UTC
	firstTick := time.Date(2026, 8, 9, 18, 0, 0, 0, utc)
	secondTickSameWeek := time.Date(2026, 8, 9, 19, 0, 0, 0, utc) // a re-run within the same hour-scan
	nextWeek := firstTick.AddDate(0, 0, 7)

	key1 := weeklyBriefDedupKey("user-1", firstTick)
	key2 := weeklyBriefDedupKey("user-1", secondTickSameWeek)
	if key1 != key2 {
		t.Errorf("expected same-week dedup keys to match: %q vs %q", key1, key2)
	}

	keyNextWeek := weeklyBriefDedupKey("user-1", nextWeek)
	if keyNextWeek == key1 {
		t.Errorf("expected ISO-week rollover to produce a fresh dedup key, got same key %q", keyNextWeek)
	}

	otherUser := weeklyBriefDedupKey("user-2", firstTick)
	if otherUser == key1 {
		t.Errorf("expected per-user dedup keys to differ, got same key %q", otherUser)
	}
}
