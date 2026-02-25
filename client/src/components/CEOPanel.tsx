import React from 'react'
import { useGameStore } from '../store/gameStore'
import './CEOPanel.css'

export const CEOPanel: React.FC = () => {
  const ceoDecisions = useGameStore((state) => state.ceoDecisions)
  
  if (!ceoDecisions || ceoDecisions.length === 0) {
    return (
      <div className="ceo-panel">
        <div className="ceo-header">
          <h3>👔 CEO决策</h3>
        </div>
        <div className="ceo-content">
          <p className="no-data">等待CEO决策...</p>
        </div>
      </div>
    )
  }
  
  // 获取决策类型图标
  const getDecisionIcon = (decision: any) => {
    if (decision.buyback > 0) return '📈'
    if (decision.issue_shares > 0) return '📉'
    if (decision.dividend_change > 0) return '💰'
    if (decision.dividend_change < 0) return '💸'
    if (decision.product_announce) return '🚀'
    return '📋'
  }
  
  // 获取决策类型文本
  const getDecisionText = (decision: any) => {
    const actions = []
    if (decision.buyback > 0) {
      actions.push(`回购${(decision.buyback / 1000000).toFixed(1)}M股`)
    }
    if (decision.issue_shares > 0) {
      actions.push(`增发${(decision.issue_shares / 1000000).toFixed(1)}M股`)
    }
    if (decision.dividend_change !== 0) {
      const sign = decision.dividend_change > 0 ? '+' : ''
      actions.push(`股息${sign}${(decision.dividend_change * 100).toFixed(1)}%`)
    }
    if (decision.product_announce) {
      actions.push(`发布: ${decision.product_announce}`)
    }
    return actions.length > 0 ? actions.join(', ') : '无重大决策'
  }
  
  // 获取决策影响颜色
  const getImpactColor = (decision: any) => {
    if (decision.buyback > 0 || decision.dividend_change > 0 || decision.product_announce) {
      return '#10b981' // 正面
    }
    if (decision.issue_shares > 0 || decision.dividend_change < 0) {
      return '#ef4444' // 负面
    }
    return '#6b7280' // 中性
  }
  
  return (
    <div className="ceo-panel">
      <div className="ceo-header">
        <h3>👔 CEO决策</h3>
        <span className="decision-count">{ceoDecisions.length} 条决策</span>
      </div>
      
      <div className="ceo-content">
        <div className="decision-list">
          {ceoDecisions.map((decision, index) => (
            <div key={index} className="decision-item">
              <div className="decision-icon">
                {getDecisionIcon(decision)}
              </div>
              
              <div className="decision-info">
                <div className="decision-company">
                  <span className="company-symbol">{decision.symbol}</span>
                  <span className="company-name">{decision.company_name}</span>
                </div>
                
                <div 
                  className="decision-action"
                  style={{ color: getImpactColor(decision) }}
                >
                  {getDecisionText(decision)}
                </div>
                
                {decision.reasoning && (
                  <div className="decision-reasoning">
                    {decision.reasoning}
                  </div>
                )}
                
                <div className="decision-meta">
                  <span className="meta-item">
                    流通股: {(decision.shares_outstanding / 1000000000).toFixed(2)}B
                  </span>
                  {decision.dividend_yield > 0 && (
                    <span className="meta-item">
                      股息率: {(decision.dividend_yield * 100).toFixed(2)}%
                    </span>
                  )}
                  <span className="meta-time">
                    {new Date(decision.timestamp * 1000).toLocaleTimeString()}
                  </span>
                </div>
              </div>
            </div>
          ))}
        </div>
      </div>
    </div>
  )
}
