-- Admin access moves from an `is_admin` GUC OR'd into every policy's USING
-- clause into its own role, raydar_admin (NOLOGIN, no BYPASSRLS). The old GUC
-- approach forced NULLIF(..., '')::uuid to dodge casting '' to uuid, which
-- collapsed "admin, no user" and "nobody scoped this tx" to the same NULL —
-- an unscoped query silently returned zero rows instead of erroring.
--
-- raydar_admin gets unconditional SELECT/DELETE on user-owned tables, plus
-- FOR ALL USING(true) on tables that had no single owner. raydar_app's own
-- policies drop the GUC OR entirely: plain current_setting(...)::uuid, which
-- now errors on a forgotten SetContext instead of returning nothing.

-- ----- Role -----

DO $$
BEGIN
    IF NOT EXISTS (SELECT FROM pg_roles WHERE rolname = 'raydar_admin') THEN
        CREATE ROLE raydar_admin NOLOGIN;
    END IF;
END $$;

GRANT USAGE ON SCHEMA public TO raydar_admin;
GRANT USAGE, SELECT ON ALL SEQUENCES IN SCHEMA public TO raydar_admin;

GRANT SELECT, INSERT, UPDATE, DELETE ON
    users,
    user_oauth_connections,
    transactions,
    sender_configurations,
    template_submissions,
    template_submission_emails,
    billing_webhook_events,
    plus_entitlements,
    notifications,
    notification_deliveries
TO raydar_admin;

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
    merchant_category_lookup
TO raydar_admin;

-- No RLS on these two (no per-user owner column) — a plain grant is enough.
-- AdminApprove/AdminReject write here as raydar_admin (TemplateService.Create/
-- Update), so it needs full DML, not just the read-only grant every other
-- reference table gets above.
GRANT SELECT, INSERT, UPDATE, DELETE ON
    parsing_templates,
    parsing_template_regions
TO raydar_admin;

GRANT SELECT, INSERT ON parsing_failures TO raydar_admin;

-- No RLS (system table, gated at the app layer). AdminAuthService looks this
-- up as raydar_admin since admin login itself has no principal yet.
GRANT SELECT ON admin_allowlist TO raydar_admin;

-- Dormant under raydar_api's NOINHERIT (000023) until SET LOCAL ROLE raydar_admin.
GRANT raydar_admin TO raydar_api;

-- SELECT-only floor for tables created after this migration (not
-- retroactive); a table needing more grants it explicitly, like above.
ALTER DEFAULT PRIVILEGES IN SCHEMA public GRANT SELECT ON TABLES TO raydar_admin;
ALTER DEFAULT PRIVILEGES IN SCHEMA public GRANT USAGE, SELECT ON SEQUENCES TO raydar_admin;

-- ----- 000010 tables: owner-only USING+WITH CHECK for raydar_app, -----
-- ----- owner (mirrored) + unconditional read/delete for raydar_admin -----

-- users
DROP POLICY IF EXISTS users_self ON users;
CREATE POLICY users_self ON users
    FOR ALL TO raydar_app
    USING (id = current_setting('app.current_user_id')::uuid)
    WITH CHECK (id = current_setting('app.current_user_id')::uuid);

DROP POLICY IF EXISTS users_admin_owner ON users;
CREATE POLICY users_admin_owner ON users
    FOR ALL TO raydar_admin
    USING (id = NULLIF(current_setting('app.current_user_id', true), '')::uuid)
    WITH CHECK (id = NULLIF(current_setting('app.current_user_id', true), '')::uuid);
DROP POLICY IF EXISTS users_admin_select ON users;
CREATE POLICY users_admin_select ON users
    FOR SELECT TO raydar_admin
    USING (true);
DROP POLICY IF EXISTS users_admin_delete ON users;
CREATE POLICY users_admin_delete ON users
    FOR DELETE TO raydar_admin
    USING (true);

-- user_oauth_connections
DROP POLICY IF EXISTS uoc_owner ON user_oauth_connections;
CREATE POLICY uoc_owner ON user_oauth_connections
    FOR ALL TO raydar_app
    USING (user_id = current_setting('app.current_user_id')::uuid)
    WITH CHECK (user_id = current_setting('app.current_user_id')::uuid);

DROP POLICY IF EXISTS uoc_admin_owner ON user_oauth_connections;
CREATE POLICY uoc_admin_owner ON user_oauth_connections
    FOR ALL TO raydar_admin
    USING (user_id = NULLIF(current_setting('app.current_user_id', true), '')::uuid)
    WITH CHECK (user_id = NULLIF(current_setting('app.current_user_id', true), '')::uuid);
DROP POLICY IF EXISTS uoc_admin_select ON user_oauth_connections;
CREATE POLICY uoc_admin_select ON user_oauth_connections
    FOR SELECT TO raydar_admin
    USING (true);
DROP POLICY IF EXISTS uoc_admin_delete ON user_oauth_connections;
CREATE POLICY uoc_admin_delete ON user_oauth_connections
    FOR DELETE TO raydar_admin
    USING (true);

-- transactions
DROP POLICY IF EXISTS txn_owner ON transactions;
CREATE POLICY txn_owner ON transactions
    FOR ALL TO raydar_app
    USING (user_id = current_setting('app.current_user_id')::uuid)
    WITH CHECK (user_id = current_setting('app.current_user_id')::uuid);

DROP POLICY IF EXISTS txn_admin_owner ON transactions;
CREATE POLICY txn_admin_owner ON transactions
    FOR ALL TO raydar_admin
    USING (user_id = NULLIF(current_setting('app.current_user_id', true), '')::uuid)
    WITH CHECK (user_id = NULLIF(current_setting('app.current_user_id', true), '')::uuid);
DROP POLICY IF EXISTS txn_admin_select ON transactions;
CREATE POLICY txn_admin_select ON transactions
    FOR SELECT TO raydar_admin
    USING (true);
DROP POLICY IF EXISTS txn_admin_delete ON transactions;
CREATE POLICY txn_admin_delete ON transactions
    FOR DELETE TO raydar_admin
    USING (true);

-- sender_configurations
DROP POLICY IF EXISTS sender_owner ON sender_configurations;
CREATE POLICY sender_owner ON sender_configurations
    FOR ALL TO raydar_app
    USING (user_id = current_setting('app.current_user_id')::uuid)
    WITH CHECK (user_id = current_setting('app.current_user_id')::uuid);

DROP POLICY IF EXISTS sender_admin_owner ON sender_configurations;
CREATE POLICY sender_admin_owner ON sender_configurations
    FOR ALL TO raydar_admin
    USING (user_id = NULLIF(current_setting('app.current_user_id', true), '')::uuid)
    WITH CHECK (user_id = NULLIF(current_setting('app.current_user_id', true), '')::uuid);
DROP POLICY IF EXISTS sender_admin_select ON sender_configurations;
CREATE POLICY sender_admin_select ON sender_configurations
    FOR SELECT TO raydar_admin
    USING (true);
DROP POLICY IF EXISTS sender_admin_delete ON sender_configurations;
CREATE POLICY sender_admin_delete ON sender_configurations
    FOR DELETE TO raydar_admin
    USING (true);

-- template_submissions
DROP POLICY IF EXISTS tsub_owner ON template_submissions;
CREATE POLICY tsub_owner ON template_submissions
    FOR ALL TO raydar_app
    USING (user_id = current_setting('app.current_user_id')::uuid)
    WITH CHECK (user_id = current_setting('app.current_user_id')::uuid);

DROP POLICY IF EXISTS tsub_admin_owner ON template_submissions;
CREATE POLICY tsub_admin_owner ON template_submissions
    FOR ALL TO raydar_admin
    USING (user_id = NULLIF(current_setting('app.current_user_id', true), '')::uuid)
    WITH CHECK (user_id = NULLIF(current_setting('app.current_user_id', true), '')::uuid);
DROP POLICY IF EXISTS tsub_admin_select ON template_submissions;
CREATE POLICY tsub_admin_select ON template_submissions
    FOR SELECT TO raydar_admin
    USING (true);
DROP POLICY IF EXISTS tsub_admin_delete ON template_submissions;
CREATE POLICY tsub_admin_delete ON template_submissions
    FOR DELETE TO raydar_admin
    USING (true);

-- tsub_admin_owner above only lets admin write rows it owns itself
-- (app.current_user_id set to the admin's own id). AdminApprove/AdminReject
-- update another user's submission row while acting as raydar_admin with no
-- current_user_id set — that matches no USING clause without this policy.
-- Verified live: admin UPDATE on another user's row raised "new row violates
-- row-level security policy" before this policy existed.
DROP POLICY IF EXISTS tsub_admin_update ON template_submissions;
CREATE POLICY tsub_admin_update ON template_submissions
    FOR UPDATE TO raydar_admin
    USING (true)
    WITH CHECK (true);

-- template_submission_emails: indirect ownership via parent submission.
-- No UPDATE policy on purpose - rows are append-only after redaction.
DROP POLICY IF EXISTS tsub_email_owner ON template_submission_emails;
CREATE POLICY tsub_email_owner ON template_submission_emails
    FOR SELECT TO raydar_app
    USING (
        EXISTS (
            SELECT 1 FROM template_submissions ts
            WHERE ts.id = template_submission_emails.submission_id
              AND ts.user_id = current_setting('app.current_user_id')::uuid
        )
    );

DROP POLICY IF EXISTS tsub_email_insert ON template_submission_emails;
CREATE POLICY tsub_email_insert ON template_submission_emails
    FOR INSERT TO raydar_app
    WITH CHECK (
        EXISTS (
            SELECT 1 FROM template_submissions ts
            WHERE ts.id = template_submission_emails.submission_id
              AND ts.user_id = current_setting('app.current_user_id')::uuid
        )
    );

DROP POLICY IF EXISTS tsub_email_delete ON template_submission_emails;
CREATE POLICY tsub_email_delete ON template_submission_emails
    FOR DELETE TO raydar_app
    USING (
        EXISTS (
            SELECT 1 FROM template_submissions ts
            WHERE ts.id = template_submission_emails.submission_id
              AND ts.user_id = current_setting('app.current_user_id')::uuid
        )
    );

DROP POLICY IF EXISTS tsub_email_admin_insert ON template_submission_emails;
CREATE POLICY tsub_email_admin_insert ON template_submission_emails
    FOR INSERT TO raydar_admin
    WITH CHECK (
        EXISTS (
            SELECT 1 FROM template_submissions ts
            WHERE ts.id = template_submission_emails.submission_id
              AND ts.user_id = NULLIF(current_setting('app.current_user_id', true), '')::uuid
        )
    );
-- tsub_email_admin_select and tsub_email_admin_delete (owner-scoped, same
-- shape as _insert above) are deliberately not created here: permissive
-- policies OR together, and _bypass_select / _bypass_delete below already
-- grant unconditional SELECT/DELETE, so an owner-scoped version underneath
-- them would never add a row neither already matches.
DROP POLICY IF EXISTS tsub_email_admin_bypass_select ON template_submission_emails;
CREATE POLICY tsub_email_admin_bypass_select ON template_submission_emails
    FOR SELECT TO raydar_admin
    USING (true);
DROP POLICY IF EXISTS tsub_email_admin_bypass_delete ON template_submission_emails;
CREATE POLICY tsub_email_admin_bypass_delete ON template_submission_emails
    FOR DELETE TO raydar_admin
    USING (true);

-- ----- 000011 (billing): admin already had unconditional read+write -----

DROP POLICY IF EXISTS bwe_admin ON billing_webhook_events;
CREATE POLICY bwe_admin ON billing_webhook_events
    FOR ALL TO raydar_admin
    USING (true)
    WITH CHECK (true);

DROP POLICY IF EXISTS plus_ent_owner ON plus_entitlements;
CREATE POLICY plus_ent_owner ON plus_entitlements
    FOR ALL TO raydar_app
    USING (user_id = current_setting('app.current_user_id')::uuid)
    WITH CHECK (user_id = current_setting('app.current_user_id')::uuid);
DROP POLICY IF EXISTS plus_ent_admin ON plus_entitlements;
CREATE POLICY plus_ent_admin ON plus_entitlements
    FOR ALL TO raydar_admin
    USING (true)
    WITH CHECK (true);

-- ----- 000012 (notifications): admin already had unconditional read+write -----

DROP POLICY IF EXISTS notifications_owner ON notifications;
CREATE POLICY notifications_owner ON notifications
    FOR ALL TO raydar_app
    USING (user_id = current_setting('app.current_user_id')::uuid)
    WITH CHECK (user_id = current_setting('app.current_user_id')::uuid);
DROP POLICY IF EXISTS notifications_admin ON notifications;
CREATE POLICY notifications_admin ON notifications
    FOR ALL TO raydar_admin
    USING (true)
    WITH CHECK (true);

DROP POLICY IF EXISTS nd_owner ON notification_deliveries;
CREATE POLICY nd_owner ON notification_deliveries
    FOR ALL TO raydar_app
    USING (
        EXISTS (
            SELECT 1 FROM notifications n
            WHERE n.id = notification_deliveries.notification_id
              AND n.user_id = current_setting('app.current_user_id')::uuid
        )
    )
    WITH CHECK (
        EXISTS (
            SELECT 1 FROM notifications n
            WHERE n.id = notification_deliveries.notification_id
              AND n.user_id = current_setting('app.current_user_id')::uuid
        )
    );
DROP POLICY IF EXISTS nd_admin ON notification_deliveries;
CREATE POLICY nd_admin ON notification_deliveries
    FOR ALL TO raydar_admin
    USING (true)
    WITH CHECK (true);
