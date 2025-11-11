package main

import (
	"context"
	"encoding/json"
	"log"
	"math/rand"
	"os"
	"time"

	pubsub "cloud.google.com/go/pubsub"
)

type NotificationType string

const (
	Email NotificationType = "email"
	SMS   NotificationType = "sms"
	Push  NotificationType = "push"
)

type Notification struct {
	UserID  string           `json:"user_id"`
	Type    NotificationType `json:"type"`
	Payload string           `json:"payload"`
	Date    time.Time        `json:"date"`
}

func main() {
	rand.Seed(time.Now().UnixNano())

	projectID := os.Getenv("PUBSUB_PROJECT_ID")
	if projectID == "" {
		projectID = "myproject"
	}

	pubsubHost := os.Getenv("PUBSUB_EMULATOR_HOST")
	if pubsubHost != "" {
		os.Setenv("PUBSUB_EMULATOR_HOST", pubsubHost)
	}

	ctx := context.Background()

	// Create Pub/Sub client
	client, err := pubsub.NewClient(ctx, projectID)
	if err != nil {
		log.Fatalf("Failed to create Pub/Sub client: %v", err)
	}
	defer client.Close()

	topicName := "notification" // existing topic
	topic := client.Topic(topicName)
	defer topic.Stop()

	// Hard-coded notifications
	messages := []Notification{
		{UserID: "1", Type: Push, Payload: "Notification 1", Date: time.Now()},
		{UserID: "2", Type: Email, Payload: "Notification 2", Date: time.Now()},
		{UserID: "3", Type: SMS, Payload: "Notification 3", Date: time.Now()},
	}

	for _, msg := range messages {
		data, _ := json.Marshal(msg)

		result := topic.Publish(ctx, &pubsub.Message{
			Data: data,
		})

		// Wait for confirmation
		id, err := result.Get(ctx)
		if err != nil {
			log.Printf("Failed to publish message: %v", err)
		} else {
			log.Printf("Sent message with ID: %s, data: %s", id, data)
		}

		// Random sleep 1–3 seconds
		time.Sleep(time.Duration(rand.Intn(3)+1) * time.Second)
	}

	log.Println("All messages sent")
}
