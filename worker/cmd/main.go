package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"syscall"

	"github.com/openclaw/openclaw-containerized/backend/internal/queue"
	"github.com/openclaw/openclaw-containerized/worker/internal/worker"
)

func main() {
	// Get configuration from environment
	kubeconfigPath := worker.GetEnvOrDefault("KUBECONFIG", "~/.kube/config")
	dockerRegistry := worker.GetEnvOrDefault("DOCKER_REGISTRY", "docker.io")

	// Initialize Azure Service Bus queue service from environment
	queueService, err := queue.NewQueueServiceFromEnv()
	if err != nil {
		log.Fatalf("Failed to initialize queue service: %v", err)
	}
	defer queueService.Close()

	// Ensure queue exists
	if err := queueService.EnsureQueue(); err != nil {
		log.Printf("Warning: failed to ensure queue exists: %v", err)
	}

	// Create worker
	workerInstance := worker.NewWorker(queueService, kubeconfigPath, dockerRegistry)

	// Setup context for graceful shutdown
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// Handle OS signals
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)

	// Start worker in goroutine
	go func() {
		if err := workerInstance.Start(ctx); err != nil {
			log.Printf("Worker error: %v", err)
		}
	}()

	log.Println("Worker started. Waiting for deployment requests from Azure Service Bus...")

	// Wait for shutdown signal
	<-sigChan
	log.Println("Shutting down worker...")
	cancel()
}
