-- Serves LastNotifiedAt: WHERE user_id = $1 AND category = $2 ORDER BY created_at DESC LIMIT 1.
-- Backs frequency-cap checks (e.g. the background new-transactions alert).
CREATE INDEX idx_notifications_user_category_recent
    ON notifications (user_id, category, created_at DESC);
