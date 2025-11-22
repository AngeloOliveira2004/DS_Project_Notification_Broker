-- -----------------------------
-- Types
-- -----------------------------
DO $$
BEGIN
    IF NOT EXISTS (SELECT 1 FROM pg_type WHERE typname = 'notification_type') THEN
        CREATE TYPE notification_type AS ENUM ('email', 'sms', 'wishlist', 'report', 'delivery');
    END IF;
END$$;

-- -----------------------------
-- Tables
-- -----------------------------
CREATE TABLE IF NOT EXISTS preferences (
    id SERIAL PRIMARY KEY,
    user_id INT NOT NULL UNIQUE,
    data JSONB NOT NULL DEFAULT '{}'::jsonb
);

CREATE TABLE IF NOT EXISTS notifications (
    id SERIAL PRIMARY KEY,
    user_id INT NOT NULL,
    type notification_type NOT NULL DEFAULT 'sms',
    payload TEXT,
    seen BOOLEAN DEFAULT FALSE,
    created_at TIMESTAMPTZ DEFAULT NOW()
);

-- -----------------------------
-- Indexes
-- -----------------------------
CREATE INDEX IF NOT EXISTS idx_preferences_user_id ON preferences(user_id);
CREATE INDEX IF NOT EXISTS idx_notifications_user_id ON notifications(user_id);

-- -----------------------------
-- Seed data: preferences
-- -----------------------------
INSERT INTO preferences (user_id, data)
VALUES
    (1, '{"email_notifications": true, "push_notifications": true, "sound_enabled": false, "language": "en"}'),
    (2, '{"email_notifications": false, "push_notifications": true, "sound_enabled": true, "language": "pt"}'),
    (3, '{"email_notifications": true, "push_notifications": false, "sound_enabled": true, "language": "fr"}')
ON CONFLICT (user_id) DO UPDATE SET data = EXCLUDED.data;

-- -----------------------------
-- Seed data: notifications
-- -----------------------------
INSERT INTO notifications (user_id, type, payload, seen)
SELECT * FROM (VALUES
    (1, 'wishlist'::notification_type, 'New bid on your auction #42', false),
    (1, 'email'::notification_type, 'Your password was changed successfully', false),
    (2, 'sms'::notification_type, 'Auction #57 has ended. You won!', false),
    (2, 'report'::notification_type, 'New message from user Carol', false),
    (3, 'email'::notification_type, 'Weekly summary: 3 new offers on your items', false),
    (3, 'report'::notification_type, 'System maintenance scheduled for tomorrow', false)
) AS v(user_id, type, payload, seen)
WHERE NOT EXISTS (
    SELECT 1 FROM notifications n
    WHERE n.user_id = v.user_id AND n.payload = v.payload
);