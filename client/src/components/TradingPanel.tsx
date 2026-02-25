import { useState } from 'react'
import { useGameStore } from '../store/gameStore'
import { useLanguage } from '../i18n/LanguageContext'
import { Chart } from './Chart'
import { OrderBook } from './OrderBook'
import './TradingPanel.css'

export function TradingPanel() {
  const { selectedSymbol, submitOrder, companies } = useGameStore()
  const { t } = useLanguage()
  const [orderType, setOrderType] = useState<'market' | 'limit'>('market')
  const [side, setSide] = useState<'buy' | 'sell'>('buy')
  const [quantity, setQuantity] = useState('')
  const [price, setPrice] = useState('')
  const [chartType, setChartType] = useState<'candlestick' | 'line'>('candlestick')

  const selectedCompany = (companies || []).find(c => c.symbol === selectedSymbol)

  const handleSubmit = (e: React.FormEvent) => {
    e.preventDefault()
    
    if (!selectedSymbol || !quantity) {
      return
    }

    submitOrder({
      symbol: selectedSymbol,
      side,
      type: orderType,
      quantity: parseInt(quantity),
      price: orderType === 'limit' ? parseFloat(price) : undefined,
    })

    // Reset form
    setQuantity('')
    setPrice('')
  }

  if (!selectedSymbol) {
    return (
      <div className="trading-panel">
        <div className="empty-state">
          <p>{t('trading.selectCompany')}</p>
        </div>
      </div>
    )
  }

  return (
    <div className="trading-panel">
      <div className="panel-header">
        <h2>{selectedSymbol}</h2>
        <div style={{ display: 'flex', alignItems: 'center', gap: '12px', position: 'relative', zIndex: 101 }}>
          <button
            onClick={() => setChartType(chartType === 'candlestick' ? 'line' : 'candlestick')}
            className="chart-toggle-btn"
            style={{
              padding: '6px 12px',
              fontSize: '12px',
              fontWeight: '500',
              color: '#3b82f6',
              background: '#fff',
              border: '1px solid #3b82f6',
              borderRadius: '4px',
              cursor: 'pointer',
              boxShadow: '0 1px 3px rgba(0,0,0,0.1)',
              transition: 'all 0.2s ease',
              position: 'relative',
              zIndex: 102,
            }}
            onMouseEnter={(e) => {
              e.currentTarget.style.background = '#eff6ff'
              e.currentTarget.style.transform = 'translateY(-1px)'
              e.currentTarget.style.boxShadow = '0 2px 4px rgba(0,0,0,0.15)'
            }}
            onMouseLeave={(e) => {
              e.currentTarget.style.background = '#fff'
              e.currentTarget.style.transform = 'translateY(0)'
              e.currentTarget.style.boxShadow = '0 1px 3px rgba(0,0,0,0.1)'
            }}
          >
            {chartType === 'candlestick' ? '📈 折线图' : '📊 K线图'}
          </button>
          {selectedCompany && (
            <div className="current-price">
              <span className={`price ${selectedCompany.change >= 0 ? 'positive' : 'negative'}`}>
                ${selectedCompany.price.toFixed(2)}
              </span>
              <span className={`change ${selectedCompany.change >= 0 ? 'positive' : 'negative'}`}>
                {selectedCompany.change >= 0 ? '+' : ''}{selectedCompany.changePercent.toFixed(2)}%
              </span>
            </div>
          )}
        </div>
      </div>

      <div className="trading-content">
        <div className="chart-section">
          <Chart symbol={selectedSymbol} chartType={chartType} />
        </div>

        <div className="trading-controls">
          <div className="order-book-section">
            <OrderBook symbol={selectedSymbol} />
          </div>

          <div className="order-form">
            <h3>{t('trading.placeOrder')}</h3>
            
            <form onSubmit={handleSubmit}>
              <div className="form-row">
                <div className="button-group">
                  <button
                    type="button"
                    className={`btn ${side === 'buy' ? 'btn-buy active' : 'btn-secondary'}`}
                    onClick={() => setSide('buy')}
                  >
                    {t('trading.buy')}
                  </button>
                  <button
                    type="button"
                    className={`btn ${side === 'sell' ? 'btn-sell active' : 'btn-secondary'}`}
                    onClick={() => setSide('sell')}
                  >
                    {t('trading.sell')}
                  </button>
                </div>
              </div>

              <div className="form-row">
                <div className="button-group">
                  <button
                    type="button"
                    className={`btn ${orderType === 'market' ? 'btn-primary active' : 'btn-secondary'}`}
                    onClick={() => setOrderType('market')}
                  >
                    {t('trading.market')}
                  </button>
                  <button
                    type="button"
                    className={`btn ${orderType === 'limit' ? 'btn-primary active' : 'btn-secondary'}`}
                    onClick={() => setOrderType('limit')}
                  >
                    {t('trading.limit')}
                  </button>
                </div>
              </div>

              <div className="form-group">
                <label htmlFor="quantity">{t('trading.quantity')}</label>
                <input
                  id="quantity"
                  type="number"
                  min="1"
                  value={quantity}
                  onChange={(e) => setQuantity(e.target.value)}
                  placeholder={t('trading.enterQuantity')}
                  required
                />
              </div>

              {orderType === 'limit' && (
                <div className="form-group">
                  <label htmlFor="price">{t('trading.limitPrice')}</label>
                  <input
                    id="price"
                    type="number"
                    step="0.01"
                    min="0.01"
                    value={price}
                    onChange={(e) => setPrice(e.target.value)}
                    placeholder={t('trading.enterPrice')}
                    required
                  />
                </div>
              )}

              <button
                type="submit"
                className={`btn btn-submit ${side === 'buy' ? 'btn-buy' : 'btn-sell'}`}
              >
                {side === 'buy' ? t('trading.buyShares').replace('{0}', quantity || '0') : t('trading.sellShares').replace('{0}', quantity || '0')}
              </button>
            </form>
          </div>
        </div>
      </div>
    </div>
  )
}
