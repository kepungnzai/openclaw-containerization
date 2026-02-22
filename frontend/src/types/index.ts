export interface DeploymentRequest {
  id?: string;
  name: string;
  namespace: string;
  modelProvider: ModelProvider;
  identityFiles: IdentityFiles;
  workspaceConfig: WorkspaceConfig;
}

export type ModelProvider = 'qwen' | 'gemini' | 'claude' | 'kimi2';

export interface IdentityFiles {
  agents: string;
  heartbeat: string;
  identity: string;
  soul: string;
  user: string;
}

export interface WorkspaceConfig {
  path: string;
}

export interface DeploymentResponse {
  id: string;
  name: string;
  namespace: string;
  status: string;
  message: string;
  kubeConfigPath?: string;
}

export interface DeploymentStatus {
  id: string;
  name: string;
  namespace: string;
  status: string;
  createdAt: string;
  updatedAt: string;
}

export interface ListDeploymentsResponse {
  deployments: DeploymentStatus[];
  total: number;
}

export const MODEL_PROVIDERS: { value: ModelProvider; label: string }[] = [
  { value: 'qwen', label: 'Qwen' },
  { value: 'gemini', label: 'Gemini' },
  { value: 'claude', label: 'Claude' },
  { value: 'kimi2', label: 'Kimi2' },
];
