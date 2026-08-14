-- Reverse of 000021_entitlement_source_trial.up.sql.
-- Fails if any 'trial' rows exist — delete them first if rolling back.

ALTER TABLE plus_entitlements DROP CONSTRAINT plus_entitlements_source_check;
ALTER TABLE plus_entitlements ADD CONSTRAINT plus_entitlements_source_check
    CHECK (source IN ('paid'));
