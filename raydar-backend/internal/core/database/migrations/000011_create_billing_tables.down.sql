-- Reverse of 000011_create_billing_tables.up.sql.

DROP POLICY IF EXISTS plus_ent_owner ON plus_entitlements;
DROP POLICY IF EXISTS bwe_admin      ON billing_webhook_events;

ALTER TABLE plus_entitlements      NO FORCE ROW LEVEL SECURITY;
ALTER TABLE plus_entitlements      DISABLE  ROW LEVEL SECURITY;
ALTER TABLE billing_webhook_events NO FORCE ROW LEVEL SECURITY;
ALTER TABLE billing_webhook_events DISABLE  ROW LEVEL SECURITY;

REVOKE ALL ON billing_webhook_events, plus_entitlements FROM raydar_app;

-- Triggers and indexes drop with their tables.
DROP TABLE IF EXISTS plus_entitlements;
DROP TABLE IF EXISTS billing_webhook_events;
