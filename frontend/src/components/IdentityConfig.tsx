import React, { useState } from 'react';

interface IdentityFiles {
  agents: string;
  heartbeat: string;
  identity: string;
  soul: string;
  user: string;
}

interface IdentityConfigProps {
  value: IdentityFiles;
  onChange: (value: IdentityFiles) => void;
  errors?: Partial<Record<keyof IdentityFiles, string>>;
}

export const IdentityConfig: React.FC<IdentityConfigProps> = ({ value, onChange, errors }) => {
  const [activeTab, setActiveTab] = useState<keyof IdentityFiles>('identity');

  const fileDescriptions: Record<keyof IdentityFiles, string> = {
    identity: 'Core identity definition for the agent',
    agents: 'Agent behavior and role configuration',
    heartbeat: 'Heartbeat and health check configuration',
    soul: 'Agent personality and response style',
    user: 'User preferences and context',
  };

  const handleContentChange = (file: keyof IdentityFiles, content: string) => {
    onChange({
      ...value,
      [file]: content,
    });
  };

  const handleFileUpload = (file: keyof IdentityFiles, event: React.ChangeEvent<HTMLInputElement>) => {
    const uploadedFile = event.target.files?.[0];
    if (uploadedFile) {
      const reader = new FileReader();
      reader.onload = (e) => {
        const content = e.target?.result as string;
        handleContentChange(file, content);
      };
      reader.readAsText(uploadedFile);
    }
  };

  const tabs: { key: keyof IdentityFiles; label: string }[] = [
    { key: 'identity', label: 'identity.md' },
    { key: 'agents', label: 'agents.md' },
    { key: 'heartbeat', label: 'heartbeat.md' },
    { key: 'soul', label: 'soul.md' },
    { key: 'user', label: 'user.md' },
  ];

  return (
    <div className="identity-config">
      <h3 className="section-title">Identity Configuration</h3>
      <p className="section-description">
        Configure the identity files that will be copied to ~/.openclaw/workspace in the container
      </p>

      <div className="tabs">
        {tabs.map((tab) => (
          <button
            key={tab.key}
            className={`tab ${activeTab === tab.key ? 'active' : ''}`}
            onClick={() => setActiveTab(tab.key)}
          >
            {tab.label}
          </button>
        ))}
      </div>

      <div className="tab-content">
        <div className="file-description">
          {fileDescriptions[activeTab]}
        </div>

        <div className="file-upload-section">
          <label className="file-upload-label">
            Upload {activeTab}.md file
            <input
              type="file"
              accept=".md,.txt"
              onChange={(e) => handleFileUpload(activeTab, e)}
              className="file-input"
            />
          </label>
          <span className="upload-hint">or paste content below</span>
        </div>

        <div className="editor-container">
          <textarea
            className={`form-textarea ${errors?.[activeTab] ? 'is-invalid' : ''}`}
            value={value[activeTab]}
            onChange={(e) => handleContentChange(activeTab, e.target.value)}
            placeholder={`Paste the content of ${activeTab}.md here...`}
            rows={15}
          />
          {errors?.[activeTab] && (
            <div className="invalid-feedback">{errors[activeTab]}</div>
          )}
        </div>

        <div className="file-status">
          {value[activeTab] ? (
            <span className="status-success">✓ Content provided</span>
          ) : (
            <span className="status-warning">⚠ Optional - will use default if not provided</span>
          )}
        </div>
      </div>
    </div>
  );
};
