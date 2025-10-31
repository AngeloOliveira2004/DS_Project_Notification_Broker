variable "frontend_image" {
  description = "Full image path for the frontend Docker image"
  type        = string
}

variable "middleware_image" {
  description = "Full image path for the middleware Docker image"
  type        = string
}

variable "project_id" {
  description = "GCP project ID"
  type        = string
}

variable "region" {
  description = "GCP region"
  type        = string
  default     = "europe-west2"
}
