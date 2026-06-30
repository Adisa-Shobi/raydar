-- 000003_create_core_tables.down.sql
-- Drop in reverse dependency order.

DROP TABLE IF EXISTS merchant_category_lookup;
DROP TABLE IF EXISTS transactions;
DROP TABLE IF EXISTS sender_configurations;
DROP TABLE IF EXISTS template_submission_emails;
DROP TABLE IF EXISTS template_submissions;
DROP TABLE IF EXISTS parsing_template_regions;
DROP TABLE IF EXISTS parsing_templates;
DROP TABLE IF EXISTS user_oauth_connections;
DROP TABLE IF EXISTS users;
