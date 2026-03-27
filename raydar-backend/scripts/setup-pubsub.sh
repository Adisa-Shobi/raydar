#!/usr/bin/env bash
set -euo pipefail

usage() {
  cat <<EOF
Usage: $(basename "$0") --project <GCP_PROJECT_ID> --endpoint <WEBHOOK_URL> [options]

Required:
  --project     Google Cloud project ID
  --endpoint    Public webhook URL (e.g. https://example.com/api/v1/webhooks/gmail)

Optional:
  --topic       Pub/Sub topic name              (default: gmail-notifications)
  --subscription Pub/Sub subscription name       (default: gmail-push-subscription)
  --ack-deadline Ack deadline in seconds         (default: 30)
  --help        Show this help message
EOF
  exit 1
}

# Defaults
TOPIC="gmail-notifications"
SUBSCRIPTION="gmail-push-subscription"
ACK_DEADLINE=30
PROJECT=""
ENDPOINT=""

while [[ $# -gt 0 ]]; do
  case "$1" in
    --project)      PROJECT="$2"; shift 2 ;;
    --endpoint)     ENDPOINT="$2"; shift 2 ;;
    --topic)        TOPIC="$2"; shift 2 ;;
    --subscription) SUBSCRIPTION="$2"; shift 2 ;;
    --ack-deadline) ACK_DEADLINE="$2"; shift 2 ;;
    --help)         usage ;;
    *)              echo "Unknown option: $1"; usage ;;
  esac
done

if [[ -z "$PROJECT" || -z "$ENDPOINT" ]]; then
  echo "Error: --project and --endpoint are required."
  echo
  usage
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

echo "==> Creating push subscription: $SUBSCRIPTION"
if gcloud pubsub subscriptions describe "$SUBSCRIPTION" --project="$PROJECT" &>/dev/null; then
  echo "    Subscription already exists, updating push endpoint."
  gcloud pubsub subscriptions update "$SUBSCRIPTION" \
    --project="$PROJECT" \
    --push-endpoint="$ENDPOINT" \
    --ack-deadline="$ACK_DEADLINE"
else
  gcloud pubsub subscriptions create "$SUBSCRIPTION" \
    --project="$PROJECT" \
    --topic="$TOPIC" \
    --push-endpoint="$ENDPOINT" \
    --ack-deadline="$ACK_DEADLINE"
fi
echo "    Done."

echo
echo "==> Setup complete. Add these to your .env:"
echo
echo "    GMAIL_PUBSUB_TOPIC=projects/$PROJECT/topics/$TOPIC"
echo "    GMAIL_WEBHOOK_URL=$ENDPOINT"
echo
