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

	wantSlot := time.Date(2026, 8, 9, 18, 0, 0, 0, time.UTC)
	wantFrom := time.Date(2026, 8, 2, 18, 0, 0, 0, time.UTC)
	if !from.Equal(wantFrom) {
		t.Errorf("from = %v, want %v", from, wantFrom)
	}
	if !to.Equal(wantSlot) {
		t.Errorf("to = %v, want %v", to, wantSlot)
	}

	nextWeek := local.AddDate(0, 0, 7)
	nextFrom, _ := digestWindow(nextWeek)
	if !nextFrom.Equal(to) {
		t.Errorf("next window's from = %v, want it to tile exactly with this window's to = %v", nextFrom, to)
	}
}

// TestDigestWindow_ImmuneToDispatchJitter guards against the window drifting
// with when the tick actually fired -- a late tick (process restart, a slow
// scan) must still produce the same window as an on-time one, so consecutive
// weeks tile exactly instead of gapping or double-counting.
func TestDigestWindow_ImmuneToDispatchJitter(t *testing.T) {
	onTime := time.Date(2026, 8, 9, 18, 0, 0, 0, time.UTC)
	late := time.Date(2026, 8, 9, 21, 30, 0, 0, time.UTC)

	fromOnTime, toOnTime := digestWindow(onTime)
	fromLate, toLate := digestWindow(late)

	if !fromOnTime.Equal(fromLate) || !toOnTime.Equal(toLate) {
		t.Errorf("digestWindow(on-time) = [%v, %v), digestWindow(late) = [%v, %v); want equal",
			fromOnTime, toOnTime, fromLate, toLate)
	}
}

// TestDigestWindow_TilesAcrossDST checks the DST-crossing week still tiles
// exactly in a zone that observes it, even though it spans 167h of real time.
func TestDigestWindow_TilesAcrossDST(t *testing.T) {
	loc, err := time.LoadLocation("Europe/London")
	if err != nil {
		t.Skipf("tzdata unavailable: %v", err)
	}

	// BST began 2026-03-29, so this pair of Sundays straddles the switch.
	before := time.Date(2026, 3, 22, 18, 0, 0, 0, loc)
	after := time.Date(2026, 3, 29, 18, 0, 0, 0, loc)

	_, toBefore := digestWindow(before)
	fromAfter, _ := digestWindow(after)
	if !fromAfter.Equal(toBefore) {
		t.Errorf("window across DST didn't tile: prior week's to = %v, next week's from = %v", toBefore, fromAfter)
	}
}

func TestDigestBody(t *testing.T) {
	tests := []struct {
		name         string
		total        decimal.Decimal
		baseCurrency string
		complete     bool
		want         string
	}{
		{name: "no spending", total: decimal.Zero, baseCurrency: "USD", complete: true, want: "No spending logged this week."},
		{name: "single total", total: decimal.NewFromFloat(12.5), baseCurrency: "USD", complete: true, want: "You spent $12.50 this week."},
		{name: "incomplete conversion adds caveat", total: decimal.NewFromFloat(12.5), baseCurrency: "USD", complete: false, want: "You spent $12.50 this week. (some transactions could not be converted)"},
		{name: "zero total from failed conversion", total: decimal.Zero, baseCurrency: "USD", complete: false, want: "We couldn't total your spending this week."},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := digestBody(tc.total, tc.baseCurrency, tc.complete); got != tc.want {
				t.Errorf("digestBody(%v, %v, %v) = %q, want %q", tc.total, tc.baseCurrency, tc.complete, got, tc.want)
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
