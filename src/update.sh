#!/bin/bash
 
set -e
set -x

AWS_ACCOUNT_ID="738396506896"
AWS_REGION="us-west-2"
ECR_REGISTRY="${AWS_ACCOUNT_ID}.dkr.ecr.${AWS_REGION}.amazonaws.com"

echo "Logging in to AWS ECR"
aws ecr get-login-password --region ${AWS_REGION} | docker login --username AWS --password-stdin ${ECR_REGISTRY}

# Product Service
echo "Building and pushing Product Service..."
REPO_NAME="cs6650l2-hw10-product-service-ecr" 
SERVICE_PATH="./product-service"
REMOTE_TAG="${ECR_REGISTRY}/${REPO_NAME}:latest"

docker buildx build \
  --platform linux/amd64 \
  --push \
  -f "${SERVICE_PATH}/Dockerfile" \
  -t "${REMOTE_TAG}" \
  "${SERVICE_PATH}"

# Shopping Cart Service
echo "Building and pushing Shopping Cart Service..."
REPO_NAME="cs6650l2-hw10-shopping-cart-service-ecr"
SERVICE_PATH="./cart-service"
REMOTE_TAG="${ECR_REGISTRY}/${REPO_NAME}:latest"

docker buildx build \
  --platform linux/amd64 \
  --push \
  -f "${SERVICE_PATH}/Dockerfile" \
  -t "${REMOTE_TAG}" \
  "${SERVICE_PATH}"

# CCA Service
echo "Building and pushing CCA Service..."
REPO_NAME="cs6650l2-hw10-cca-service-ecr"
SERVICE_PATH="./cca-service"
REMOTE_TAG="${ECR_REGISTRY}/${REPO_NAME}:latest"

docker buildx build \
  --platform linux/amd64 \
  --push \
  -f "${SERVICE_PATH}/Dockerfile" \
  -t "${REMOTE_TAG}" \
  "${SERVICE_PATH}"

# Product Service (Bad)
echo "Building and pushing Product Service Bad..."
REPO_NAME="cs6650l2-hw10-product-service-bad-ecr"
SERVICE_PATH="./product-service-bad"
REMOTE_TAG="${ECR_REGISTRY}/${REPO_NAME}:latest"

docker buildx build \
  --platform linux/amd64 \
  --push \
  -f "${SERVICE_PATH}/Dockerfile" \
  -t "${REMOTE_TAG}" \
  "${SERVICE_PATH}"

# Warehouse Service
echo "Building and pushing Warehouse Service..."
REPO_NAME="cs6650l2-hw10-warehouse-service-ecr"
SERVICE_PATH="./warehouse-service"
REMOTE_TAG="${ECR_REGISTRY}/${REPO_NAME}:latest"

docker buildx build \
  --platform linux/amd64 \
  --push \
  -f "${SERVICE_PATH}/Dockerfile" \
  -t "${REMOTE_TAG}" \
  "${SERVICE_PATH}"

echo "✅ All images built and pushed successfully!"
set +x