package api

import (
	"log"
	"net/http"
	"strconv"

	"myapp/internal/db"

	"github.com/gin-gonic/gin"
)

// Notification represents the JSON response for notifications
type Notification struct {
	ID        uint   `json:"id"`
	Type      string `json:"type"`
	Payload   string `json:"payload"`
	Seen      bool   `json:"seen"`
	CreatedAt string `json:"created_at"`
}

// Preferences represents the JSON structure for user preferences
type Preferences struct {
	EmailNotifications bool   `json:"email_notifications"`
	PushNotifications  bool   `json:"push_notifications"`
	SoundEnabled       bool   `json:"sound_enabled"`
	Language           string `json:"language"`
}

// Handlers holds the DB reference
type Handlers struct {
	DB *db.DB
}

// GetAllNotifications handles GET /:user_id/notifications
func (h *Handlers) GetAllNotifications(c *gin.Context) {
	userID := c.Param("user_id")
	log.Printf("[API] GET /%s/notifications received", userID)

	notifs, err := h.DB.GetNotifications(userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch notifications"})
		return
	}

	var res []Notification
	for _, n := range notifs {
		res = append(res, Notification{
			ID:        n.ID,
			Type:      string(n.Type),
			Payload:   n.Payload,
			Seen:      n.Seen,
			CreatedAt: n.CreatedAt.Format("2006-01-02T15:04:05Z07:00"),
		})
	}

	c.JSON(http.StatusOK, res)
}

// GetUnseenNotifications handles GET /:user_id/notifications/unseen
func (h *Handlers) GetUnseenNotifications(c *gin.Context) {
	userID := c.Param("user_id")
	log.Printf("[API] GET /%s/notifications/unseen received", userID)

	notifs, err := h.DB.GetUnseenNotifications(userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch unseen notifications"})
		return
	}

	var res []Notification
	for _, n := range notifs {
		res = append(res, Notification{
			ID:        n.ID,
			Type:      string(n.Type),
			Payload:   n.Payload,
			Seen:      n.Seen,
			CreatedAt: n.CreatedAt.Format("2006-01-02T15:04:05Z07:00"),
		})
	}

	c.JSON(http.StatusOK, res)
}

// MarkNotificationSeen handles PATCH /:user_id/notifications/:notification_id/seen
func (h *Handlers) MarkNotificationSeen(c *gin.Context) {
	notificationID, _ := strconv.Atoi(c.Param("notification_id"))
	userID := c.Param("user_id")
	log.Printf("[API] PATCH /%s/notifications/%d/seen received", userID, notificationID)

	if err := h.DB.MarkNotificationSeen(uint(notificationID)); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to mark notification as seen"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Notification marked as seen"})
}

// GetPreferences handles GET /:user_id/preferences
func (h *Handlers) GetPreferences(c *gin.Context) {
	userID := c.Param("user_id")
	log.Printf("[API] GET /%s/preferences received", userID)

	prefs, err := h.DB.GetPreferences(userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch preferences"})
		return
	}

	c.JSON(http.StatusOK, prefs.Data)
}

// UpdatePreferences handles PATCH /:user_id/preferences
func (h *Handlers) UpdatePreferences(c *gin.Context) {
	userID := c.Param("user_id")
	log.Printf("[API] PATCH /%s/preferences received", userID)

	var prefs map[string]any
	if err := c.BindJSON(&prefs); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	err := h.DB.UpdatePreferences(userID, db.Preferences{
		UserID: userID,
		Data:   prefs,
	})
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update preferences"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Preferences updated successfully"})
}
