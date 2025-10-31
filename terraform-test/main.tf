# ---------------------------
# Middleware Service
# ---------------------------
resource "google_cloud_run_service" "middleware" {
  name     = "notifications-middleware"
  location = var.region

  template {
    spec {
      containers {
        image = var.middleware_image

        # Optional: set environment variables
        # env {
        #   name  = "API_URL"
        #   value = "https://example.com/api"
        # }
      }
    }
  }

  traffic {
    percent         = 100
    latest_revision = true
  }

  autogenerate_revision_name = true
}

# Allow public access to middleware
resource "google_cloud_run_service_iam_member" "middleware_public" {
  location = var.region
  project  = var.project_id
  service  = google_cloud_run_service.middleware.name
  role     = "roles/run.invoker"
  member   = "allUsers"
}

# ---------------------------
# Frontend Service
# ---------------------------
resource "google_cloud_run_service" "frontend" {
  name     = "notifications-frontend"
  location = var.region

  template {
    spec {
      containers {
        image = var.frontend_image

        # Optional: set environment variables
        # env {
        #   name  = "API_URL"
        #   value = "https://example.com/api"
        # }
      }
    }
  }

  traffic {
    percent         = 100
    latest_revision = true
  }

  autogenerate_revision_name = true
}

# Allow public access to frontend
resource "google_cloud_run_service_iam_member" "frontend_public" {
  location = var.region
  project  = var.project_id
  service  = google_cloud_run_service.frontend.name
  role     = "roles/run.invoker"
  member   = "allUsers"
}
