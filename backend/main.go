package main

import (
	"context"
	"encoding/json"
	"log"
	"myapp/internal/api"
	"myapp/internal/broker"
	"myapp/internal/config"
	"myapp/internal/db"
	"myapp/internal/ws"

	"cloud.google.com/go/pubsub"
	"github.com/gin-gonic/gin"
)

func main() {
	cfg := config.LoadConfig()

	// Firestore client
	database := db.NewDB(cfg.FirebaseProjectID)

	notificationCh := make(chan broker.NotificationMessage, 100)

	ctx := context.Background()

	pubsubClient, err := pubsub.NewClient(ctx, cfg.PubSubProjectID)
	if err != nil {
		log.Fatalf("Failed to create Pub/Sub client: %v", err)
	}
	defer pubsubClient.Close()

	go broker.StartSubscriber(ctx, cfg, notificationCh, pubsubClient)

	wsManager := ws.NewManager()

	go func() {
		for msg := range notificationCh {
			notif := msg.Notif
			log.Printf("[Worker] Processing notification for user %s: %s", msg.UserID, msg.Notif.Payload)

			// Save to Firestore
			docID, err := database.SaveNotification(notif)
			if err != nil {
				log.Printf("[Worker] Error saving notification: %v", err)
				continue
			}

			// Prepare payload for WebSocket
			wsPayload := notif
			wsPayload.ID = docID // assign Firestore doc ID
			wsJSON, _ := json.Marshal(wsPayload)

			// Send email if type is email
			if notif.Type == "email" {
				log.Printf("[Worker] TODO: implement email microservice")
			}

			wsManager.SendMessage(msg.UserID, wsJSON)
		}
	}()

	router := gin.Default()

	// Simple CORS middleware for testing
	router.Use(func(c *gin.Context) {
		c.Writer.Header().Set("Access-Control-Allow-Origin", "*")
		c.Writer.Header().Set("Access-Control-Allow-Methods", "GET, POST, PATCH, OPTIONS")
		c.Writer.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")
		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(204)
			return
		}
		c.Next()
	})

	handlers := &api.Handlers{DB: database}

	router.GET("/ws/:user_id", func(c *gin.Context) {
		userID := c.Param("user_id")
		wsManager.HandleConnection(c.Writer, c.Request, userID)
	})

	api.RegisterRoutes(router, handlers)

	log.Printf("[Server] Running on port %s", cfg.Port)
	if err := router.Run(":" + cfg.Port); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}