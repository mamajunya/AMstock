import { useState, useMemo, useEffect } from 'react'
import { useGameStore } from '../store/gameStore'
import { useLanguage } from '../i18n/LanguageContext'
import { useServerStore } from '../store/serverStore'
import './InfoCenter.css'

type TabType = 'all' | 'funds' | 'macro' | 'ceo' | 'news'

export function InfoCenter() {
  const { 
    newsEvents, 
    centralBankDecisions, 
    governmentDecisions, 
    socialSentiments,
    ceoDecisions,
    corporateActions
  } = useGameStore()
  const { language } = useLanguage()
  const [activeTab, setActiveTab] = useState<TabType>('all')
  const [historyMessages, setHistoryMessages] = useState<any[]>([])
  const [loading, setLoading] = useState(true)
  const { getApiUrl } = useServerStore()

  // 加载历史消息
  useEffect(() => {
    const loadHistoryMessages = async () => {
      try {
        // 根据当前语言请求对应的消息
        const lang = language === 'zh' ? 'zh' : 'en'
        const response = await fetch(`${getApiUrl()}/messages/history?limit=200&language=${lang}`)
        const data = await response.json()
        
        if (data.success && data.messages) {
          // 将历史消息转换为统一格式
          const messages = data.messages.map((msg: any) => {
            const timestamp = new Date(msg.timestamp).getTime()
            
            return {
              type: msg.type,
              timestamp,
              data: {
                title: msg.title,
                description: msg.content,
                content: msg.content,
                reasoning: msg.content,
                company_name: msg.title,
                market_phase: msg.title,
                policy_tone: msg.title,
                // 默认值
                affectedSymbols: [],
                crash_probability: 0,
                bubble_score: 0,
                interest_rate_change: 0,
                new_interest_rate: 0,
                liquidity_injection: 0,
                tax_change: 0,
                regulation_level: 0,
                trade_tensions: 0,
                target_sector: '',
                hype_level: 0,
                fear_level: 0,
                sentiment_shift: 0,
                symbol: '',
                buyback: 0,
                issue_shares: 0,
                dividend_change: 0,
                product_announce: ''
              }
            }
          })
          
          setHistoryMessages(messages)
        }
      } catch (error) {
        console.error('Failed to load history messages:', error)
      } finally {
        setLoading(false)
      }
    }

    loadHistoryMessages()
  }, [language]) // 当语言改变时重新加载

  // 合并所有消息并按时间排序（包括历史消息和实时消息）
  const allMessages = useMemo(() => {
    const messages: Array<{
      type: string
      timestamp: number
      data: any
    }> = []

    // 添加历史消息
    messages.push(...historyMessages)

    // 添加实时消息
    newsEvents.forEach(news => {
      messages.push({ type: 'news', timestamp: news.timestamp, data: news })
    })

    centralBankDecisions.forEach(decision => {
      messages.push({ type: 'central_bank', timestamp: decision.timestamp, data: decision })
    })

    governmentDecisions.forEach(decision => {
      messages.push({ type: 'government', timestamp: decision.timestamp, data: decision })
    })

    socialSentiments.forEach(sentiment => {
      messages.push({ type: 'social', timestamp: sentiment.timestamp, data: sentiment })
    })

    ceoDecisions.forEach(decision => {
      messages.push({ type: 'ceo', timestamp: decision.timestamp, data: decision })
    })

    corporateActions.forEach(action => {
      messages.push({ type: 'corporate', timestamp: action.timestamp, data: action })
    })

    // 去重（基于timestamp和type）
    const uniqueMessages = Array.from(
      new Map(messages.map(m => [`${m.type}-${m.timestamp}`, m])).values()
    )

    return uniqueMessages.sort((a, b) => b.timestamp - a.timestamp)
  }, [historyMessages, newsEvents, centralBankDecisions, governmentDecisions, socialSentiments, ceoDecisions, corporateActions])

  // 根据标签过滤消息
  const filteredMessages = useMemo(() => {
    if (activeTab === 'all') return allMessages
    
    if (activeTab === 'funds') {
      return allMessages.filter(m => m.type === 'social')
    }
    
    if (activeTab === 'macro') {
      return allMessages.filter(m => m.type === 'central_bank' || m.type === 'government')
    }
    
    if (activeTab === 'ceo') {
      return allMessages.filter(m => m.type === 'ceo')
    }
    
    if (activeTab === 'news') {
      return allMessages.filter(m => m.type === 'news')
    }
    
    return allMessages
  }, [allMessages, activeTab])

  const formatTime = (timestamp: number) => {
    return new Date(timestamp).toLocaleString(language === 'zh' ? 'zh-CN' : 'en-US', {
      month: 'short',
      day: 'numeric',
      hour: '2-digit',
      minute: '2-digit'
    })
  }

  const renderMessage = (message: any) => {
    switch (message.type) {
      case 'news':
        return (
          <div className="message-card news-card" key={`news-${message.timestamp}`}>
            <div className="message-header">
              <span className="message-icon">📰</span>
              <span className="message-type">{language === 'zh' ? '市场新闻' : 'Market News'}</span>
              <span className="message-time">{formatTime(message.timestamp)}</span>
            </div>
            <h3 className="message-title">{message.data.title}</h3>
            <p className="message-content">{message.data.description}</p>
            {message.data.affectedSymbols && message.data.affectedSymbols.length > 0 && (
              <div className="message-tags">
                {message.data.affectedSymbols.map((symbol: string) => (
                  <span key={symbol} className="tag">{symbol}</span>
                ))}
              </div>
            )}
          </div>
        )

      case 'central_bank':
        return (
          <div className="message-card macro-card" key={`cb-${message.timestamp}`}>
            <div className="message-header">
              <span className="message-icon">🏦</span>
              <span className="message-type">{language === 'zh' ? '央行决策' : 'Central Bank'}</span>
              <span className="message-time">{formatTime(message.timestamp)}</span>
            </div>
            <h3 className="message-title">
              {language === 'zh' ? '利率调整' : 'Interest Rate'}: {message.data.new_interest_rate.toFixed(2)}%
            </h3>
            <div className="macro-details">
              <div className="detail-item">
                <span>{language === 'zh' ? '变化' : 'Change'}: </span>
                <span className={message.data.interest_rate_change > 0 ? 'positive' : 'negative'}>
                  {message.data.interest_rate_change > 0 ? '+' : ''}{message.data.interest_rate_change.toFixed(2)}%
                </span>
              </div>
              <div className="detail-item">
                <span>{language === 'zh' ? '流动性注入' : 'Liquidity'}: </span>
                <span>${(message.data.liquidity_injection / 1e9).toFixed(1)}B</span>
              </div>
            </div>
            <p className="message-content">{message.data.reasoning}</p>
          </div>
        )

      case 'government':
        return (
          <div className="message-card macro-card" key={`gov-${message.timestamp}`}>
            <div className="message-header">
              <span className="message-icon">🏛️</span>
              <span className="message-type">{language === 'zh' ? '政府政策' : 'Government Policy'}</span>
              <span className="message-time">{formatTime(message.timestamp)}</span>
            </div>
            <h3 className="message-title">
              {language === 'zh' ? '财政政策调整' : 'Fiscal Policy Update'}
            </h3>
            <div className="macro-details">
              <div className="detail-item">
                <span>{language === 'zh' ? '税率变化' : 'Tax Change'}: </span>
                <span className={message.data.tax_change < 0 ? 'positive' : 'negative'}>
                  {message.data.tax_change > 0 ? '+' : ''}{(message.data.tax_change * 100).toFixed(1)}%
                </span>
              </div>
              <div className="detail-item">
                <span>{language === 'zh' ? '目标行业' : 'Target Sector'}: </span>
                <span>{message.data.target_sector}</span>
              </div>
            </div>
            <p className="message-content">{message.data.reasoning}</p>
          </div>
        )

      case 'social':
        return (
          <div className="message-card social-card" key={`social-${message.timestamp}`}>
            <div className="message-header">
              <span className="message-icon">💬</span>
              <span className="message-type">{language === 'zh' ? '社交情绪' : 'Social Sentiment'}</span>
              <span className="message-time">{formatTime(message.timestamp)}</span>
            </div>
            <h3 className="message-title">{language === 'zh' ? '市场情绪分析' : 'Market Sentiment'}</h3>
            <div className="sentiment-metrics">
              <div className="metric">
                <span className="metric-label">{language === 'zh' ? '炒作指数' : 'Hype'}</span>
                <span className="metric-value">{(message.data.hype_level * 100).toFixed(0)}%</span>
              </div>
              <div className="metric">
                <span className="metric-label">{language === 'zh' ? '恐慌指数' : 'Fear'}</span>
                <span className="metric-value">{(message.data.fear_level * 100).toFixed(0)}%</span>
              </div>
            </div>
            {message.data.trending_symbols && message.data.trending_symbols.length > 0 && (
              <div className="message-tags">
                <span className="tag-label">{language === 'zh' ? '热门股票' : 'Trending'}:</span>
                {message.data.trending_symbols.map((symbol: string) => (
                  <span key={symbol} className="tag trending">{symbol}</span>
                ))}
              </div>
            )}
            <p className="message-content">{message.data.reasoning}</p>
          </div>
        )

      case 'ceo':
        return (
          <div className="message-card ceo-card" key={`ceo-${message.timestamp}`}>
            <div className="message-header">
              <span className="message-icon">👔</span>
              <span className="message-type">{language === 'zh' ? 'CEO决策' : 'CEO Decision'}</span>
              <span className="message-time">{formatTime(message.timestamp)}</span>
            </div>
            <h3 className="message-title">
              {message.data.company_name} ({message.data.symbol})
            </h3>
            <div className="ceo-actions">
              {message.data.buyback > 0 && (
                <div className="action-item positive">
                  <span>📈 {language === 'zh' ? '股票回购' : 'Buyback'}: </span>
                  <span>${(message.data.buyback / 1e6).toFixed(1)}M</span>
                </div>
              )}
              {message.data.issue_shares > 0 && (
                <div className="action-item negative">
                  <span>📉 {language === 'zh' ? '增发股票' : 'Issue Shares'}: </span>
                  <span>{(message.data.issue_shares / 1e6).toFixed(1)}M shares</span>
                </div>
              )}
              {message.data.dividend_change !== 0 && (
                <div className={`action-item ${message.data.dividend_change > 0 ? 'positive' : 'negative'}`}>
                  <span>💰 {language === 'zh' ? '股息调整' : 'Dividend'}: </span>
                  <span>{message.data.dividend_change > 0 ? '+' : ''}{(message.data.dividend_change * 100).toFixed(1)}%</span>
                </div>
              )}
              {message.data.product_announce && (
                <div className="action-item neutral">
                  <span>🚀 {language === 'zh' ? '产品发布' : 'Product'}: </span>
                  <span>{message.data.product_announce}</span>
                </div>
              )}
            </div>
            <p className="message-content">{message.data.reasoning}</p>
          </div>
        )

      case 'corporate':
        return (
          <div className="message-card corporate-card" key={`corp-${message.timestamp}`}>
            <div className="message-header">
              <span className="message-icon">
                {message.data.action_type === 'ipo' ? '🏢' : 
                 message.data.action_type === 'acquisition' ? '🤝' :
                 message.data.action_type === 'subsidiary' ? '📊' :
                 message.data.action_type === 'bankruptcy' ? '💀' : '📋'}
              </span>
              <span className="message-type">
                {language === 'zh' ? (
                  message.data.action_type === 'ipo' ? '新股上市' :
                  message.data.action_type === 'acquisition' ? '公司收购' :
                  message.data.action_type === 'subsidiary' ? '战略控股' :
                  message.data.action_type === 'bankruptcy' ? '公司破产' : '公司行为'
                ) : (
                  message.data.action_type === 'ipo' ? 'IPO' :
                  message.data.action_type === 'acquisition' ? 'Acquisition' :
                  message.data.action_type === 'subsidiary' ? 'Subsidiary' :
                  message.data.action_type === 'bankruptcy' ? 'Bankruptcy' : 'Corporate Action'
                )}
              </span>
              <span className="message-time">{formatTime(message.timestamp)}</span>
            </div>
            <h3 className="message-title">
              {message.data.action_type === 'ipo' && (
                <>{message.data.company_name} ({message.data.symbol}) - ${message.data.ipo_price?.toFixed(2)}</>
              )}
              {message.data.action_type === 'acquisition' && (
                <>{message.data.acquirer_name} → {message.data.target_name}</>
              )}
              {message.data.action_type === 'subsidiary' && (
                <>{message.data.acquirer_name} ⊃ {message.data.target_name} ({((message.data.stake_percent || 0) * 100).toFixed(0)}%)</>
              )}
              {message.data.action_type === 'bankruptcy' && (
                <>{message.data.target_name} 💀</>
              )}
            </h3>
            {message.data.description && (
              <p className="message-content" style={{fontSize: '0.85rem', color: '#6b7280'}}>{message.data.description}</p>
            )}
            <p className="message-content">{message.data.reasoning}</p>
          </div>
        )

      default:
        return null
    }
  }

  return (
    <div className="info-center">
      <div className="info-header">
        <h1>{language === 'zh' ? '信息中心' : 'Information Center'}</h1>
        <p className="info-subtitle">
          {language === 'zh' ? '实时市场动态与分析' : 'Real-time Market Updates & Analysis'}
        </p>
      </div>

      <div className="info-tabs">
        <button
          className={`tab ${activeTab === 'all' ? 'active' : ''}`}
          onClick={() => setActiveTab('all')}
        >
          <span className="tab-icon">📋</span>
          <span>{language === 'zh' ? '全部消息' : 'All'}</span>
          <span className="tab-count">{allMessages.length}</span>
        </button>
        <button
          className={`tab ${activeTab === 'news' ? 'active' : ''}`}
          onClick={() => setActiveTab('news')}
        >
          <span className="tab-icon">📰</span>
          <span>{language === 'zh' ? '市场新闻' : 'News'}</span>
          <span className="tab-count">{newsEvents.length}</span>
        </button>
        <button
          className={`tab ${activeTab === 'funds' ? 'active' : ''}`}
          onClick={() => setActiveTab('funds')}
        >
          <span className="tab-icon">📊</span>
          <span>{language === 'zh' ? '基金和分析' : 'Funds & Analysis'}</span>
          <span className="tab-count">{socialSentiments.length}</span>
        </button>
        <button
          className={`tab ${activeTab === 'macro' ? 'active' : ''}`}
          onClick={() => setActiveTab('macro')}
        >
          <span className="tab-icon">🏦</span>
          <span>{language === 'zh' ? '宏观经济' : 'Macro'}</span>
          <span className="tab-count">{centralBankDecisions.length + governmentDecisions.length}</span>
        </button>
        <button
          className={`tab ${activeTab === 'ceo' ? 'active' : ''}`}
          onClick={() => setActiveTab('ceo')}
        >
          <span className="tab-icon">👔</span>
          <span>{language === 'zh' ? 'CEO决策' : 'CEO'}</span>
          <span className="tab-count">{ceoDecisions.length}</span>
        </button>
      </div>

      <div className="info-content">
        {loading ? (
          <div className="empty-state">
            <span className="empty-icon">⏳</span>
            <p>{language === 'zh' ? '加载中...' : 'Loading...'}</p>
          </div>
        ) : filteredMessages.length > 0 ? (
          <div className="messages-list">
            {filteredMessages.map(message => renderMessage(message))}
          </div>
        ) : (
          <div className="empty-state">
            <span className="empty-icon">📭</span>
            <p>{language === 'zh' ? '暂无消息' : 'No messages yet'}</p>
          </div>
        )}
      </div>
    </div>
  )
}
