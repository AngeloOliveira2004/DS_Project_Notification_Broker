#!/bin/bash
set -e

# Stop and remove all containers
docker compose down

# Remove the database volume (replace 'db_data' with your volume name)
docker volume rm -f prototype-61-push-notifications_db_data || true

# Remove all images
docker compose rm -sf

# Remove dangling images
docker image prune -f

# Run go mod tidy in all directories with go.mod
echo "Running 'go mod tidy' in Go modules..."
# Find all directories containing go.mod
for dir in $(find . -name "go.mod" -exec dirname {} \;); do
    echo "Tidying $dir"
    (cd "$dir" && go mod tidy)
done

# Build and start everything
docker compose up --build -d
