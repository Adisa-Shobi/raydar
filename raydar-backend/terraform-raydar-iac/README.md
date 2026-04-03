# Terraform — Dockerized Go App on DigitalOcean

Deploys a Go app (as a Docker container) to a DigitalOcean Droplet, backed by DO's Container Registry, with Cloudflare DNS and Caddy.

## What gets created

- **Reserved IP** — static IP for the droplet.
- **Container Registry** — private registry to push your Docker image.
- **Droplet** (Ubuntu 24.04) — runs Docker, pulls your image, runs it as a systemd service natively managed by cloud-init.
- **Cloudflare DNS** — a proxied A record pointing to the Reserved IP.

## Prerequisites

- Terraform >= 1.5
- A DigitalOcean account + personal access token
- Cloudflare API Token
- Your SSH public key
- Doppler configuration injected to the droplet

## Workflow

### 1. Provision Infrastructure

```bash
cp terraform.tfvars.example terraform.tfvars
# Edit terraform.tfvars with your values

terraform init
terraform plan
terraform apply
```

> **Warning: Droplet Recreation on Config Change**
> Any change to the variables that go into `user_data` (like `app_domain`, `doppler_token`, etc.) or the `cloud-init.yaml` structure itself will cause Terraform to **destroy and recreate the entire Droplet**. This applies a clean state but will incur ~3-5 minutes of downtime.

### 2. Deployment (CI/CD)

Deployments are entirely automated using **GitHub Actions**.

Whenever code is pushed to the `main` branch (in the `raydar-backend` folder), the pipeline will:
1. Run lint and test checks.
2. Build the Docker production image.
3. Push the image to the DO Container Registry.
4. SSH into the Droplet, pull the new container, and restart the backend systemd service.

### 3. SSH into the Server

If you need to manually inspect the server, SSH login as the root user is **disabled** via cloud-init. Secure SSH access is provided to the `deploy` user instead:

```bash
ssh deploy@<droplet-ip>

# Check the app is running
sudo systemctl status raydar-api-svc

# View logs via Caddy or Docker
sudo docker logs -f raydar-api
```

## Tearing down

```bash
terraform destroy
```
