output "artifact_registry_repository" {
  description = "Artifact Registry repository resource ID."
  value       = google_artifact_registry_repository.go_apps.id
}

output "shipnpacks_service_url" {
  description = "URL of the Ships n Packs Cloud Run service."
  value       = google_cloud_run_v2_service.shipnpacks.uri
}
