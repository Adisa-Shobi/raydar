# Terraform — Dockerized Go App on DigitalOcean

Deploys a Go app (as a Docker container) to a DigitalOcean Droplet, backed by DO's Container Registry.

## What gets created

- **VPC** — private network for your droplet
- **Firewall** — allows SSH, HTTP, HTTPS, and your app port
- **Container Registry** — private registry to push your Docker image
- **Droplet** (Ubuntu 22.04) — runs Docker, pulls your image, runs it as a systemd service
- **Project** — groups everything in your DO dashboard

## Prerequisites

- Terraform >= 1.5
- A DigitalOcean account + personal access token
- Your SSH public key
- Docker installed locally (to build and push your image)
- `doctl` (optional, but handy)

## Workflow

### 1. Authenticate with the registry

After `terraform apply`, authenticate your local Docker with the registry:

```bash
doctl registry login
```

### 2. Build and push your image

```bash
# Build your Go app image
docker build -t go-app:latest .

# Tag it for the DO registry (use the registry_endpoint output)
docker tag go-app:latest registry.digitalocean.com/<your-registry>/go-app:latest

# Push it
docker push registry.digitalocean.com/<your-registry>/go-app:latest
```

Or use the `docker_push_command` output directly:

```bash
terraform output -raw docker_push_command
```

### 3. Deploy infrastructure

```bash
cp terraform.tfvars.example terraform.tfvars
# Edit terraform.tfvars with your values

terraform init
terraform plan
terraform apply
```

### 4. SSH in and check the service

```bash
# Use the ssh_command output
terraform output -raw ssh_command

# Check the app is running
ssh root@<droplet-ip> "systemctl status go-app"

# Tail logs
ssh root@<droplet-ip> "docker logs -f go-app"
```

### Deploying a new version

Push a new image, then SSH in and restart the service:

```bash
docker build -t go-app:v2 . && docker push registry.digitalocean.com/<registry>/go-app:v2

ssh root@<droplet-ip> << 'EOF'
docker pull registry.digitalocean.com/<registry>/go-app:v2
docker stop go-app && docker rm go-app
systemctl start go-app
EOF
```

For automated deploys, wire this into your CI pipeline (GitHub Actions, etc.).

## Upgrading the Droplet size

Change `droplet_size` in your tfvars and run `terraform apply`. The droplet will be rebuilt — make sure your app is stateless or your data lives outside the droplet.

## Tearing down

```bash
terraform destroy
```
