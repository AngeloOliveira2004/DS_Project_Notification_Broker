package broker

import (
	"context"
	"encoding/json"
	"log"
	"myapp/internal/config"

	pubsub "cloud.google.com/go/pubsub"
)

// NotificationMessage represents a parsed message from Pub/Sub
type NotificationMessage struct {
	UserID  string
	Payload []byte
}

// StartSubscriber continuously listens to the Pub/Sub topic and sends messages to notificationCh
func StartSubscriber(ctx context.Context, cfg *config.Config, notificationCh chan<- NotificationMessage, client *pubsub.Client) {
	subName := "notifications-sub" // subscription name, fixed

	sub := client.Subscription(subName)
	log.Printf("[Broker] Listening on subscription %s", subName)

	// Receive blocks until ctx is canceled
	err := sub.Receive(ctx, func(ctx context.Context, msg *pubsub.Message) {
		log.Printf("[Broker] Received message: %s", string(msg.Data))

		userID := parseUserID(msg.Data)
		notificationCh <- NotificationMessage{
			UserID:  userID,
			Payload: msg.Data,
		}

		msg.Ack()
	})

	if err != nil {
		log.Printf("[Broker] Error receiving messages: %v", err)
	}
}

// parseUserID extracts the user_id from the message payload
func parseUserID(data []byte) string {
	var msg struct {
		UserID string `json:"user_id"`
	}

	if err := json.Unmarshal(data, &msg); err != nil {
		log.Printf("[Broker] Failed to parse user_id: %v", err)
		return ""
	}

	return msg.UserID
}
