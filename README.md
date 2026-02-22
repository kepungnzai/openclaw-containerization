# OpenClaw Container Deployer

A complete platform for creating and deploying OpenClaw containers to Kubernetes environments with configurable LLM providers.

## Table of Contents

- [Overview](#overview)
- [Architecture](#architecture)
- [Features](#features)
- [Prerequisites](#prerequisites)
- [Quick Start](#quick-start)
- [Running Components](#running-components)
  - [1. Running the Frontend](#1-running-the-frontend)
  - [2. Building and Running the Backend](#2-building-and-running-the-backend)
  - [3. Building and Running the Worker](#3-building-and-running-the-worker)
- [Azure Service Bus Configuration](#azure-service-bus-configuration)
- [Kubernetes Deployment](#kubernetes-deployment)
- [Configuration Reference](#configuration-reference)
- [API Documentation](#api-documentation)
- [Troubleshooting](#troubleshooting)
- [Project Structure](#project-structure)

## Overview

This application provides:
- **React UI** for configuring OpenClaw deployments
- **Go Backend API** for handling deployment requests
- **Azure Service Bus** for async message processing
- **Worker Service** for building and deploying containers
- **Kubernetes manifests** for deployment

## Architecture

```
┌─────────────┐     ┌─────────────┐     ┌─────────────────────┐
│   React     │────▶│   Go        │────▶│  Azure Service      │
│   Frontend  │     │   Backend   │     │  Bus Queue          │
└─────────────┘     └─────────────┘     └─────────────────────┘
                                               │
                                               ▼
                                      ┌─────────────────────┐
                                      │   Worker Service    │
                                      │   - Build Image     │
                                      │   - Deploy to K8s   │
                                      └─────────────────────┘
                                               │
                                               ▼
                                      ┌─────────────────────┐
                                      │   Kubernetes        │
                                      │   - OpenClaw Pods   │
                                      │   - Services        │
                                      └─────────────────────┘
```

## Features

- **Multiple LLM Providers**: Qwen, Gemini, Claude, Kimi2
- **Identity Configuration**: Upload agents.md, heartbeat.md, identity.md, soul.md, user.md
- **Azure Service Bus Integration**: Reliable message queue processing
- **Kubernetes Deployment**: Automatic deployment to configurable namespaces
- **Web UI**: Intuitive React-based interface
- **Multiple Deployments**: Create multiple OpenClaw instances

## Prerequisites

### Required
- **Docker** - Container runtime
- **Kubernetes cluster** - minikube, kind, or cloud provider (AKS, EKS, GKE)
- **kubectl** - Kubernetes CLI

### For Local Development
- **Go 1.21+** - Backend and worker development
- **Node.js 18+** - Frontend development
- **Azure Service Bus** - Message queue (namespace and queue)

### For Azure Service Bus
- Azure subscription
- Service Bus namespace
- Queue named `openclaw-create-request-queue`

## Quick Start

### 1. Create Azure Service Bus Resources

```bash
# Login to Azure
az login

# Create resource group
az group create --name openclaw-rg --location eastus

# Create Service Bus namespace
az servicebus namespace create \
  --resource-group openclaw-rg \
  --name openclaw-sb-namespace

# Create queue
az servicebus queue create \
  --resource-group openclaw-rg \
  --namespace-name openclaw-sb-namespace \
  --name openclaw-create-request-queue

# Get connection string
az servicebus namespace authorization-rule keys list \
  --resource-group openclaw-rg \
  --namespace-name openclaw-sb-namespace \
  --name RootManageSharedAccessKey
```

### 2. Deploy to Kubernetes

```bash
# Create namespace and secret
kubectl create namespace openclaw-deployer --dry-run=client -o yaml | kubectl apply -f -

kubectl create secret generic azure-servicebus-secret \
  -n openclaw-deployer \
  --from-literal=AZURE_SERVICEBUS_CONNECTION_STRING="Endpoint=sb://YOUR_NAMESPACE.servicebus.windows.net/;SharedAccessKeyName=RootManageSharedAccessKey;SharedAccessKey=YOUR_KEY" \
  --from-literal=AZURE_SERVICEBUS_QUEUE_NAME="openclaw-create-request-queue" \
  --from-literal=AZURE_USE_DEFAULT_CREDENTIAL="false"

# Build and deploy
./scripts/deploy.sh
```

### 3. Access the UI

```bash
# Port-forward for local access
kubectl port-forward service/frontend -n openclaw-deployer 3000:80
```

Navigate to `http://localhost:3000`

---

## Running Components

### 1. Running the Frontend

The React UI provides the interface for creating and managing OpenClaw deployments.

#### Prerequisites

- **Node.js 18+** and **npm** installed
- Backend API running (see [Running the Backend](#2-building-and-running-the-backend))

#### Step 1: Install Dependencies

```bash
cd frontend
npm install
```

#### Step 2: Configure Environment (Optional)

Create a `.env` file in the `frontend` directory:

```bash
# frontend/.env
REACT_APP_API_URL=http://localhost:8080/api
```

#### Step 3: Start Development Server

```bash
npm start
```

The application will open in your browser at `http://localhost:3000`

#### Production Build

```bash
# Build for production
npm run build

# The build artifacts will be in the build/ directory
# Serve with a static file server or use Docker
docker build -f docker/Dockerfile.frontend -t openclaw-deployer-frontend:latest .
docker run -d -p 80:80 openclaw-deployer-frontend:latest
```

#### Troubleshooting

**Port 3000 already in use:**
```bash
# Use a different port
PORT=3001 npm start
```

**Cannot connect to backend:**
```bash
# Verify backend is running
curl http://localhost:8080/health

# Update API URL in .env
REACT_APP_API_URL=http://localhost:8080/api
```

---

### 2. Building and Running the Backend

The backend API handles deployment requests and publishes them to Azure Service Bus.

#### Prerequisites

- **Go 1.21+** installed
- **Azure Service Bus** namespace and queue created
- Connection string or credentials available

#### Step 1: Get Azure Service Bus Connection String

```bash
# Login to Azure
az login

# Get the connection string
az servicebus namespace authorization-rule keys list \
  --resource-group openclaw-rg \
  --namespace-name YOUR_NAMESPACE \
  --name RootManageSharedAccessKey \
  --query primaryConnectionString -o tsv
```

#### Step 2: Configure Environment

Create a `.env` file in the `backend` directory:

```bash
# backend/.env
SERVER_PORT=8080
AZURE_SERVICEBUS_CONNECTION_STRING=Endpoint=sb://YOUR_NAMESPACE.servicebus.windows.net/;SharedAccessKeyName=RootManageSharedAccessKey;SharedAccessKey=YOUR_KEY
AZURE_SERVICEBUS_QUEUE_NAME=openclaw-create-request-queue
```

Or export as environment variables:

```bash
export AZURE_SERVICEBUS_CONNECTION_STRING="Endpoint=sb://..."
export AZURE_SERVICEBUS_QUEUE_NAME="openclaw-create-request-queue"
```

#### Step 3: Build the Backend

```bash
cd backend

# Download dependencies
go mod download

# Build the binary
go build -o bin/backend ./cmd/main.go

# The binary will be created at backend/bin/backend
```

#### Step 4: Run the Backend

**Option A: Run the binary**
```bash
./bin/backend
```

**Option B: Run directly with Go**
```bash
go run cmd/main.go
```

**Option C: Run with Docker**
```bash
# Build Docker image
docker build -f docker/Dockerfile.backend -t openclaw-deployer-backend:latest .

# Run container
docker run -d \
  -p 8080:8080 \
  -e AZURE_SERVICEBUS_CONNECTION_STRING="Endpoint=sb://..." \
  -e AZURE_SERVICEBUS_QUEUE_NAME="openclaw-create-request-queue" \
  openclaw-deployer-backend:latest
```

#### Step 5: Verify the Backend is Running

```bash
# Health check
curl http://localhost:8080/health

# Expected response: {"status":"healthy"}

# List deployments (should be empty initially)
curl http://localhost:8080/api/deployments
```

#### Step 6: Test Creating a Deployment

```bash
curl -X POST http://localhost:8080/api/deployments \
  -H "Content-Type: application/json" \
  -d '{
    "name": "test-deployment",
    "namespace": "openclaw",
    "modelProvider": "qwen",
    "identityFiles": {
      "agents": "",
      "heartbeat": "",
      "identity": "",
      "soul": "",
      "user": ""
    },
    "workspaceConfig": {
      "path": "/root/.openclaw/workspace"
    }
  }'
```

Expected response:
```json
{
  "id": "uuid-here",
  "name": "test-deployment",
  "status": "queued",
  "message": "Deployment request queued successfully"
}
```

#### Environment Variables Reference

| Variable | Default | Required | Description |
|----------|---------|----------|-------------|
| `SERVER_PORT` | `8080` | No | HTTP server port |
| `AZURE_SERVICEBUS_CONNECTION_STRING` | - | **Yes** | Azure Service Bus connection string |
| `AZURE_SERVICEBUS_QUEUE_NAME` | `openclaw-create-request-queue` | No | Queue name |
| `AZURE_USE_DEFAULT_CREDENTIAL` | `false` | No | Use DefaultAzureCredential (set to `true` for managed identity) |
| `AZURE_TENANT_ID` | - | No | Azure tenant ID (for service principal auth) |
| `AZURE_CLIENT_ID` | - | No | Azure client ID (for service principal auth) |
| `AZURE_CLIENT_SECRET` | - | No | Azure client secret (for service principal auth) |

#### Authentication Options

**Connection String (Recommended for Development):**
```bash
export AZURE_SERVICEBUS_CONNECTION_STRING="Endpoint=sb://YOUR_NAMESPACE.servicebus.windows.net/;SharedAccessKeyName=RootManageSharedAccessKey;SharedAccessKey=YOUR_KEY"
```

**Service Principal:**
```bash
export AZURE_TENANT_ID="your-tenant-id"
export AZURE_CLIENT_ID="your-client-id"
export AZURE_CLIENT_SECRET="your-client-secret"
export AZURE_SERVICEBUS_NAMESPACE="your-namespace"
```

**Managed Identity / Azure CLI (Recommended for Production):**
```bash
az login
export AZURE_USE_DEFAULT_CREDENTIAL="true"
export AZURE_SERVICEBUS_NAMESPACE="your-namespace"
```

#### Troubleshooting

**Cannot connect to Azure Service Bus:**
```
Error: failed to create client from connection string
```
- Verify the connection string is correct
- Ensure the Service Bus namespace exists
- Check network rules on the Service Bus namespace

**Port already in use:**
```bash
# Change the port
export SERVER_PORT=8081
./bin/backend
```

**Module download fails:**
```bash
# Clear Go module cache
go clean -modcache
go mod download
```

---

### 3. Building and Running the Worker

The worker consumes messages from Azure Service Bus and deploys OpenClaw containers to Kubernetes.

#### Prerequisites

- **Go 1.21+** installed
- **Docker** installed and running (for building images)
- **kubectl** configured with cluster access
- **Azure Service Bus** connection

#### Step 1: Configure Environment

Create a `.env` file in the `worker` directory:

```bash
# worker/.env
AZURE_SERVICEBUS_CONNECTION_STRING=Endpoint=sb://YOUR_NAMESPACE.servicebus.windows.net/;SharedAccessKeyName=RootManageSharedAccessKey;SharedAccessKey=YOUR_KEY
AZURE_SERVICEBUS_QUEUE_NAME=openclaw-create-request-queue
KUBECONFIG=/home/youruser/.kube/config
DOCKER_REGISTRY=docker.io
```

Or export as environment variables:

```bash
export AZURE_SERVICEBUS_CONNECTION_STRING="Endpoint=sb://..."
export AZURE_SERVICEBUS_QUEUE_NAME="openclaw-create-request-queue"
export KUBECONFIG="$HOME/.kube/config"
export DOCKER_REGISTRY="docker.io"
```

#### Step 2: Build the Worker

```bash
cd worker

# Download dependencies
go mod download

# Build the binary
go build -o bin/worker ./cmd/main.go

# The binary will be created at worker/bin/worker
```

#### Step 3: Run the Worker

**Option A: Run the binary**
```bash
./bin/worker
```

**Option B: Run directly with Go**
```bash
go run cmd/main.go
```

**Option C: Run with Docker**
```bash
# Build Docker image
docker build -f docker/Dockerfile.worker -t openclaw-deployer-worker:latest .

# Run container (needs Docker socket and kubeconfig)
docker run -d \
  -v /var/run/docker.sock:/var/run/docker.sock \
  -v $HOME/.kube/config:/root/.kube/config \
  -e AZURE_SERVICEBUS_CONNECTION_STRING="Endpoint=sb://..." \
  -e AZURE_SERVICEBUS_QUEUE_NAME="openclaw-create-request-queue" \
  -e DOCKER_REGISTRY="docker.io" \
  openclaw-deployer-worker:latest
```

#### Step 4: Verify the Worker is Running

Check the worker logs:

```bash
# If running directly
# Look for log output in the terminal

# If running in Docker
docker logs -f <container-id>
```

Expected log output:
```
Starting worker...
Worker started. Waiting for deployment requests from Azure Service Bus...
```

#### Step 5: Test the Worker

1. Create a deployment via the backend API or UI
2. Watch the worker logs for message processing:

```bash
# Expected log output
Received deployment request <uuid>
Processing deployment request: <uuid>
Starting deployment for <name> in namespace <namespace>
Building Docker image: ...
Pushing Docker image: ...
Applying Kubernetes deployment for <name>
Deployment successful for <uuid>
```

#### Environment Variables Reference

| Variable | Default | Required | Description |
|----------|---------|----------|-------------|
| `AZURE_SERVICEBUS_CONNECTION_STRING` | - | **Yes** | Azure Service Bus connection string |
| `AZURE_SERVICEBUS_QUEUE_NAME` | `openclaw-create-request-queue` | No | Queue name |
| `KUBECONFIG` | `~/.kube/config` | No | Kubernetes config path |
| `DOCKER_REGISTRY` | `docker.io` | No | Docker registry for built images |
| `AZURE_USE_DEFAULT_CREDENTIAL` | `false` | No | Use DefaultAzureCredential |

#### Troubleshooting

**Cannot access Docker:**
```
Error: Cannot connect to the Docker daemon
```
- Ensure Docker is running: `systemctl status docker`
- Check socket permissions: `ls -la /var/run/docker.sock`
- Add user to docker group: `sudo usermod -aG docker $USER`

**Cannot access Kubernetes:**
```
Error: configuration error: unable to load config
```
- Verify kubeconfig: `kubectl config current-context`
- Test cluster access: `kubectl get nodes`

**Cannot connect to Azure Service Bus:**
- Verify connection string is correct
- Ensure queue exists in the namespace

---

## Azure Service Bus Configuration

### Authentication Options

#### Option 1: Connection String (Recommended for Development)

```bash
export AZURE_SERVICEBUS_CONNECTION_STRING="Endpoint=sb://YOUR_NAMESPACE.servicebus.windows.net/;SharedAccessKeyName=RootManageSharedAccessKey;SharedAccessKey=YOUR_KEY"
export AZURE_SERVICEBUS_QUEUE_NAME="openclaw-create-request-queue"
```

#### Option 2: Service Principal

```bash
export AZURE_TENANT_ID="your-tenant-id"
export AZURE_CLIENT_ID="your-client-id"
export AZURE_CLIENT_SECRET="your-client-secret"
export AZURE_SERVICEBUS_NAMESPACE="your-namespace"
export AZURE_SERVICEBUS_QUEUE_NAME="openclaw-create-request-queue"
```

#### Option 3: Managed Identity / Azure CLI (Recommended for Production)

```bash
# Login with Azure CLI
az login

# Enable managed identity on AKS or use Azure CLI credentials
export AZURE_USE_DEFAULT_CREDENTIAL="true"
export AZURE_SERVICEBUS_NAMESPACE="your-namespace"
export AZURE_SERVICEBUS_QUEUE_NAME="openclaw-create-request-queue"
```

### Create Queue via Azure CLI

```bash
# Create resource group
az group create --name openclaw-rg --location eastus

# Create Service Bus namespace
az servicebus namespace create \
  --resource-group openclaw-rg \
  --name openclaw-sb-namespace \
  --location eastus

# Create queue
az servicebus queue create \
  --resource-group openclaw-rg \
  --namespace-name openclaw-sb-namespace \
  --name openclaw-create-request-queue
```

---

## Kubernetes Deployment

### 1. Prepare the Cluster

```bash
# Ensure kubectl is configured
kubectl config current-context

# Create namespace
kubectl create namespace openclaw-deployer
```

### 2. Create Secrets

```bash
# Azure Service Bus credentials
kubectl create secret generic azure-servicebus-secret \
  -n openclaw-deployer \
  --from-literal=AZURE_SERVICEBUS_CONNECTION_STRING="your-connection-string" \
  --from-literal=AZURE_SERVICEBUS_QUEUE_NAME="openclaw-create-request-queue" \
  --from-literal=AZURE_USE_DEFAULT_CREDENTIAL="false"
```

### 3. Build and Push Images

```bash
# Set your registry
export DOCKER_REGISTRY=docker.io/yourusername

# Build images
docker build -f docker/Dockerfile.backend -t ${DOCKER_REGISTRY}/openclaw-deployer-backend:latest .
docker build -f docker/Dockerfile.worker -t ${DOCKER_REGISTRY}/openclaw-deployer-worker:latest .
docker build -f docker/Dockerfile.frontend -t ${DOCKER_REGISTRY}/openclaw-deployer-frontend:latest .

# Push images
docker push ${DOCKER_REGISTRY}/openclaw-deployer-backend:latest
docker push ${DOCKER_REGISTRY}/openclaw-deployer-worker:latest
docker push ${DOCKER_REGISTRY}/openclaw-deployer-frontend:latest
```

### 4. Deploy with Kustomize

```bash
# Deploy
kubectl apply -k k8s/overlays/development
```

### 5. Verify Deployment

```bash
# Check pods
kubectl get pods -n openclaw-deployer

# Check services
kubectl get svc -n openclaw-deployer

# View logs
kubectl logs -f deployment/backend -n openclaw-deployer
kubectl logs -f deployment/worker -n openclaw-deployer
```

---

## Configuration Reference

### Model Providers

| Provider | Base URL | API Type | Models |
|----------|----------|----------|--------|
| Qwen | https://portal.qwen.ai/v1 | openai-completions | coder-model, vision-model |
| Gemini | https://generativelanguage.googleapis.com/v1beta | openai-completions | gemini-pro, gemini-pro-vision |
| Claude | https://api.anthropic.com/v1 | anthropic | claude-sonnet-4-20250514, claude-opus-20240229 |
| Kimi2 | https://api.moonshot.cn/v1 | openai-completions | kimi-latest, kimi-chat |

### Identity Files

| File | Description |
|------|-------------|
| `identity.md` | Core identity definition for the agent |
| `agents.md` | Agent behavior and role configuration |
| `heartbeat.md` | Heartbeat and health check configuration |
| `soul.md` | Agent personality and response style |
| `user.md` | User preferences and context |

---

## API Documentation

### Endpoints

#### Create Deployment

```http
POST /api/deployments
Content-Type: application/json

{
  "name": "my-openclaw",
  "namespace": "openclaw",
  "modelProvider": "qwen",
  "identityFiles": {
    "agents": "...",
    "heartbeat": "...",
    "identity": "...",
    "soul": "...",
    "user": "..."
  },
  "workspaceConfig": {
    "path": "/root/.openclaw/workspace"
  }
}
```

Response:
```json
{
  "id": "uuid-here",
  "name": "my-openclaw",
  "status": "queued",
  "message": "Deployment request queued successfully"
}
```

#### List Deployments

```http
GET /api/deployments
```

Response:
```json
{
  "deployments": [
    {
      "id": "uuid-here",
      "name": "my-openclaw",
      "namespace": "openclaw",
      "status": "running",
      "createdAt": "2026-02-22T10:00:00Z",
      "updatedAt": "2026-02-22T10:05:00Z"
    }
  ],
  "total": 1
}
```

#### Get Deployment Status

```http
GET /api/deployments/{id}
```

#### Health Check

```http
GET /health
```

Response:
```json
{"status": "healthy"}
```

---

## Troubleshooting

### Backend Issues

**Cannot connect to Azure Service Bus:**
- Check connection string format
- Verify Service Bus namespace exists
- Check network rules and firewall settings

**Port already in use:**
```bash
# Change port
export SERVER_PORT=8081
```

### Worker Issues

**Cannot access Docker:**
```bash
# Check Docker daemon
systemctl status docker

# Add user to docker group
sudo usermod -aG docker $USER
newgrp docker
```

**Cannot access Kubernetes:**
```bash
# Verify kubeconfig
kubectl config current-context

# Test cluster access
kubectl get nodes
```

### Frontend Issues

**Cannot connect to backend:**
```bash
# Test backend connectivity
curl http://localhost:8080/health

# Update API URL
REACT_APP_API_URL=http://localhost:8080/api
```

### Kubernetes Issues

**Pods not starting:**
```bash
# Check pod status
kubectl describe pod <pod-name> -n openclaw-deployer

# Check logs
kubectl logs <pod-name> -n openclaw-deployer
```

**Secrets not configured:**
```bash
# Verify secret exists
kubectl get secret azure-servicebus-secret -n openclaw-deployer
```

---

## Project Structure

```
openclaw-containerized/
├── backend/                    # Go backend API
│   ├── cmd/
│   │   └── main.go            # Entry point
│   ├── internal/
│   │   ├── handler/           # HTTP handlers
│   │   ├── service/           # Business logic
│   │   ├── queue/             # Azure Service Bus integration
│   │   └── model/             # Data models
│   └── go.mod
├── worker/                     # Go worker service
│   ├── cmd/
│   │   └── main.go            # Entry point
│   ├── internal/
│   │   ├── worker/            # Worker logic
│   │   └── deployer/          # Kubernetes deployment
│   └── go.mod
├── frontend/                   # React UI
│   ├── src/
│   │   ├── components/        # React components
│   │   ├── pages/             # Page components
│   │   ├── services/          # API services
│   │   └── types/             # TypeScript types
│   ├── public/
│   └── package.json
├── docker/                     # Dockerfiles
│   ├── Dockerfile.backend
│   ├── Dockerfile.worker
│   ├── Dockerfile.frontend
│   ├── Dockerfile.openclaw
│   └── nginx.conf
├── k8s/                        # Kubernetes manifests
│   ├── base/
│   │   ├── namespace.yaml
│   │   ├── azure-secret.yaml
│   │   ├── backend.yaml
│   │   ├── worker.yaml
│   │   ├── frontend.yaml
│   │   └── kustomization.yaml
│   └── overlays/
│       ├── development/
│       └── production/
├── config/                     # Configuration templates
│   ├── openclaw.template.json
│   ├── openclaw.qwen.sample.json
│   ├── openclaw.gemini.sample.json
│   ├── openclaw.claude.sample.json
│   └── openclaw.kimi2.sample.json
├── k8s/templates/              # Kubernetes templates
│   └── deployment.yaml.tpl
├── scripts/                    # Deployment scripts
│   ├── deploy.sh
│   └── local-dev.sh
├── README.md
└── QUICKSTART.md
```

---

## License

MIT
