CREATE TABLE parsing_failures (
    id                      UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    template_id             UUID NOT NULL REFERENCES parsing_templates(id) ON DELETE CASCADE,
    sender_configuration_id UUID NOT NULL REFERENCES sender_configurations(id) ON DELETE CASCADE,
    email_message_id        TEXT NOT NULL,
    error_type              TEXT NOT NULL,  -- 'amount', 'currency', 'rules'
    error_message           TEXT NOT NULL,
    created_at              TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX idx_parsing_failures_template ON parsing_failures (template_id, created_at DESC);
