import { useState } from 'react'
import { MonitoringDashboard } from './MonitoringDashboard'
import { ConfigManager } from './ConfigManager'
import './AdminPanel.css'

export function AdminPanel() {
  const [activeTab, setActiveTab] = useState<'monitoring' | 'config'>('monitoring')

  return (
    <div className="admin-panel">
      <div className="admin-header">
        <h1>Admin Panel</h1>
        <div className="tab-buttons">
          <button
            className={`tab-btn ${activeTab === 'monitoring' ? 'active' : ''}`}
            onClick={() => setActiveTab('monitoring')}
          >
            Monitoring
          </button>
          <button
            className={`tab-btn ${activeTab === 'config' ? 'active' : ''}`}
            onClick={() => setActiveTab('config')}
          >
            Configuration
          </button>
        </div>
      </div>

      <div className="admin-content">
        {activeTab === 'monitoring' ? (
          <MonitoringDashboard />
        ) : (
          <ConfigManager />
        )}
      </div>
    </div>
  )
}
