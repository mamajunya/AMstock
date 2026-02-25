import { useGameStore } from '../store/gameStore'
import { useLanguage } from '../i18n/LanguageContext'
import { useState } from 'react'
import './NewsPanel.css'

export function NewsPanel() {
  const { 
    newsEvents, 
    centralBankDecisions, 
    governmentDecisions, 
    socialSentiments, 
    analystReports,
    ceoDecisions 
  } = useGameStore()
  const { language } = useLanguage()
  const [expandedId, setExpandedId] = useState<string | null>(null)

  // 合并所有新闻
  const allNews = [
    ...newsEvents.map(n => ({
      id: `news-${n.timestamp}`,
      type: 'news',
      timestamp: n.timestamp,
      title: n.title,
      description: n.description,
      sentiment: n.sentiment,
      data: n
    })),
    ...centralBankDecisions.map(d => ({
      id: `bank-${d.timestamp}`,
      type: 'central_bank',
      timestamp: d.timestamp,
      title: language === 'zh' ? '央行决策' : 'Central Bank Decision',
      description: d.reasoning,
      sentiment: d.interest_rate_change < 0 ? 0.5 : -0.5,
      data: d
    })),
    ...governmentDecisions.map(d => ({
      id: `gov-${d.timestamp}`,
      type: 'government',
      timestamp: d.timestamp,
      title: language === 'zh' ? '政府决策' : 'Government Decision',
      description: d.reasoning,
      sentiment: d.tax_change < 0 ? 0.5 : -0.5,
      data: d
    })),
    ...socialSentiments.map(s => ({
      id: `social-${s.timestamp}`,
      type: 'social',
      timestamp: s.timestamp,
      title: language === 'zh' ? '社会情绪' : 'Social Sentiment',
      description: s.reasoning,
      sentiment: s.sentiment_shift,
      data: s
    })),
    ...analystReports.map(r => ({
      id: `analyst-${r.timestamp}`,
      type: 'analyst',
      timestamp: r.timestamp,
      title: language === 'zh' ? '分析师报告' : 'Analyst Report',
      description: r.reasoning,
      sentiment: r.crash_probability > 0.5 ? -0.5 : 0.5,
      data: r
    })),
    ...ceoDecisions.map(c => ({
      id: `ceo-${c.timestamp}`,
      type: 'ceo',
      timestamp: c.timestamp,
      title: `${c.company_name} CEO`,
      description: c.reasoning,
      sentiment: c.buyback > 0 ? 0.5 : (c.issue_shares > 0 ? -0.5 : 0),
      data: c
    }))
  ].sort((a, b) => b.timestamp - a.timestamp)

  const getIcon = (type: string) => {
    switch (type) {
      case 'news': return '📰'
      case 'central_bank': return '🏦'
      case 'government': return '🏛️'
      case 'social': return '💬'
      case 'analyst': return '📊'
      case 'ceo': return '👔'
      default: return '📌'
    }
  }

  const getSentimentClass = (sentiment: number) => {
    if (sentiment > 0.2) return 'positive'
    if (sentiment < -0.2) return 'negative'
    return 'neutral'
  }

  const formatTime = (timestamp: number) => {
    const date = new Date(timestamp * 1000)
    return date.toLocaleTimeString('zh-CN', {
      hour: '2-digit',
      minute: '2-digit'
    })
  }

  return (
    <div className="news-panel">
      <div className="news-header">
        <h3>{language === 'zh' ? '新闻动态' : 'News Feed'}</h3>
        <span className="news-count">{allNews.length}</span>
      </div>
      
      <div className="news-list">
        {allNews.length > 0 ? (
          allNews.map((item) => (
            <div 
              key={item.id} 
              className={`news-item ${getSentimentClass(item.sentiment)}`}
              onClick={() => setExpandedId(expandedId === item.id ? null : item.id)}
            >
              <div className="news-item-header">
                <span className="news-icon">{getIcon(item.type)}</span>
                <span className="news-title">{item.title}</span>
                <span className="news-time">{formatTime(item.timestamp)}</span>
              </div>
              
              <div className="news-description">
                {item.description.length > 100 && expandedId !== item.id
                  ? `${item.description.substring(0, 100)}...`
                  : item.description
                }
              </div>
              
              {expandedId === item.id && (
                <div className="news-details">
                  {item.type === 'news' && 'sector' in item.data && (
                    <>
                      <div className="detail-row">
                        <span className="label">{language === 'zh' ? '板块' : 'Sector'}:</span>
                        <span className="value">{item.data.sector}</span>
                      </div>
                      <div className="detail-row">
                        <span className="label">{language === 'zh' ? '影响股票' : 'Affected'}:</span>
                        <span className="value">{item.data.affectedSymbols.join(', ')}</span>
                      </div>
                    </>
                  )}
                  
                  {item.type === 'central_bank' && 'interest_rate_change' in item.data && (
                    <>
                      <div className="detail-row">
                        <span className="label">{language === 'zh' ? '利率变化' : 'Rate Change'}:</span>
                        <span className="value">{(item.data.interest_rate_change * 100).toFixed(2)}%</span>
                      </div>
                      <div className="detail-row">
                        <span className="label">{language === 'zh' ? '新利率' : 'New Rate'}:</span>
                        <span className="value">{(item.data.new_interest_rate * 100).toFixed(2)}%</span>
                      </div>
                    </>
                  )}
                  
                  {item.type === 'government' && 'tax_change' in item.data && (
                    <>
                      <div className="detail-row">
                        <span className="label">{language === 'zh' ? '税收变化' : 'Tax Change'}:</span>
                        <span className="value">{(item.data.tax_change * 100).toFixed(2)}%</span>
                      </div>
                      <div className="detail-row">
                        <span className="label">{language === 'zh' ? '目标板块' : 'Target Sector'}:</span>
                        <span className="value">{item.data.target_sector}</span>
                      </div>
                    </>
                  )}
                  
                  {item.type === 'analyst' && 'market_phase' in item.data && (
                    <>
                      <div className="detail-row">
                        <span className="label">{language === 'zh' ? '市场阶段' : 'Market Phase'}:</span>
                        <span className="value">{item.data.market_phase}</span>
                      </div>
                      <div className="detail-row">
                        <span className="label">{language === 'zh' ? '崩盘概率' : 'Crash Prob'}:</span>
                        <span className="value">{(item.data.crash_probability * 100).toFixed(1)}%</span>
                      </div>
                    </>
                  )}
                  
                  {item.type === 'ceo' && 'buyback' in item.data && (
                    <>
                      {item.data.buyback > 0 && (
                        <div className="detail-row">
                          <span className="label">{language === 'zh' ? '回购' : 'Buyback'}:</span>
                          <span className="value">{item.data.buyback} {language === 'zh' ? '股' : 'shares'}</span>
                        </div>
                      )}
                      {'issue_shares' in item.data && item.data.issue_shares > 0 && (
                        <div className="detail-row">
                          <span className="label">{language === 'zh' ? '增发' : 'Issue'}:</span>
                          <span className="value">{item.data.issue_shares} {language === 'zh' ? '股' : 'shares'}</span>
                        </div>
                      )}
                      {'product_announce' in item.data && item.data.product_announce && (
                        <div className="detail-row">
                          <span className="label">{language === 'zh' ? '产品' : 'Product'}:</span>
                          <span className="value">{item.data.product_announce}</span>
                        </div>
                      )}
                    </>
                  )}
                </div>
              )}
            </div>
          ))
        ) : (
          <div className="empty-state">
            <p>{language === 'zh' ? '暂无新闻' : 'No news yet'}</p>
          </div>
        )}
      </div>
    </div>
  )
}
