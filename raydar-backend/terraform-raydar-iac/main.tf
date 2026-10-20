resource "random_password" "cf_origin_token" {
  length  = 64
  special = false
}

resource "random_password" "ml_worker_token" {
  length  = 64
  special = false
}

resource "doppler_secret" "ml_worker_url" {
  project = var.doppler_project
  config  = var.doppler_config
  name    = "ML_WORKER_URL"
  value   = var.ml_worker_url
}

resource "doppler_secret" "ml_worker_secret_token" {
  project = var.doppler_project
  config  = var.doppler_config
  name    = "ML_WORKER_SECRET_TOKEN"
  value   = random_password.ml_worker_token.result
}

resource "doppler_secret" "cf_origin_token" {
  project = var.doppler_project
  config  = var.doppler_config
  name    = "CF_ORIGIN_TOKEN"
  value   = random_password.cf_origin_token.result
}

# --- CLOUDFLARE DNS ---
resource "cloudflare_record" "api" {
  zone_id = var.cloudflare_zone_id
  name    = var.app_subdomain
  content = "ghs.googlehosted.com"
  type    = "CNAME"
  proxied = true
  ttl     = 1
}

# Universal-links host. Same origin as the api service; the app's
# applinks: entitlement and DEEP_LINK_DOMAIN both point here.
resource "cloudflare_record" "link" {
  zone_id = var.cloudflare_zone_id
  name    = "link"
  content = "ghs.googlehosted.com"
  type    = "CNAME"

  # Kept false through initial cert issuance: while proxied, Cloudflare
  # flattens the CNAME to its own anycast IPs and Google never sees
  # ghs.googlehosted.com, so issuance never begins. Cert provisioned
  # 2026-09-23; re-proxied here to match api and to keep the origin-token
  # transform rule in front of this host. Grey-cloud again before any future
  # cert renewal that stalls.
  proxied = true
  ttl     = 1
}

resource "cloudflare_ruleset" "origin_auth" {
  zone_id     = var.cloudflare_zone_id
  name        = "Origin Authentication"
  description = "Inject origin token header on forwarded requests"
  kind        = "zone"
  phase       = "http_request_late_transform"

  rules {
    ref         = "inject_origin_token"
    description = "Inject X-Raydar-Origin-Token"
    expression  = "(http.host in {\"${var.app_subdomain}.${var.app_domain}\" \"link.${var.app_domain}\"})"
    enabled     = true
    action      = "rewrite"
    action_parameters {
      headers {
        name      = "X-Raydar-Origin-Token"
        operation = "set"
        value     = random_password.cf_origin_token.result
      }
    }
  }
}