project_id = "ds-push-notifications-476811"
region     = "europe-west2"

# Docker Images (from Artifact Registry or GCR)
backend_docker_image     = "push-notifications/ds-push-notifications-476811/backend:latest"
frontend_docker_image    = "push-notifications/ds-push-notifications-476811/frontend:latest"
middleware_docker_image  = "push-notifications/ds-push-notifications-476811/middleware:latest"
db_docker_image  = "push-notifications/ds-push-notifications-476811/db:latest"


# Database
db_instance_name = "notifications_db"
db_name          = "notifications"
db_user          = "user"
db_password      = "password"
