import React from 'react';

interface ModelSelectorProps {
  value: string;
  onChange: (value: string) => void;
  error?: string;
}

export const ModelSelector: React.FC<ModelSelectorProps> = ({ value, onChange, error }) => {
  const modelProviders = [
    { value: 'qwen', label: 'Qwen' },
    { value: 'gemini', label: 'Gemini' },
    { value: 'claude', label: 'Claude' },
    { value: 'kimi2', label: 'Kimi2' },
  ];

  return (
    <div className="form-group">
      <label htmlFor="modelProvider" className="form-label">
        Default Model Provider <span className="required">*</span>
      </label>
      <select
        id="modelProvider"
        className={`form-select ${error ? 'is-invalid' : ''}`}
        value={value}
        onChange={(e) => onChange(e.target.value)}
      >
        <option value="">Select a model provider</option>
        {modelProviders.map((provider) => (
          <option key={provider.value} value={provider.value}>
            {provider.label}
          </option>
        ))}
      </select>
      {error && <div className="invalid-feedback">{error}</div>}
      <div className="form-text">
        Select the LLM provider for your OpenClaw agent
      </div>
    </div>
  );
};
