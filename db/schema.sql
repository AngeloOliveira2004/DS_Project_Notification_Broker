-- Drop table and type if they exist (safe to re-run)
DROP TABLE IF EXISTS notifications CASCADE;
DROP TYPE IF EXISTS notification_type;

-- Create enum for notification type
CREATE TYPE notification_type AS ENUM (
    'message',
    'new_order',
    'wishlist_available',
    'report',
    'seller_new_product',
    'email_update'
);

-- Create notifications table
CREATE TABLE notifications (
    id SERIAL PRIMARY KEY,
    title TEXT NOT NULL,
    read BOOLEAN DEFAULT FALSE,
    date TIMESTAMP NOT NULL DEFAULT NOW(),
    type notification_type NOT NULL,
    user_id INT -- optional, remove comment if you want it mandatory
);

-- Sample inserts
INSERT INTO notifications (title, type, user_id) 
VALUES ('Order #123 has been shipped', 'new_order', 1);

INSERT INTO notifications (title, type, user_id) 
VALUES ('You have a new message', 'message', 2);

INSERT INTO notifications (title, type, user_id)
VALUES ('Wishlist item is now available', 'wishlist_available', 1);

INSERT INTO notifications (title, type, user_id)
VALUES ('New report submitted by user', 'report', 0); -- 0 for admin

INSERT INTO notifications (title, type, user_id)
VALUES ('Seller added a new product', 'seller_new_product', 1);

INSERT INTO notifications (title, type, user_id)
VALUES ('Weekly email update', 'email_update', 1);

INSERT INTO notifications (title, type, user_id)
VALUES ('Weekly email update 1', 'email_update', 1);