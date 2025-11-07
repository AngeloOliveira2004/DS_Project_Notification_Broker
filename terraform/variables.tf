variable "project_id" {
  description = "GCP project ID"
  type        = string
}

variable "region" {
  description = "GCP region (e.g., eu-west-1)"
  default     = "europe-west2"
}

variable "artifact_repo" {
  description = "Name of the Artifact Registry repository"
  default     = "push-notifications"
}

variable "backend_docker_image" {
  description = "Full image path for the backend Docker image"
  type        = string
}

variable "frontend_docker_image" {
  description = "Full image path for the frontend Docker image"
  type        = string
}

variable "middleware_docker_image" {
  description = "Full image path for the middleware Docker image"
  type        = string
}

variable "db_docker_image" {
  description = "Full image path for the database Docker image"
  type        = string
}

variable "db_instance_name" {
  description = "Name of the Cloud SQL instance"
  type        = string
}

variable "db_name" {
  description = "Name of the database"
  type        = string

}

variable "db_user" {
  description = "Database username"
  type        = string
}

variable "db_password" {
  description = "Database password"
  type        = string
  sensitive   = true
}

variable "mailtrap_host" {}
variable "mailtrap_port" {}
variable "mailtrap_user" {}
variable "mailtrap_pass" {}

