-- 000019_weekly_brief_push_only.up.sql
-- weekly_brief drops email: no rendered email template exists for it today,
-- and a recurring digest needs a List-Unsubscribe header (domain.MailMessage
-- has none) to ship on email at all. Push+in_app only until both exist.

ALTER TABLE users ALTER COLUMN notification_preferences SET DEFAULT '{
    "channels": {
        "large_transaction": {"push": true,  "email": false, "in_app": true},
        "monthly_spending":  {"push": true,  "email": false, "in_app": true},
        "trial":             {"push": true,  "email": true,  "in_app": true},
        "weekly_brief":      {"push": true,  "email": false, "in_app": true},
        "review_needed":         {"push": false, "email": false, "in_app": true}
    },
    "thresholds": {
        "large_transaction_threshold": 100,
        "monthly_spending_limit": 0
    }
}'::jsonb;

UPDATE users
SET notification_preferences = jsonb_set(
    notification_preferences, '{channels,weekly_brief}',
    '{"push": true, "email": false, "in_app": true}'::jsonb)
WHERE notification_preferences #> '{channels,weekly_brief}'
    = '{"push": true, "email": true, "in_app": true}'::jsonb;
