ALTER TABLE transactions ALTER COLUMN sender_configuration_id DROP NOT NULL;
ALTER TABLE transactions DROP CONSTRAINT transactions_sender_configuration_id_fkey;
ALTER TABLE transactions
    ADD CONSTRAINT transactions_sender_configuration_id_fkey
    FOREIGN KEY (sender_configuration_id) REFERENCES sender_configurations(id) ON DELETE SET NULL;
