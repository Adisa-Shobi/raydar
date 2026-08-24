// Package weeklybrief dispatches a weekly spending digest to each user at
// their local Sunday-evening slot.
package weeklybrief

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"github.com/shopspring/decimal"

	"github.com/shobi/raydar-backend/internal/domain"
	"github.com/shobi/raydar-backend/internal/money"
	"github.com/shobi/raydar-backend/internal/repository/user"
	"github.com/shobi/raydar-backend/internal/service"
)

const (
	interval      = time.Hour
	digestWeekday = time.Sunday
	digestHour    = 18
)

// Worker runs the weekly-digest loop on a fixed interval.
type Worker struct {
	users    user.Repository
	txnSvc   *service.TransactionService
	notifSvc *service.NotificationService
	logger   *slog.Logger
}

func NewWorker(users user.Repository, txnSvc *service.TransactionService, notifSvc *service.NotificationService, logger *slog.Logger) *Worker {
	return &Worker{users: users, txnSvc: txnSvc, notifSvc: notifSvc, logger: logger}
}

func (w *Worker) Run(ctx context.Context) {
	w.logger.InfoContext(ctx, "weekly brief worker started", "interval", interval)
	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			w.logger.InfoContext(ctx, "weekly brief worker stopping")
			return
		case <-ticker.C:
			w.tick(ctx)
		}
	}
}

func (w *Worker) tick(ctx context.Context) {
	defer func() {
		if r := recover(); r != nil {
			w.logger.ErrorContext(ctx, "weekly brief panic recovered", "panic", r)
		}
	}()

	// ponytail: hourly full-user scan is fine at current scale; indexed "due
	// this hour" query is the upgrade path (finding P1).
	users, err := w.users.ListActiveTimezones(ctx)
	if err != nil {
		w.logger.ErrorContext(ctx, "weekly brief: listing users failed", "error", err)
		return
	}

	now := time.Now()
	zones := make(map[string]*time.Location, len(users))

	var sent, failed int
	for _, u := range users {
		loc, ok := zones[u.Timezone]
		if !ok {
			var locErr error
			loc, locErr = time.LoadLocation(u.Timezone)
			if locErr != nil {
				loc = time.UTC
			}
			zones[u.Timezone] = loc
		}
		local := now.In(loc)
		if !isDigestDue(local) {
			continue
		}
		if w.sendDigest(ctx, u.UserID, local) {
			sent++
		} else {
			failed++
		}
	}
	w.logger.InfoContext(ctx, "weekly brief tick complete", "sent", sent, "failed", failed, "scanned", len(users))
}

func (w *Worker) sendDigest(ctx context.Context, userID string, local time.Time) bool {
	from, to := digestWindow(local)

	total, baseCurrency, complete, err := w.txnSvc.WeeklySpendingSummary(ctx, userID, from, to)
	if err != nil {
		w.logger.WarnContext(ctx, "weekly brief: spending summary failed", "user_id", userID, "error", err)
		return false
	}

	if err := w.notifSvc.Dispatch(ctx, domain.DispatchParams{
		UserID:   userID,
		Category: domain.CategoryWeeklyBrief,
		Title:    "Your week in review",
		Body:     digestBody(total, baseCurrency, complete),
		Data:     map[string]string{"route": "/dashboard"},
		DedupKey: weeklyBriefDedupKey(userID, local),
	}); err != nil {
		w.logger.WarnContext(ctx, "weekly brief dispatch failed", "user_id", userID, "error", err)
		return false
	}
	return true
}

// digestWindow returns the 7-day window ending at this week's Sunday digest
// slot. Anchored to the slot rather than the tick, so a late or restarted
// tick still produces windows that tile exactly.
// ponytail: a fully missed Sunday still loses that week; persisting the last
// window end per user is the upgrade path.
func digestWindow(local time.Time) (from, to time.Time) {
	to = time.Date(local.Year(), local.Month(), local.Day(), digestHour, 0, 0, 0, local.Location())
	return to.AddDate(0, 0, -7), to
}

// digestBody renders the spending summary line for a digest notification.
func digestBody(total decimal.Decimal, baseCurrency string, complete bool) string {
	if total.IsZero() {
		if !complete {
			return "We couldn't total your spending this week."
		}
		return "No spending logged this week."
	}
	body := fmt.Sprintf("You spent %s this week.", money.FormatDisplay(total, baseCurrency))
	if !complete {
		body += " (some transactions could not be converted)"
	}
	return body
}

// isDigestDue reports whether local time falls at or after the user's weekly
// digest slot. >= (not ==) so a delayed or restarted tick still catches the
// slot instead of skipping the week entirely; the week-stamped DedupKey in
// weeklyBriefDedupKey makes any repeat tick within the same week a no-op.
func isDigestDue(local time.Time) bool {
	return local.Weekday() == digestWeekday && local.Hour() >= digestHour
}

// weeklyBriefDedupKey is week-stamped so re-runs within the same ISO week never double-send.
func weeklyBriefDedupKey(userID string, local time.Time) string {
	year, week := local.ISOWeek()
	return fmt.Sprintf("raydar:weekly_brief:%s:%d-W%02d", userID, year, week)
}
