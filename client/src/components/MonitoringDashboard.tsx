import { useEffect, useState } from 'react'
import './MonitoringDashboard.css'

interface SystemMetrics {
  cpu: number
  memory: number
  latency: number
  activeConnections: number
}

interface MarketStats {
  totalVolume: number
  totalTrades: number
  activeOrders: number
  averageSpread: number
}

interface AIActivity {
  totalCalls: number
  callsPerMinute: number
  averageLatency: number
  cacheHitRate: number
  activeFunds: number
}

export function MonitoringDashboard() {
  const [systemMetrics, setSystemMetrics] = useState<SystemMetrics>({
    cpu: 0,
    memory: 0,
    latency: 0,
    activeConnections: 0,
  })

  const [marketStats, setMarketStats] = useState<MarketStats>({
    totalVolume: 0,
    totalTrades: 0,
    activeOrders: 0,
    averageSpread: 0,
  })

  const [aiActivity, setAIActivity] = useState<AIActivity>({
    totalCalls: 0,
    callsPerMinute: 0,
    averageLatency: 0,
    cacheHitRate: 0,
    activeFunds: 0,
  })

  useEffect(() => {
    // Simulate metrics updates
    const interval = setInterval(() => {
      setSystemMetrics({
        cpu: Math.random() * 100,
        memory: 60 + Math.random() * 20,
        latency: 10 + Math.random() * 50,
        activeConnections: Math.floor(50 + Math.random() * 100),
      })

      setMarketStats({
        totalVolume: Math.floor(1000000 + Math.random() * 500000),
        totalTrades: Math.floor(5000 + Math.random() * 1000),
        activeOrders: Math.floor(200 + Math.random() * 100),
        averageSpread: 0.01 + Math.random() * 0.05,
      })

      setAIActivity({
        totalCalls: Math.floor(10000 + Math.random() * 5000),
        callsPerMinute: Math.floor(50 + Math.random() * 30),
        averageLatency: 200 + Math.random() * 300,
        cacheHitRate: 0.7 + Math.random() * 0.2,
        activeFunds: Math.floor(20 + Math.random() * 10),
      })
    }, 2000)

    return () => clearInterval(interval)
  }, [])

  return (
    <div className="monitoring-dashboard">
      <section className="metrics-section">
        <h2>System Performance</h2>
        <div className="metrics-grid">
          <div className="metric-card">
            <div className="metric-label">CPU Usage</div>
            <div className="metric-value">{systemMetrics.cpu.toFixed(1)}%</div>
            <div className="metric-bar">
              <div 
                className="metric-bar-fill cpu"
                style={{ width: `${systemMetrics.cpu}%` }}
              />
            </div>
          </div>

          <div className="metric-card">
            <div className="metric-label">Memory Usage</div>
            <div className="metric-value">{systemMetrics.memory.toFixed(1)}%</div>
            <div className="metric-bar">
              <div 
                className="metric-bar-fill memory"
                style={{ width: `${systemMetrics.memory}%` }}
              />
            </div>
          </div>

          <div className="metric-card">
            <div className="metric-label">Latency</div>
            <div className="metric-value">{systemMetrics.latency.toFixed(0)}ms</div>
            <div className={`metric-status ${systemMetrics.latency < 50 ? 'good' : 'warning'}`}>
              {systemMetrics.latency < 50 ? 'Good' : 'High'}
            </div>
          </div>

          <div className="metric-card">
            <div className="metric-label">Active Connections</div>
            <div className="metric-value">{systemMetrics.activeConnections}</div>
            <div className="metric-status good">Online</div>
          </div>
        </div>
      </section>

      <section className="metrics-section">
        <h2>Market Statistics</h2>
        <div className="metrics-grid">
          <div className="metric-card">
            <div className="metric-label">Total Volume</div>
            <div className="metric-value">
              ${(marketStats.totalVolume / 1000000).toFixed(2)}M
            </div>
          </div>

          <div className="metric-card">
            <div className="metric-label">Total Trades</div>
            <div className="metric-value">{marketStats.totalTrades.toLocaleString()}</div>
          </div>

          <div className="metric-card">
            <div className="metric-label">Active Orders</div>
            <div className="metric-value">{marketStats.activeOrders}</div>
          </div>

          <div className="metric-card">
            <div className="metric-label">Avg Spread</div>
            <div className="metric-value">{(marketStats.averageSpread * 100).toFixed(2)}%</div>
          </div>
        </div>
      </section>

      <section className="metrics-section">
        <h2>AI Activity</h2>
        <div className="metrics-grid">
          <div className="metric-card">
            <div className="metric-label">Total AI Calls</div>
            <div className="metric-value">{aiActivity.totalCalls.toLocaleString()}</div>
          </div>

          <div className="metric-card">
            <div className="metric-label">Calls/Minute</div>
            <div className="metric-value">{aiActivity.callsPerMinute}</div>
          </div>

          <div className="metric-card">
            <div className="metric-label">AI Latency</div>
            <div className="metric-value">{aiActivity.averageLatency.toFixed(0)}ms</div>
          </div>

          <div className="metric-card">
            <div className="metric-label">Cache Hit Rate</div>
            <div className="metric-value">{(aiActivity.cacheHitRate * 100).toFixed(1)}%</div>
            <div className="metric-bar">
              <div 
                className="metric-bar-fill cache"
                style={{ width: `${aiActivity.cacheHitRate * 100}%` }}
              />
            </div>
          </div>

          <div className="metric-card">
            <div className="metric-label">Active Funds</div>
            <div className="metric-value">{aiActivity.activeFunds}</div>
          </div>
        </div>
      </section>

      <section className="metrics-section">
        <h2>Service Health</h2>
        <div className="service-list">
          <ServiceStatus name="Exchange Engine (Rust)" status="healthy" />
          <ServiceStatus name="Clearing Engine (Rust)" status="healthy" />
          <ServiceStatus name="Event Sequencer (Rust)" status="healthy" />
          <ServiceStatus name="Gateway Server (Go)" status="healthy" />
          <ServiceStatus name="Room Server (Go)" status="healthy" />
          <ServiceStatus name="AI Service (Python)" status="healthy" />
          <ServiceStatus name="Redis" status="healthy" />
          <ServiceStatus name="ClickHouse" status="warning" />
          <ServiceStatus name="Qdrant" status="healthy" />
        </div>
      </section>
    </div>
  )
}

interface ServiceStatusProps {
  name: string
  status: 'healthy' | 'warning' | 'error'
}

function ServiceStatus({ name, status }: ServiceStatusProps) {
  const statusIcon = {
    healthy: '🟢',
    warning: '🟡',
    error: '🔴',
  }

  return (
    <div className={`service-item status-${status}`}>
      <span className="service-icon">{statusIcon[status]}</span>
      <span className="service-name">{name}</span>
      <span className="service-status">{status.toUpperCase()}</span>
    </div>
  )
}
