#!/bin/bash

# Quick start script for local development
# This script sets up the entire stack locally using Docker Compose

set -e

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
cd "$SCRIPT_DIR/.."

echo "=== OpenClaw Deployer - Local Development Setup ==="
echo ""

# Check prerequisites
echo "Checking prerequisites..."

if ! command -v docker &> /dev/null; then
    echo "Error: Docker is not installed"
    exit 1
fi

if ! command -v kubectl &> /dev/null; then
    echo "Warning: kubectl is not installed. Kubernetes deployment features will be limited."
fi

if ! command -v go &> /dev/null; then
    echo "Warning: Go is not installed. Building worker/backend locally will not work."
fi

if ! command -v node &> /dev/null; then
    echo "Warning: Node.js is not installed. Building frontend locally will not work."
fi

echo ""
echo "=== Starting RabbitMQ ==="
docker run -d --name openclaw-rabbitmq \
    -p 5672:5672 \
    -p 15672:15672 \
    -e RABBITMQ_DEFAULT_USER=guest \
    -e RABBITMQ_DEFAULT_PASS=guest \
    rabbitmq:3.12-management

echo "RabbitMQ started. Management UI: http://localhost:15672"
echo ""

# Build backend
echo "=== Building Backend ==="
cd backend
go mod download
go build -o ../bin/backend ./cmd/main.go
cd ..

# Build worker
echo "=== Building Worker ==="
cd worker
go mod download
go build -o ../bin/worker ./cmd/main.go
cd ..

# Build frontend
echo "=== Building Frontend ==="
cd frontend
npm install
npm run build
cd ..

echo ""
echo "=== Setup Complete ==="
echo ""
echo "To start the backend:"
echo "  RABBITMQ_URL=amqp://guest:guest@localhost:5672/ ./bin/backend"
echo ""
echo "To start the worker:"
echo "  RABBITMQ_URL=amqp://guest:guest@localhost:5672/ ./bin/worker"
echo ""
echo "To start the frontend:"
echo "  cd frontend && npm start"
echo ""
echo "RabbitMQ Management: http://localhost:15672 (guest/guest)"
