#!/bin/sh
set -e

echo "⏳ Waiting for Pub/Sub emulator to start..."
sleep 5

# Environment variables (optional fallback defaults)
PROJECT_ID="${PUBSUB_PROJECT_ID:-myproject}"
EMULATOR_HOST="${PUBSUB_EMULATOR_HOST:-localhost:8085}"

echo "📡 Creating topic and subscription in emulator at $EMULATOR_HOST (project: $PROJECT_ID)"

# Create topic
curl -s -X PUT "http://${EMULATOR_HOST}/v1/projects/${PROJECT_ID}/topics/notification" \
  -H "Content-Type: application/json" \
  -d '{}' \
  && echo "✅ Topic 'notification' created (or already exists)" \
  || echo "⚠️ Failed to create topic"

# Create subscription
curl -s -X PUT "http://${EMULATOR_HOST}/v1/projects/${PROJECT_ID}/subscriptions/notifications-sub" \
  -H "Content-Type: application/json" \
  -d "{\"topic\": \"projects/${PROJECT_ID}/topics/notification\"}" \
  && echo "✅ Subscription 'notifications-sub' created (or already exists)" \
  || echo "⚠️ Failed to create subscription"

echo "✅ Pub/Sub emulator initialized successfully!"