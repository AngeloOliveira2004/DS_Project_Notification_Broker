package main

import (
	"context"
	"encoding/json"
	"log"
	"myapp/internal/api"
	"myapp/internal/broker"
	"myapp/internal/config"
	"myapp/internal/db"
	"myapp/internal/email"
	"myapp/internal/ws"
	"time"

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
			log.Printf("[Worker] Processing notification for user %s: %s", msg.UserID, string(msg.Payload))

			// Parse payload first to extract type
			var payload struct {
				Type    string `json:"type"`
				Content string `json:"payload"`
				Email   string `json:"email,omitempty"` // optional
			}
			if err := json.Unmarshal(msg.Payload, &payload); err != nil {
				log.Printf("[Worker] Failed to parse payload: %v", err)
				continue
			}

			// Save to Firestore
			docID, err := database.SaveNotification(msg.UserID, msg.Payload, db.NotificationType(payload.Type))
			if err != nil {
				log.Printf("[Worker] Error saving notification: %v", err)
				continue
			}

			wsPayload := map[string]interface{}{
				"id":         docID,
				"type":       payload.Type,
				"payload":    payload.Content,
				"seen":       false,
				"created_at": time.Now().Format(time.RFC3339),
			}
			wsJSON, _ := json.Marshal(wsPayload)

			// Send email if type is email
			if payload.Type == "email" && payload.Email != "" {
				mailCfg := email.Config{
					Host: cfg.MailHost,
					Port: cfg.MailPort,
					User: cfg.MailUser,
					Pass: cfg.MailPass,
					From: cfg.MailFrom,
				}
				subject := "New Notification"
				body := payload.Content
				email.SendEmail(mailCfg, payload.Email, subject, body)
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
