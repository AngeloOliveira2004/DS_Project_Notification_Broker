variable "project_id" {
  description = "GCP project ID"
  type        = string
}

variable "pub_sub_id" {
  description = "Global GCP Pub/Sub ID"
  type        = string
}

variable "region" {
  description = "GCP region"
  type        = string
  default     = "europe-west2"
}

variable "backend_image" {
  description = "Container image URL for backend"
  type        = string
}

variable "frontend_image" {
  description = "Container image URL for frontend"
  type        = string
}