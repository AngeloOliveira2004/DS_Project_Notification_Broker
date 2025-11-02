# Create Artifact Registry repo
resource "google_artifact_registry_repository" "repo" {
  location      = var.region
  repository_id = var.artifact_repo
  format        = "DOCKER"
  description   = "Docker images for notifications app"

  lifecycle {
    create_before_destroy = true
  }
}

# Backend Service
resource "google_cloud_run_v2_service" "backend" {
  name     = "notifications-backend"
  location = var.region

  template {
      containers {
        image = "${var.region}-docker.pkg.dev/${var.project_id}/${var.artifact_repo}/backend:latest"

        ports {
          name           = "h2c"
          container_port = 8080
        }

        env {
          name  = "DB_USER"
          value = "user"
        }
        env {
          name  = "DB_PASSWORD"
          value = "password"
        }
        env {
          name  = "DB_HOST"
          value = google_sql_database_instance.postgres.connection_name
        }
        env {
          name  = "DB_PORT"
          value = "5432"
        }
        env {
          name  = "DB_NAME"
          value = "notifications"
        }
        env {
          name  = "MAILTRAP_HOST"
          value = var.mailtrap_host
        }
        env {
          name  = "MAILTRAP_PORT"
          value = var.mailtrap_port
        }
        env {
          name  = "MAILTRAP_USER"
          value = var.mailtrap_user
        }
        env {
          name  = "MAILTRAP_PASS"
          value = var.mailtrap_pass
        }
      }
  }
}

# Middleware Service
resource "google_cloud_run_service" "middleware" {
  name     = "notifications-middleware"
  location = var.region

  template {
    spec {
      containers {
        image = "${var.region}-docker.pkg.dev/${var.project_id}/${var.artifact_repo}/middleware:latest"
        env {
          name  = "BACKEND_HOST"
          value = google_cloud_run_v2_service.backend.uri
        }

      }
    }
  }

  autogenerate_revision_name = true
}

# Frontend Service
resource "google_cloud_run_service" "frontend" {
  name     = "notifications-frontend"
  location = var.region

  template {
    spec {
      containers {
        image = "${var.region}-docker.pkg.dev/${var.project_id}/${var.artifact_repo}/frontend:latest"

        env {
          name  = "VITE_MIDDLEWARE_URL"
          value = google_cloud_run_service.middleware.status[0].url
        }
      }
    }
  }

  autogenerate_revision_name = true
}

# Database (Cloud SQL Postgres)
resource "google_sql_database_instance" "postgres" {
  name             = "notifications-db"
  database_version = "POSTGRES_15"
  region           = var.region

  settings {
    tier = "db-f1-micro"
  }
}

resource "google_sql_user" "db_user" {
  name     = "user"
  instance = google_sql_database_instance.postgres.name
  password = "password"
}

resource "google_sql_database" "notifications" {
  name     = "notifications"
  instance = google_sql_database_instance.postgres.name
}

data "google_iam_policy" "noauth" {
  binding {
    role    = "roles/run.invoker"
    members = ["allUsers"]
  }
}

resource "google_cloud_run_service_iam_policy" "noauth" {
  location    = google_cloud_run_service.frontend.location
  project     = var.project_id
  service     = google_cloud_run_service.frontend.name
  policy_data = data.google_iam_policy.noauth.policy_data
}

resource "google_cloud_run_service_iam_policy" "middleware_noauth" {
  location    = google_cloud_run_service.middleware.location
  project     = var.project_id
  service     = google_cloud_run_service.middleware.name
  policy_data = data.google_iam_policy.noauth.policy_data
}

resource "google_cloud_run_service_iam_policy" "backend_noauth" {
  location    = google_cloud_run_v2_service.backend.location
  project     = var.project_id
  service     = google_cloud_run_v2_service.backend.name
  policy_data = data.google_iam_policy.noauth.policy_data
}