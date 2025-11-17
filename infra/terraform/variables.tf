variable "project_id" {
  type        = string
  description = "Existing GCP project ID."
}

variable "region" {
  type        = string
  description = "Region for Artifact Registry and Cloud Run."
  default     = "us-central1"
}

variable "artifact_repo_id" {
  type        = string
  description = "Artifact Registry repository ID."
  default     = "go-apps"
}

variable "artifact_repo_description" {
  type        = string
  description = "Description for the Artifact Registry repository."
  default     = "Repository for Ships n Packs images"
}

variable "shipnpacks_service_name" {
  type        = string
  description = "Name of the main Ships n Packs Cloud Run service."
  default     = "shipnpacks"
}

variable "shipnpacks_image" {
  type        = string
  description = "Container image to deploy for Ships n Packs."
}

variable "shipnpacks_cpu" {
  type        = string
  description = "CPU limit for Ships n Packs."
  default     = "4"
}

variable "shipnpacks_memory" {
  type        = string
  description = "Memory limit for Ships n Packs."
  default     = "8Gi"
}

variable "shipnpacks_concurrency" {
  type        = number
  description = "Maximum number of concurrent requests per instance for Ships n Packs."
  default     = 10
}

variable "shipnpacks_min_instances" {
  type        = number
  description = "Minimum number of instances for Ships n Packs."
  default     = 0
}

variable "shipnpacks_max_instances" {
  type        = number
  description = "Maximum number of instances for Ships n Packs."
  default     = 1
}
