package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gorilla/mux"
	"github.com/openclaw/openclaw-containerized/backend/internal/handler"
	"github.com/openclaw/openclaw-containerized/backend/internal/queue"
	"github.com/openclaw/openclaw-containerized/backend/internal/service"
)

func main() {
	// Get configuration from environment
	serverPort := os.Getenv("SERVER_PORT")
	if serverPort == "" {
		serverPort = "8080"
	}

	// Initialize Azure Service Bus queue service
	queueService, err := queue.NewQueueServiceFromEnv()
	if err != nil {
		log.Fatalf("Failed to initialize queue service: %v", err)
	}
	defer queueService.Close()

	// Ensure queue exists
	if err := queueService.EnsureQueue(); err != nil {
		log.Printf("Warning: failed to ensure queue exists: %v", err)
	}

	// Initialize deployment service
	deploymentService := service.NewDeploymentService(queueService)

	// Initialize handler
	deploymentHandler := handler.NewDeploymentHandler(deploymentService)

	// Setup routes
	router := mux.NewRouter()

	// API routes
	apiRouter := router.PathPrefix("/api").Subrouter()
	apiRouter.HandleFunc("/deployments", deploymentHandler.CreateDeployment).Methods("POST")
	apiRouter.HandleFunc("/deployments", deploymentHandler.ListDeployments).Methods("GET")
	apiRouter.HandleFunc("/deployments/{id}", deploymentHandler.GetDeployment).Methods("GET")

	// Health check
	router.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"status":"healthy"}`))
	}).Methods("GET")

	// Setup graceful shutdown
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// Handle OS signals
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)

	go func() {
		<-sigChan
		log.Println("Shutting down server...")
		cancel()
	}()

	// Start server
	server := &http.Server{
		Addr:         ":" + serverPort,
		Handler:      router,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 15 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	go func() {
		log.Printf("Starting server on port %s", serverPort)
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("Server failed: %v", err)
		}
	}()

	<-ctx.Done()

	// Graceful shutdown with timeout
	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer shutdownCancel()

	if err := server.Shutdown(shutdownCtx); err != nil {
		log.Printf("Server shutdown error: %v", err)
	}

	log.Println("Server stopped")
}
