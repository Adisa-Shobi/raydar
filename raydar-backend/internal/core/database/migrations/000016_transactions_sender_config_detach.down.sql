DELETE FROM transactions WHERE sender_configuration_id IS NULL;
ALTER TABLE transactions DROP CONSTRAINT transactions_sender_configuration_id_fkey;
ALTER TABLE transactions
    ADD CONSTRAINT transactions_sender_configuration_id_fkey
    FOREIGN KEY (sender_configuration_id) REFERENCES sender_configurations(id);
ALTER TABLE transactions ALTER COLUMN sender_configuration_id SET NOT NULL;
