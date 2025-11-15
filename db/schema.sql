CREATE TYPE notification_type AS ENUM ('email', 'sms', 'wishlist', 'report', 'delivery');


CREATE TABLE notifications (
    id SERIAL PRIMARY KEY,
    user_id INT NOT NULL,
    type notification_type NOT NULL DEFAULT 'push',
    payload TEXT,
    seen BOOLEAN DEFAULT FALSE,
    created_at TIMESTAMPTZ DEFAULT NOW()
);

CREATE INDEX idx_notifications_user_id ON notifications(user_id);

CREATE TABLE preferences (
    id SERIAL PRIMARY KEY,
    user_id INT NOT NULL,
    data JSONB NOT NULL DEFAULT '{}'::jsonb
);

CREATE INDEX idx_preferences_user_id ON preferences(user_id);

INSERT INTO preferences (user_id, data)
VALUES
    (1, '{"email_notifications": true, "push_notifications": true, "sound_enabled": false, "language": "en"}'),
    (2, '{"email_notifications": false, "push_notifications": true, "sound_enabled": true, "language": "pt"}'),
    (3, '{"email_notifications": true, "push_notifications": false, "sound_enabled": true, "language": "fr"}');

INSERT INTO notifications (user_id, type, payload, seen)
VALUES
    (1, 'whislist', 'New bid on your auction #42', false),
    (1, 'email', 'Your password was changed successfully', false),
    (2, 'sms', 'Auction #57 has ended. You won!', false),
    (2, 'report', 'New message from user Carol', false),
    (3, 'email', 'Weekly summary: 3 new offers on your items', false),
    (3, 'report', 'System maintenance scheduled for tomorrow', false);