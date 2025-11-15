package db

import (
	"database/sql/driver"
	"encoding/json"
	"fmt"
	"time"
)

// JSONB wraps map[string]any for GORM + Postgres JSONB
type JSONB map[string]any

// Value converts JSONB to []byte for writing to DB
func (j JSONB) Value() (driver.Value, error) {
	return json.Marshal(j)
}

// Scan converts []byte from DB into JSONB
func (j *JSONB) Scan(src interface{}) error {
	bytes, ok := src.([]byte)
	if !ok {
		return fmt.Errorf("failed to scan JSONB: %v", src)
	}
	return json.Unmarshal(bytes, j)
}

// NotificationType defines the type of notification
type NotificationType string

const (
	Email    NotificationType = "email"
	SMS      NotificationType = "sms"
	Wishlist NotificationType = "wishlist"
	Report   NotificationType = "report"
	Delivery NotificationType = "delivery"
)

// Notification represents a notification record
type Notification struct {
	ID        uint             `gorm:"primaryKey" json:"id"`
	UserID    string           `gorm:"not null" json:"user_id"`
	Type      NotificationType `gorm:"type:notification_type;not null;default:'push'" json:"type"`
	Payload   string           `gorm:"type:text" json:"payload"`
	Seen      bool             `gorm:"default:false" json:"seen"`
	CreatedAt time.Time        `gorm:"autoCreateTime" json:"created_at"`
}

// Preferences represents user preferences stored as JSONB
type Preferences struct {
	ID     uint   `gorm:"primaryKey" json:"id"`
	UserID string `gorm:"not null" json:"user_id"`
	Data   JSONB  `gorm:"type:jsonb;default:'{}'" json:"data"` // map for JSONB
}
