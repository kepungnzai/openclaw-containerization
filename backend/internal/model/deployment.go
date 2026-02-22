package model

// ModelProvider represents the LLM provider type
type ModelProvider string

const (
	ModelProviderQwen   ModelProvider = "qwen"
	ModelProviderGemini ModelProvider = "gemini"
	ModelProviderClaude ModelProvider = "claude"
	ModelProviderKimi2  ModelProvider = "kimi2"
)

// DeploymentRequest represents a request to create an OpenClaw deployment
type DeploymentRequest struct {
	ID              string            `json:"id"`
	Name            string            `json:"name"`
	Namespace       string            `json:"namespace"`
	ModelProvider   ModelProvider     `json:"modelProvider"`
	IdentityFiles   IdentityFiles     `json:"identityFiles"`
	WorkspaceConfig WorkspaceConfig   `json:"workspaceConfig"`
	CreatedAt       string            `json:"createdAt"`
}

// IdentityFiles contains the identity configuration files
type IdentityFiles struct {
	Agents    string `json:"agents"`
	Heartbeat string `json:"heartbeat"`
	Identity  string `json:"identity"`
	Soul      string `json:"soul"`
	User      string `json:"user"`
}

// WorkspaceConfig contains workspace configuration
type WorkspaceConfig struct {
	Path string `json:"path"`
}

// DeploymentResponse represents the response after creating a deployment
type DeploymentResponse struct {
	ID             string `json:"id"`
	Name           string `json:"name"`
	Namespace      string `json:"namespace"`
	Status         string `json:"status"`
	Message        string `json:"message"`
	KubeConfigPath string `json:"kubeConfigPath,omitempty"`
}

// DeploymentStatus represents the current status of a deployment
type DeploymentStatus struct {
	ID        string `json:"id"`
	Name      string `json:"name"`
	Namespace string `json:"namespace"`
	Status    string `json:"status"`
	CreatedAt string `json:"createdAt"`
	UpdatedAt string `json:"updatedAt"`
}

// ListDeploymentsResponse represents the response for listing deployments
type ListDeploymentsResponse struct {
	Deployments []DeploymentStatus `json:"deployments"`
	Total       int                `json:"total"`
}
