terraform {
  required_version = ">= 1.7.0"

  required_providers {
    google = {
      source  = "hashicorp/google"
      version = "~> 5.40"
    }
  }
}

provider "google" {
  project = var.project_id
  region  = var.region
}

resource "google_project_service" "artifact_registry" {
  project            = var.project_id
  service            = "artifactregistry.googleapis.com"
  disable_on_destroy = false
}

resource "google_project_service" "run" {
  project            = var.project_id
  service            = "run.googleapis.com"
  disable_on_destroy = false
}

resource "google_artifact_registry_repository" "go_apps" {
  project       = var.project_id
  location      = var.region
  repository_id = var.artifact_repo_id
  format        = "DOCKER"
  description   = var.artifact_repo_description

  depends_on = [
    google_project_service.artifact_registry,
  ]
}

resource "google_cloud_run_v2_service" "shipnpacks" {
  name     = var.shipnpacks_service_name
  location = var.region

  template {
    containers {
      image = var.shipnpacks_image
      resources {
        limits = {
          cpu    = var.shipnpacks_cpu
          memory = var.shipnpacks_memory
        }
      }
    }

    container_concurrency = var.shipnpacks_concurrency

    scaling {
      min_instance_count = var.shipnpacks_min_instances
      max_instance_count = var.shipnpacks_max_instances
    }
  }

  depends_on = [
    google_project_service.run,
  ]
}

resource "google_cloud_run_v2_service_iam_member" "shipnpacks_invoker" {
  project  = var.project_id
  location = var.region
  name     = google_cloud_run_v2_service.shipnpacks.name
  role     = "roles/run.invoker"
  member   = "allUsers"
}
