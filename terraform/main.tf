# -----------------------------
# Pub/Sub topic
# -----------------------------
resource "google_pubsub_topic" "notifications" {
  name = "notifications"
}

# -----------------------------
# Pub/Sub subscription
# -----------------------------
resource "google_pubsub_subscription" "notifications_sub" {
  name  = "notifications-sub"
  topic = google_pubsub_topic.notifications.name

  # Optional settings
  ack_deadline_seconds = 20
  retain_acked_messages = false
}

# -----------------------------
# Cloud Run: Backend
# -----------------------------
resource "google_cloud_run_service" "backend" {
  name     = "notifications-backend"
  location = var.region

  template {
    spec {
      containers {
        image = var.backend_image

        env {
          name  = "PUBSUB_PROJECT_ID"
          value = var.project_id
        }

        env {
          name  = "FIREBASE_PROJECT_ID"
          value = var.project_id
        }

        env {
          name  = "MAILTRAP_HOST"
          value = "smtp.mailtrap.io"
        }

        env {
          name  = "MAILTRAP_PORT"
          value = "587"
        }

        env {
          name  = "MAILTRAP_USER"
          value = "your_mailtrap_username"
        }

        env {
          name  = "MAILTRAP_PASS"
          value = "your_mailtrap_password"
        }

        env {
          name  = "MAILTRAP_FROM"
          value = "no-reply@example.com"
        }
      }
    }
  }

  traffic {
    percent         = 100
    latest_revision = true
  }
}

# Allow unauthenticated access
resource "google_cloud_run_service_iam_member" "backend_invoker" {
  service = google_cloud_run_service.backend.name
  location = var.region
  role    = "roles/run.invoker"
  member  = "allUsers"
}

# -----------------------------
# Cloud Run: Frontend
# -----------------------------
resource "google_cloud_run_service" "frontend" {
  name     = "notifications-frontend"
  location = var.region

  template {
    spec {
      containers {
        image = var.frontend_image

        env {
          name  = "VITE_BACKEND_URL"
          value = google_cloud_run_service.backend.status[0].url
        }

        env {
          name  = "VITE_WS_URL"
          value = "${google_cloud_run_service.backend.status[0].url}/ws"
        }

      }
    }
  }

  traffic {
    percent         = 100
    latest_revision = true
  }
}

resource "google_cloud_run_service_iam_member" "frontend_invoker" {
  service = google_cloud_run_service.frontend.name
  location = var.region
  role    = "roles/run.invoker"
  member  = "allUsers"
}