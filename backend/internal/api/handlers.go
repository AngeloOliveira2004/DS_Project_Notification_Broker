package api

import (
	"log"
	"net/http"
	"github.com/gin-gonic/gin"
)

// Notification API response struct
type Notification struct {
	ID        string `json:"id"`
	Type      string `json:"type"`
	Payload   string `json:"payload"`
	Seen      bool   `json:"seen"`
	CreatedAt string `json:"created_at"`
	Hyperlink string `json:"hyperlink"`
}

// NotificationStore defines the DB operations used by handlers
type NotificationStore interface {
	GetNotifications(userID string) ([]map[string]interface{}, error)
	MarkNotificationSeen(userID, notificationID string) error
	GetPreferences(userID string) (map[string]interface{}, error)
	UpdatePreferences(userID string, prefs map[string]interface{}) error
}

// Handlers holds the DB reference
type Handlers struct {
	DB NotificationStore
}

// GetAllNotifications handles GET /:user_id/notifications
func (h *Handlers) GetAllNotifications(c *gin.Context) {
	userID := c.Param("user_id")
	log.Printf("[API] GET /%s/notifications", userID)

	notifs, err := h.DB.GetNotifications(userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch notifications"})
		return
	}

	var res []Notification
	for _, doc := range notifs {

		createdAt := ""
		if t, ok := doc["created_at"].(interface{ String() string }); ok {
			createdAt = t.String()
		}

		res = append(res, Notification{
			ID:        doc["id"].(string),
			Type:      doc["type"].(string),
			Payload:   doc["payload"].(string),
			Seen:      doc["seen"].(bool),
			Hyperlink: doc["hyperlink"].(string),
			CreatedAt: createdAt,
		})
	}

	c.JSON(http.StatusOK, res)
}

// GetUnseenNotifications handles GET /:user_id/notifications/unseen
func (h *Handlers) GetUnseenNotifications(c *gin.Context) {
	userID := c.Param("user_id")
	log.Printf("[API] GET /%s/notifications/unseen", userID)

	notifs, err := h.DB.GetNotifications(userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch notifications"})
		return
	}

	var unseen []Notification
	for _, doc := range notifs {
		if seen, _ := doc["seen"].(bool); !seen {

			createdAt := ""
			if t, ok := doc["created_at"].(interface{ String() string }); ok {
				createdAt = t.String()
			}

			unseen = append(unseen, Notification{
				ID:        doc["id"].(string),
				Type:      doc["type"].(string),
				Payload:   doc["payload"].(string),
				Seen:      false,
				Hyperlink: doc["hyperlink"].(string),
				CreatedAt: createdAt,
			})
		}
	}

	c.JSON(http.StatusOK, unseen)
}

// MarkNotificationSeen handles PATCH /:user_id/notifications/:notification_id/seen
func (h *Handlers) MarkNotificationSeen(c *gin.Context) {
	userID := c.Param("user_id")
	notifID := c.Param("notification_id")

	log.Printf("[API] PATCH /%s/notifications/%s/seen", userID, notifID)

	if err := h.DB.MarkNotificationSeen(userID, notifID); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to mark notification as seen"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Notification marked as seen"})
}

// GetPreferences handles GET /:user_id/preferences
func (h *Handlers) GetPreferences(c *gin.Context) {
	userID := c.Param("user_id")
	log.Printf("[API] GET /%s/preferences", userID)

	prefs, err := h.DB.GetPreferences(userID)
	if err != nil {
		c.JSON(http.StatusOK, gin.H{}) // no prefs yet → return empty object
		return
	}

	c.JSON(http.StatusOK, prefs)
}

// UpdatePreferences handles PATCH /:user_id/preferences
func (h *Handlers) UpdatePreferences(c *gin.Context) {
	userID := c.Param("user_id")
	log.Printf("[API] PATCH /%s/preferences", userID)

	var prefs map[string]interface{}
	if err := c.BindJSON(&prefs); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if err := h.DB.UpdatePreferences(userID, prefs); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update preferences"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Preferences updated successfully"})
}
