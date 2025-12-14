package db

import (
	"encoding/json"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

func TestNotificationType_Values(t *testing.T) {
	assert.Equal(t, NotificationType("email"), Email)
	assert.Equal(t, NotificationType("sms"), SMS)
	assert.Equal(t, NotificationType("wishlist"), Wishlist)
	assert.Equal(t, NotificationType("report"), Report)
	assert.Equal(t, NotificationType("delivery"), Delivery)
}

func TestNotification_ZeroValue(t *testing.T) {
	var n Notification

	assert.Equal(t, "", n.ID)
	assert.Equal(t, "", n.UserID)
	assert.Equal(t, NotificationType(""), n.Type)
	assert.Equal(t, "", n.Payload)
	assert.False(t, n.Seen)
	assert.True(t, n.CreatedAt.IsZero())
}

func TestNotification_JSONMarshalling(t *testing.T) {
	now := time.Date(2024, 1, 1, 10, 0, 0, 0, time.UTC)

	n := Notification{
		ID:        "n1",
		UserID:    "u1",
		Type:      Email,
		Payload:   "Hello",
		Seen:      false,
		CreatedAt: now,
	}

	data, err := json.Marshal(n)
	assert.NoError(t, err)

	var m map[string]interface{}
	err = json.Unmarshal(data, &m)
	assert.NoError(t, err)

	assert.Equal(t, "n1", m["id"])
	assert.Equal(t, "u1", m["user_id"])
	assert.Equal(t, "email", m["type"])
	assert.Equal(t, "Hello", m["payload"])
	assert.Equal(t, false, m["seen"])
	assert.NotNil(t, m["created_at"])

	// omitempty fields should not exist
	assert.NotContains(t, m, "title")
	assert.NotContains(t, m, "hyperlink")
}

func TestPreferences_JSONMarshalling(t *testing.T) {
	p := Preferences{
		UserID: "user1",
		Data: map[string]interface{}{
			"email": true,
			"sms":   false,
		},
	}

	data, err := json.Marshal(p)
	assert.NoError(t, err)

	var out Preferences
	err = json.Unmarshal(data, &out)
	assert.NoError(t, err)

	assert.Equal(t, "user1", out.UserID)
	assert.Equal(t, true, out.Data["email"])
	assert.Equal(t, false, out.Data["sms"])
}
