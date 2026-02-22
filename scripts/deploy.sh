#!/bin/bash

# Build and deploy script for OpenClaw Deployer
# This script builds all components and deploys to Kubernetes

set -e

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
cd "$SCRIPT_DIR"

# Configuration
REGISTRY="${DOCKER_REGISTRY:-docker.io}"
VERSION="${VERSION:-latest}"
NAMESPACE="${KUBE_NAMESPACE:-openclaw-deployer}"

echo "=== OpenClaw Deployer Build & Deploy ==="
echo "Registry: $REGISTRY"
echo "Version: $VERSION"
echo "Namespace: $NAMESPACE"
echo ""

# Build backend
echo "=== Building Backend ==="
docker build -f docker/Dockerfile.backend -t "${REGISTRY}/openclaw-deployer-backend:${VERSION}" .
echo "Backend image built: ${REGISTRY}/openclaw-deployer-backend:${VERSION}"

# Build worker
echo "=== Building Worker ==="
docker build -f docker/Dockerfile.worker -t "${REGISTRY}/openclaw-deployer-worker:${VERSION}" .
echo "Worker image built: ${REGISTRY}/openclaw-deployer-worker:${VERSION}"

# Build frontend
echo "=== Building Frontend ==="
docker build -f docker/Dockerfile.frontend -t "${REGISTRY}/openclaw-deployer-frontend:${VERSION}" .
echo "Frontend image built: ${REGISTRY}/openclaw-deployer-frontend:${VERSION}"

# Push images (optional)
if [ "$PUSH_IMAGES" = "true" ]; then
    echo ""
    echo "=== Pushing Images ==="
    docker push "${REGISTRY}/openclaw-deployer-backend:${VERSION}"
    docker push "${REGISTRY}/openclaw-deployer-worker:${VERSION}"
    docker push "${REGISTRY}/openclaw-deployer-frontend:${VERSION}"
fi

# Deploy to Kubernetes
echo ""
echo "=== Deploying to Kubernetes ==="

# Create namespace if not exists
kubectl create namespace "$NAMESPACE" --dry-run=client -o yaml | kubectl apply -f -

# Apply base manifests
echo "Applying base manifests..."
kubectl apply -k k8s/base --namespace "$NAMESPACE"

# Wait for deployments
echo ""
echo "Waiting for deployments to be ready..."
kubectl rollout status deployment/backend -n "$NAMESPACE" --timeout=300s
kubectl rollout status deployment/worker -n "$NAMESPACE" --timeout=300s
kubectl rollout status deployment/frontend -n "$NAMESPACE" --timeout=300s

echo ""
echo "=== Deployment Complete ==="
echo ""
echo "Access the UI at:"
kubectl get service frontend -n "$NAMESPACE" -o jsonpath='{.status.loadBalancer.ingress[0].ip}' 2>/dev/null || echo "Check 'kubectl get svc -n $NAMESPACE' for the service IP"
echo ""
