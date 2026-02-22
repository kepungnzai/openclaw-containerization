import React, { useEffect, useState } from 'react';
import { DeploymentList } from '../components/DeploymentList';
import { deploymentService } from '../services/api';
import { DeploymentStatus } from '../types';

export const DeploymentsPage: React.FC = () => {
  const [deployments, setDeployments] = useState<DeploymentStatus[]>([]);
  const [isLoading, setIsLoading] = useState(true);

  const fetchDeployments = async () => {
    try {
      const response = await deploymentService.listDeployments();
      setDeployments(response.deployments);
    } catch (error) {
      console.error('Failed to fetch deployments:', error);
    } finally {
      setIsLoading(false);
    }
  };

  useEffect(() => {
    fetchDeployments();
  }, []);

  return (
    <div className="deployments-page">
      <DeploymentList
        deployments={deployments}
        onRefresh={fetchDeployments}
        isLoading={isLoading}
      />
    </div>
  );
};
