package config

import (
	"log"
	"os"
)

// Config holds all application configuration
type Config struct {
	Port        string // HTTP server port
	DatabaseURL string // PostgreSQL connection string

	// Pub/Sub
	PubSubProjectID string
	Topic           string

	// Mailtrap / SMTP
	MailHost string
	MailPort string
	MailUser string
	MailPass string
	MailFrom string
}

// LoadConfig reads environment variables and returns a Config struct
func LoadConfig() *Config {
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	dbURL := os.Getenv("DATABASE_URL")
	if dbURL == "" {
		log.Fatal("DATABASE_URL is required")
	}

	projectID := os.Getenv("PUBSUB_PROJECT_ID")
	if projectID == "" {
		log.Fatal("PUBSUB_PROJECT_ID is required")
	}

	// Hardcoded single topic
	topic := "notifications"

	mailHost := os.Getenv("MAILTRAP_HOST")
	mailPort := os.Getenv("MAILTRAP_PORT")
	mailUser := os.Getenv("MAILTRAP_USER")
	mailPass := os.Getenv("MAILTRAP_PASS")
	mailFrom := os.Getenv("MAILTRAP_FROM")

	return &Config{
		Port:            port,
		DatabaseURL:     dbURL,
		PubSubProjectID: projectID,
		Topic:           topic,
		MailHost:        mailHost,
		MailPort:        mailPort,
		MailUser:        mailUser,
		MailPass:        mailPass,
		MailFrom:        mailFrom,
	}
}
