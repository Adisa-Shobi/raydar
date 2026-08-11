package service

import (
	"testing"
	"time"
)

func TestNewTransactionsQuietHoursDeliverAt(t *testing.T) {
	utc := time.UTC
	day := func(hour, min int) time.Time {
		return time.Date(2026, 8, 11, hour, min, 0, 0, utc)
	}

	tests := []struct {
		name     string
		now      time.Time
		wantHeld bool
		wantNext time.Time // only checked when wantHeld
	}{
		{name: "just before quiet hours (9:59pm) sends immediately", now: day(21, 59), wantHeld: false},
		{name: "exactly 10pm is quiet, held until next 7am", now: day(22, 0), wantHeld: true, wantNext: time.Date(2026, 8, 12, 7, 0, 0, 0, utc)},
		{name: "11pm is quiet, held until next 7am", now: day(23, 0), wantHeld: true, wantNext: time.Date(2026, 8, 12, 7, 0, 0, 0, utc)},
		{name: "1am is quiet, held until 7am same day", now: day(1, 0), wantHeld: true, wantNext: time.Date(2026, 8, 11, 7, 0, 0, 0, utc)},
		{name: "6:59am is quiet, held until 7am same day", now: day(6, 59), wantHeld: true, wantNext: time.Date(2026, 8, 11, 7, 0, 0, 0, utc)},
		{name: "exactly 7am is not quiet, sends immediately", now: day(7, 0), wantHeld: false},
		{name: "noon sends immediately", now: day(12, 0), wantHeld: false},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := newTransactionsQuietHoursDeliverAt(tc.now, utc)
			if tc.wantHeld {
				if got == nil {
					t.Fatalf("expected delivery to be held, got nil (immediate)")
				}
				if !got.Equal(tc.wantNext) {
					t.Errorf("expected deliverAt %v, got %v", tc.wantNext, *got)
				}
			} else if got != nil {
				t.Errorf("expected immediate delivery (nil), got deliverAt %v", *got)
			}
		})
	}
}

func TestNewTransactionsQuietHoursDeliverAt_TimezoneConversion(t *testing.T) {
	loc, err := time.LoadLocation("America/Los_Angeles")
	if err != nil {
		t.Skipf("tzdata unavailable: %v", err)
	}
	now := time.Date(2026, 8, 11, 23, 0, 0, 0, loc) // 11pm local, quiet
	got := newTransactionsQuietHoursDeliverAt(now, loc)
	if got == nil {
		t.Fatal("expected delivery to be held for 11pm local time")
	}
	wantLocal := time.Date(2026, 8, 12, 7, 0, 0, 0, loc)
	if !got.Equal(wantLocal) {
		t.Errorf("expected deliverAt %v (== %v UTC), got %v", wantLocal, wantLocal.UTC(), *got)
	}
}
