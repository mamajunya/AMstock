import React, { useState } from 'react'
import { useGameStore } from '../store/gameStore'
import './MacroPanel.css'

export const MacroPanel: React.FC = () => {
  const [activeTab, setActiveTab] = useState<'central_bank' | 'government' | 'social'>('central_bank')
  
  const centralBankDecisions = useGameStore((state) => state.centralBankDecisions)
  const governmentDecisions = useGameStore((state) => state.governmentDecisions)
  const socialSentiments = useGameStore((state) => state.socialSentiments)

  const formatTimestamp = (timestamp: number) => {
    const date = new Date(timestamp * 1000)
    return date.toLocaleTimeString('zh-CN', { hour: '2-digit', minute: '2-digit', second: '2-digit' })
  }

  const renderCentralBank = () => {
    if (centralBankDecisions.length === 0) {
      return <div className="macro-empty">暂无央行决策</div>
    }

    return centralBankDecisions.map((decision, index) => (
      <div key={`cb-${decision.timestamp}-${index}`} className="macro-item">
        <div className="macro-item-header">
          <span className="macro-icon">🏦</span>
          <span className="macro-label">央行决策</span>
          <span className="macro-time">{formatTimestamp(decision.timestamp)}</span>
        </div>
        <div className="macro-item-content">
          <div className="macro-metric">
            <span className="metric-label">利率变化:</span>
            <span className={`metric-value ${decision.interest_rate_change > 0 ? 'negative' : decision.interest_rate_change < 0 ? 'positive' : ''}`}>
              {decision.interest_rate_change > 0 ? '+' : ''}{(decision.interest_rate_change * 100).toFixed(2)}%
            </span>
          </div>
          <div className="macro-metric">
            <span className="metric-label">新利率:</span>
            <span className="metric-value">{(decision.new_interest_rate * 100).toFixed(2)}%</span>
          </div>
          <div className="macro-metric">
            <span className="metric-label">流动性注入:</span>
            <span className="metric-value positive">${decision.liquidity_injection.toLocaleString()}</span>
          </div>
          <div className="macro-metric">
            <span className="metric-label">政策基调:</span>
            <span className={`metric-badge ${decision.policy_tone}`}>{decision.policy_tone}</span>
          </div>
          {decision.risk_warning && (
            <div className="macro-warning">⚠️ {decision.risk_warning}</div>
          )}
          <div className="macro-reasoning">{decision.reasoning}</div>
        </div>
      </div>
    ))
  }

  const renderGovernment = () => {
    if (governmentDecisions.length === 0) {
      return <div className="macro-empty">暂无政府决策</div>
    }

    return governmentDecisions.map((decision, index) => (
      <div key={`gov-${decision.timestamp}-${index}`} className="macro-item">
        <div className="macro-item-header">
          <span className="macro-icon">🏛️</span>
          <span className="macro-label">政府政策</span>
          <span className="macro-time">{formatTimestamp(decision.timestamp)}</span>
        </div>
        <div className="macro-item-content">
          <div className="macro-metric">
            <span className="metric-label">税收变化:</span>
            <span className={`metric-value ${decision.tax_change > 0 ? 'negative' : decision.tax_change < 0 ? 'positive' : ''}`}>
              {decision.tax_change > 0 ? '+' : ''}{(decision.tax_change * 100).toFixed(2)}%
            </span>
          </div>
          <div className="macro-metric">
            <span className="metric-label">监管水平:</span>
            <span className="metric-value">{(decision.regulation_level * 100).toFixed(0)}%</span>
          </div>
          <div className="macro-metric">
            <span className="metric-label">贸易紧张度:</span>
            <span className="metric-value">{(decision.trade_tensions * 100).toFixed(0)}%</span>
          </div>
          {decision.target_sector && (
            <div className="macro-metric">
              <span className="metric-label">目标行业:</span>
              <span className="metric-badge">{decision.target_sector}</span>
            </div>
          )}
          <div className="macro-reasoning">{decision.reasoning}</div>
        </div>
      </div>
    ))
  }

  const renderSocial = () => {
    if (socialSentiments.length === 0) {
      return <div className="macro-empty">暂无社交情绪</div>
    }

    return socialSentiments.map((sentiment, index) => (
      <div key={`social-${sentiment.timestamp}-${index}`} className="macro-item">
        <div className="macro-item-header">
          <span className="macro-icon">💬</span>
          <span className="macro-label">社交情绪</span>
          <span className="macro-time">{formatTimestamp(sentiment.timestamp)}</span>
        </div>
        <div className="macro-item-content">
          <div className="sentiment-bars">
            <div className="sentiment-bar">
              <span className="bar-label">炒作指数</span>
              <div className="bar-container">
                <div 
                  className="bar-fill hype" 
                  style={{ width: `${sentiment.hype_level}%` }}
                />
              </div>
              <span className="bar-value">{sentiment.hype_level.toFixed(0)}</span>
            </div>
            <div className="sentiment-bar">
              <span className="bar-label">恐慌指数</span>
              <div className="bar-container">
                <div 
                  className="bar-fill fear" 
                  style={{ width: `${sentiment.fear_level}%` }}
                />
              </div>
              <span className="bar-value">{sentiment.fear_level.toFixed(0)}</span>
            </div>
          </div>
          <div className="macro-metric">
            <span className="metric-label">情绪转变:</span>
            <span className={`metric-value ${sentiment.sentiment_shift > 0 ? 'positive' : sentiment.sentiment_shift < 0 ? 'negative' : ''}`}>
              {sentiment.sentiment_shift > 0 ? '+' : ''}{sentiment.sentiment_shift.toFixed(1)}
            </span>
          </div>
          {sentiment.trending_symbols.length > 0 && (
            <div className="macro-metric">
              <span className="metric-label">热门股票:</span>
              <span className="trending-symbols">
                {sentiment.trending_symbols.map(symbol => (
                  <span key={symbol} className="trending-symbol">🔥 {symbol}</span>
                ))}
              </span>
            </div>
          )}
          <div className="macro-reasoning">{sentiment.reasoning}</div>
        </div>
      </div>
    ))
  }

  return (
    <div className="macro-panel">
      <div className="macro-panel-header">
        <h3>🌍 宏观经济</h3>
      </div>
      <div className="macro-tabs">
        <button
          className={`macro-tab ${activeTab === 'central_bank' ? 'active' : ''}`}
          onClick={() => setActiveTab('central_bank')}
        >
          🏦 央行
        </button>
        <button
          className={`macro-tab ${activeTab === 'government' ? 'active' : ''}`}
          onClick={() => setActiveTab('government')}
        >
          🏛️ 政府
        </button>
        <button
          className={`macro-tab ${activeTab === 'social' ? 'active' : ''}`}
          onClick={() => setActiveTab('social')}
        >
          💬 社交
        </button>
      </div>
      <div className="macro-content">
        {activeTab === 'central_bank' && renderCentralBank()}
        {activeTab === 'government' && renderGovernment()}
        {activeTab === 'social' && renderSocial()}
      </div>
    </div>
  )
}
