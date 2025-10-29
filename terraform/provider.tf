module "backend" {
  source       = "./cloudrun_service"
  service_name = "backend"
  docker_image = "gcr.io/my-project/backend:latest"
}

module "middleware" {
  source       = "./cloudrun_service"
  service_name = "middleware"
  docker_image = "gcr.io/my-project/middleware:latest"
}