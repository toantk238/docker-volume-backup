#!/bin/sh
# test-garage.sh — run the Garage S3 integration test without Docker.
# Reads credentials from ~/.backup.env and runs go test directly.
#
# Usage:
#   ./test-garage.sh [bucket-name]
#
# bucket-name defaults to "stc-prod" if not given.

set -e

BUCKET="${1:-stc-prod}"
ENV_FILE="${HOME}/.backup.env"

if [ ! -f "$ENV_FILE" ]; then
  echo "ERROR: $ENV_FILE not found" >&2
  exit 1
fi

# Export vars from the env file (strips leading/trailing whitespace, skips comments).
while IFS='=' read -r key value; do
  case "$key" in
    '#'*|'') continue ;;
  esac
  key=$(echo "$key" | tr -d ' ')
  value=$(echo "$value" | sed "s/^['\"]//;s/['\"]$//")
  export "$key=$value"
done < "$ENV_FILE"

export AWS_S3_BUCKET_NAME="$BUCKET"

cd "$(dirname "$0")"

echo "==> Running Garage S3 integration test"
echo "    Endpoint : ${AWS_ENDPOINT}"
echo "    Region   : ${AWS_S3_REGION}"
echo "    Bucket   : ${AWS_S3_BUCKET_NAME}"
echo ""

go test -v -run TestGarageUpload -count=1 ./internal/storage/s3/
