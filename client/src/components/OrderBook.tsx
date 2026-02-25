import { useGameStore } from '../store/gameStore'
import './OrderBook.css'

interface OrderBookProps {
  symbol: string
}

export function OrderBook({ symbol }: OrderBookProps) {
  const { orderBooks } = useGameStore()
  const orderBook = orderBooks.get(symbol)

  if (!orderBook) {
    return (
      <div className="order-book">
        <h4>Order Book</h4>
        <div className="empty-state">
          <p>No order book data</p>
        </div>
      </div>
    )
  }

  const maxVolume = Math.max(
    ...orderBook.bids.map(b => b.quantity),
    ...orderBook.asks.map(a => a.quantity)
  )

  return (
    <div className="order-book">
      <h4>Order Book</h4>
      
      <div className="order-book-header">
        <span className="col-price">Price</span>
        <span className="col-quantity">Quantity</span>
        <span className="col-total">Total</span>
      </div>

      {/* Asks (sell orders) - displayed in reverse order */}
      <div className="asks">
        {orderBook.asks.slice(0, 10).reverse().map((level, index) => {
          const total = level.price * level.quantity
          const volumePercent = (level.quantity / maxVolume) * 100

          return (
            <div key={`ask-${index}`} className="order-level ask">
              <div 
                className="volume-bar" 
                style={{ width: `${volumePercent}%` }}
              />
              <span className="price">${level.price.toFixed(2)}</span>
              <span className="quantity">{level.quantity}</span>
              <span className="total">${total.toFixed(2)}</span>
            </div>
          )
        })}
      </div>

      {/* Spread */}
      <div className="spread">
        {orderBook.asks.length > 0 && orderBook.bids.length > 0 && (
          <>
            <span className="spread-label">Spread:</span>
            <span className="spread-value">
              ${(orderBook.asks[0].price - orderBook.bids[0].price).toFixed(2)}
            </span>
          </>
        )}
      </div>

      {/* Bids (buy orders) */}
      <div className="bids">
        {orderBook.bids.slice(0, 10).map((level, index) => {
          const total = level.price * level.quantity
          const volumePercent = (level.quantity / maxVolume) * 100

          return (
            <div key={`bid-${index}`} className="order-level bid">
              <div 
                className="volume-bar" 
                style={{ width: `${volumePercent}%` }}
              />
              <span className="price">${level.price.toFixed(2)}</span>
              <span className="quantity">{level.quantity}</span>
              <span className="total">${total.toFixed(2)}</span>
            </div>
          )
        })}
      </div>
    </div>
  )
}
