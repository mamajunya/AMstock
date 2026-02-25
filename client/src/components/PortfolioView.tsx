import { useGameStore } from '../store/gameStore'
import { useLanguage } from '../i18n/LanguageContext'
import { useMemo, useState } from 'react'
import { NewsPanel } from './NewsPanel'
import './PortfolioView.css'

export function PortfolioView() {
  const { account, trades, companies } = useGameStore()
  const { t, language } = useLanguage()
  const [expandedPosition, setExpandedPosition] = useState<string | null>(null)

  const recentTrades = trades.slice(0, 20)
  
  // 实时计算持仓数据
  const positions = useMemo(() => {
    if (!account || !account.positions) return []
    
    return Object.entries(account.positions)
      .filter(([_, qty]) => (qty as number) > 0)
      .map(([symbol, quantity]) => {
        const company = companies.find(c => c.symbol === symbol)
        const currentPrice = company?.price || 0
        const avgPrice = account.avg_prices?.[symbol] || 0
        const cost = avgPrice * (quantity as number)
        const value = currentPrice * (quantity as number)
        const pnl = value - cost
        const pnlPercent = cost > 0 ? (pnl / cost) * 100 : 0
        
        // 获取该股票的购买记录
        const purchaseHistory = trades
          .filter(t => t.symbol === symbol && t.side === 'buy')
          .sort((a, b) => b.timestamp - a.timestamp)
        
        return {
          symbol,
          quantity: quantity as number,
          avgPrice,
          currentPrice,
          cost,
          value,
          pnl,
          pnlPercent,
          purchaseHistory
        }
      })
  }, [account, companies, trades])
  
  // 计算今日盈亏
  const todayPnL = useMemo(() => {
    const today = new Date()
    today.setHours(0, 0, 0, 0)
    const todayTimestamp = today.getTime()
    
    const todayTrades = trades.filter(t => t.timestamp >= todayTimestamp)
    
    let totalPnL = 0
    let buyValue = 0
    let sellValue = 0
    
    todayTrades.forEach(trade => {
      const tradeValue = (trade.price || 0) * trade.quantity
      if (trade.side === 'buy') {
        buyValue += tradeValue
      } else {
        sellValue += tradeValue
      }
    })
    
    // 计算持仓的未实现盈亏（今日买入的部分）
    todayTrades.filter(t => t.side === 'buy').forEach(trade => {
      const company = companies.find(c => c.symbol === trade.symbol)
      const currentPrice = company?.price || 0
      const tradePrice = trade.price || 0
      totalPnL += (currentPrice - tradePrice) * trade.quantity
    })
    
    // 加上卖出的已实现盈亏
    todayTrades.filter(t => t.side === 'sell').forEach(trade => {
      const avgPrice = account?.avg_prices?.[trade.symbol] || trade.price || 0
      const tradePrice = trade.price || 0
      totalPnL += (tradePrice - avgPrice) * trade.quantity
    })
    
    return {
      amount: totalPnL,
      tradeCount: todayTrades.length,
      buyValue,
      sellValue
    }
  }, [trades, companies, account])

  return (
    <div className="portfolio-view">
      <div className="panel-header">
        <h2>{t('portfolio.title')}</h2>
      </div>

      <div className="portfolio-content">
        {/* Positions Section */}
        <div className="section">
          <h3>{t('portfolio.positions')}</h3>
          {positions.length > 0 ? (
            <div className="positions-list">
              {positions.map((position) => (
                <div key={position.symbol} className="position-item">
                  <div className="position-header">
                    <span className="symbol">{position.symbol}</span>
                    <span className={`pnl ${position.pnl >= 0 ? 'positive' : 'negative'}`}>
                      {position.pnl >= 0 ? '+' : ''}${position.pnl.toFixed(2)}
                    </span>
                  </div>
                  <div className="position-details">
                    <div className="detail">
                      <span className="label">{t('portfolio.quantity')}:</span>
                      <span className="value">{position.quantity}</span>
                    </div>
                    <div 
                      className="detail clickable" 
                      onClick={() => setExpandedPosition(expandedPosition === position.symbol ? null : position.symbol)}
                      title={language === 'zh' ? '点击查看购买记录' : 'Click to view purchase history'}
                    >
                      <span className="label">{t('portfolio.avgPrice')}:</span>
                      <span className="value avg-price">${position.avgPrice.toFixed(2)} 📋</span>
                    </div>
                    <div className="detail">
                      <span className="label">{t('portfolio.currentPrice')}:</span>
                      <span className="value">${position.currentPrice.toFixed(2)}</span>
                    </div>
                    <div className="detail">
                      <span className="label">{t('portfolio.profitPercent')}:</span>
                      <span className={`value ${position.pnlPercent >= 0 ? 'positive' : 'negative'}`}>
                        {position.pnlPercent >= 0 ? '+' : ''}{position.pnlPercent.toFixed(2)}%
                      </span>
                    </div>
                  </div>
                  
                  {/* Purchase History Dropdown */}
                  {expandedPosition === position.symbol && position.purchaseHistory.length > 0 && (
                    <div className="purchase-history">
                      <div className="history-header">
                        {language === 'zh' ? '购买记录' : 'Purchase History'}
                      </div>
                      {position.purchaseHistory.map((trade, idx) => (
                        <div key={idx} className="history-item">
                          <div className="history-row">
                            <span className="history-label">{language === 'zh' ? '数量' : 'Qty'}:</span>
                            <span className="history-value">{trade.quantity}</span>
                          </div>
                          <div className="history-row">
                            <span className="history-label">{language === 'zh' ? '价格' : 'Price'}:</span>
                            <span className="history-value">${trade.price?.toFixed(2)}</span>
                          </div>
                          <div className="history-row">
                            <span className="history-label">{language === 'zh' ? '时间' : 'Time'}:</span>
                            <span className="history-value">
                              {new Date(trade.timestamp).toLocaleString()}
                            </span>
                          </div>
                        </div>
                      ))}
                    </div>
                  )}
                </div>
              ))}
            </div>
          ) : (
            <div className="empty-state">
              <p>{t('portfolio.noPositions')}</p>
            </div>
          )}
        </div>

        {/* Today's P/L Section - 替换活跃订单 */}
        <div className="section">
          <h3>{language === 'zh' ? '今日盈亏' : "Today's P/L"}</h3>
          <div className="today-pnl-card" onClick={() => {/* TODO: 跳转到交易记录页面 */}}>
            <div className="pnl-main">
              <div className="pnl-amount">
                <span className={`value ${todayPnL.amount >= 0 ? 'positive' : 'negative'}`}>
                  {todayPnL.amount >= 0 ? '+' : ''}${todayPnL.amount.toFixed(2)}
                </span>
              </div>
              <div className="pnl-stats">
                <div className="stat-item">
                  <span className="stat-label">{language === 'zh' ? '交易次数' : 'Trades'}:</span>
                  <span className="stat-value">{todayPnL.tradeCount}</span>
                </div>
                <div className="stat-item">
                  <span className="stat-label">{language === 'zh' ? '买入' : 'Buy'}:</span>
                  <span className="stat-value">${todayPnL.buyValue.toFixed(2)}</span>
                </div>
                <div className="stat-item">
                  <span className="stat-label">{language === 'zh' ? '卖出' : 'Sell'}:</span>
                  <span className="stat-value">${todayPnL.sellValue.toFixed(2)}</span>
                </div>
              </div>
            </div>
            <div className="pnl-footer">
              <span className="cash-label">
                {language === 'zh' ? '💰 现金' : '💰 Cash'}: ${account?.cash?.toFixed(2) || '0.00'}
              </span>
              <span className="view-history">
                {language === 'zh' ? '点击查看详情 →' : 'Click for details →'}
              </span>
            </div>
          </div>
        </div>

        {/* News Panel */}
        <div className="section">
          <NewsPanel />
        </div>

        {/* Recent Trades Section */}
        <div className="section">
          <h3>{t('portfolio.recentTrades')}</h3>
          {recentTrades.length > 0 ? (
            <div className="trades-list">
              {recentTrades.map((trade, index) => (
                <div key={trade.id || `trade-${index}`} className="trade-item">
                  <div className="trade-header">
                    <span className="symbol">{trade.symbol}</span>
                    <span className={`side ${trade.side}`}>
                      {trade.side === 'buy' ? t('trading.buy') : t('trading.sell')}
                    </span>
                  </div>
                  <div className="trade-details">
                    <div className="detail">
                      <span className="label">{t('portfolio.quantity')}:</span>
                      <span className="value">{trade.quantity}</span>
                    </div>
                    <div className="detail">
                      <span className="label">{t('trading.price')}:</span>
                      <span className="value">${trade.price?.toFixed(2) ?? '0.00'}</span>
                    </div>
                    <div className="detail">
                      <span className="label">{t('orderbook.total')}:</span>
                      <span className="value">${((trade.quantity ?? 0) * (trade.price ?? 0)).toFixed(2)}</span>
                    </div>
                  </div>
                  <div className="trade-time">
                    {new Date(trade.timestamp).toLocaleTimeString()}
                  </div>
                </div>
              ))}
            </div>
          ) : (
            <div className="empty-state">
              <p>{t('portfolio.noTrades')}</p>
            </div>
          )}
        </div>
      </div>
    </div>
  )
}
