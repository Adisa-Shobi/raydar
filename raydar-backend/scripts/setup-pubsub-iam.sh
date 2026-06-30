#!/usr/bin/env bash
set -euo pipefail

usage() {
  cat <<EOF
Usage: $(basename "$0") [options]

This script is interactive by default. You can bypass prompts by providing flags.
It creates a dedicated Service Account for Pub/Sub and grants the Pub/Sub Service
Agent permission to generate OIDC tokens with it.

Options:
  --project               Google Cloud project ID
  --service-account-name  Name of the service account to create (default: pubsub-webhook-invoker)
  --help                  Show this help message
EOF
  exit 1
}

# Defaults
PROJECT=""
SA_NAME="pubsub-webhook-invoker"

while [[ $# -gt 0 ]]; do
  case "$1" in
    --project)              PROJECT="$2"; shift 2 ;;
    --service-account-name) SA_NAME="$2"; shift 2 ;;
    --help)                 usage ;;
    *)                      echo "Unknown option: $1"; usage ;;
  esac
done

if [ -t 0 ]; then
  echo "=== Google Cloud Pub/Sub IAM Setup ==="
  echo "Press Enter to accept the default values in brackets."
  echo

  while [[ -z "$PROJECT" ]]; do
    read -p "Google Cloud Project ID: " PROJECT
  done

  read -p "Service Account Name [$SA_NAME]: " input
  SA_NAME="${input:-$SA_NAME}"

  echo
else
  if [[ -z "$PROJECT" ]]; then
    echo "Error: --project is required in non-interactive mode." >&2
    echo "Run with --help for usage." >&2
    exit 1
  fi
fi

SA_EMAIL="${SA_NAME}@${PROJECT}.iam.gserviceaccount.com"

echo "==> Creating Service Account: $SA_EMAIL"
if gcloud iam service-accounts describe "$SA_EMAIL" --project="$PROJECT" &>/dev/null; then
  echo "    Service Account already exists, skipping creation."
else
  gcloud iam service-accounts create "$SA_NAME" \
    --project="$PROJECT" \
    --display-name="PubSub Webhook Invoker"
  echo "    Created."
fi

echo "==> Fetching Project Number for $PROJECT"
PROJECT_NUMBER=$(gcloud projects describe "$PROJECT" --format="value(projectNumber)")
echo "    Project Number: $PROJECT_NUMBER"

PUBSUB_AGENT="serviceAccount:service-${PROJECT_NUMBER}@gcp-sa-pubsub.iam.gserviceaccount.com"

echo "==> Granting Service Account Token Creator role to Pub/Sub Service Agent"
echo "    Agent: $PUBSUB_AGENT"
gcloud projects add-iam-policy-binding "$PROJECT" \
  --member="$PUBSUB_AGENT" \
  --role="roles/iam.serviceAccountTokenCreator" \
  --condition=None \
  --quiet > /dev/null
echo "    Done."

echo
echo "==> Setup complete. You can now use this service account email"
echo "    when running the setup-pubsub.sh script:"
echo
echo "    $SA_EMAIL"
echo
