-- Login role for the API, distinct from the superuser/BYPASSRLS owner role
-- DATABASE_URL points at today. NOINHERIT means membership in raydar_app
-- grants nothing until a session does SET LOCAL ROLE inside a tx — an
-- unwrapped query fails loud ("permission denied") instead of reading every
-- tenant's rows.
--
-- PASSWORD NULL: no credential in git. Ops sets the real one out-of-band via
-- ALTER ROLE; locally run scripts/dev-db-role.sh once after this migration.
DO $$
BEGIN
    IF NOT EXISTS (SELECT FROM pg_roles WHERE rolname = 'raydar_api') THEN
        CREATE ROLE raydar_api LOGIN NOINHERIT PASSWORD NULL;
    END IF;
END $$;

GRANT raydar_app TO raydar_api;

-- raydar_api owns nothing and gets no direct table grants — only the
-- membership above, which NOINHERIT keeps dormant until SET LOCAL ROLE.
