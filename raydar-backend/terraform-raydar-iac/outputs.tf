output "app_id" {
  description = "The ID of the DigitalOcean App (for CI/CD deployment)"
  value       = digitalocean_app.raydar_api.id
}

output "app_url" {
  description = "The default ingress URL of the App Platform"
  value       = digitalocean_app.raydar_api.default_ingress
}