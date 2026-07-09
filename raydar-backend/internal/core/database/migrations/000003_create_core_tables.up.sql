-- 000003_create_core_tables.up.sql
-- Core business tables. Created in dependency order.

-- ============================================================
-- Users
-- ============================================================
CREATE TABLE users (
    id                       UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    email                    TEXT NOT NULL UNIQUE,
    auth_provider            TEXT NOT NULL DEFAULT 'custom',
    auth_provider_id         TEXT NOT NULL,
    base_currency            TEXT NOT NULL DEFAULT 'USD',
    timezone                 TEXT NOT NULL DEFAULT 'UTC',
    date_format              TEXT NOT NULL DEFAULT 'yyyy-MM-dd',
    country_of_residence     TEXT,
    countries_of_banking     TEXT[] NOT NULL DEFAULT '{}',
    email_verified           BOOLEAN NOT NULL DEFAULT false,
    onboarding_complete      BOOLEAN NOT NULL DEFAULT false,
    created_at               TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at               TIMESTAMPTZ NOT NULL DEFAULT now(),

    -- Category x channel matrix (push/email/in_app) + thresholds. security/account
    -- bypass this and always send. Resilient parser defaults unknown categories to in_app.
    notification_preferences JSONB NOT NULL DEFAULT '{
        "channels": {
            "large_transaction": {"push": true,  "email": false, "in_app": true},
            "monthly_spending":  {"push": true,  "email": false, "in_app": true},
            "trial":             {"push": true,  "email": true,  "in_app": true},
            "weekly_brief":      {"push": false, "email": true,  "in_app": true},
            "review_needed":         {"push": false, "email": false, "in_app": true}
        },
        "thresholds": {
            "large_transaction_threshold": 100,
            "monthly_spending_limit": 0
        }
    }'::jsonb,

    deleted_at               TIMESTAMPTZ,

    CONSTRAINT fk_users_base_currency
        FOREIGN KEY (base_currency) REFERENCES supported_currencies(code)
);

CREATE INDEX idx_users_auth_provider_id ON users (auth_provider, auth_provider_id);
-- Partial index for the purge background job scan (only non-NULL rows need scanning).
CREATE INDEX idx_users_deleted_at ON users (deleted_at) WHERE deleted_at IS NOT NULL;

CREATE TRIGGER trg_users_updated_at
    BEFORE UPDATE ON users
    FOR EACH ROW EXECUTE FUNCTION set_updated_at();

-- ============================================================
-- User OAuth Connections (1NF: separate table, not embedded JSON)
-- ============================================================
CREATE TABLE user_oauth_connections (
    id                   UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id              UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    provider             TEXT NOT NULL,
    is_connected         BOOLEAN NOT NULL DEFAULT true,
    access_token_enc     BYTEA,
    refresh_token_enc    BYTEA,
    token_expires_at     TIMESTAMPTZ,
    push_subscription_id TEXT,
    last_sync            TIMESTAMPTZ,
    email                TEXT,
    created_at           TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at           TIMESTAMPTZ NOT NULL DEFAULT now(),

    CONSTRAINT uq_user_provider UNIQUE (user_id, provider)
);

CREATE INDEX idx_oauth_user_id ON user_oauth_connections (user_id);
CREATE INDEX idx_oauth_token_expiry ON user_oauth_connections (token_expires_at)
    WHERE is_connected = true;
CREATE UNIQUE INDEX idx_oauth_connected_email ON user_oauth_connections (email)
    WHERE is_connected = true AND email IS NOT NULL;

CREATE TRIGGER trg_oauth_updated_at
    BEFORE UPDATE ON user_oauth_connections
    FOR EACH ROW EXECUTE FUNCTION set_updated_at();

-- ============================================================
-- Parsing Templates (shared across users, no user_id)
-- ============================================================
CREATE TABLE parsing_templates (
    id               UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    provider_name    TEXT NOT NULL,
    bank_email       TEXT NOT NULL,
    version          INTEGER NOT NULL,
    is_current       BOOLEAN NOT NULL DEFAULT true,
    is_published     BOOLEAN NOT NULL DEFAULT false,
    category_default TEXT,
    logo_url         TEXT,
    created_at       TIMESTAMPTZ NOT NULL DEFAULT now(),

    parsing_rules    JSONB NOT NULL,

    CONSTRAINT uq_template_version UNIQUE (bank_email, version)
);

CREATE INDEX idx_template_current ON parsing_templates (bank_email)
    WHERE is_current = true;

-- ============================================================
-- Parsing Template Regions (many-to-many)
-- ============================================================
CREATE TABLE parsing_template_regions (
    template_id UUID NOT NULL REFERENCES parsing_templates(id) ON DELETE CASCADE,
    region_code TEXT NOT NULL REFERENCES regions(code),
    PRIMARY KEY (template_id, region_code)
);

CREATE INDEX idx_ptr_region ON parsing_template_regions (region_code);

-- ============================================================
-- Template Submissions: forward-token based bank template intake.
-- Lifecycle: awaiting_forward → redacted_preview → pending → approved|rejected
-- ============================================================
CREATE TABLE template_submissions (
    id                UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id           UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    bank_name         TEXT NOT NULL,
    country           TEXT NOT NULL,
    status            TEXT NOT NULL DEFAULT 'awaiting_forward'
                      CHECK (status IN (
                          'awaiting_forward',
                          'redacted_preview',
                          'pending',
                          'approved',
                          'rejected'
                      )),
    submission_token  TEXT NOT NULL UNIQUE,
    token_expires_at  TIMESTAMPTZ NOT NULL,
    submitted_at      TIMESTAMPTZ NOT NULL DEFAULT now(),
    -- reviewed_by FK to admin_users added in #206 (deferred per scope).
    reviewed_by       UUID,
    reviewed_at       TIMESTAMPTZ,
    created_at        TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at        TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX idx_template_submissions_user_recent
    ON template_submissions (user_id, submitted_at DESC);

CREATE INDEX idx_template_submissions_pending_queue
    ON template_submissions (submitted_at DESC)
    WHERE status = 'pending';

-- Used by the ingestion worker to look up an active intent by its token.
CREATE INDEX idx_template_submissions_active_token
    ON template_submissions (submission_token)
    WHERE status = 'awaiting_forward';

-- At most one in-flight or approved submission per (user, bank, country).
-- 'rejected' is excluded so the user can retry after rejection. Enforced at
-- INSERT — repo maps the violation to ErrBankAlreadyApproved.
CREATE UNIQUE INDEX template_submissions_one_approved_per_bank
    ON template_submissions (user_id, lower(trim(bank_name)), country)
    WHERE status IN ('awaiting_forward', 'redacted_preview', 'pending', 'approved');

CREATE TRIGGER trg_template_submissions_updated_at
    BEFORE UPDATE ON template_submissions
    FOR EACH ROW EXECUTE FUNCTION set_updated_at();

-- subject + bank_email default to '' so Go scanners can read into plain
-- string fields ('' means "not provided").
CREATE TABLE template_submission_emails (
    id                 UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    submission_id      UUID NOT NULL REFERENCES template_submissions(id) ON DELETE CASCADE,
    subject            TEXT NOT NULL DEFAULT '',
    body               TEXT NOT NULL,
    bank_email         TEXT NOT NULL DEFAULT '',
    received_at        TIMESTAMPTZ,
    redaction_metadata JSONB NOT NULL DEFAULT '{}'::jsonb,
    created_at         TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX idx_template_submission_emails_submission
    ON template_submission_emails (submission_id);

-- ============================================================
-- Seed Parsing Templates (Phase 1: Africa-focused)
-- ============================================================

-- 1. M-Pesa (Safaricom)
INSERT INTO parsing_templates (id, provider_name, bank_email, version, is_current, is_published, category_default, parsing_rules) VALUES
	('00000000-0000-0000-0000-000000000001', 'M-Pesa (Safaricom)', 'mpesa@safaricom.co.ke', 1, true, true, 'Transfers & Payments',
     '{"amount_pattern": "Ksh([0-9,]+\\.?\\d*)", "merchant_extraction": {"type": "regex", "pattern": "(?:sent to|paid to|received from)\\s+(.+?)\\s+on"}, "date_formats": ["2/1/06", "2006-01-02"], "currency": "KES", "variants": [{"type": "debit", "discriminator": null}]}'::jsonb);

INSERT INTO parsing_template_regions (template_id, region_code) VALUES
    ('00000000-0000-0000-0000-000000000001', 'east_africa');

-- 2. UBA
INSERT INTO parsing_templates (id, provider_name, bank_email, version, is_current, is_published, category_default, parsing_rules) VALUES
	('00000000-0000-0000-0000-000000000002', 'UBA', 'UBA.Alert@ubagroup.com', 1, true, true, 'Transfers & Payments',
     '{"amount_pattern": "Transaction Amount</td>\\s*<td[^>]*>([\\d,]+\\.\\d{2})</td>", "currency_pattern": "Transaction Currency</td>\\s*<td[^>]*>([A-Z]{3})</td>", "merchant_extraction": {"type": "regex", "pattern": "Transaction Narration</td>\\s*<td[^>]*>(.+?)</td>"}, "date_formats": ["02-Jan-2006 15:04"], "variants": [{"type": "credit", "discriminator": "(?i)\\bcredit\\b"}, {"type": "debit", "discriminator": "(?i)\\bdebit\\b"}, {"type": "reversal", "discriminator": "(?i)\\breversal\\b"}]}'::jsonb);

INSERT INTO parsing_template_regions (template_id, region_code) VALUES
    ('00000000-0000-0000-0000-000000000002', 'west_africa');

-- ============================================================
-- Sender Configurations
-- ============================================================
CREATE TABLE sender_configurations (
    id               UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id          UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    provider_name    TEXT NOT NULL,
    email_provider   TEXT NOT NULL REFERENCES email_providers(code),
    email_pattern    TEXT NOT NULL,
    is_active        BOOLEAN NOT NULL DEFAULT true,
    template_id      UUID REFERENCES parsing_templates(id),
    template_version INTEGER,
    created_at       TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at       TIMESTAMPTZ NOT NULL DEFAULT now(),

    CONSTRAINT uq_user_sender UNIQUE (user_id, email_pattern)
);

CREATE INDEX idx_sender_user_active ON sender_configurations (user_id)
    WHERE is_active = true;

CREATE TRIGGER trg_sender_updated_at
    BEFORE UPDATE ON sender_configurations
    FOR EACH ROW EXECUTE FUNCTION set_updated_at();

-- ============================================================
-- Transactions (flattened — no nested JSON for queryable fields)
-- ============================================================
CREATE TABLE transactions (
    id                      UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id                 UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    sender_configuration_id UUID NOT NULL REFERENCES sender_configurations(id),
    template_id             UUID REFERENCES parsing_templates(id),
    email_message_id        TEXT NOT NULL,

    -- Money: NUMERIC, never float
    amount                  NUMERIC(12, 2) NOT NULL,
    original_currency       TEXT NOT NULL,
    converted_amount        NUMERIC(12, 2),
    converted_currency      TEXT,
    exchange_rate           NUMERIC(15, 6),
    exchange_rate_source    TEXT,
    rate_timestamp          TIMESTAMPTZ,

    -- Merchant & category (denormalized snapshot at parse time)
    raw_merchant_name       TEXT,
    merchant_name           TEXT,
    description             TEXT,
    transaction_date        TIMESTAMPTZ NOT NULL,
    category                TEXT NOT NULL DEFAULT 'Other',
    subcategory             TEXT,
    payment_method          TEXT NOT NULL DEFAULT 'unknown',
    is_recurring            BOOLEAN NOT NULL DEFAULT false,
    transaction_type        TEXT NOT NULL DEFAULT 'debit',

    -- Parsing metadata
    confidence_score        NUMERIC(3, 2) NOT NULL,
    parsing_method          TEXT NOT NULL,

    -- User review (flattened from nested JSON)
    review_status           TEXT NOT NULL DEFAULT 'pending',
    corrected_category      TEXT,
    corrected_amount        NUMERIC(12, 2),
    corrected_merchant      TEXT,
    reviewed_at             TIMESTAMPTZ,

    created_at              TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at              TIMESTAMPTZ NOT NULL DEFAULT now(),

    -- Deduplication at the database level
    CONSTRAINT uq_user_email_message UNIQUE (user_id, email_message_id),

    -- Mathematical invariants only (not evolving enums)
    CONSTRAINT chk_amount_positive   CHECK (amount >= 0),
    CONSTRAINT chk_confidence_range  CHECK (confidence_score >= 0 AND confidence_score <= 1),

    -- FK to reference tables
    CONSTRAINT fk_txn_original_currency
        FOREIGN KEY (original_currency) REFERENCES supported_currencies(code),
    CONSTRAINT fk_txn_converted_currency
        FOREIGN KEY (converted_currency) REFERENCES supported_currencies(code),
    CONSTRAINT fk_txn_parsing_method
        FOREIGN KEY (parsing_method) REFERENCES parsing_methods(code),
    CONSTRAINT fk_txn_payment_method
        FOREIGN KEY (payment_method) REFERENCES payment_methods(code),
    CONSTRAINT fk_txn_category
        FOREIGN KEY (category) REFERENCES transaction_categories(name) ON UPDATE CASCADE,
    CONSTRAINT fk_txn_review_status
        FOREIGN KEY (review_status) REFERENCES review_statuses(code),
    CONSTRAINT fk_txn_transaction_type
        FOREIGN KEY (transaction_type) REFERENCES transaction_types(code)
);

CREATE INDEX idx_txn_user_date     ON transactions (user_id, transaction_date DESC);
CREATE INDEX idx_txn_user_category ON transactions (user_id, category);
CREATE INDEX idx_txn_sender_config ON transactions (sender_configuration_id);

CREATE INDEX idx_txn_transaction_review  ON transactions (user_id, confidence_score)
    WHERE review_status = 'pending';

CREATE TRIGGER trg_txn_updated_at
    BEFORE UPDATE ON transactions
    FOR EACH ROW EXECUTE FUNCTION set_updated_at();

-- ============================================================
-- Merchant-Category Lookup (feedback loop core)
-- ============================================================
CREATE TABLE merchant_category_lookup (
    id                       UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    merchant_name_normalized TEXT NOT NULL UNIQUE,
    category                 TEXT NOT NULL,
    subcategory              TEXT,
    source                   TEXT NOT NULL,
    correction_count         INTEGER NOT NULL DEFAULT 0,
    confidence               NUMERIC(3, 2) NOT NULL DEFAULT 0.50,
    created_at               TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at               TIMESTAMPTZ NOT NULL DEFAULT now(),

    CONSTRAINT chk_mcl_confidence_range  CHECK (confidence >= 0 AND confidence <= 1),
    CONSTRAINT chk_mcl_correction_count  CHECK (correction_count >= 0)
);

CREATE INDEX idx_merchant_lookup ON merchant_category_lookup (merchant_name_normalized);

CREATE TRIGGER trg_merchant_updated_at
    BEFORE UPDATE ON merchant_category_lookup
    FOR EACH ROW EXECUTE FUNCTION set_updated_at();

