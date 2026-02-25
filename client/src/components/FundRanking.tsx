import React from 'react'
import { useGameStore } from '../store/gameStore'
import './FundRanking.css'

export const FundRanking: React.FC = () => {
  const aiFunds = useGameStore((state) => state.aiFunds)
  
  if (!aiFunds || aiFunds.length === 0) {
    return (
      <div className="fund-ranking">
        <div className="fund-header">
          <h3>🏆 AI基金排行榜</h3>
        </div>
        <div className="fund-content">
          <p className="no-data">等待AI基金数据...</p>
        </div>
      </div>
    )
  }
  
  // 按收益率排序
  const sortedFunds = [...aiFunds].sort((a, b) => b.returns - a.returns)
  
  // 获取策略类型颜色
  const getStrategyColor = (strategy: string) => {
    switch (strategy) {
      case 'aggressive': return '#ef4444'
      case 'conservative': return '#3b82f6'
      case 'balanced': return '#10b981'
      default: return '#6b7280'
    }
  }
  
  // 获取策略类型文本
  const getStrategyText = (strategy: string) => {
    switch (strategy) {
      case 'aggressive': return '激进'
      case 'conservative': return '保守'
      case 'balanced': return '平衡'
      default: return '未知'
    }
  }
  
  // 获取收益率颜色
  const getReturnsColor = (returns: number) => {
    if (returns > 5) return '#10b981'
    if (returns > 0) return '#3b82f6'
    if (returns > -5) return '#f59e0b'
    return '#ef4444'
  }
  
  return (
    <div className="fund-ranking">
      <div className="fund-header">
        <h3>🏆 AI基金排行榜</h3>
        <span className="fund-count">{aiFunds.length} 只基金</span>
      </div>
      
      <div className="fund-content">
        <div className="fund-list">
          {sortedFunds.map((fund, index) => (
            <div key={fund.id} className="fund-item">
              <div className="fund-rank">
                {index === 0 && <span className="rank-medal">🥇</span>}
                {index === 1 && <span className="rank-medal">🥈</span>}
                {index === 2 && <span className="rank-medal">🥉</span>}
                {index > 2 && <span className="rank-number">#{index + 1}</span>}
              </div>
              
              <div className="fund-info">
                <div className="fund-name">{fund.name}</div>
                <div className="fund-meta">
                  <span 
                    className="fund-strategy"
                    style={{ color: getStrategyColor(fund.strategy_type) }}
                  >
                    {getStrategyText(fund.strategy_type)}
                  </span>
                  <span className="fund-trades">
                    {fund.trade_count} 笔交易
                  </span>
                </div>
              </div>
              
              <div className="fund-performance">
                <div 
                  className="fund-returns"
                  style={{ color: getReturnsColor(fund.returns) }}
                >
                  {fund.returns > 0 ? '+' : ''}{fund.returns.toFixed(2)}%
                </div>
                <div className="fund-value">
                  ${(fund.net_value / 1000).toFixed(1)}K
                </div>
              </div>
            </div>
          ))}
        </div>
        
        {/* 统计信息 */}
        <div className="fund-stats">
          <div className="stat-item">
            <div className="stat-label">平均收益</div>
            <div className="stat-value">
              {(aiFunds.reduce((sum, f) => sum + f.returns, 0) / aiFunds.length).toFixed(2)}%
            </div>
          </div>
          <div className="stat-item">
            <div className="stat-label">最佳表现</div>
            <div className="stat-value" style={{ color: '#10b981' }}>
              +{Math.max(...aiFunds.map(f => f.returns)).toFixed(2)}%
            </div>
          </div>
          <div className="stat-item">
            <div className="stat-label">总交易量</div>
            <div className="stat-value">
              {aiFunds.reduce((sum, f) => sum + f.trade_count, 0)} 笔
            </div>
          </div>
        </div>
      </div>
    </div>
  )
}
