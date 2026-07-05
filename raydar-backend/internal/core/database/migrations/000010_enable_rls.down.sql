-- Reverse of 000010_enable_rls.up.sql.

DROP POLICY IF EXISTS users_self            ON users;
DROP POLICY IF EXISTS uoc_owner             ON user_oauth_connections;
DROP POLICY IF EXISTS txn_owner             ON transactions;
DROP POLICY IF EXISTS sender_owner          ON sender_configurations;
DROP POLICY IF EXISTS tsub_owner            ON template_submissions;
DROP POLICY IF EXISTS tsub_email_owner      ON template_submission_emails;
DROP POLICY IF EXISTS tsub_email_insert     ON template_submission_emails;
DROP POLICY IF EXISTS tsub_email_delete     ON template_submission_emails;

ALTER TABLE users                      NO FORCE ROW LEVEL SECURITY;
ALTER TABLE users                      DISABLE  ROW LEVEL SECURITY;
ALTER TABLE user_oauth_connections     NO FORCE ROW LEVEL SECURITY;
ALTER TABLE user_oauth_connections     DISABLE  ROW LEVEL SECURITY;
ALTER TABLE transactions               NO FORCE ROW LEVEL SECURITY;
ALTER TABLE transactions               DISABLE  ROW LEVEL SECURITY;
ALTER TABLE sender_configurations      NO FORCE ROW LEVEL SECURITY;
ALTER TABLE sender_configurations      DISABLE  ROW LEVEL SECURITY;
ALTER TABLE template_submissions       NO FORCE ROW LEVEL SECURITY;
ALTER TABLE template_submissions       DISABLE  ROW LEVEL SECURITY;
ALTER TABLE template_submission_emails NO FORCE ROW LEVEL SECURITY;
ALTER TABLE template_submission_emails DISABLE  ROW LEVEL SECURITY;

REVOKE ALL ON
    users,
    user_oauth_connections,
    transactions,
    sender_configurations,
    template_submissions,
    template_submission_emails,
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
    merchant_category_lookup,
    parsing_failures
FROM raydar_app;

REVOKE ALL ON ALL SEQUENCES IN SCHEMA public FROM raydar_app;
REVOKE USAGE ON SCHEMA public FROM raydar_app;

DO $$
BEGIN
    EXECUTE format('REVOKE raydar_app FROM %I', CURRENT_USER);
END $$;

DROP ROLE IF EXISTS raydar_app;
