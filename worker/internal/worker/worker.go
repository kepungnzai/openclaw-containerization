package worker

import (
	"context"
	"log"
	"os"
	"time"

	"github.com/openclaw/openclaw-containerized/backend/internal/model"
	"github.com/openclaw/openclaw-containerized/backend/internal/queue"
	"github.com/openclaw/openclaw-containerized/worker/internal/deployer"
)

// Worker processes deployment requests from the Azure Service Bus queue
type Worker struct {
	queueService *queue.QueueService
	deployer     *deployer.Deployer
}

// NewWorker creates a new worker
func NewWorker(queueService *queue.QueueService, kubeconfigPath, dockerRegistry string) *Worker {
	return &Worker{
		queueService: queueService,
		deployer:     deployer.NewDeployer(kubeconfigPath, dockerRegistry),
	}
}

// Start starts the worker
func (w *Worker) Start(ctx context.Context) error {
	log.Println("Starting worker...")

	handler := func(req model.DeploymentRequest) error {
		log.Printf("Processing deployment request: %s", req.ID)

		result, err := w.deployer.Deploy(ctx, req)
		if err != nil {
			log.Printf("Deployment failed for %s: %v", req.ID, err)
			return err
		}

		log.Printf("Deployment successful for %s: %s", req.ID, result.ImageName)
		return nil
	}

	if err := w.queueService.ConsumeDeploymentRequests(ctx, handler); err != nil {
		return err
	}

	return nil
}

// GetEnvOrDefault returns environment variable or default value
func GetEnvOrDefault(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

// GetEnvDurationOrDefault returns environment variable as duration or default
func GetEnvDurationOrDefault(key string, defaultValue time.Duration) time.Duration {
	if value := os.Getenv(key); value != "" {
		if d, err := time.ParseDuration(value); err == nil {
			return d
		}
	}
	return defaultValue
}
