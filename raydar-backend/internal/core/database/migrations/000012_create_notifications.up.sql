-- Notifications: in-app inbox + per-channel delivery trail.
--   notifications:           one canonical row per (user, event) — IS the in-app
--                            delivery and the audit record. dedup_key makes it idempotent.
--   notification_deliveries: per-channel record for push/email AND the outbox queue
--                            the notification worker drains (mirrors billing_webhook_events).
--                            No in_app row is written — the notifications row is the in-app delivery.

-- ----- Tables -----

CREATE TABLE notifications (
    id          UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id     UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    category    TEXT NOT NULL,
    title       TEXT NOT NULL,
    body        TEXT NOT NULL,
    data        JSONB NOT NULL DEFAULT '{}',  -- deep-link route + ids (e.g. transaction_id)
    dedup_key   TEXT,                         -- replay guard; NULL = always distinct
    read_at     TIMESTAMPTZ,                  -- NULL = unread
    archived_at TIMESTAMPTZ,                  -- NULL = not archived
    created_at  TIMESTAMPTZ NOT NULL DEFAULT now()
);

-- Idempotency: a replayed (user, dedup_key) is a no-op insert (Dispatch gates sends on it).
CREATE UNIQUE INDEX uq_notifications_dedup ON notifications (user_id, dedup_key)
    WHERE dedup_key IS NOT NULL;
-- Inbox feed (reverse-chronological, per user).
CREATE INDEX idx_notifications_feed ON notifications (user_id, created_at DESC);
-- Unread-count hot path (fires on every app resume): keep it O(unread), not O(all-history).
CREATE INDEX idx_notifications_unread ON notifications (user_id)
    WHERE read_at IS NULL AND archived_at IS NULL;

CREATE TABLE notification_deliveries (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    notification_id UUID NOT NULL REFERENCES notifications(id) ON DELETE CASCADE,
    channel         TEXT NOT NULL CHECK (channel IN ('push', 'email', 'in_app')),
    -- 'processing' is the in-flight claim; next_retry_at is its lease deadline.
    -- 'skipped_by_pref' is terminal: records that the channel was off at send time.
    -- 'cancelled' is terminal: scheduled rows revoked before they become due.
    status          TEXT NOT NULL DEFAULT 'queued'
        CHECK (status IN ('queued', 'processing', 'sent', 'failed', 'skipped_by_pref', 'cancelled')),
    provider        TEXT,
    receipt_id      TEXT,
    error           TEXT,
    retry_count     INT NOT NULL DEFAULT 0,
    next_retry_at   TIMESTAMPTZ,             -- backoff target / lease deadline
    -- NULL = send immediately (triggers NOTIFY wakeup); future = hold until due (ticker picks it up).
    deliver_at      TIMESTAMPTZ,
    sent_at         TIMESTAMPTZ,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT now(),

    -- One delivery per channel per notification: backs up the app-level fresh-insert
    -- gate against any concurrent/duplicate Dispatch.
    CONSTRAINT uq_notification_deliveries_channel UNIQUE (notification_id, channel)
);

-- Worker claim query: status='queued' OR (status IN ('failed','processing') AND next_retry_at <= now()).
CREATE INDEX idx_nd_claim ON notification_deliveries (status, next_retry_at);
-- Future-due claims: deliver_at <= now() filter used by the ticker path.
CREATE INDEX idx_nd_deliver_at ON notification_deliveries (deliver_at)
  WHERE status = 'queued' AND deliver_at IS NOT NULL;

-- NOTIFY trigger — wakes the outbox worker on every insert.
-- The claim query (deliver_at IS NULL OR deliver_at <= now()) is the eligibility filter;
-- the trigger is just a wakeup signal.
CREATE OR REPLACE FUNCTION notify_delivery_insert()
RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
  PERFORM pg_notify('notification_deliveries', NEW.id::text);
  RETURN NEW;
END;
$$;

CREATE TRIGGER trg_notify_delivery_insert
AFTER INSERT ON notification_deliveries
FOR EACH ROW EXECUTE FUNCTION notify_delivery_insert();

-- ----- Grants -----
GRANT SELECT, INSERT, UPDATE, DELETE ON notifications, notification_deliveries TO raydar_app;

-- ----- Enable + FORCE RLS -----
ALTER TABLE notifications           ENABLE ROW LEVEL SECURITY;
ALTER TABLE notifications           FORCE  ROW LEVEL SECURITY;
ALTER TABLE notification_deliveries ENABLE ROW LEVEL SECURITY;
ALTER TABLE notification_deliveries FORCE  ROW LEVEL SECURITY;

-- ----- Policies -----

-- notifications: user-owner shape (admin also admitted for the worker + cleanup).
CREATE POLICY notifications_owner ON notifications
    FOR ALL TO raydar_app
    USING (
        user_id = NULLIF(current_setting('app.current_user_id', true), '')::uuid
        OR current_setting('app.is_admin', true) = 'true'
    )
    WITH CHECK (
        user_id = NULLIF(current_setting('app.current_user_id', true), '')::uuid
        OR current_setting('app.is_admin', true) = 'true'
    );

-- notification_deliveries: ownership flows through the parent notification.
CREATE POLICY nd_owner ON notification_deliveries
    FOR ALL TO raydar_app
    USING (
        current_setting('app.is_admin', true) = 'true'
        OR EXISTS (
            SELECT 1 FROM notifications n
            WHERE n.id = notification_deliveries.notification_id
              AND n.user_id = NULLIF(current_setting('app.current_user_id', true), '')::uuid
        )
    )
    WITH CHECK (
        current_setting('app.is_admin', true) = 'true'
        OR EXISTS (
            SELECT 1 FROM notifications n
            WHERE n.id = notification_deliveries.notification_id
              AND n.user_id = NULLIF(current_setting('app.current_user_id', true), '')::uuid
        )
    );
