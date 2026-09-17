-- email_message_id goes back to NOT NULL, which manual rows cannot satisfy.
CREATE TABLE IF NOT EXISTS archived_manual_transactions (LIKE transactions INCLUDING DEFAULTS);
INSERT INTO archived_manual_transactions SELECT * FROM transactions WHERE parsing_method = 'manual';
DELETE FROM transactions WHERE parsing_method = 'manual';
DELETE FROM parsing_methods WHERE code = 'manual';

DROP INDEX uq_user_client_entry;
ALTER TABLE transactions DROP COLUMN client_entry_id;

DROP INDEX uq_user_email_message;
ALTER TABLE transactions ALTER COLUMN email_message_id SET NOT NULL;
ALTER TABLE transactions ADD CONSTRAINT uq_user_email_message UNIQUE (user_id, email_message_id);
