#!/bin/bash

MIN_DELAY=5   
MAX_DELAY=10  

for file in ../mock-notifications/*.json; do
  now=$(date -u +"%Y-%m-%dT%H:%M:%SZ")
  tmp=$(mktemp)

  jq --arg date "$now" '.created_at = $date' "$file" > "$tmp"

  echo "Sending: $(cat "$tmp")"
  gcloud pubsub topics publish notifications --message "$(cat "$tmp")"

  rm "$tmp"

  # Random wait
  sleep_time=$(( RANDOM % (MAX_DELAY - MIN_DELAY + 1) + MIN_DELAY ))
  echo "Waiting ${sleep_time}s before next notification..."
  sleep $sleep_time
done

echo "All notifications sent!"
