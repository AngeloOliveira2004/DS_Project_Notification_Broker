package broker

import (
	"context"
	"log"

	"myapp/internal/config"
	"myapp/internal/db"
	notifpb "myapp/proto"

	pubsub "cloud.google.com/go/pubsub"
	"google.golang.org/protobuf/proto"
)

// NotificationMessage carries the validated notification to processing
type NotificationMessage struct {
	UserID string
	Notif  db.Notification
}

// StartSubscriber listens to Pub/Sub and decodes protobuf messages
func StartSubscriber(ctx context.Context, cfg *config.Config, notificationCh chan<- NotificationMessage, client *pubsub.Client) {
	subName := "notifications-sub"

	sub := client.Subscription(subName)
	log.Printf("[Broker] Listening on subscription %s", subName)

	err := sub.Receive(ctx, func(ctx context.Context, msg *pubsub.Message) {
		log.Printf("[Broker] Received protobuf message (%d bytes)", len(msg.Data))

		// 1. Decode protobuf into notifpb.Notification
		var pb notifpb.NotificationMessage
		if err := proto.Unmarshal(msg.Data, &pb); err != nil {
			log.Printf("[Broker] Failed to decode protobuf: %v", err)
			msg.Ack()
			return
		}

		// 2. Validate required fields (protobuf doesn't enforce)
		if pb.UserId == "" || pb.Type == "" || pb.Payload == "" || pb.CreatedAt == "" {
			log.Printf("[Broker] Invalid fields in protobuf message user_id=%s type=%s payload=%s created_at=%s", pb.UserId, pb.Type, pb.Payload, pb.CreatedAt)
			msg.Ack()
			return
		}

		// 3. Convert protobuf message → db.Notification
		notif := db.Notification{
			UserID:    pb.UserId,
			Type:      db.NotificationType(pb.Type),
			Title:     pb.Title,
			Payload:   pb.Payload,
			Hyperlink: pb.Hyperlink,
			CreatedAt: db.ParseTimestamp(pb.CreatedAt),
		}

		// 4. Forward to processing channel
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
