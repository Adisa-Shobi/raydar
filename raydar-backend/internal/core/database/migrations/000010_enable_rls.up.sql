-- ============================================================
-- Row-Level Security for user-scoped tables.
--
-- Wired-up version of the policies that used to live in (deleted) 000004.
-- The application sets `app.current_user_id` (and optionally `app.is_admin`)
-- per request via the rls middleware; queries run under SET LOCAL ROLE
-- raydar_app inside a transaction. FORCE applies the policies to the
-- migration role too — closes the table-owner-bypasses-RLS gotcha.
--
-- NOT under RLS (gated at the app layer):
--   * auth surface: refresh_tokens, otp_codes, social_identities
--     (queried before user identity is resolved)
--   * reference tables: supported_currencies, email_providers,
--     parsing_methods, payment_methods, transaction_types, review_statuses,
--     transaction_categories, transaction_subcategories, regions,
--     parsing_templates, parsing_template_regions, merchant_category_lookup
--   * admin / system: admin_allowlist
-- ============================================================

-- ----- Role + grants -----

DO $$
BEGIN
    IF NOT EXISTS (SELECT FROM pg_roles WHERE rolname = 'raydar_app') THEN
        CREATE ROLE raydar_app NOLOGIN;
    END IF;
END $$;

-- The DSN user runs migrations and is the table owner. Granting raydar_app
-- TO that user lets the app's connection SET ROLE raydar_app per request.
DO $$
BEGIN
    EXECUTE format('GRANT raydar_app TO %I', CURRENT_USER);
END $$;

GRANT USAGE ON SCHEMA public TO raydar_app;
GRANT USAGE, SELECT ON ALL SEQUENCES IN SCHEMA public TO raydar_app;

-- DML on user-scoped tables; policies below gate visibility.
GRANT SELECT, INSERT, UPDATE, DELETE ON
    users,
    user_oauth_connections,
    transactions,
    sender_configurations,
    template_submissions,
    template_submission_emails
TO raydar_app;

-- Read-only on reference / lookup tables.
GRANT SELECT ON
    supported_currencies,
    email_providers,
    parsing_methods,
    payment_methods,
    transaction_types,
    review_statuses,
    transaction_categories,
    transaction_subcategories,
    regions,
    parsing_templates,
    parsing_template_regions,
    merchant_category_lookup
TO raydar_app;

-- Append-only failure log written by the ingestion worker inside its
-- per-message RLS tx; no user_id column to scope by, so no RLS policy.
GRANT SELECT, INSERT ON parsing_failures TO raydar_app;

-- ----- Enable + FORCE RLS -----
-- FORCE applies the policies to the table owner (the DSN/migration role) too.
-- Without it, any query path that forgets SET LOCAL ROLE bypasses RLS.

ALTER TABLE users                      ENABLE ROW LEVEL SECURITY;
ALTER TABLE users                      FORCE  ROW LEVEL SECURITY;
ALTER TABLE user_oauth_connections     ENABLE ROW LEVEL SECURITY;
ALTER TABLE user_oauth_connections     FORCE  ROW LEVEL SECURITY;
ALTER TABLE transactions               ENABLE ROW LEVEL SECURITY;
ALTER TABLE transactions               FORCE  ROW LEVEL SECURITY;
ALTER TABLE sender_configurations      ENABLE ROW LEVEL SECURITY;
ALTER TABLE sender_configurations      FORCE  ROW LEVEL SECURITY;
ALTER TABLE template_submissions       ENABLE ROW LEVEL SECURITY;
ALTER TABLE template_submissions       FORCE  ROW LEVEL SECURITY;
ALTER TABLE template_submission_emails ENABLE ROW LEVEL SECURITY;
ALTER TABLE template_submission_emails FORCE  ROW LEVEL SECURITY;

-- ----- Policies -----
-- Shape: USING filters reads/updates/deletes; WITH CHECK filters inserts.
-- Admin GUC bypasses USING (read across users) but NOT WITH CHECK — admins
-- read everything but can't write rows owned by other users by mistake.
--
-- NULLIF(..., ''): a pooled connection resets app.current_user_id to '' (not
-- NULL) at tx end, and a bare ''::uuid throws 22P02 before the admin OR can
-- short-circuit. NULLIF maps '' and NULL alike to NULL so the cast is safe.

-- users: row id == current user
CREATE POLICY users_self ON users
    FOR ALL TO raydar_app
    USING (
        id = NULLIF(current_setting('app.current_user_id', true), '')::uuid
        OR current_setting('app.is_admin', true) = 'true'
    )
    WITH CHECK (id = NULLIF(current_setting('app.current_user_id', true), '')::uuid);

-- user_oauth_connections
CREATE POLICY uoc_owner ON user_oauth_connections
    FOR ALL TO raydar_app
    USING (
        user_id = NULLIF(current_setting('app.current_user_id', true), '')::uuid
        OR current_setting('app.is_admin', true) = 'true'
    )
    WITH CHECK (user_id = NULLIF(current_setting('app.current_user_id', true), '')::uuid);

-- transactions
CREATE POLICY txn_owner ON transactions
    FOR ALL TO raydar_app
    USING (
        user_id = NULLIF(current_setting('app.current_user_id', true), '')::uuid
        OR current_setting('app.is_admin', true) = 'true'
    )
    WITH CHECK (user_id = NULLIF(current_setting('app.current_user_id', true), '')::uuid);

-- sender_configurations
CREATE POLICY sender_owner ON sender_configurations
    FOR ALL TO raydar_app
    USING (
        user_id = NULLIF(current_setting('app.current_user_id', true), '')::uuid
        OR current_setting('app.is_admin', true) = 'true'
    )
    WITH CHECK (user_id = NULLIF(current_setting('app.current_user_id', true), '')::uuid);

-- template_submissions
CREATE POLICY tsub_owner ON template_submissions
    FOR ALL TO raydar_app
    USING (
        user_id = NULLIF(current_setting('app.current_user_id', true), '')::uuid
        OR current_setting('app.is_admin', true) = 'true'
    )
    WITH CHECK (user_id = NULLIF(current_setting('app.current_user_id', true), '')::uuid);

-- template_submission_emails: indirect ownership via parent submission.
-- No UPDATE policy on purpose — rows are append-only after redaction.
CREATE POLICY tsub_email_owner ON template_submission_emails
    FOR SELECT TO raydar_app
    USING (
        EXISTS (
            SELECT 1 FROM template_submissions ts
            WHERE ts.id = template_submission_emails.submission_id
              AND (
                  ts.user_id = NULLIF(current_setting('app.current_user_id', true), '')::uuid
                  OR current_setting('app.is_admin', true) = 'true'
              )
        )
    );

CREATE POLICY tsub_email_insert ON template_submission_emails
    FOR INSERT TO raydar_app
    WITH CHECK (
        EXISTS (
            SELECT 1 FROM template_submissions ts
            WHERE ts.id = template_submission_emails.submission_id
              AND ts.user_id = NULLIF(current_setting('app.current_user_id', true), '')::uuid
        )
    );

CREATE POLICY tsub_email_delete ON template_submission_emails
    FOR DELETE TO raydar_app
    USING (
        EXISTS (
            SELECT 1 FROM template_submissions ts
            WHERE ts.id = template_submission_emails.submission_id
              AND (
                  ts.user_id = NULLIF(current_setting('app.current_user_id', true), '')::uuid
                  OR current_setting('app.is_admin', true) = 'true'
              )
        )
    );
