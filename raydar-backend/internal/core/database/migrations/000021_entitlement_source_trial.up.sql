-- Allow a server-granted card-less trial row alongside the existing 'paid'
-- source. UNIQUE(user_id, source) already permits one of each per user.

ALTER TABLE plus_entitlements DROP CONSTRAINT plus_entitlements_source_check;
ALTER TABLE plus_entitlements ADD CONSTRAINT plus_entitlements_source_check
    CHECK (source IN ('paid', 'trial'));
