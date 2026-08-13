-- 000018_weekly_brief_push_default.up.sql
-- weekly_brief gains push (alongside its existing email) as the default channel:
-- push drives the app-open, email stays as a richer digest backup.

ALTER TABLE users ALTER COLUMN notification_preferences SET DEFAULT '{
    "channels": {
        "large_transaction": {"push": true,  "email": false, "in_app": true},
        "monthly_spending":  {"push": true,  "email": false, "in_app": true},
        "trial":             {"push": true,  "email": true,  "in_app": true},
        "weekly_brief":      {"push": true,  "email": true,  "in_app": true},
        "review_needed":         {"push": false, "email": false, "in_app": true}
    },
    "thresholds": {
        "large_transaction_threshold": 100,
        "monthly_spending_limit": 0
    }
}'::jsonb;

UPDATE users
SET notification_preferences = jsonb_set(notification_preferences, '{channels,weekly_brief,push}', 'true'::jsonb)
WHERE notification_preferences #> '{channels,weekly_brief,push}' = 'false'::jsonb;
