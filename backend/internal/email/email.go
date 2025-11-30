package email

import (
	"context"
	"encoding/json"
	"log"

	"cloud.google.com/go/pubsub"
)

// TestSend publishes a test email message to Pub/Sub
func TestSend(ctx context.Context, projectID string) {
	topicID := "email-topic"

	client, err := pubsub.NewClient(ctx, projectID)
	if err != nil {
		log.Printf("[Worker] Failed to create Pub/Sub client: %v", err)
		return
	}
	defer client.Close()

	topic := client.Topic(topicID)

	// Hardcoded test message
	msg := map[string]interface{}{
		"emails":  []string{"test@gmail.com"},
		"subject": "Test Email",
		"body":    "This is a test body",
		"html":    "<b>This is a test HTML body</b>",
	}

	data, err := json.Marshal(msg)
	if err != nil {
		log.Printf("[Worker] Failed to marshal JSON: %v", err)
		return
	}

	result := topic.Publish(ctx, &pubsub.Message{
		Data: data,
	})

	id, err := result.Get(ctx)
	if err != nil {
		log.Printf("[Worker] Failed to publish message: %v", err)
		return
	}

	log.Printf("[Worker] Published test message to topic %s with ID: %s", topicID, id)
}
