#!/usr/bin/env bash
set -euo pipefail

# One-time bootstrap script for the local single-node Garage container.
# Run after: docker compose -f deploy/docker-compose.yml up -d

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
COMPOSE_FILE="${SCRIPT_DIR}/docker-compose.yml"
BUCKET_NAME="${S3_BUCKET:-familytree-portraits}"
KEY_NAME="familytree-app"

garage() {
  docker compose -f "${COMPOSE_FILE}" exec -T garage /garage "$@"
}

echo "==> Checking Garage node status..."
NODE_ID="$(garage status | awk '/^[0-9a-f]{16}/ {print $1; exit}')"
if [[ -z "${NODE_ID}" ]]; then
  echo "Error: Could not find Garage node ID. Is the container running?" >&2
  exit 1
fi
echo "    Node ID: ${NODE_ID}"

echo "==> Configuring single-node layout (if not already applied)..."
if garage layout show | grep -q "No nodes currently have a role in the cluster"; then
  garage layout assign -z dc1 -c 10G "${NODE_ID}"
  garage layout apply --version 1
else
  echo "    Layout already configured."
fi

echo "==> Ensuring bucket '${BUCKET_NAME}' exists..."
if ! garage bucket info "${BUCKET_NAME}" >/dev/null 2>&1; then
  garage bucket create "${BUCKET_NAME}"
else
  echo "    Bucket '${BUCKET_NAME}' already exists."
fi

echo "==> Ensuring API key '${KEY_NAME}' exists..."
if ! garage key info "${KEY_NAME}" >/dev/null 2>&1; then
  KEY_OUTPUT="$(garage key create "${KEY_NAME}")"
  echo "${KEY_OUTPUT}"
else
  echo "    Key '${KEY_NAME}' already exists:"
  garage key info --show-secret "${KEY_NAME}"
fi

echo "==> Granting bucket permissions..."
garage bucket allow \
  --read \
  --write \
  --owner \
  "${BUCKET_NAME}" \
  --key "${KEY_NAME}"

echo ""
echo "Done! Copy Key ID -> S3_ACCESS_KEY and Secret key -> S3_SECRET_KEY in your .env file."
