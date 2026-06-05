-- Billing: Plus subscription plumbing (#198).
--   billing_webhook_events: audit log + idempotency key + outbox queue.
--   plus_entitlements: materialized Plus state (one row per user per source).

-- ----- Tables -----

CREATE TABLE billing_webhook_events (
    id                  UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    rc_event_id         TEXT NOT NULL UNIQUE,          -- idempotency key, stable across RC retries
    event_type          TEXT NOT NULL,
    app_user_id         TEXT,
    -- NULL for unmatched events and for TRANSFER (two users). SET NULL keeps the
    -- audit row if the user is removed.
    raydar_user_id      UUID REFERENCES users(id) ON DELETE SET NULL,
    environment         TEXT,
    event_timestamp_ms  BIGINT,
    payload             JSONB NOT NULL,                -- raw event body (DLQ replay source)
    auth_verified       BOOLEAN NOT NULL DEFAULT true,
    -- 'processing' is the in-flight claim; next_retry_at is its lease deadline.
    processing_status   TEXT NOT NULL DEFAULT 'received'
        CHECK (processing_status IN (
            'received', 'processing', 'processed', 'unmatched', 'sandbox_ignored', 'stale_ignored', 'failed'
        )),
    retry_count         INT NOT NULL DEFAULT 0,
    next_retry_at       TIMESTAMPTZ,                   -- backoff target / lease deadline
    error               TEXT,
    received_at         TIMESTAMPTZ NOT NULL DEFAULT now(),
    processed_at        TIMESTAMPTZ
);

-- Worker claim query: status='received' OR (status='failed' AND next_retry_at <= now()).
CREATE INDEX idx_bwe_claim ON billing_webhook_events (processing_status, next_retry_at);

CREATE TABLE plus_entitlements (
    id                         UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id                    UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    source                     TEXT NOT NULL
        CHECK (source IN ('paid', 'trial')),
    status                     TEXT NOT NULL
        CHECK (status IN (
            'active', 'cancelled', 'in_grace_period', 'billing_issue',
            'expired', 'refunded', 'expired_trial'
        )),
    period_start               TIMESTAMPTZ,
    period_end                 TIMESTAMPTZ,            -- subscription expiry
    will_renew                 BOOLEAN NOT NULL DEFAULT true,
    purchase_region            TEXT,                  -- snapshot from event country_code, immutable
    store                      TEXT,                  -- APP_STORE | PLAY_STORE | ...
    environment                TEXT,                  -- SANDBOX | PRODUCTION
    rc_product_id              TEXT,
    rc_entitlement_identifier  TEXT,
    rc_original_transaction_id TEXT,                  -- NULL for app-managed trial
    is_family_share            BOOLEAN NOT NULL DEFAULT false,
    refunded_at                TIMESTAMPTZ,           -- durable credit-restore signal for #207
    last_event_id              TEXT,
    last_event_timestamp_ms    BIGINT NOT NULL DEFAULT 0,  -- monotonic write guard
    created_at                 TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at                 TIMESTAMPTZ NOT NULL DEFAULT now(),

    CONSTRAINT uq_plus_entitlements_user_source UNIQUE (user_id, source)
);

-- user_id lookups are served by the leading column of uq_plus_entitlements_user_source.
-- #207 queries refunded entitlements to restore consumed credit days.
CREATE INDEX idx_plus_entitlements_refunded ON plus_entitlements (status) WHERE status = 'refunded';

-- Keeps the daily trial-expiry sweep proportional to active trials, not the table.
CREATE INDEX idx_plus_entitlements_trial_active
    ON plus_entitlements (period_end)
    WHERE source = 'trial' AND status = 'active';

CREATE TRIGGER trg_plus_entitlements_updated_at
    BEFORE UPDATE ON plus_entitlements
    FOR EACH ROW EXECUTE FUNCTION set_updated_at();

-- ----- Grants -----
GRANT SELECT, INSERT, UPDATE, DELETE ON billing_webhook_events, plus_entitlements TO raydar_app;

-- ----- Enable + FORCE RLS -----
ALTER TABLE billing_webhook_events ENABLE ROW LEVEL SECURITY;
ALTER TABLE billing_webhook_events FORCE  ROW LEVEL SECURITY;
ALTER TABLE plus_entitlements      ENABLE ROW LEVEL SECURITY;
ALTER TABLE plus_entitlements      FORCE  ROW LEVEL SECURITY;

-- ----- Policies -----

-- billing_webhook_events: admin-only (USING and WITH CHECK) — rows are written
-- before a user is resolved, and unmatched/TRANSFER events have no single owner.
CREATE POLICY bwe_admin ON billing_webhook_events
    FOR ALL TO raydar_app
    USING (current_setting('app.is_admin', true) = 'true')
    WITH CHECK (current_setting('app.is_admin', true) = 'true');

-- plus_entitlements: user-owner shape. Both USING and WITH CHECK admit admin so
-- the cross-user trial-expiry sweep can read and downgrade lapsed trials; normal
-- writes are still pinned to the current user by the owner clause.
CREATE POLICY plus_ent_owner ON plus_entitlements
    FOR ALL TO raydar_app
    USING (
        user_id = NULLIF(current_setting('app.current_user_id', true), '')::uuid
        OR current_setting('app.is_admin', true) = 'true'
    )
    WITH CHECK (
        user_id = NULLIF(current_setting('app.current_user_id', true), '')::uuid
        OR current_setting('app.is_admin', true) = 'true'
    );
