DROP TABLE IF EXISTS submission_audit_log;
DROP INDEX IF EXISTS uq_template_sender_type_current;
ALTER TABLE parsing_templates DROP CONSTRAINT IF EXISTS uq_template_version;
ALTER TABLE parsing_templates ADD CONSTRAINT uq_template_version UNIQUE (sender_email, version);
ALTER TABLE parsing_templates
    DROP COLUMN IF EXISTS source_submission_id,
    DROP COLUMN IF EXISTS transaction_type;
ALTER TABLE template_submissions
    DROP COLUMN IF EXISTS transaction_type,
    DROP COLUMN IF EXISTS reviewed_by_email,
    DROP COLUMN IF EXISTS rejection_reason;
