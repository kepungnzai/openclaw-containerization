# Quick Start Guide

## Azure Service Bus Setup

```bash
# Login to Azure
az login

# Create Service Bus namespace and queue
az group create --name openclaw-rg --location eastus
az servicebus namespace create --resource-group openclaw-rg --name openclaw-sb-namespace
az servicebus queue create --resource-group openclaw-rg --namespace-name openclaw-sb-namespace --name openclaw-create-request-queue

# Get connection string
CONNECTION_STRING=$(az servicebus namespace authorization-rule keys list \
  --resource-group openclaw-rg \
  --namespace-name openclaw-sb-namespace \
  --name RootManageSharedAccessKey \
  --query primaryConnectionString -o tsv)
```

## Local Development

### Terminal 1 - Backend
```bash
cd backend
export AZURE_SERVICEBUS_CONNECTION_STRING="$CONNECTION_STRING"
export AZURE_SERVICEBUS_QUEUE_NAME="openclaw-create-request-queue"
go run cmd/main.go
```

### Terminal 2 - Worker
```bash
cd worker
export AZURE_SERVICEBUS_CONNECTION_STRING="$CONNECTION_STRING"
export AZURE_SERVICEBUS_QUEUE_NAME="openclaw-create-request-queue"
export KUBECONFIG="$HOME/.kube/config"
go run cmd/main.go
```

### Terminal 3 - Frontend
```bash
cd frontend
npm install
npm start
```

Navigate to http://localhost:3000

## Kubernetes Deployment

```bash
# Create namespace and secret
kubectl create namespace openclaw-deployer
kubectl create secret generic azure-servicebus-secret \
  -n openclaw-deployer \
  --from-literal=AZURE_SERVICEBUS_CONNECTION_STRING="$CONNECTION_STRING" \
  --from-literal=AZURE_SERVICEBUS_QUEUE_NAME="openclaw-create-request-queue"

# Build and deploy
./scripts/deploy.sh
```

## Environment Variables Quick Reference

### Backend
```bash
SERVER_PORT=8080
AZURE_SERVICEBUS_CONNECTION_STRING="Endpoint=sb://..."
AZURE_SERVICEBUS_QUEUE_NAME="openclaw-create-request-queue"
```

### Worker
```bash
AZURE_SERVICEBUS_CONNECTION_STRING="Endpoint=sb://..."
AZURE_SERVICEBUS_QUEUE_NAME="openclaw-create-request-queue"
KUBECONFIG="$HOME/.kube/config"
DOCKER_REGISTRY="docker.io"
```

### Frontend
```bash
REACT_APP_API_URL="http://localhost:8080/api"
```

## Test API Directly

```bash
# Health check
curl http://localhost:8080/health

# Create deployment
curl -X POST http://localhost:8080/api/deployments \
  -H "Content-Type: application/json" \
  -d '{
    "name": "test-openclaw",
    "namespace": "openclaw",
    "modelProvider": "qwen",
    "identityFiles": {},
    "workspaceConfig": {"path": "/root/.openclaw/workspace"}
  }'

# List deployments
curl http://localhost:8080/api/deployments
```
