-- Admin review columns and intent metadata on submissions.
ALTER TABLE template_submissions
    ADD COLUMN rejection_reason  TEXT,
    ADD COLUMN reviewed_by_email TEXT,
    ADD COLUMN transaction_type  TEXT NOT NULL DEFAULT 'debit'
        CHECK (transaction_type IN ('credit', 'debit', 'reversal'));

-- Promote transaction_type to a first-class column for dedup and querying.
-- Default 'debit' matches the parser's own fallback (normalizeTransactionType).
ALTER TABLE parsing_templates
    ADD COLUMN transaction_type TEXT NOT NULL DEFAULT 'debit'
        CHECK (transaction_type IN ('credit', 'debit', 'reversal')),
    ADD COLUMN source_submission_id UUID REFERENCES template_submissions(id);

-- Widen the version uniqueness constraint to include transaction_type so
-- (sender_email, "debit", 1) and (sender_email, "credit", 1) can coexist.
ALTER TABLE parsing_templates DROP CONSTRAINT uq_template_version;
ALTER TABLE parsing_templates
    ADD CONSTRAINT uq_template_version UNIQUE (sender_email, transaction_type, version);

-- One active template per bank per transaction type.
CREATE UNIQUE INDEX uq_template_sender_type_current
    ON parsing_templates (sender_email, transaction_type)
    WHERE is_current = true;

CREATE TABLE submission_audit_log (
    id            UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    submission_id UUID        NOT NULL REFERENCES template_submissions(id),
    action        TEXT        NOT NULL CHECK (action IN ('approved', 'rejected')),
    admin_email   TEXT        NOT NULL,
    reason        TEXT,
    template_id   UUID        REFERENCES parsing_templates(id),
    created_at    TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX ON submission_audit_log (submission_id);

-- Denormalize sender email so the dedup index can use it.
ALTER TABLE template_submissions ADD COLUMN sender_email TEXT;

-- Global dedup: one active submission per (sender_email, transaction_type) system-wide.
-- Mirrors parsing_templates uniqueness. Fires once the forwarded email is attached and
-- sender_email is known; awaiting_forward rows (sender_email IS NULL) are excluded.
DROP INDEX IF EXISTS template_submissions_one_approved_per_bank;
CREATE UNIQUE INDEX template_submissions_one_approved_per_bank
    ON template_submissions (lower(trim(sender_email)), transaction_type)
    WHERE status IN ('redacted_preview', 'pending', 'approved');
