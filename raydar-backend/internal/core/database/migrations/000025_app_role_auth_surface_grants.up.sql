-- refresh_tokens/otp_codes/social_identities are gated at the app layer, not
-- RLS (000010), so 000023's NOINHERIT switch left raydar_api's raw pool
-- calls on these tables with no grant path. Grant raydar_app instead of
-- raydar_api directly, so access still requires SET LOCAL ROLE per query —
-- no standing privilege on the login role.
GRANT SELECT, INSERT, UPDATE, DELETE ON refresh_tokens, otp_codes, social_identities TO raydar_app;
