-- Drop the admin-role policies and restore the original OR-admin/NULLIF
-- policies exactly as they were in 000010-000012.

DROP POLICY IF EXISTS tsub_email_admin_bypass_delete ON template_submission_emails;
DROP POLICY IF EXISTS tsub_email_admin_bypass_select ON template_submission_emails;
DROP POLICY IF EXISTS tsub_email_admin_delete         ON template_submission_emails; -- pre-existing on envs migrated before this policy was retired as dead
DROP POLICY IF EXISTS tsub_email_admin_insert         ON template_submission_emails;
DROP POLICY IF EXISTS tsub_email_admin_select         ON template_submission_emails; -- pre-existing on envs migrated before this policy was retired as dead
DROP POLICY IF EXISTS tsub_admin_update      ON template_submissions;
DROP POLICY IF EXISTS tsub_admin_delete      ON template_submissions;
DROP POLICY IF EXISTS tsub_admin_select      ON template_submissions;
DROP POLICY IF EXISTS tsub_admin_owner       ON template_submissions;
DROP POLICY IF EXISTS sender_admin_delete    ON sender_configurations;
DROP POLICY IF EXISTS sender_admin_select    ON sender_configurations;
DROP POLICY IF EXISTS sender_admin_owner     ON sender_configurations;
DROP POLICY IF EXISTS txn_admin_delete       ON transactions;
DROP POLICY IF EXISTS txn_admin_select       ON transactions;
DROP POLICY IF EXISTS txn_admin_owner        ON transactions;
DROP POLICY IF EXISTS uoc_admin_delete       ON user_oauth_connections;
DROP POLICY IF EXISTS uoc_admin_select       ON user_oauth_connections;
DROP POLICY IF EXISTS uoc_admin_owner        ON user_oauth_connections;
DROP POLICY IF EXISTS users_admin_delete     ON users;
DROP POLICY IF EXISTS users_admin_select     ON users;
DROP POLICY IF EXISTS users_admin_owner      ON users;
DROP POLICY IF EXISTS nd_admin               ON notification_deliveries;
DROP POLICY IF EXISTS notifications_admin    ON notifications;
DROP POLICY IF EXISTS plus_ent_admin         ON plus_entitlements;
DROP POLICY IF EXISTS bwe_admin              ON billing_webhook_events;

DROP POLICY nd_owner ON notification_deliveries;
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

DROP POLICY notifications_owner ON notifications;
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

DROP POLICY plus_ent_owner ON plus_entitlements;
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

CREATE POLICY bwe_admin ON billing_webhook_events
    FOR ALL TO raydar_app
    USING (current_setting('app.is_admin', true) = 'true')
    WITH CHECK (current_setting('app.is_admin', true) = 'true');

DROP POLICY tsub_email_delete ON template_submission_emails;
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

DROP POLICY tsub_email_insert ON template_submission_emails;
CREATE POLICY tsub_email_insert ON template_submission_emails
    FOR INSERT TO raydar_app
    WITH CHECK (
        EXISTS (
            SELECT 1 FROM template_submissions ts
            WHERE ts.id = template_submission_emails.submission_id
              AND ts.user_id = NULLIF(current_setting('app.current_user_id', true), '')::uuid
        )
    );

DROP POLICY tsub_email_owner ON template_submission_emails;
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

DROP POLICY tsub_owner ON template_submissions;
CREATE POLICY tsub_owner ON template_submissions
    FOR ALL TO raydar_app
    USING (
        user_id = NULLIF(current_setting('app.current_user_id', true), '')::uuid
        OR current_setting('app.is_admin', true) = 'true'
    )
    WITH CHECK (user_id = NULLIF(current_setting('app.current_user_id', true), '')::uuid);

DROP POLICY sender_owner ON sender_configurations;
CREATE POLICY sender_owner ON sender_configurations
    FOR ALL TO raydar_app
    USING (
        user_id = NULLIF(current_setting('app.current_user_id', true), '')::uuid
        OR current_setting('app.is_admin', true) = 'true'
    )
    WITH CHECK (user_id = NULLIF(current_setting('app.current_user_id', true), '')::uuid);

DROP POLICY txn_owner ON transactions;
CREATE POLICY txn_owner ON transactions
    FOR ALL TO raydar_app
    USING (
        user_id = NULLIF(current_setting('app.current_user_id', true), '')::uuid
        OR current_setting('app.is_admin', true) = 'true'
    )
    WITH CHECK (user_id = NULLIF(current_setting('app.current_user_id', true), '')::uuid);

DROP POLICY uoc_owner ON user_oauth_connections;
CREATE POLICY uoc_owner ON user_oauth_connections
    FOR ALL TO raydar_app
    USING (
        user_id = NULLIF(current_setting('app.current_user_id', true), '')::uuid
        OR current_setting('app.is_admin', true) = 'true'
    )
    WITH CHECK (user_id = NULLIF(current_setting('app.current_user_id', true), '')::uuid);

DROP POLICY users_self ON users;
CREATE POLICY users_self ON users
    FOR ALL TO raydar_app
    USING (
        id = NULLIF(current_setting('app.current_user_id', true), '')::uuid
        OR current_setting('app.is_admin', true) = 'true'
    )
    WITH CHECK (id = NULLIF(current_setting('app.current_user_id', true), '')::uuid);

ALTER DEFAULT PRIVILEGES IN SCHEMA public REVOKE SELECT ON TABLES FROM raydar_admin;
ALTER DEFAULT PRIVILEGES IN SCHEMA public REVOKE USAGE, SELECT ON SEQUENCES FROM raydar_admin;

REVOKE raydar_admin FROM raydar_api;

REVOKE SELECT ON admin_allowlist FROM raydar_admin;
REVOKE SELECT, INSERT, UPDATE, DELETE ON parsing_templates, parsing_template_regions FROM raydar_admin;
REVOKE SELECT, INSERT ON parsing_failures FROM raydar_admin;
REVOKE SELECT ON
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
FROM raydar_admin;
REVOKE SELECT, INSERT, UPDATE, DELETE ON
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
FROM raydar_admin;
REVOKE USAGE, SELECT ON ALL SEQUENCES IN SCHEMA public FROM raydar_admin;
REVOKE USAGE ON SCHEMA public FROM raydar_admin;

DROP ROLE IF EXISTS raydar_admin;
