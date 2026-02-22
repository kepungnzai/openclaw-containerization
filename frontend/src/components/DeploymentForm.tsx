import React from 'react';

interface DeploymentFormProps {
  name: string;
  namespace: string;
  modelProvider: string;
  onNameChange: (value: string) => void;
  onNamespaceChange: (value: string) => void;
  onModelProviderChange: (value: string) => void;
  onSubmit: () => void;
  isLoading: boolean;
  errors: Record<string, string>;
}

export const DeploymentForm: React.FC<DeploymentFormProps> = ({
  name,
  namespace,
  modelProvider,
  onNameChange,
  onNamespaceChange,
  onModelProviderChange,
  onSubmit,
  isLoading,
  errors,
}) => {
  return (
    <form className="deployment-form" onSubmit={(e) => { e.preventDefault(); onSubmit(); }}>
      <div className="form-group">
        <label htmlFor="name" className="form-label">
          Deployment Name <span className="required">*</span>
        </label>
        <input
          type="text"
          id="name"
          className={`form-input ${errors.name ? 'is-invalid' : ''}`}
          value={name}
          onChange={(e) => onNameChange(e.target.value)}
          placeholder="my-openclaw-deployment"
        />
        {errors.name && <div className="invalid-feedback">{errors.name}</div>}
        <div className="form-text">
          A unique name for your OpenClaw deployment
        </div>
      </div>

      <div className="form-group">
        <label htmlFor="namespace" className="form-label">
          Kubernetes Namespace <span className="required">*</span>
        </label>
        <input
          type="text"
          id="namespace"
          className={`form-input ${errors.namespace ? 'is-invalid' : ''}`}
          value={namespace}
          onChange={(e) => onNamespaceChange(e.target.value)}
          placeholder="openclaw"
        />
        {errors.namespace && <div className="invalid-feedback">{errors.namespace}</div>}
        <div className="form-text">
          The target Kubernetes namespace for deployment
        </div>
      </div>

      <div className="form-group">
        <label htmlFor="modelProvider" className="form-label">
          Model Provider <span className="required">*</span>
        </label>
        <select
          id="modelProvider"
          className={`form-select ${errors.modelProvider ? 'is-invalid' : ''}`}
          value={modelProvider}
          onChange={(e) => onModelProviderChange(e.target.value)}
        >
          <option value="">Select a model provider</option>
          <option value="qwen">Qwen</option>
          <option value="gemini">Gemini</option>
          <option value="claude">Claude</option>
          <option value="kimi2">Kimi2</option>
        </select>
        {errors.modelProvider && <div className="invalid-feedback">{errors.modelProvider}</div>}
        <div className="form-text">
          The LLM provider for your OpenClaw agent
        </div>
      </div>

      <div className="form-actions">
        <button type="submit" className="btn btn-primary" disabled={isLoading}>
          {isLoading ? 'Creating Deployment...' : 'Create Deployment'}
        </button>
      </div>
    </form>
  );
};
