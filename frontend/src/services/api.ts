import axios from 'axios';
import {
  DeploymentRequest,
  DeploymentResponse,
  DeploymentStatus,
  ListDeploymentsResponse,
} from '../types';

const API_BASE_URL = process.env.REACT_APP_API_URL || 'http://localhost:8080/api';

const api = axios.create({
  baseURL: API_BASE_URL,
  headers: {
    'Content-Type': 'application/json',
  },
});

export const deploymentService = {
  async createDeployment(request: DeploymentRequest): Promise<DeploymentResponse> {
    const response = await api.post<DeploymentResponse>('/deployments', request);
    return response.data;
  },

  async getDeployment(id: string): Promise<DeploymentStatus> {
    const response = await api.get<DeploymentStatus>(`/deployments/${id}`);
    return response.data;
  },

  async listDeployments(): Promise<ListDeploymentsResponse> {
    const response = await api.get<ListDeploymentsResponse>('/deployments');
    return response.data;
  },

  async healthCheck(): Promise<{ status: string }> {
    const response = await api.get<{ status: string }>('/health');
    return response.data;
  },
};
