package queue

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"os"
	"time"

	"github.com/Azure/azure-sdk-for-go/sdk/azidentity"
	"github.com/Azure/azure-sdk-for-go/sdk/messaging/azservicebus"
	"github.com/openclaw/openclaw-containerized/backend/internal/model"
)

// QueueService handles Azure Service Bus operations
type QueueService struct {
	client       *azservicebus.Client
	sender       *azservicebus.Sender
	queueName    string
	connectionString string
}

// QueueConfig holds the configuration for the queue service
type QueueConfig struct {
	ConnectionString string
	QueueName        string
	UseDefaultCredential bool
	TenantID         string
	ClientID         string
	ClientSecret     string
}

// NewQueueService creates a new Azure Service Bus queue service
func NewQueueService(config QueueConfig) (*QueueService, error) {
	var client *azservicebus.Client
	var err error

	if config.UseDefaultCredential {
		// Use DefaultAzureCredential for managed identity or Azure CLI login
		cred, err := azidentity.NewDefaultAzureCredential(nil)
		if err != nil {
			return nil, fmt.Errorf("failed to create default credential: %w", err)
		}
		client, err = azservicebus.NewClient(config.ConnectionString, cred, nil)
		if err != nil {
			return nil, fmt.Errorf("failed to create client with default credential: %w", err)
		}
	} else if config.TenantID != "" && config.ClientID != "" && config.ClientSecret != "" {
		// Use client credentials
		cred, err := azidentity.NewClientSecretCredential(config.TenantID, config.ClientID, config.ClientSecret, nil)
		if err != nil {
			return nil, fmt.Errorf("failed to create client secret credential: %w", err)
		}
		client, err = azservicebus.NewClient(config.ConnectionString, cred, nil)
		if err != nil {
			return nil, fmt.Errorf("failed to create client with client secret: %w", err)
		}
	} else if config.ConnectionString != "" {
		// Use connection string
		client, err = azservicebus.NewClientFromConnectionString(config.ConnectionString, nil)
		if err != nil {
			return nil, fmt.Errorf("failed to create client from connection string: %w", err)
		}
	} else {
		return nil, fmt.Errorf("no valid authentication method provided")
	}

	queueName := config.QueueName
	if queueName == "" {
		queueName = "openclaw-create-request-queue"
	}

	// Create sender
	sender, err := client.NewSender(queueName, nil)
	if err != nil {
		client.Close(context.Background())
		return nil, fmt.Errorf("failed to create sender: %w", err)
	}

	return &QueueService{
		client:    client,
		sender:    sender,
		queueName: queueName,
	}, nil
}

// NewQueueServiceFromEnv creates a queue service from environment variables
func NewQueueServiceFromEnv() (*QueueService, error) {
	config := QueueConfig{
		ConnectionString:     os.Getenv("AZURE_SERVICEBUS_CONNECTION_STRING"),
		QueueName:            os.Getenv("AZURE_SERVICEBUS_QUEUE_NAME"),
		UseDefaultCredential: os.Getenv("AZURE_USE_DEFAULT_CREDENTIAL") == "true",
		TenantID:             os.Getenv("AZURE_TENANT_ID"),
		ClientID:             os.Getenv("AZURE_CLIENT_ID"),
		ClientSecret:         os.Getenv("AZURE_CLIENT_SECRET"),
	}

	// If connection string is not set, use namespace with credentials
	if config.ConnectionString == "" {
		namespace := os.Getenv("AZURE_SERVICEBUS_NAMESPACE")
		if namespace != "" {
			config.ConnectionString = fmt.Sprintf("sb://%s.servicebus.windows.net/", namespace)
		}
	}

	return NewQueueService(config)
}

// Close closes the queue connection
func (q *QueueService) Close() error {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if q.sender != nil {
		if err := q.sender.Close(ctx); err != nil {
			log.Printf("failed to close sender: %v", err)
		}
	}
	if q.client != nil {
		return q.client.Close(ctx)
	}
	return nil
}

// EnsureQueue ensures the queue exists (requires management plane access)
func (q *QueueService) EnsureQueue() error {
	// Azure Service Bus queues are typically created via ARM templates or Azure CLI
	// This is a placeholder - in production, ensure queue exists via Azure CLI or ARM
	log.Printf("Queue '%s' should exist in Service Bus namespace", q.queueName)
	return nil
}

// PublishDeploymentRequest publishes a deployment request to the queue
func (q *QueueService) PublishDeploymentRequest(ctx context.Context, req model.DeploymentRequest) error {
	data, err := json.Marshal(req)
	if err != nil {
		return fmt.Errorf("failed to marshal request: %w", err)
	}

	msg := &azservicebus.Message{
		Body:           data,
		ContentType:    toPtr("application/json"),
		CorrelationID:  toPtr(req.ID),
		MessageID:      toPtr(fmt.Sprintf("deployment-%s", req.ID)),
	}

	err = q.sender.SendMessage(ctx, msg, nil)
	if err != nil {
		return fmt.Errorf("failed to send message: %w", err)
	}

	log.Printf("Published deployment request %s to queue '%s'", req.ID, q.queueName)
	return nil
}

// ConsumeDeploymentRequests consumes deployment requests from the queue
func (q *QueueService) ConsumeDeploymentRequests(ctx context.Context, handler func(model.DeploymentRequest) error) error {
	receiver, err := q.client.NewReceiverForQueue(q.queueName, nil)
	if err != nil {
		return fmt.Errorf("failed to create receiver: %w", err)
	}
	defer receiver.Close(ctx)

	log.Printf("Starting to consume messages from queue '%s'", q.queueName)

	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		default:
			messages, err := receiver.ReceiveMessages(ctx, 1, nil)
			if err != nil {
				log.Printf("Error receiving messages: %v", err)
				time.Sleep(5 * time.Second)
				continue
			}

			for _, msg := range messages {
				var req model.DeploymentRequest
				if err := json.Unmarshal(msg.Body, &req); err != nil {
					log.Printf("failed to unmarshal message: %v", err)
					// Dead letter the message
					receiver.DeadLetterMessage(ctx, msg, nil)
					continue
				}

				log.Printf("Received deployment request %s", req.ID)

				if err := handler(req); err != nil {
					log.Printf("failed to process request %s: %v", req.ID, err)
					// Abandon the message for retry
					receiver.AbandonMessage(ctx, msg, nil)
					continue
				}

				// Complete the message
				if err := receiver.CompleteMessage(ctx, msg, nil); err != nil {
					log.Printf("failed to complete message: %v", err)
				}
			}
		}
	}
}

func toPtr[T any](v T) *T {
	return &v
}
