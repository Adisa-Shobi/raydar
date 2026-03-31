-- 000006_add_password_hash.up.sql
-- Add nullable password_hash column for custom auth (NULL for social-only accounts).

ALTER TABLE users ADD COLUMN password_hash TEXT;
