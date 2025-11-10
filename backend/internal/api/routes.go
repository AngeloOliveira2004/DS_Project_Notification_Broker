package api

import "github.com/gin-gonic/gin"

// RegisterRoutes sets up the REST API endpoints
func RegisterRoutes(router *gin.Engine, handlers *Handlers) {
	router.GET("/:user_id/notifications", handlers.GetAllNotifications)
	router.GET("/:user_id/notifications/unseen", handlers.GetUnseenNotifications)
	router.PATCH("/:user_id/notifications/:notification_id/seen", handlers.MarkNotificationSeen)
	router.GET("/:user_id/preferences", handlers.GetPreferences)
	router.PATCH("/:user_id/preferences", handlers.UpdatePreferences)
}
