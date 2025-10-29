#!/bin/bash
set -e

# Start the original entrypoint in the background
/docker-entrypoint.sh postgres &

# Wait until PostgreSQL is ready
until pg_isready -U "$POSTGRES_USER" -d "$POSTGRES_DB"; do
  echo "Waiting for Postgres to start..."
  sleep 2
done

echo "Postgres is ready. Applying schema..."
psql -U "$POSTGRES_USER" -d "$POSTGRES_DB" -f /docker-entrypoint-initdb.d/schema.sql

echo "Schema applied successfully."

# Keep Postgres running in the foreground
wait