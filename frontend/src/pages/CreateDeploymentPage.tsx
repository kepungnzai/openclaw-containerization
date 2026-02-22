import React, { useState } from 'react';
import { DeploymentForm } from '../components/DeploymentForm';
import { IdentityConfig } from '../components/IdentityConfig';
import { deploymentService } from '../services/api';
import { IdentityFiles } from '../types';

interface CreateDeploymentPageProps {
  onDeploymentCreated: () => void;
}

export const CreateDeploymentPage: React.FC<CreateDeploymentPageProps> = ({ onDeploymentCreated }) => {
  const [name, setName] = useState('');
  const [namespace, setNamespace] = useState('');
  const [modelProvider, setModelProvider] = useState('');
  const [identityFiles, setIdentityFiles] = useState<IdentityFiles>({
    agents: '',
    heartbeat: '',
    identity: '',
    soul: '',
    user: '',
  });
  const [workspacePath, setWorkspacePath] = useState('/root/.openclaw/workspace');
  const [isLoading, setIsLoading] = useState(false);
  const [errors, setErrors] = useState<Record<string, string>>({});
  const [identityErrors, setIdentityErrors] = useState<Partial<Record<keyof IdentityFiles, string>>>({});

  const validateForm = (): boolean => {
    const newErrors: Record<string, string> = {};

    if (!name.trim()) {
      newErrors.name = 'Deployment name is required';
    } else if (!/^[a-z0-9-]+$/.test(name)) {
      newErrors.name = 'Name must contain only lowercase letters, numbers, and hyphens';
    }

    if (!namespace.trim()) {
      newErrors.namespace = 'Namespace is required';
    } else if (!/^[a-z0-9-]+$/.test(namespace)) {
      newErrors.namespace = 'Namespace must contain only lowercase letters, numbers, and hyphens';
    }

    if (!modelProvider) {
      newErrors.modelProvider = 'Model provider is required';
    }

    setErrors(newErrors);
    return Object.keys(newErrors).length === 0;
  };

  const handleSubmit = async () => {
    if (!validateForm()) {
      return;
    }

    setIsLoading(true);
    try {
      const request = {
        name,
        namespace,
        modelProvider,
        identityFiles,
        workspaceConfig: {
          path: workspacePath,
        },
      };

      await deploymentService.createDeployment(request);
      onDeploymentCreated();
    } catch (error) {
      console.error('Failed to create deployment:', error);
      setErrors({
        submit: 'Failed to create deployment. Please try again.',
      });
    } finally {
      setIsLoading(false);
    }
  };

  return (
    <div className="create-deployment-page">
      <div className="page-header">
        <h1>Create OpenClaw Deployment</h1>
        <p>Configure and deploy OpenClaw to your Kubernetes cluster</p>
      </div>

      {errors.submit && (
        <div className="alert alert-danger">
          {errors.submit}
        </div>
      )}

      <div className="form-container">
        <DeploymentForm
          name={name}
          namespace={namespace}
          modelProvider={modelProvider}
          onNameChange={setName}
          onNamespaceChange={setNamespace}
          onModelProviderChange={setModelProvider}
          onSubmit={handleSubmit}
          isLoading={isLoading}
          errors={errors}
        />

        <div className="divider">
          <span>Identity Configuration</span>
        </div>

        <IdentityConfig
          value={identityFiles}
          onChange={setIdentityFiles}
          errors={identityErrors}
        />

        <div className="form-group">
          <label htmlFor="workspacePath" className="form-label">
            Workspace Path
          </label>
          <input
            type="text"
            id="workspacePath"
            className="form-input"
            value={workspacePath}
            onChange={(e) => setWorkspacePath(e.target.value)}
          />
          <div className="form-text">
            Path inside the container where workspace files will be stored
          </div>
        </div>
      </div>
    </div>
  );
};
