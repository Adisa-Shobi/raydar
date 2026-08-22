package service

import (
	"context"
	"errors"
	"html"
	"log/slog"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/shobi/raydar-backend/internal/domain"
	rendererPkg "github.com/shobi/raydar-backend/internal/mailer"
	"github.com/shobi/raydar-backend/internal/middleware/rls"
	"github.com/shobi/raydar-backend/internal/provider/mailer"
	"github.com/shobi/raydar-backend/internal/provider/notification"
	notifrepo "github.com/shobi/raydar-backend/internal/repository/notification"
)

// Shared backoff curve used by both the notification and billing workers.
const (
	workerInitialBackoff = 30 * time.Second
	workerMaxBackoff     = time.Hour
	workerMaxRetries     = 8
)

// NotificationService orchestrates multi-channel notifications: Dispatch writes
// the inbox row + per-channel delivery rows; the worker drains and sends
// push/email. The notifications row IS the in-app delivery (no in_app row).
type NotificationService struct {
	push     notification.NotificationProvider
	mailer   mailer.MailerProvider // may be nil when email is unconfigured
	senders  rendererPkg.Senders
	renderer *rendererPkg.Renderer // may be nil; used for category-specific templates
	repo     notifrepo.Repository
	settings *UserSettingsService
	pool     *pgxpool.Pool // nil in unit tests → writes run on the provided ctx
	logger   *slog.Logger
}

func NewNotificationService(
	push notification.NotificationProvider,
	emailer mailer.MailerProvider,
	senders rendererPkg.Senders,
	repo notifrepo.Repository,
	settings *UserSettingsService,
	pool *pgxpool.Pool,
	renderer *rendererPkg.Renderer,
	logger *slog.Logger,
) *NotificationService {
	return &NotificationService{
		push:     push,
		mailer:   emailer,
		senders:  senders,
		renderer: renderer,
		repo:     repo,
		settings: settings,
		pool:     pool,
		logger:   logger,
	}
}

// Dispatch records a notification and queues its enabled channels. The outbox
// write joins the caller's existing RLS transaction when there is one, so a
// notification can never be sent for a change that later rolls back — which
// also means a failed outbox write aborts that transaction; a caller sharing
// one must propagate this error, not swallow it.
func (s *NotificationService) Dispatch(ctx context.Context, p domain.DispatchParams) error {
	err := s.userTx(ctx, p.UserID, func(ctx context.Context) error {
		inserted, notifID, err := s.repo.InsertNotification(ctx, notifrepo.InsertParams{
			UserID:   p.UserID,
			Category: p.Category,
			Title:    p.Title,
			Body:     p.Body,
			Data:     p.Data,
			DedupKey: p.DedupKey,
		})
		if err != nil {
			return err
		}
		// A replayed (deduped) event re-inserts nothing, so it never re-sends.
		if !inserted {
			return nil
		}
		channels := s.resolveChannels(ctx, p)
		// No in_app delivery row — the notifications row is the in-app delivery.
		// Email is gated on a configured mailer so an enabled-but-unsendable
		// channel records skipped_by_pref instead of churning the DLQ.
		if err := s.queueChannel(ctx, notifID, domain.ChannelPush, channels.Push, p.DeliverAt); err != nil {
			return err
		}
		return s.queueChannel(ctx, notifID, domain.ChannelEmail, channels.Email && s.mailer != nil, p.DeliverAt)
	})
	if err != nil {
		s.logger.WarnContext(ctx, "notification dispatch failed",
			"user_id", p.UserID, "category", p.Category, "error", err)
		return err
	}
	return nil
}

func (s *NotificationService) queueChannel(ctx context.Context, notifID, channel string, enabled bool, deliverAt *time.Time) error {
	status := notifrepo.StatusSkippedByPref
	if enabled {
		status = notifrepo.StatusQueued
	}
	// skipped_by_pref rows are always immediate; deliver_at only applies to queued rows.
	var at *time.Time
	if enabled {
		at = deliverAt
	}
	return s.repo.InsertDelivery(ctx, notifID, channel, status, at)
}

// resolveChannels picks channels from the user's prefs; critical categories
// bypass prefs, a lookup failure degrades to in_app-only.
func (s *NotificationService) resolveChannels(ctx context.Context, p domain.DispatchParams) domain.ChannelPrefs {
	if domain.CategoryBypassesPrefs(p.Category) {
		return domain.ChannelPrefs{Push: true, Email: true, InApp: true}
	}
	settings, provErr := s.settings.Get(ctx, p.UserID)
	if provErr != nil {
		s.logger.WarnContext(ctx, "notification prefs lookup failed; defaulting to in_app only",
			"user_id", p.UserID, "error", provErr)
		return domain.ChannelPrefs{InApp: true}
	}
	return settings.NotificationPreferences.ChannelsFor(p.Category)
}

// userTx joins the caller's ambient RLS tx if there is one, else opens a fresh one.
func (s *NotificationService) userTx(ctx context.Context, userID string, fn func(context.Context) error) error {
	return rls.RunAsUserIfPool(ctx, s.pool, userID, fn)
}

// --- Worker-facing (outbox drain; runs admin-scoped for cross-user sends) ---

// ClaimDueDeliveries leases due push/email delivery rows for the worker.
func (s *NotificationService) ClaimDueDeliveries(ctx context.Context, limit int, lease time.Duration) ([]notifrepo.DueDelivery, error) {
	var out []notifrepo.DueDelivery
	err := rls.RunAsAdmin(ctx, s.pool, func(ctx context.Context) error {
		ds, err := s.repo.ClaimDueDeliveries(ctx, limit, lease)
		out = ds
		return err
	})
	return out, err
}

// CancelCategoryDeliveries cancels future-dated queued deliveries for userID+category.
// Used by BillingService to revoke pending trial emails when a trial is cancelled or
// re-synced. Runs under admin context so RLS does not filter across users.
func (s *NotificationService) CancelCategoryDeliveries(ctx context.Context, userID, category string) (int, error) {
	var n int
	err := rls.RunAsAdmin(ctx, s.pool, func(ctx context.Context) error {
		cancelled, err := s.repo.CancelDeliveries(ctx, userID, category)
		n = cancelled
		return err
	})
	return n, err
}

// SendDelivery sends one claimed delivery and marks it sent. Returns a non-nil
// error only for failures the worker should retry (FailDelivery handles backoff).
func (s *NotificationService) SendDelivery(ctx context.Context, d notifrepo.DueDelivery) error {
	switch d.Channel {
	case domain.ChannelPush:
		receipt, provErr := s.push.Send(ctx, domain.Notification{
			Type:  domain.NotificationPush,
			Topic: domain.AlertTopicForUser(d.UserID),
			Title: d.Title,
			Body:  d.Body,
			Data:  d.Data,
		})
		if provErr != nil {
			return provErr
		}
		return s.markSent(ctx, d.ID, receipt.Provider, receipt.ReceiptID)
	case domain.ChannelEmail:
		if s.mailer == nil {
			return domain.NewInternalError("notification", "send_email", errors.New("mailer not configured"))
		}
		htmlBody, textBody := s.renderEmailBody(ctx, d)
		_, provErr := s.mailer.Send(ctx, domain.MailMessage{
			From:     s.getSenderForCategory(d.Category),
			To:       d.Email,
			Subject:  d.Title,
			HTMLBody: htmlBody,
			TextBody: textBody,
		})
		if provErr != nil {
			return provErr
		}
		return s.markSent(ctx, d.ID, s.mailer.Name(), "")
	default:
		// No writer should ever queue a non-push/email channel (in_app has no
		// delivery row). Surface the invariant violation rather than swallow it,
		// then mark sent so the row doesn't churn the claim loop.
		s.logger.WarnContext(ctx, "notification delivery has unexpected channel",
			"delivery_id", d.ID, "channel", d.Channel)
		return s.markSent(ctx, d.ID, "", "")
	}
}

// renderEmailBody returns the HTML and plain-text body for an email delivery.
// Category-specific templates are rendered when a renderer is configured; all
// others fall back to the plain body wrapped in a paragraph tag.
func (s *NotificationService) renderEmailBody(ctx context.Context, d notifrepo.DueDelivery) (htmlBody, textBody string) {
	if s.renderer == nil {
		return "<p>" + html.EscapeString(d.Body) + "</p>", d.Body
	}
	switch d.Category {
	case domain.CategoryTrial:
		emailType := d.Data["email_type"]
		h, t, err := s.renderer.RenderTrialEmail(emailType, rendererPkg.TrialEmailData{
			TrialEndDate: d.Data["trial_end_date"],
			AnnualPrice:  d.Data["annual_price"],
			MonthlyPrice: d.Data["monthly_price"],
			IsCardless:   d.Data["server_granted"] == "true",
		})
		if err == nil {
			return h, t
		}
		s.logger.WarnContext(ctx, "trial email render failed, using plain body",
			"email_type", emailType, "error", err)
	case domain.CategoryTemplateLive:
		h, t, err := s.renderer.RenderTemplateLive(rendererPkg.TemplateLiveData{
			BankName: d.Data["bank_name"],
		})
		if err == nil {
			return h, t
		}
		s.logger.WarnContext(ctx, "template_live email render failed, using plain body",
			"error", err)
	case domain.CategoryTemplateRejected:
		h, t, err := s.renderer.RenderTemplateRejected(rendererPkg.TemplateRejectedData{
			BankName: d.Data["bank_name"],
		})
		if err == nil {
			return h, t
		}
		s.logger.WarnContext(ctx, "template_rejected email render failed, using plain body",
			"error", err)
	case domain.CategoryUpdates:
		h, t, err := s.renderer.RenderScanComplete(rendererPkg.ScanCompleteData{
			Body: d.Body,
		})
		if err == nil {
			return h, t
		}
		s.logger.WarnContext(ctx, "scan_complete email render failed, using plain body",
			"error", err)
	case domain.CategoryLargeTransaction:
		h, t, err := s.renderer.RenderLargeTransaction(rendererPkg.LargeTransactionData{
			Body: d.Body,
		})
		if err == nil {
			return h, t
		}
		s.logger.WarnContext(ctx, "large_transaction email render failed, using plain body",
			"error", err)
	case domain.CategoryMonthlySpending:
		h, t, err := s.renderer.RenderMonthlySpending(rendererPkg.MonthlySpendingData{
			Body: d.Body,
		})
		if err == nil {
			return h, t
		}
		s.logger.WarnContext(ctx, "monthly_spending email render failed, using plain body",
			"error", err)
	case domain.CategoryWeeklyBrief:
		h, t, err := s.renderer.RenderWeeklyBrief(rendererPkg.WeeklyBriefData{
			Body: d.Body,
		})
		if err == nil {
			return h, t
		}
		s.logger.WarnContext(ctx, "weekly_brief email render failed, using plain body",
			"error", err)
	}
	return "<p>" + html.EscapeString(d.Body) + "</p>", d.Body
}

func (s *NotificationService) getSenderForCategory(category string) string {
	switch category {
	case domain.CategorySecurity, domain.CategoryAccount, domain.CategoryTrial:
		return s.senders.Accounts
	default:
		return s.senders.Updates
	}
}

func (s *NotificationService) markSent(ctx context.Context, deliveryID, provider, receiptID string) error {
	return rls.RunAsAdmin(ctx, s.pool, func(ctx context.Context) error {
		return s.repo.MarkSent(ctx, deliveryID, provider, receiptID)
	})
}

// FailDelivery schedules an exponential-backoff retry until the cap, after which
// the row stays terminally failed. Best-effort: persist errors are logged.
func (s *NotificationService) FailDelivery(ctx context.Context, d notifrepo.DueDelivery, cause error) {
	retry := d.RetryCount + 1
	var provErr *domain.ProviderError
	nonRetryable := errors.As(cause, &provErr) && !provErr.Retryable

	var next *time.Time
	if !nonRetryable && retry <= workerMaxRetries {
		backoff := workerInitialBackoff << (retry - 1)
		if backoff > workerMaxBackoff || backoff <= 0 { // <= 0 catches shift overflow
			backoff = workerMaxBackoff
		}
		t := time.Now().UTC().Add(backoff)
		next = &t
	} else {
		s.logger.ErrorContext(ctx, "notification delivery hit DLQ",
			"delivery_id", d.ID, "channel", d.Channel, "retries", retry,
			"retryable", !nonRetryable, "error", cause)
	}
	err := rls.RunAsAdmin(ctx, s.pool, func(ctx context.Context) error {
		return s.repo.MarkFailed(ctx, d.ID, retry, next, cause.Error())
	})
	if err != nil {
		s.logger.ErrorContext(ctx, "could not persist failed delivery",
			"delivery_id", d.ID, "error", err)
	}
}

// --- Inbox reads (open their own user-scoped RLS tx via userTx) ---

func (s *NotificationService) List(ctx context.Context, userID, cursor string, limit int) ([]notifrepo.Item, bool, error) {
	var items []notifrepo.Item
	err := s.userTx(ctx, userID, func(ctx context.Context) error {
		var err error
		items, err = s.repo.List(ctx, userID, cursor, limit)
		return err
	})
	if err != nil {
		return nil, false, err
	}
	hasMore := len(items) > limit
	if hasMore {
		items = items[:limit]
	}
	return items, hasMore, nil
}

func (s *NotificationService) UnreadCount(ctx context.Context, userID string) (int, error) {
	var n int
	err := s.userTx(ctx, userID, func(ctx context.Context) error {
		var err error
		n, err = s.repo.UnreadCount(ctx, userID)
		return err
	})
	return n, err
}

// LastNotifiedAt returns when userID was last sent a notification in category, or nil if never.
func (s *NotificationService) LastNotifiedAt(ctx context.Context, userID, category string) (*time.Time, error) {
	var t *time.Time
	err := s.userTx(ctx, userID, func(ctx context.Context) error {
		var err error
		t, err = s.repo.LastNotifiedAt(ctx, userID, category)
		return err
	})
	return t, err
}

func (s *NotificationService) MarkRead(ctx context.Context, userID, id string) error {
	return s.userTx(ctx, userID, func(ctx context.Context) error {
		return s.repo.MarkRead(ctx, userID, id)
	})
}

func (s *NotificationService) MarkAllRead(ctx context.Context, userID string) error {
	return s.userTx(ctx, userID, func(ctx context.Context) error {
		return s.repo.MarkAllRead(ctx, userID)
	})
}

func (s *NotificationService) Archive(ctx context.Context, userID, id string) error {
	return s.userTx(ctx, userID, func(ctx context.Context) error {
		return s.repo.Archive(ctx, userID, id)
	})
}
