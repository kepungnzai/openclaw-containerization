import React from 'react';
import { DeploymentStatus } from '../types';

interface DeploymentListProps {
  deployments: DeploymentStatus[];
  onRefresh: () => void;
  isLoading: boolean;
}

export const DeploymentList: React.FC<DeploymentListProps> = ({ deployments, onRefresh, isLoading }) => {
  const getStatusBadgeClass = (status: string) => {
    switch (status.toLowerCase()) {
      case 'running':
        return 'badge-success';
      case 'deploying':
      case 'building':
        return 'badge-warning';
      case 'failed':
        return 'badge-danger';
      case 'queued':
      case 'pending':
        return 'badge-info';
      default:
        return 'badge-secondary';
    }
  };

  const formatDate = (dateString: string) => {
    return new Date(dateString).toLocaleString();
  };

  if (isLoading) {
    return <div className="loading">Loading deployments...</div>;
  }

  if (deployments.length === 0) {
    return (
      <div className="empty-state">
        <p>No deployments yet. Create your first OpenClaw deployment!</p>
      </div>
    );
  }

  return (
    <div className="deployment-list">
      <div className="list-header">
        <h2>Deployments</h2>
        <button className="btn btn-secondary" onClick={onRefresh}>
          Refresh
        </button>
      </div>

      <div className="table-container">
        <table className="deployment-table">
          <thead>
            <tr>
              <th>Name</th>
              <th>Namespace</th>
              <th>Status</th>
              <th>Created</th>
              <th>Last Updated</th>
            </tr>
          </thead>
          <tbody>
            {deployments.map((deployment) => (
              <tr key={deployment.id}>
                <td>
                  <strong>{deployment.name}</strong>
                  <div className="text-muted small">{deployment.id}</div>
                </td>
                <td>{deployment.namespace}</td>
                <td>
                  <span className={`badge ${getStatusBadgeClass(deployment.status)}`}>
                    {deployment.status}
                  </span>
                </td>
                <td>{formatDate(deployment.createdAt)}</td>
                <td>{formatDate(deployment.updatedAt)}</td>
              </tr>
            ))}
          </tbody>
        </table>
      </div>
    </div>
  );
};
