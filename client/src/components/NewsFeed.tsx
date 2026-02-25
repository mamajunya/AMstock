import React from 'react'
import { useGameStore } from '../store/gameStore'
import './NewsFeed.css'

export const NewsFeed: React.FC = () => {
  const newsEvents = useGameStore((state) => state.newsEvents)

  const formatTimestamp = (timestamp: number) => {
    const date = new Date(timestamp * 1000)
    const now = new Date()
    const diffMs = now.getTime() - date.getTime()
    const diffSecs = Math.floor(diffMs / 1000)
    
    if (diffSecs < 60) {
      return `${diffSecs}秒前`
    } else if (diffSecs < 3600) {
      return `${Math.floor(diffSecs / 60)}分钟前`
    } else {
      return date.toLocaleTimeString('zh-CN', { hour: '2-digit', minute: '2-digit' })
    }
  }

  const getSentimentClass = (sentiment: number) => {
    if (sentiment > 5) return 'positive'
    if (sentiment < -5) return 'negative'
    return 'neutral'
  }

  const getSentimentIcon = (sentiment: number) => {
    if (sentiment > 5) return '📈'
    if (sentiment < -5) return '📉'
    return '📊'
  }

  return (
    <div className="news-feed">
      <div className="news-feed-header">
        <h3>📰 市场新闻</h3>
      </div>
      <div className="news-feed-content">
        {newsEvents.length === 0 ? (
          <div className="news-empty">
            <p>暂无新闻</p>
          </div>
        ) : (
          newsEvents.map((event, index) => (
            <div
              key={`${event.timestamp}-${index}`}
              className={`news-item ${getSentimentClass(event.sentiment)}`}
            >
              <div className="news-item-header">
                <span className="news-icon">{getSentimentIcon(event.sentiment)}</span>
                <span className="news-sector">{event.sector}</span>
                <span className="news-time">{formatTimestamp(event.timestamp)}</span>
              </div>
              <div className="news-item-title">{event.title}</div>
              <div className="news-item-description">{event.description}</div>
              {event.affectedSymbols.length > 0 && (
                <div className="news-item-symbols">
                  影响股票: {event.affectedSymbols.join(', ')}
                </div>
              )}
            </div>
          ))
        )}
      </div>
    </div>
  )
}
