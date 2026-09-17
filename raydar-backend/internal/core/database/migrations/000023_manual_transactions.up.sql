-- Allow hand-entered transactions (iOS Shortcut, in-app quick-add): no source
-- email, no sender configuration. See plans/17-log-a-spend-from-a-shortcut.md.

-- email_message_id: manual entries have none. Replace the table-wide unique
-- constraint with a partial index so dedup still applies to real emails.
ALTER TABLE transactions ALTER COLUMN email_message_id DROP NOT NULL;
ALTER TABLE transactions DROP CONSTRAINT uq_user_email_message;
CREATE UNIQUE INDEX uq_user_email_message ON transactions (user_id, email_message_id)
    WHERE email_message_id IS NOT NULL;

-- sender_configuration_id: manual entries have no sender. Already nullable
-- since 000016_transactions_sender_config_detach — nothing to do here.

-- 'manual' parsing method for hand-entered transactions.
INSERT INTO parsing_methods (code, name) VALUES ('manual', 'Manual Entry') ON CONFLICT DO NOTHING;

-- client_entry_id: idempotency key for the Shortcut / quick-add sheet so a
-- retried POST returns the same row instead of creating a duplicate.
ALTER TABLE transactions ADD COLUMN client_entry_id UUID;
CREATE UNIQUE INDEX uq_user_client_entry ON transactions (user_id, client_entry_id)
    WHERE client_entry_id IS NOT NULL;
