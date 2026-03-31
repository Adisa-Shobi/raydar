output "permanent_ip" {
  description = "The static IP for GitHub Secrets and SSH"
  value       = digitalocean_reserved_ip.raydar_ip.ip_address
}