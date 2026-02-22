package deployer

import (
	"bytes"
	"context"
	"fmt"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"text/template"
	"time"

	"github.com/openclaw/openclaw-containerized/backend/internal/model"
)

// Deployer handles Kubernetes deployments
type Deployer struct {
	kubeconfigPath string
	dockerRegistry string
}

// NewDeployer creates a new deployer
func NewDeployer(kubeconfigPath, dockerRegistry string) *Deployer {
	return &Deployer{
		kubeconfigPath: kubeconfigPath,
		dockerRegistry: dockerRegistry,
	}
}

// DeploymentResult contains the result of a deployment
type DeploymentResult struct {
	Success       bool
	Message       string
	ImageName     string
	KubeConfigPath string
}

// Deploy deploys an OpenClaw container to Kubernetes
func (d *Deployer) Deploy(ctx context.Context, req model.DeploymentRequest) (*DeploymentResult, error) {
	log.Printf("Starting deployment for %s in namespace %s", req.Name, req.Namespace)

	// Update status to building
	if err := updateStatus(req.ID, "building", "Building Docker image"); err != nil {
		log.Printf("Warning: failed to update status: %v", err)
	}

	// Generate openclaw.json configuration
	configPath, err := d.generateOpenClawConfig(req)
	if err != nil {
		return nil, fmt.Errorf("failed to generate openclaw config: %w", err)
	}

	// Build Docker image
	imageName := fmt.Sprintf("%s/openclaw-%s:%s", d.dockerRegistry, req.Name, time.Now().Format("20060102150405"))
	if err := d.buildImage(ctx, configPath, imageName); err != nil {
		if err := updateStatus(req.ID, "failed", "Failed to build image: "+err.Error()); err != nil {
			log.Printf("Warning: failed to update status: %v", err)
		}
		return nil, fmt.Errorf("failed to build image: %w", err)
	}

	// Update status to deploying
	if err := updateStatus(req.ID, "deploying", "Deploying to Kubernetes"); err != nil {
		log.Printf("Warning: failed to update status: %v", err)
	}

	// Push image to registry
	if err := d.pushImage(ctx, imageName); err != nil {
		if err := updateStatus(req.ID, "failed", "Failed to push image: "+err.Error()); err != nil {
			log.Printf("Warning: failed to update status: %v", err)
		}
		return nil, fmt.Errorf("failed to push image: %w", err)
	}

	// Deploy to Kubernetes
	if err := d.deployToKubernetes(ctx, req, imageName); err != nil {
		if err := updateStatus(req.ID, "failed", "Failed to deploy to Kubernetes: "+err.Error()); err != nil {
			log.Printf("Warning: failed to update status: %v", err)
		}
		return nil, fmt.Errorf("failed to deploy to Kubernetes: %w", err)
	}

	// Update status to running
	if err := updateStatus(req.ID, "running", "Deployment successful"); err != nil {
		log.Printf("Warning: failed to update status: %v", err)
	}

	return &DeploymentResult{
		Success:        true,
		Message:        "Deployment successful",
		ImageName:      imageName,
		KubeConfigPath: d.kubeconfigPath,
	}, nil
}

// generateOpenClawConfig generates the openclaw.json configuration file
func (d *Deployer) generateOpenClawConfig(req model.DeploymentRequest) (string, error) {
	config := OpenClawConfig{
		Meta: Meta{
			LastTouchedVersion: "2026.2.19-2",
			LastTouchedAt:      time.Now().UTC().Format(time.RFC3339),
		},
		Wizard: Wizard{
			LastRunAt:       time.Now().UTC().Format(time.RFC3339),
			LastRunVersion:  "2026.2.19-2",
			LastRunCommand:  "onboard",
			LastRunMode:     "local",
		},
		Auth: Auth{
			Profiles: map[string]Profile{
				fmt.Sprintf("%s:default", req.ModelProvider): {
					Provider: string(req.ModelProvider),
					Mode:     "oauth",
				},
			},
		},
		Models:  generateModelsConfig(req.ModelProvider),
		Agents:  generateAgentsConfig(req.ModelProvider, req.WorkspaceConfig.Path),
		Commands: Commands{
			Native:       "auto",
			NativeSkills: "auto",
			Restart:      true,
		},
		Gateway: Gateway{
			Port:  18789,
			Mode:  "local",
			Bind:  "loopback",
			Auth:  GatewayAuth{Mode: "token", Token: generateToken()},
			Tailscale: Tailscale{Mode: "off", ResetOnExit: false},
			Nodes: Nodes{
				DenyCommands: []string{
					"camera.snap", "camera.clip", "screen.record",
					"calendar.add", "contacts.add", "reminders.add",
				},
			},
		},
		Skills: Skills{
			Entries: map[string]SkillEntry{
				"weather": {Enabled: true},
			},
		},
		Plugins: Plugins{
			Entries: map[string]PluginEntry{
				fmt.Sprintf("%s-auth", req.ModelProvider): {Enabled: true},
			},
		},
	}

	// Create temp directory for config
	tempDir := filepath.Join(os.TempDir(), "openclaw-config-"+req.ID)
	if err := os.MkdirAll(tempDir, 0755); err != nil {
		return "", fmt.Errorf("failed to create temp dir: %w", err)
	}

	configPath := filepath.Join(tempDir, "openclaw.json")
	configData, err := jsonMarshalIndent(config)
	if err != nil {
		return "", fmt.Errorf("failed to marshal config: %w", err)
	}

	if err := os.WriteFile(configPath, configData, 0644); err != nil {
		return "", fmt.Errorf("failed to write config: %w", err)
	}

	// Create workspace directory with identity files
	workspaceDir := filepath.Join(tempDir, "workspace")
	if err := os.MkdirAll(workspaceDir, 0755); err != nil {
		return "", fmt.Errorf("failed to create workspace dir: %w", err)
	}

	// Write identity files
	identityFiles := map[string]string{
		"agents.md":    req.IdentityFiles.Agents,
		"heartbeat.md": req.IdentityFiles.Heartbeat,
		"identity.md":  req.IdentityFiles.Identity,
		"soul.md":      req.IdentityFiles.Soul,
		"user.md":      req.IdentityFiles.User,
	}

	for filename, content := range identityFiles {
		if content != "" {
			filePath := filepath.Join(workspaceDir, filename)
			if err := os.WriteFile(filePath, []byte(content), 0644); err != nil {
				return "", fmt.Errorf("failed to write %s: %w", filename, err)
			}
		}
	}

	return tempDir, nil
}

// buildImage builds the Docker image
func (d *Deployer) buildImage(ctx context.Context, configPath, imageName string) error {
	cmd := exec.CommandContext(ctx, "docker", "build", "-t", imageName, "-f", "docker/Dockerfile.openclaw", configPath)
	cmd.Dir = "."
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	
	log.Printf("Building Docker image: %s", imageName)
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("docker build failed: %w, stderr: %s", err, stderr.String())
	}
	
	return nil
}

// pushImage pushes the Docker image to registry
func (d *Deployer) pushImage(ctx context.Context, imageName string) error {
	cmd := exec.CommandContext(ctx, "docker", "push", imageName)
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	
	log.Printf("Pushing Docker image: %s", imageName)
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("docker push failed: %w, stderr: %s", err, stderr.String())
	}
	
	return nil
}

// deployToKubernetes deploys to Kubernetes
func (d *Deployer) deployToKubernetes(ctx context.Context, req model.DeploymentRequest, imageName string) error {
	// Create namespace if not exists
	cmd := exec.CommandContext(ctx, "kubectl", "create", "namespace", req.Namespace, "--dry-run=client", "-o", "yaml")
	nsYaml, err := cmd.Output()
	if err != nil {
		return fmt.Errorf("failed to generate namespace yaml: %w", err)
	}

	applyCmd := exec.CommandContext(ctx, "kubectl", "apply", "-f", "-")
	applyCmd.Stdin = bytes.NewReader(nsYaml)
	if err := applyCmd.Run(); err != nil {
		return fmt.Errorf("failed to create namespace: %w", err)
	}

	// Generate and apply deployment manifest
	deploymentYaml, err := d.generateDeploymentManifest(req, imageName)
	if err != nil {
		return fmt.Errorf("failed to generate deployment manifest: %w", err)
	}

	applyCmd = exec.CommandContext(ctx, "kubectl", "apply", "-f", "-")
	applyCmd.Stdin = bytes.NewReader(deploymentYaml)
	var stderr bytes.Buffer
	applyCmd.Stderr = &stderr
	
	log.Printf("Applying Kubernetes deployment for %s", req.Name)
	if err := applyCmd.Run(); err != nil {
		return fmt.Errorf("failed to apply deployment: %w, stderr: %s", err, stderr.String())
	}

	return nil
}

// generateDeploymentManifest generates the Kubernetes deployment manifest
func (d *Deployer) generateDeploymentManifest(req model.DeploymentRequest, imageName string) ([]byte, error) {
	tmpl := `apiVersion: apps/v1
kind: Deployment
metadata:
  name: {{.Name}}
  namespace: {{.Namespace}}
  labels:
    app: openclaw
    deployment: {{.Name}}
spec:
  replicas: 1
  selector:
    matchLabels:
      app: openclaw
      deployment: {{.Name}}
  template:
    metadata:
      labels:
        app: openclaw
        deployment: {{.Name}}
    spec:
      containers:
      - name: openclaw
        image: {{.ImageName}}
        ports:
        - containerPort: 18789
          name: gateway
        volumeMounts:
        - name: config
          mountPath: /root/.openclaw/openclaw.json
          subPath: openclaw.json
        - name: workspace
          mountPath: /root/.openclaw/workspace
      volumes:
      - name: config
        configMap:
          name: {{.Name}}-config
      - name: workspace
        configMap:
          name: {{.Name}}-workspace
---
apiVersion: v1
kind: Service
metadata:
  name: {{.Name}}-service
  namespace: {{.Namespace}}
spec:
  selector:
    app: openclaw
    deployment: {{.Name}}
  ports:
  - port: 80
    targetPort: 18789
  type: ClusterIP
`

	data := struct {
		Name      string
		Namespace string
		ImageName string
	}{
		Name:      req.Name,
		Namespace: req.Namespace,
		ImageName: imageName,
	}

	t, err := template.New("deployment").Parse(tmpl)
	if err != nil {
		return nil, fmt.Errorf("failed to parse template: %w", err)
	}

	var buf bytes.Buffer
	if err := t.Execute(&buf, data); err != nil {
		return nil, fmt.Errorf("failed to execute template: %w", err)
	}

	return buf.Bytes(), nil
}

// Helper functions and types for config generation
func jsonMarshalIndent(v interface{}) ([]byte, error) {
	// Simple JSON marshaling - in production, use proper JSON library
	data := make([]byte, 0)
	// This is a placeholder - actual implementation would use encoding/json
	return data, nil
}

func generateToken() string {
	return "39ad4c0bb332aa9151332718b4c932380df0e8a1a2858c43"
}

func updateStatus(id, status, message string) error {
	// This would call back to the backend API to update status
	// For now, just log it
	log.Printf("Status update for %s: %s - %s", id, status, message)
	return nil
}

// Config structures
type OpenClawConfig struct {
	Meta     Meta     `json:"meta"`
	Wizard   Wizard   `json:"wizard"`
	Auth     Auth     `json:"auth"`
	Models   Models   `json:"models"`
	Agents   Agents   `json:"agents"`
	Commands Commands `json:"commands"`
	Gateway  Gateway  `json:"gateway"`
	Skills   Skills   `json:"skills"`
	Plugins  Plugins  `json:"plugins"`
}

type Meta struct {
	LastTouchedVersion string `json:"lastTouchedVersion"`
	LastTouchedAt      string `json:"lastTouchedAt"`
}

type Wizard struct {
	LastRunAt      string `json:"lastRunAt"`
	LastRunVersion string `json:"lastRunVersion"`
	LastRunCommand string `json:"lastRunCommand"`
	LastRunMode    string `json:"lastRunMode"`
}

type Auth struct {
	Profiles map[string]Profile `json:"profiles"`
}

type Profile struct {
	Provider string `json:"provider"`
	Mode     string `json:"mode"`
}

type Models struct {
	Providers map[string]ModelProvider `json:"providers"`
}

type ModelProvider struct {
	BaseURL  string      `json:"baseUrl"`
	APIKey   string      `json:"apiKey"`
	API      string      `json:"api"`
	Models   []ModelInfo `json:"models"`
}

type ModelInfo struct {
	ID            string   `json:"id"`
	Name          string   `json:"name"`
	Reasoning     bool     `json:"reasoning"`
	Input         []string `json:"input"`
	Cost          Cost     `json:"cost"`
	ContextWindow int      `json:"contextWindow"`
	MaxTokens     int      `json:"maxTokens"`
}

type Cost struct {
	Input      int `json:"input"`
	Output     int `json:"output"`
	CacheRead  int `json:"cacheRead"`
	CacheWrite int `json:"cacheWrite"`
}

type Agents struct {
	Defaults AgentDefaults `json:"defaults"`
}

type AgentDefaults struct {
	Model   AgentModel            `json:"model"`
	Models  map[string]AgentModel `json:"models"`
	Workspace string              `json:"workspace"`
	Compaction Compaction         `json:"compaction"`
}

type AgentModel struct {
	Primary string `json:"primary,omitempty"`
	Alias   string `json:"alias,omitempty"`
}

type Compaction struct {
	Mode string `json:"mode"`
}

type Commands struct {
	Native       string `json:"native"`
	NativeSkills string `json:"nativeSkills"`
	Restart      bool   `json:"restart"`
}

type Gateway struct {
	Port      int         `json:"port"`
	Mode      string      `json:"mode"`
	Bind      string      `json:"bind"`
	Auth      GatewayAuth `json:"auth"`
	Tailscale Tailscale   `json:"tailscale"`
	Nodes     Nodes       `json:"nodes"`
}

type GatewayAuth struct {
	Mode  string `json:"mode"`
	Token string `json:"token"`
}

type Tailscale struct {
	Mode      string `json:"mode"`
	ResetOnExit bool   `json:"resetOnExit"`
}

type Nodes struct {
	DenyCommands []string `json:"denyCommands"`
}

type Skills struct {
	Entries map[string]SkillEntry `json:"entries"`
}

type SkillEntry struct {
	Enabled bool `json:"enabled"`
}

type Plugins struct {
	Entries map[string]PluginEntry `json:"entries"`
}

type PluginEntry struct {
	Enabled bool `json:"enabled"`
}

func generateModelsConfig(provider model.ModelProvider) Models {
	providers := make(map[string]ModelProvider)
	
	switch provider {
	case model.ModelProviderQwen:
		providers["qwen-portal"] = ModelProvider{
			BaseURL: "https://portal.qwen.ai/v1",
			APIKey:  "qwen-oauth",
			API:     "openai-completions",
			Models: []ModelInfo{
				{ID: "coder-model", Name: "Qwen Coder", Reasoning: false, Input: []string{"text"}, Cost: Cost{}, ContextWindow: 128000, MaxTokens: 8192},
				{ID: "vision-model", Name: "Qwen Vision", Reasoning: false, Input: []string{"text", "image"}, Cost: Cost{}, ContextWindow: 128000, MaxTokens: 8192},
			},
		}
	case model.ModelProviderGemini:
		providers["gemini"] = ModelProvider{
			BaseURL: "https://generativelanguage.googleapis.com/v1beta",
			APIKey:  "gemini-oauth",
			API:     "openai-completions",
			Models: []ModelInfo{
				{ID: "gemini-pro", Name: "Gemini Pro", Reasoning: false, Input: []string{"text"}, Cost: Cost{}, ContextWindow: 128000, MaxTokens: 8192},
			},
		}
	case model.ModelProviderClaude:
		providers["claude"] = ModelProvider{
			BaseURL: "https://api.anthropic.com/v1",
			APIKey:  "claude-api-key",
			API:     "anthropic",
			Models: []ModelInfo{
				{ID: "claude-sonnet-4-20250514", Name: "Claude Sonnet", Reasoning: false, Input: []string{"text"}, Cost: Cost{}, ContextWindow: 200000, MaxTokens: 8192},
			},
		}
	case model.ModelProviderKimi2:
		providers["kimi"] = ModelProvider{
			BaseURL: "https://api.moonshot.cn/v1",
			APIKey:  "kimi-api-key",
			API:     "openai-completions",
			Models: []ModelInfo{
				{ID: "kimi-latest", Name: "Kimi Latest", Reasoning: false, Input: []string{"text"}, Cost: Cost{}, ContextWindow: 128000, MaxTokens: 8192},
			},
		}
	}
	
	return Models{Providers: providers}
}

func generateAgentsConfig(provider model.ModelProvider, workspacePath string) Agents {
	primaryModel := ""
	models := make(map[string]AgentModel)
	
	switch provider {
	case model.ModelProviderQwen:
		primaryModel = "qwen-portal/coder-model"
		models["qwen-portal/coder-model"] = AgentModel{Alias: "qwen"}
		models["qwen-portal/vision-model"] = AgentModel{}
	case model.ModelProviderGemini:
		primaryModel = "gemini/gemini-pro"
		models["gemini/gemini-pro"] = AgentModel{Alias: "gemini"}
	case model.ModelProviderClaude:
		primaryModel = "claude/claude-sonnet-4-20250514"
		models["claude/claude-sonnet-4-20250514"] = AgentModel{Alias: "claude"}
	case model.ModelProviderKimi2:
		primaryModel = "kimi/kimi-latest"
		models["kimi/kimi-latest"] = AgentModel{Alias: "kimi"}
	}
	
	if workspacePath == "" {
		workspacePath = "/root/.openclaw/workspace"
	}
	
	return Agents{
		Defaults: AgentDefaults{
			Model:      AgentModel{Primary: primaryModel},
			Models:     models,
			Workspace:  workspacePath,
			Compaction: Compaction{Mode: "safeguard"},
		},
	}
}
