#!/usr/bin/env bash

set -euo pipefail

TABLE_NAME="${CARTS_TABLE:-shopping-carts}"
ENDPOINT_URL="${DYNAMODB_ENDPOINT:-http://localhost:4566}"
REGION="${AWS_REGION:-us-east-1}"

aws dynamodb create-table \
  --table-name "${TABLE_NAME}" \
  --attribute-definitions AttributeName=cart_id,AttributeType=S \
  --key-schema AttributeName=cart_id,KeyType=HASH \
  --billing-mode PAY_PER_REQUEST \
  --region "${REGION}" \
  --endpoint-url "${ENDPOINT_URL}" >/dev/null

echo "Created DynamoDB table '${TABLE_NAME}' at ${ENDPOINT_URL}"


