import React, { useState } from 'react';
import { CreateDeploymentPage } from './pages/CreateDeploymentPage';
import { DeploymentsPage } from './pages/DeploymentsPage';

type Page = 'create' | 'deployments';

function App() {
  const [currentPage, setCurrentPage] = useState<Page>('create');

  const handleDeploymentCreated = () => {
    setCurrentPage('deployments');
  };

  return (
    <div className="app">
      <nav className="navbar">
        <div className="navbar-brand">
          <h1>OpenClaw Deployer</h1>
        </div>
        <div className="navbar-links">
          <button
            className={`nav-link ${currentPage === 'create' ? 'active' : ''}`}
            onClick={() => setCurrentPage('create')}
          >
            Create Deployment
          </button>
          <button
            className={`nav-link ${currentPage === 'deployments' ? 'active' : ''}`}
            onClick={() => setCurrentPage('deployments')}
          >
            Deployments
          </button>
        </div>
      </nav>

      <main className="main-content">
        {currentPage === 'create' && (
          <CreateDeploymentPage onDeploymentCreated={handleDeploymentCreated} />
        )}
        {currentPage === 'deployments' && <DeploymentsPage />}
      </main>
    </div>
  );
}

export default App;
