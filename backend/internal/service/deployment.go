package service

import (
	"context"
	"fmt"
	"log"
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/openclaw/openclaw-containerized/backend/internal/model"
	"github.com/openclaw/openclaw-containerized/backend/internal/queue"
)

// DeploymentService handles deployment business logic
type DeploymentService struct {
	queueService  *queue.QueueService
	deployments   map[string]model.DeploymentStatus
	deploymentsMu sync.RWMutex
}

// NewDeploymentService creates a new deployment service
func NewDeploymentService(queueService *queue.QueueService) *DeploymentService {
	return &DeploymentService{
		queueService: queueService,
		deployments:  make(map[string]model.DeploymentStatus),
	}
}

// CreateDeployment creates a new deployment request
func (s *DeploymentService) CreateDeployment(ctx context.Context, req model.DeploymentRequest) (*model.DeploymentResponse, error) {
	// Generate unique ID
	req.ID = uuid.New().String()
	req.CreatedAt = time.Now().UTC().Format(time.RFC3339)

	// Store initial status
	status := model.DeploymentStatus{
		ID:        req.ID,
		Name:      req.Name,
		Namespace: req.Namespace,
		Status:    "pending",
		CreatedAt: req.CreatedAt,
		UpdatedAt: req.CreatedAt,
	}

	s.deploymentsMu.Lock()
	s.deployments[req.ID] = status
	s.deploymentsMu.Unlock()

	// Publish to Azure Service Bus
	if err := s.queueService.PublishDeploymentRequest(ctx, req); err != nil {
		status.Status = "failed"
		status.UpdatedAt = time.Now().UTC().Format(time.RFC3339)
		s.deploymentsMu.Lock()
		s.deployments[req.ID] = status
		s.deploymentsMu.Unlock()
		return nil, fmt.Errorf("failed to publish to Azure Service Bus: %w", err)
	}

	// Update status to queued
	status.Status = "queued"
	status.UpdatedAt = time.Now().UTC().Format(time.RFC3339)
	s.deploymentsMu.Lock()
	s.deployments[req.ID] = status
	s.deploymentsMu.Unlock()

	log.Printf("Deployment request %s created and queued in Azure Service Bus", req.ID)

	return &model.DeploymentResponse{
		ID:      req.ID,
		Name:    req.Name,
		Status:  "queued",
		Message: "Deployment request queued successfully",
	}, nil
}

// GetDeploymentStatus returns the status of a deployment
func (s *DeploymentService) GetDeploymentStatus(id string) (*model.DeploymentStatus, error) {
	s.deploymentsMu.RLock()
	defer s.deploymentsMu.RUnlock()

	status, exists := s.deployments[id]
	if !exists {
		return nil, fmt.Errorf("deployment %s not found", id)
	}

	return &status, nil
}

// ListDeployments returns all deployments
func (s *DeploymentService) ListDeployments() []model.DeploymentStatus {
	s.deploymentsMu.RLock()
	defer s.deploymentsMu.RUnlock()

	deployments := make([]model.DeploymentStatus, 0, len(s.deployments))
	for _, d := range s.deployments {
		deployments = append(deployments, d)
	}

	return deployments
}

// UpdateDeploymentStatus updates the status of a deployment (called by worker)
func (s *DeploymentService) UpdateDeploymentStatus(id, status, message string) error {
	s.deploymentsMu.Lock()
	defer s.deploymentsMu.Unlock()

	d, exists := s.deployments[id]
	if !exists {
		return fmt.Errorf("deployment %s not found", id)
	}

	d.Status = status
	d.UpdatedAt = time.Now().UTC().Format(time.RFC3339)
	s.deployments[id] = d

	log.Printf("Deployment %s status updated to %s: %s", id, status, message)
	return nil
}
