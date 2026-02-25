import { useEffect, useState } from 'react'
import { useGameStore, NewsEvent } from '../store/gameStore'
import { useLanguage } from '../i18n/LanguageContext'
import './NewsToast.css'

interface ToastItem extends NewsEvent {
  id: string
  isExiting: boolean
}

export function NewsToast() {
  const { newsEvents } = useGameStore()
  const { language } = useLanguage()
  const [toasts, setToasts] = useState<ToastItem[]>([])

  useEffect(() => {
    // 当有新的新闻事件时，添加到 toast 列表
    if (newsEvents.length > 0) {
      const latestNews = newsEvents[0]
      
      // 检查是否已经显示过这条新闻
      const alreadyShown = toasts.some(t => t.timestamp === latestNews.timestamp)
      if (alreadyShown) return

      const newToast: ToastItem = {
        ...latestNews,
        id: `toast-${latestNews.timestamp}`,
        isExiting: false
      }

      setToasts(prev => [...prev, newToast])

      // 3秒后自动移除
      setTimeout(() => {
        setToasts(prev => 
          prev.map(t => 
            t.id === newToast.id ? { ...t, isExiting: true } : t
          )
        )
        
        // 动画结束后真正移除
        setTimeout(() => {
          setToasts(prev => prev.filter(t => t.id !== newToast.id))
        }, 300)
      }, 3000)
    }
  }, [newsEvents])

  const handleClose = (id: string) => {
    setToasts(prev => 
      prev.map(t => 
        t.id === id ? { ...t, isExiting: true } : t
      )
    )
    
    setTimeout(() => {
      setToasts(prev => prev.filter(t => t.id !== id))
    }, 300)
  }

  const handleClick = (toast: ToastItem) => {
    // 跳转到新闻详情（可以打开一个模态框或跳转到新闻页面）
    // 这里先简单地关闭 toast
    handleClose(toast.id)
    
    // TODO: 实现新闻详情页面
    console.log('Open news detail:', toast)
  }

  return (
    <div className="news-toast-container">
      {toasts.map(toast => (
        <div
          key={toast.id}
          className={`news-toast ${toast.isExiting ? 'exiting' : ''}`}
          onClick={() => handleClick(toast)}
        >
          <button
            className="toast-close"
            onClick={(e) => {
              e.stopPropagation()
              handleClose(toast.id)
            }}
          >
            ×
          </button>
          
          <div className="toast-header">
            <span className="toast-icon">📰</span>
            <span className="toast-time">
              {new Date(toast.timestamp).toLocaleTimeString(language === 'zh' ? 'zh-CN' : 'en-US', {
                hour: '2-digit',
                minute: '2-digit'
              })}
            </span>
          </div>
          
          <div className="toast-title">{toast.title}</div>
          
          <div className="toast-description">{toast.description}</div>
          
          {toast.affectedSymbols && toast.affectedSymbols.length > 0 && (
            <div className="toast-symbols">
              {toast.affectedSymbols.map(symbol => (
                <span key={symbol} className="symbol-tag">{symbol}</span>
              ))}
            </div>
          )}
        </div>
      ))}
    </div>
  )
}
