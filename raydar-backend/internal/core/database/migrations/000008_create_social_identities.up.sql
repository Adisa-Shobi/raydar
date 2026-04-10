CREATE TABLE social_identities (
    id         UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id    UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    provider   TEXT NOT NULL,
    subject    TEXT NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    CONSTRAINT uq_social_provider_subject UNIQUE (provider, subject)
);
CREATE INDEX idx_social_identities_user_id ON social_identities (user_id);

CREATE TABLE admin_allowlist (
    email      TEXT PRIMARY KEY CHECK (email = lower(email)),
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);
