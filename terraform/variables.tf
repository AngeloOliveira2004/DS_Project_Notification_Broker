variable "db_url" {
  description = "Database connection string"
  type        = string
  default     = ""
}

variable "backend_url" {
  description = "Backend service URL for middleware"
  type        = string
  default     = ""
}