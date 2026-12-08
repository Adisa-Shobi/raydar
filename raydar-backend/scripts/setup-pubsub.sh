#!/usr/bin/env bash
set -euo pipefail

usage() {
  cat <<EOF
Usage: $(basename "$0") [options]

This script is interactive by default. You can bypass prompts by providing flags.

Options:
  --project           Google Cloud project ID
  --endpoint          Public webhook URL (e.g. https://example.com/api/v1/webhooks/gmail)
  --topic             Pub/Sub topic name              (default: gmail-notifications)
  --subscription      Pub/Sub subscription name       (default: gmail-push-subscription)
  --ack-deadline      Ack deadline in seconds         (default: 30)
  --service-account   Service Account email for OIDC  (optional)
  --help              Show this help message
EOF
  exit 1
}

# Defaults
TOPIC="gmail-notifications"
SUBSCRIPTION="gmail-push-subscription"
ACK_DEADLINE=30
PROJECT=""
ENDPOINT=""
SERVICE_ACCOUNT=""

while [[ $# -gt 0 ]]; do
  case "$1" in
    --project)         PROJECT="$2"; shift 2 ;;
    --endpoint)        ENDPOINT="$2"; shift 2 ;;
    --topic)           TOPIC="$2"; shift 2 ;;
    --subscription)    SUBSCRIPTION="$2"; shift 2 ;;
    --ack-deadline)    ACK_DEADLINE="$2"; shift 2 ;;
    --service-account) SERVICE_ACCOUNT="$2"; shift 2 ;;
    --help)            usage ;;
    *)                 echo "Unknown option: $1"; usage ;;
  esac
done

if [ -t 0 ]; then
  echo "=== Google Cloud Pub/Sub Setup ==="
  echo "Press Enter to accept the default values in brackets."
  echo

  while [[ -z "$PROJECT" ]]; do
    read -p "Google Cloud Project ID: " PROJECT
  done

  while [[ -z "$ENDPOINT" ]]; do
    read -p "Public Webhook URL (e.g. https://api.domain.com/webhooks/gmail): " ENDPOINT
  done

  read -p "Pub/Sub Topic Name [$TOPIC]: " input
  TOPIC="${input:-$TOPIC}"

  read -p "Pub/Sub Subscription Name [$SUBSCRIPTION]: " input
  SUBSCRIPTION="${input:-$SUBSCRIPTION}"

  read -p "Ack Deadline (seconds) [$ACK_DEADLINE]: " input
  ACK_DEADLINE="${input:-$ACK_DEADLINE}"

  read -p "Service Account Email for OIDC (leave blank to skip) [$SERVICE_ACCOUNT]: " input
  SERVICE_ACCOUNT="${input:-$SERVICE_ACCOUNT}"

  echo
else
  if [[ -z "$PROJECT" || -z "$ENDPOINT" ]]; then
    echo "Error: --project and --endpoint are required in non-interactive mode." >&2
    echo "Run with --help for usage." >&2
    exit 1
  fi
fi

echo "==> Creating Pub/Sub topic: $TOPIC"
if gcloud pubsub topics describe "$TOPIC" --project="$PROJECT" &>/dev/null; then
  echo "    Topic already exists, skipping."
else
  gcloud pubsub topics create "$TOPIC" --project="$PROJECT"
  echo "    Created."
fi

echo "==> Granting Gmail publish permission on topic"
gcloud pubsub topics add-iam-policy-binding "$TOPIC" \
  --project="$PROJECT" \
  --member="serviceAccount:gmail-api-push@system.gserviceaccount.com" \
  --role="roles/pubsub.publisher" \
  --quiet
echo "    Done."

AUTH_ARGS=()
if [[ -n "$SERVICE_ACCOUNT" ]]; then
  echo "==> Configuring OIDC Authentication for endpoint"
  AUTH_ARGS+=(--push-auth-service-account="$SERVICE_ACCOUNT")
  AUTH_ARGS+=(--push-auth-token-audience="$ENDPOINT")
fi

echo "==> Creating push subscription: $SUBSCRIPTION"
if gcloud pubsub subscriptions describe "$SUBSCRIPTION" --project="$PROJECT" &>/dev/null; then
  echo "    Subscription already exists, updating push endpoint."
  gcloud pubsub subscriptions update "$SUBSCRIPTION" \
    --project="$PROJECT" \
    --push-endpoint="$ENDPOINT" \
    --ack-deadline="$ACK_DEADLINE" \
    ${AUTH_ARGS:+"${AUTH_ARGS[@]}"}
else
  gcloud pubsub subscriptions create "$SUBSCRIPTION" \
    --project="$PROJECT" \
    --topic="$TOPIC" \
    --push-endpoint="$ENDPOINT" \
    --ack-deadline="$ACK_DEADLINE" \
    ${AUTH_ARGS:+"${AUTH_ARGS[@]}"}
fi
echo "    Done."

echo
echo "==> Setup complete. Add these to your .env:"
echo
echo "    GMAIL_PUBSUB_TOPIC=projects/$PROJECT/topics/$TOPIC"
echo "    GMAIL_WEBHOOK_URL=$ENDPOINT"
if [[ -n "$SERVICE_ACCOUNT" ]]; then
  echo "    WEBHOOK_AUDIENCE=$ENDPOINT"
  echo "    WEBHOOK_SERVICE_ACCOUNT=$SERVICE_ACCOUNT"
fi
echo
