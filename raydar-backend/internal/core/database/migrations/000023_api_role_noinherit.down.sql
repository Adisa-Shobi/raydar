REVOKE raydar_app FROM raydar_api;
-- raydar_api owns no objects (no direct grants — see the up migration), but
-- DROP ROLE still fails if a session is holding it open or ownership crept
-- in some other way; DROP OWNED clears both before the drop.
DROP OWNED BY raydar_api;
DROP ROLE IF EXISTS raydar_api;
