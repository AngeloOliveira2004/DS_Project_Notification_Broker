#!/usr/bin/env bash
set -e

# =====================================================
# Settings
# =====================================================

PROJECT_ID="ds-push-notifications-476917"
REGION="europe-west2"
ARTIFACT_REPO="push-notifications"

# Toggle which containers to push
PUSH_BACKEND=true
PUSH_FRONTEND=false
PUSH_DB=false

# Image names
BACKEND_IMAGE="${REGION}-docker.pkg.dev/${PROJECT_ID}/${ARTIFACT_REPO}/backend:latest"
FRONTEND_IMAGE="${REGION}-docker.pkg.dev/${PROJECT_ID}/${ARTIFACT_REPO}/frontend:latest"
DB_IMAGE="${REGION}-docker.pkg.dev/${PROJECT_ID}/${ARTIFACT_REPO}/db:latest"

# Docker build contexts (NO MORE ROOT CONTEXT)
BACKEND_CONTEXT="./../backend"
FRONTEND_CONTEXT="./../frontend"
DB_CONTEXT="./../db"

# =====================================================
# Function: Build + Push
# =====================================================
function build_and_push() {
  local IMAGE=$1
  local DOCKERFILE=$2
  local CONTEXT=$3

  echo "📦 Building ${IMAGE} from ${DOCKERFILE}..."
  docker buildx build \
    --platform linux/amd64 \
    -t "${IMAGE}" \
    -f "${DOCKERFILE}" \
    --push \
    "${CONTEXT}"

  echo "Successfully pushed: ${IMAGE}"
}

# =====================================================
# Execution
# =====================================================
echo "Starting build & push..."

if [ "$PUSH_BACKEND" = true ]; then
  build_and_push "${BACKEND_IMAGE}" "${BACKEND_CONTEXT}/Dockerfile" "${BACKEND_CONTEXT}"
fi

if [ "$PUSH_FRONTEND" = true ]; then
  build_and_push "${FRONTEND_IMAGE}" "${FRONTEND_CONTEXT}/Dockerfile" "${FRONTEND_CONTEXT}"
fi

if [ "$PUSH_DB" = true ]; then
  build_and_push "${DB_IMAGE}" "${DB_CONTEXT}/Dockerfile" "${DB_CONTEXT}"
fi

echo ""
echo "All selected images built & pushed!"