package db

import "time"

// NotificationType defines the type of notification
type NotificationType string

const (
    Email    NotificationType = "email"
    SMS      NotificationType = "sms"
    Wishlist NotificationType = "wishlist"
    Report   NotificationType = "report"
    Delivery NotificationType = "delivery"
)

// Notification represents a Firestore notification document
type Notification struct {
    ID        string           `json:"id" firestore:"id"`
    UserID    string           `json:"user_id" firestore:"user_id"`
    Type      NotificationType `json:"type" firestore:"type"`
    Title     string           `json:"title,omitempty" firestore:"title,omitempty"`
    Payload   string           `json:"payload" firestore:"payload"`
    Hyperlink string           `json:"hyperlink,omitempty" firestore:"hyperlink,omitempty"`
    Seen      bool             `json:"seen" firestore:"seen"`
    CreatedAt time.Time        `json:"created_at" firestore:"created_at"`
}

// Preferences represents Firestore user preferences document
type Preferences struct {
    UserID string                 `json:"user_id" firestore:"user_id"`
    Data   map[string]interface{} `json:"data" firestore:"data"`
}