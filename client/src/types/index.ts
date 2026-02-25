export interface Company {
  symbol: string
  name: string
  sector: string
  price: number
  change: number
  changePercent: number
  volume: number
  marketCap: number
  parentCompany?: string
  isBankrupt?: boolean
}

export interface Order {
  id: string
  symbol: string
  side: 'buy' | 'sell'
  type: 'market' | 'limit' | 'stop' | 'stop-limit'
  quantity: number
  price?: number
  status: 'pending' | 'filled' | 'cancelled' | 'partial'
  timestamp: number
}

export interface Position {
  symbol: string
  quantity: number
  avgPrice: number
  currentPrice: number
  unrealizedPnL: number
  unrealizedPnLPercent: number
}

export interface Trade {
  id: string
  symbol: string
  side: 'buy' | 'sell'
  quantity: number
  price: number
  timestamp: number
}

export interface MarketData {
  symbol: string
  price: number
  volume: number
  timestamp: number
  bid?: number
  ask?: number
  bidSize?: number
  askSize?: number
}

export interface OrderBookLevel {
  price: number
  quantity: number
  orderCount: number
}

export interface OrderBook {
  symbol: string
  bids: OrderBookLevel[]
  asks: OrderBookLevel[]
  timestamp: number
}

export interface PlayerAccount {
  playerId: string
  cash: number
  portfolioValue: number
  totalValue: number
  positions: Record<string, number> // symbol -> quantity
  avg_prices?: Record<string, number> // symbol -> average price
}

export type ConnectionStatus = 'connected' | 'connecting' | 'disconnected'
