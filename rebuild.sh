#!/bin/bash
set -e

# Stop and remove all containers
docker compose down

# Remove all images
docker compose rm -sf

docker image prune -f

# Build and start everything
docker compose up --build -d