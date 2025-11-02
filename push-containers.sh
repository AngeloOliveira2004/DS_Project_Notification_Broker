#!/usr/bin/env bash
set -e

# -------------------------
# Configurable Variables
# -------------------------
PROJECT_ID="ds-push-notifications-476917"
REGION="europe-west2"
ARTIFACT_REPO="push-notifications"

# Docker tags
BACKEND_IMAGE="${REGION}-docker.pkg.dev/${PROJECT_ID}/${ARTIFACT_REPO}/backend:latest"
MIDDLEWARE_IMAGE="${REGION}-docker.pkg.dev/${PROJECT_ID}/${ARTIFACT_REPO}/middleware:latest"
FRONTEND_IMAGE="${REGION}-docker.pkg.dev/${PROJECT_ID}/${ARTIFACT_REPO}/frontend:latest"
DB_IMAGE="${REGION}-docker.pkg.dev/${PROJECT_ID}/${ARTIFACT_REPO}/db:latest"

# Dockerfile locations
BACKEND_DOCKERFILE="./backend/Dockerfile"
MIDDLEWARE_DOCKERFILE="./middleware/Dockerfile"
FRONTEND_DOCKERFILE="./frontend/Dockerfile"
DB_DOCKERFILE="./db/Dockerfile"

# -------------------------
# Build & Push Functions
# -------------------------
function build_and_push() {
  local IMAGE=$1
  local DOCKERFILE=$2

  echo "Building ${IMAGE} from ${DOCKERFILE} for linux/amd64..."
  docker buildx build --platform linux/amd64 -t "${IMAGE}" -f "${DOCKERFILE}" --no-cache --push .
  echo "✅ ${IMAGE} built and pushed successfully!"
}

# -------------------------
# Main
# -------------------------
build_and_push "${BACKEND_IMAGE}" "${BACKEND_DOCKERFILE}"
build_and_push "${MIDDLEWARE_IMAGE}" "${MIDDLEWARE_DOCKERFILE}"
build_and_push "${FRONTEND_IMAGE}" "${FRONTEND_DOCKERFILE}"
build_and_push "${DB_IMAGE}" "${DB_DOCKERFILE}"

echo "🎉 All images built and pushed for linux/amd64!"
