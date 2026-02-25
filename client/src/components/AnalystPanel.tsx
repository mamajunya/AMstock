import React from 'react'
import { useGameStore } from '../store/gameStore'
import './AnalystPanel.css'

export const AnalystPanel: React.FC = () => {
  const analystReports = useGameStore((state) => state.analystReports)
  
  const latestReport = analystReports[0]
  
  if (!latestReport) {
    return (
      <div className="analyst-panel">
        <div className="analyst-header">
          <h3>📊 市场分析</h3>
        </div>
        <div className="analyst-content">
          <p className="no-data">等待分析师报告...</p>
        </div>
      </div>
    )
  }
  
  // 市场阶段颜色
  const getPhaseColor = (phase: string) => {
    switch (phase) {
      case 'bull': return '#10b981'
      case 'bear': return '#ef4444'
      case 'sideways': return '#f59e0b'
      default: return '#6b7280'
    }
  }
  
  // 市场阶段文本
  const getPhaseText = (phase: string) => {
    switch (phase) {
      case 'bull': return '牛市'
      case 'bear': return '熊市'
      case 'sideways': return '震荡'
      default: return '未知'
    }
  }
  
  // 风险等级
  const getRiskLevel = (crashProb: number, bubbleScore: number) => {
    const avgRisk = (crashProb * 100 + bubbleScore) / 2
    if (avgRisk > 70) return { level: '极高', color: '#dc2626' }
    if (avgRisk > 50) return { level: '高', color: '#f59e0b' }
    if (avgRisk > 30) return { level: '中', color: '#fbbf24' }
    return { level: '低', color: '#10b981' }
  }
  
  const riskLevel = getRiskLevel(latestReport.crash_probability, latestReport.bubble_score)
  
  return (
    <div className="analyst-panel">
      <div className="analyst-header">
        <h3>📊 市场分析</h3>
        <span className="update-time">
          {new Date(latestReport.timestamp * 1000).toLocaleTimeString()}
        </span>
      </div>
      
      <div className="analyst-content">
        {/* 市场阶段 */}
        <div className="analyst-section">
          <div className="section-title">市场阶段</div>
          <div 
            className="market-phase"
            style={{ 
              backgroundColor: getPhaseColor(latestReport.market_phase) + '20',
              borderColor: getPhaseColor(latestReport.market_phase)
            }}
          >
            <span 
              className="phase-indicator"
              style={{ backgroundColor: getPhaseColor(latestReport.market_phase) }}
            />
            <span className="phase-text">{getPhaseText(latestReport.market_phase)}</span>
          </div>
        </div>
        
        {/* 风险指标 */}
        <div className="analyst-section">
          <div className="section-title">风险评估</div>
          <div className="risk-metrics">
            <div className="risk-item">
              <div className="risk-label">崩盘概率</div>
              <div className="risk-bar-container">
                <div 
                  className="risk-bar"
                  style={{ 
                    width: `${latestReport.crash_probability * 100}%`,
                    backgroundColor: latestReport.crash_probability > 0.7 ? '#ef4444' : 
                                   latestReport.crash_probability > 0.4 ? '#f59e0b' : '#10b981'
                  }}
                />
              </div>
              <div className="risk-value">{(latestReport.crash_probability * 100).toFixed(1)}%</div>
            </div>
            
            <div className="risk-item">
              <div className="risk-label">泡沫指数</div>
              <div className="risk-bar-container">
                <div 
                  className="risk-bar"
                  style={{ 
                    width: `${latestReport.bubble_score}%`,
                    backgroundColor: latestReport.bubble_score > 70 ? '#ef4444' : 
                                   latestReport.bubble_score > 40 ? '#f59e0b' : '#10b981'
                  }}
                />
              </div>
              <div className="risk-value">{latestReport.bubble_score.toFixed(1)}</div>
            </div>
            
            <div className="risk-summary">
              <span>综合风险等级: </span>
              <span 
                className="risk-level"
                style={{ color: riskLevel.color }}
              >
                {riskLevel.level}
              </span>
            </div>
          </div>
        </div>
        
        {/* 行业轮动 */}
        {latestReport.sector_rotation && Object.keys(latestReport.sector_rotation).length > 0 && (
          <div className="analyst-section">
            <div className="section-title">行业轮动建议</div>
            <div className="sector-rotation">
              {Object.entries(latestReport.sector_rotation)
                .sort(([, a], [, b]) => b - a)
                .map(([sector, weight]) => (
                  <div key={sector} className="sector-item">
                    <div className="sector-name">{sector}</div>
                    <div className="sector-bar-container">
                      <div 
                        className="sector-bar"
                        style={{ 
                          width: `${weight * 100}%`,
                          backgroundColor: weight > 0.3 ? '#10b981' : 
                                         weight > 0.2 ? '#3b82f6' : '#6b7280'
                        }}
                      />
                    </div>
                    <div className="sector-weight">{(weight * 100).toFixed(0)}%</div>
                  </div>
                ))}
            </div>
          </div>
        )}
        
        {/* 分析理由 */}
        <div className="analyst-section">
          <div className="section-title">分析师观点</div>
          <div className="analyst-reasoning">
            {latestReport.reasoning}
          </div>
        </div>
        
        {/* 历史报告 */}
        {analystReports.length > 1 && (
          <div className="analyst-section">
            <div className="section-title">历史报告</div>
            <div className="history-list">
              {analystReports.slice(1, 4).map((report, index) => (
                <div key={index} className="history-item">
                  <span className="history-time">
                    {new Date(report.timestamp * 1000).toLocaleTimeString()}
                  </span>
                  <span 
                    className="history-phase"
                    style={{ color: getPhaseColor(report.market_phase) }}
                  >
                    {getPhaseText(report.market_phase)}
                  </span>
                  <span className="history-risk">
                    风险: {((report.crash_probability * 100 + report.bubble_score) / 2).toFixed(0)}
                  </span>
                </div>
              ))}
            </div>
          </div>
        )}
      </div>
    </div>
  )
}
