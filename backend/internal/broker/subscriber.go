package broker

import (
    "context"
    "encoding/json"
    "log"
    "myapp/internal/config"
    "myapp/internal/db"

    pubsub "cloud.google.com/go/pubsub"
)

// NotificationMessage represents a parsed, validated notification ready for processing
type NotificationMessage struct {
    UserID string
    Notif  db.Notification
}

// StartSubscriber continuously listens to the Pub/Sub topic and sends messages to notificationCh
func StartSubscriber(ctx context.Context, cfg *config.Config, notificationCh chan<- NotificationMessage, client *pubsub.Client) {
    subName := "notifications-sub" // subscription name

    sub := client.Subscription(subName)
    log.Printf("[Broker] Listening on subscription %s", subName)

    err := sub.Receive(ctx, func(ctx context.Context, msg *pubsub.Message) {
        log.Printf("[Broker] Received raw message: %s", string(msg.Data))

        // Attempt to parse into db.Notification
        var notif db.Notification
        if err := json.Unmarshal(msg.Data, &notif); err != nil {
            log.Printf("[Broker] Invalid notification JSON, skipping. Error: %v", err)
            msg.Ack()
            return
        }

        // Validate required fields
        if notif.UserID == "" || notif.Type == "" || notif.Payload == "" || notif.CreatedAt.IsZero() {
            log.Printf("[Broker] Invalid notification, missing required fields: %+v", notif)
            msg.Ack()
            return
        }

        // Forward to processing channel
        notificationCh <- NotificationMessage{
            UserID: notif.UserID,
            Notif:  notif,
        }

        msg.Ack()
    })

    if err != nil {
        log.Printf("[Broker] Error receiving messages: %v", err)
    }
}