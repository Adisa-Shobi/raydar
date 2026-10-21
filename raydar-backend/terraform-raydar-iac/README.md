# Raydar API Infrastructure (Terraform)

Infrastructure-as-Code for the `raydar-backend` API service running on Google Cloud Platform and Cloudflare.

## Architecture

The infrastructure runs on an **Always-Free GCP Compute Engine** instance fronted by a **Cloudflare Zero Trust Tunnel**:

- **Compute:** GCP `e2-micro` instance (1 vCPU, 1 GB RAM, 30 GB standard persistent disk, 1 GB swapfile) in `us-central1-a` running Google Container-Optimized OS (COS).
- **Ingress & Security:** Cloudflare Zero Trust Tunnel (`cloudflared` daemon in Docker). The VM has **zero public inbound ports**; all HTTP traffic arrives via outbound tunnel connections to Cloudflare Edge.
- **Origin Protection:** Cloudflare HTTP Request Transform Rule injects an `X-Raydar-Origin-Token` header validated by the backend.
- **Management:** Google Cloud Identity-Aware Proxy (IAP) provides secure, keyless SSH access (port 22 restricted strictly to Google's IAP netblock `35.235.240.0/20`).
- **CI/CD:** GitHub Actions utilizes Google Workload Identity Federation (WIF) for keyless deployment. The pipeline pushes images to GitHub Container Registry (GHCR), streams secrets to the VM over IAP SSH, and performs automated container rollouts with `/health` verification and instant rollback.
- **Secret Management:** Google Secret Manager stores Doppler and Cloudflare Tunnel credentials; Doppler injects application environment variables into the container on startup.
- **Cost Guardrails:** Google Cloud Billing Budget configured with a $1.00 gross spend threshold and automated email notifications.

## What Gets Provisioned

- **Cloudflare:**
  - Zero Trust Tunnel (`cloudflare_tunnel`) & ingress configuration.
  - CNAME records for `api.raydarhq.com` and `link.raydarhq.com`.
  - Transform ruleset for origin token injection.
  - Doppler secrets (`ML_WORKER_URL`, `ML_WORKER_SECRET_TOKEN`, `CF_ORIGIN_TOKEN`).
- **Google Cloud:**
  - VPC network (`raydar-api-vpc`), subnet (`10.0.0.0/24`), and IAP SSH firewall rule.
  - Compute Engine VM (`raydar-api-vm`) with cloud-init provisioning systemd unit files, Docker bridge network (`raydar-net`), metadata server SSRF protection, and swapfile.
  - Secret Manager secrets (`raydar-api-tunnel-token`, `raydar-api-doppler-token`).
  - Runtime service account (`raydar-api-run`) and CI deployer service account (`raydar-api-ci`).
  - Workload Identity Pool and Provider for GitHub Actions.
  - Billing budget alert.

## Prerequisites

- Terraform >= 1.5
- GCP Project with Owner/Editor permissions
- Cloudflare API token with Zone & DNS edit permissions
- Doppler CLI / API tokens

## Local Workflow

Copy the environment credentials or source `.envrc`:

```bash
source .envrc

terraform init
terraform plan
terraform apply
```

## CI/CD Deployment

Deployments are automated through [`.github/workflows/deploy.yml`](../../.github/workflows/deploy.yml):
1. Code changes merged to `main` trigger a Docker build.
2. The image is pushed to GitHub Container Registry (`ghcr.io`).
3. GitHub Actions authenticates to GCP via Workload Identity Federation.
4. Over Google IAP SSH, GitHub Actions pulls the image, restarts `raydar-api.service`, polls `/health` for startup success, and automatically rolls back to the previous image tag if health checks fail.
