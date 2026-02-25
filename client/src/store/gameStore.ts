import { create } from 'zustand'
import { useServerStore } from './serverStore'
import type { 
  Company, 
  Order, 
  Trade, 
  MarketData, 
  OrderBook,
  PlayerAccount,
  ConnectionStatus 
} from '../types'

export interface PricePoint {
  time: number
  price: number
}

export interface CandleData {
  time: number
  open: number
  high: number
  low: number
  close: number
  volume: number
}

export interface NewsEvent {
  title: string
  description: string
  sector: string
  sentiment: number
  affectedSymbols: string[]
  duration: number
  timestamp: number
}

export interface CentralBankDecision {
  interest_rate_change: number
  new_interest_rate: number
  liquidity_injection: number
  policy_tone: string
  risk_warning: string
  reasoning: string
  timestamp: number
}

export interface GovernmentDecision {
  tax_change: number
  regulation_level: number
  trade_tensions: number
  target_sector: string
  reasoning: string
  timestamp: number
}

export interface SocialSentiment {
  hype_level: number
  fear_level: number
  sentiment_shift: number
  rumor_probability: number
  trending_symbols: string[]
  reasoning: string
  timestamp: number
}

export interface AnalystReport {
  market_phase: string
  crash_probability: number
  bubble_score: number
  sector_rotation: Record<string, number>
  reasoning: string
  timestamp: number
}

export interface AIFund {
  id: string
  name: string
  strategy_type: string
  net_value: number
  returns: number
  cash: number
  positions: Record<string, number>
  trade_count: number
}

export interface CEODecision {
  symbol: string
  company_name: string
  buyback: number
  issue_shares: number
  dividend_change: number
  product_announce: string
  reasoning: string
  shares_outstanding: number
  dividend_yield: number
  timestamp: number
}

export interface CorporateAction {
  action_type: string // "ipo", "acquisition", "subsidiary", "bankruptcy"
  symbol?: string
  company_name?: string
  acquirer_symbol?: string
  acquirer_name?: string
  target_symbol?: string
  target_name?: string
  premium?: number
  stake_percent?: number
  ipo_price?: number
  sector?: string
  description?: string
  reasoning: string
  timestamp: number
}

interface GameState {
  // Connection
  ws: WebSocket | null
  connectionStatus: ConnectionStatus
  playerID: string | null
  
  // Game time
  currentGameTime: number | null // Unix timestamp from market_data
  
  // Market data
  companies: Company[]
  companyOrder: string[] // 保存公司的初始顺序
  selectedSymbol: string | null
  marketData: Map<string, MarketData>
  orderBooks: Map<string, OrderBook>
  priceHistory: Map<string, PricePoint[]> // 价格历史记录
  klineData: Map<string, CandleData[]> // K线数据（后端生成）
  newsEvents: NewsEvent[] // 新闻事件
  
  // Macro AI decisions
  centralBankDecisions: CentralBankDecision[]
  governmentDecisions: GovernmentDecision[]
  socialSentiments: SocialSentiment[]
  analystReports: AnalystReport[]
  aiFunds: AIFund[]
  ceoDecisions: CEODecision[]
  corporateActions: CorporateAction[]
  
  // Player data
  account: PlayerAccount | null
  orders: Order[]
  trades: Trade[]
  
  // Actions
  setPlayerID: (playerID: string) => void
  connect: () => void
  disconnect: () => void
  selectSymbol: (symbol: string) => void
  submitOrder: (order: Omit<Order, 'id' | 'status' | 'timestamp'>) => void
  cancelOrder: (orderId: string) => void
  prependKLineData: (symbol: string, klines: CandleData[]) => void
}

export const useGameStore = create<GameState>((set, get) => ({
  // Initial state
  ws: null,
  connectionStatus: 'disconnected',
  playerID: null,
  currentGameTime: null,
  companies: [],
  companyOrder: [], // 初始化公司顺序
  selectedSymbol: null,
  marketData: new Map(),
  orderBooks: new Map(),
  priceHistory: new Map(),
  klineData: new Map(),
  newsEvents: [],
  centralBankDecisions: [],
  governmentDecisions: [],
  socialSentiments: [],
  analystReports: [],
  aiFunds: [],
  ceoDecisions: [],
  corporateActions: [],
  account: null,
  orders: [],
  trades: [],
  
  // Set player ID
  setPlayerID: (playerID: string) => {
    set({ playerID })
  },
  
  // Connect to WebSocket
  connect: () => {
    const wsUrl = useServerStore.getState().getWsUrl()
    
    set({ connectionStatus: 'connecting' })
    
    const ws = new WebSocket(wsUrl)
    
    ws.onopen = () => {
      console.log('WebSocket connected')
      set({ connectionStatus: 'connected', ws })
      
      const { playerID } = get()
      console.log('Sending subscribe with playerID:', playerID)
      
      // Subscribe to market data with player ID
      ws.send(JSON.stringify({
        type: 'subscribe',
        payload: {
          channels: ['market_data', 'trades', 'orders'],
          player_id: playerID
        }
      }))
    }
    
    ws.onmessage = (event) => {
      try {
        const message = JSON.parse(event.data)
        handleMessage(message, set)
      } catch (error) {
        console.error('Failed to parse message:', error)
      }
    }
    
    ws.onerror = (error) => {
      console.error('WebSocket error:', error)
      set({ connectionStatus: 'disconnected' })
    }
    
    ws.onclose = () => {
      console.log('WebSocket disconnected')
      set({ connectionStatus: 'disconnected', ws: null })
      
      // Attempt to reconnect after 5 seconds
      setTimeout(() => {
        if (get().connectionStatus === 'disconnected') {
          get().connect()
        }
      }, 5000)
    }
  },
  
  // Disconnect from WebSocket
  disconnect: () => {
    const { ws } = get()
    if (ws) {
      ws.close()
      set({ ws: null, connectionStatus: 'disconnected' })
    }
  },
  
  // Select a symbol
  selectSymbol: (symbol: string) => {
    set({ selectedSymbol: symbol })
  },
  
  // Submit an order
  submitOrder: (order) => {
    const { ws } = get()
    if (!ws || ws.readyState !== WebSocket.OPEN) {
      console.error('WebSocket not connected')
      return
    }
    
    ws.send(JSON.stringify({
      type: 'submit_order',
      payload: order,
    }))
    
    // 暂时添加到本地订单列表（等待服务器确认）
    const fullOrder: Order = {
      ...order,
      id: crypto.randomUUID(),
      status: 'pending',
      timestamp: Date.now(),
    }
    
    set((state) => ({
      orders: [...state.orders, fullOrder],
    }))
  },
  
  // Cancel an order
  cancelOrder: (orderId: string) => {
    const { ws } = get()
    if (!ws || ws.readyState !== WebSocket.OPEN) {
      console.error('WebSocket not connected')
      return
    }
    
    ws.send(JSON.stringify({
      type: 'cancel_order',
      orderId,
    }))
  },
  
  // Prepend K-line data (for lazy loading)
  prependKLineData: (symbol: string, klines: CandleData[]) => {
    set((state: GameState) => {
      const newKlineData = new Map(state.klineData)
      const existingKlines = newKlineData.get(symbol) || []
      
      // 合并旧数据和现有数据，去重
      const allKlines = [...klines, ...existingKlines]
      const uniqueKlines = Array.from(
        new Map(allKlines.map(k => [k.time, k])).values()
      ).sort((a, b) => a.time - b.time)
      
      newKlineData.set(symbol, uniqueKlines)
      console.log(`[GameStore] Prepended ${klines.length} klines to ${symbol}, total: ${uniqueKlines.length}`)
      
      return { klineData: newKlineData }
    })
  },
}))

// Handle incoming WebSocket messages
function handleMessage(message: any, set: any) {
  switch (message.type) {
    case 'subscribed':
      console.log('Subscribed to channels:', message.payload?.channels || message.channels)
      break
      
    case 'market_data':
      set((state: GameState) => {
        const newMarketData = new Map(state.marketData)
        newMarketData.set(message.data.symbol, message.data)
        
        // 更新价格历史
        const newPriceHistory = new Map(state.priceHistory)
        const symbol = message.data.symbol
        const history = newPriceHistory.get(symbol) || []
        
        // 添加新的价格点
        const pricePoint: PricePoint = {
          time: message.data.timestamp || Math.floor(Date.now() / 1000),
          price: message.data.price
        }
        
        // 保留最近300个数据点（约10分钟的数据，每2秒一个点）
        const updatedHistory = [...history, pricePoint].slice(-300)
        newPriceHistory.set(symbol, updatedHistory)
        
        return { 
          marketData: newMarketData,
          priceHistory: newPriceHistory,
          currentGameTime: message.data.timestamp || state.currentGameTime // 更新游戏时间
        }
      })
      break
      
    case 'order_book':
      set((state: GameState) => {
        const newOrderBooks = new Map(state.orderBooks)
        newOrderBooks.set(message.data.symbol, message.data)
        return { orderBooks: newOrderBooks }
      })
      break
      
    case 'trade':
      set((state: GameState) => ({
        trades: [message.data, ...state.trades].slice(0, 100), // Keep last 100 trades
      }))
      break
      
    case 'order_update':
      set((state: GameState) => ({
        orders: state.orders.map((order) =>
          order.id === message.data.id ? { ...order, ...message.data } : order
        ),
      }))
      break
      
    case 'account_update':
    case 'account':
      console.log('Account update received:', message.data || message.payload)
      set({ account: message.data || message.payload })
      break
      
    case 'order_error':
      console.error('Order error:', message.data?.error || message.error)
      // 可以在这里添加UI提示
      alert('订单错误: ' + (message.data?.error || message.error || '未知错误'))
      break
      
    case 'companies':
      const companies = message.data || message.payload
      
      // 确保companies是数组
      if (!Array.isArray(companies)) {
        // 静默忽略，不显示警告
        break
      }
      
      set((state: GameState) => {
        // 如果是第一次接收公司数据，保存初始顺序
        // 否则，保留现有顺序并追加新公司
        let companyOrder = state.companyOrder
        if (companyOrder.length === 0) {
          companyOrder = companies.map((c: Company) => c.symbol)
        } else {
          // 检查是否有新公司加入
          const newSymbols = companies
            .map((c: Company) => c.symbol)
            .filter((s: string) => !companyOrder.includes(s))
          if (newSymbols.length > 0) {
            companyOrder = [...companyOrder, ...newSymbols]
          }
        }
        
        // 如果还没有选中的股票，自动选择第一个
        const selectedSymbol = state.selectedSymbol || (companies.length > 0 ? companies[0].symbol : null)
        
        return { 
          companies: companies,
          companyOrder,
          selectedSymbol
        }
      })
      
      // 不再初始化假的历史数据，等待真实的market_data
      // K线图将使用后端发送的kline数据
      break
      
    case 'news_event':
      console.log('News event received:', message.data)
      set((state: GameState) => ({
        newsEvents: [message.data, ...state.newsEvents].slice(0, 50), // Keep last 50 news events
      }))
      break
      
    case 'central_bank_decision':
      console.log('Central bank decision received:', message.data)
      set((state: GameState) => ({
        centralBankDecisions: [message.data, ...state.centralBankDecisions].slice(0, 20),
      }))
      break
      
    case 'government_decision':
      console.log('Government decision received:', message.data)
      set((state: GameState) => ({
        governmentDecisions: [message.data, ...state.governmentDecisions].slice(0, 20),
      }))
      break
      
    case 'social_sentiment':
      console.log('Social sentiment received:', message.data)
      set((state: GameState) => ({
        socialSentiments: [message.data, ...state.socialSentiments].slice(0, 20),
      }))
      break
      
    case 'analyst_report':
      console.log('Analyst report received:', message.data)
      set((state: GameState) => ({
        analystReports: [message.data, ...state.analystReports].slice(0, 20),
      }))
      break
      
    case 'fund_ranking':
      console.log('Fund ranking received:', message.data)
      set({ aiFunds: message.data })
      break
      
    case 'fund_update':
      console.log('Fund update received:', message.data)
      set((state: GameState) => {
        const updatedFunds = state.aiFunds.map(fund =>
          fund.id === message.data.id ? { ...fund, ...message.data } : fund
        )
        // 如果是新基金，添加到列表
        if (!state.aiFunds.find(f => f.id === message.data.id)) {
          updatedFunds.push(message.data)
        }
        return { aiFunds: updatedFunds }
      })
      break
      
    case 'ceo_decision':
      console.log('CEO decision received:', message.data)
      set((state: GameState) => ({
        ceoDecisions: [message.data, ...state.ceoDecisions].slice(0, 30),
      }))
      break
      
    case 'corporate_action':
      console.log('Corporate action received:', message.data)
      set((state: GameState) => ({
        corporateActions: [message.data, ...state.corporateActions].slice(0, 30),
      }))
      break
      
    case 'kline':
      // 处理K线数据
      set((state: GameState) => {
        const newKlineData = new Map(state.klineData)
        const symbol = message.data.symbol
        const klines = newKlineData.get(symbol) || []
        
        // 确保所有数值都是 number 类型（后端可能发送字符串）
        const newKline: CandleData = {
          time: typeof message.data.time === 'number' ? message.data.time : parseInt(message.data.time),
          open: typeof message.data.open === 'number' ? message.data.open : parseFloat(message.data.open),
          high: typeof message.data.high === 'number' ? message.data.high : parseFloat(message.data.high),
          low: typeof message.data.low === 'number' ? message.data.low : parseFloat(message.data.low),
          close: typeof message.data.close === 'number' ? message.data.close : parseFloat(message.data.close),
          volume: typeof message.data.volume === 'number' ? message.data.volume : parseFloat(message.data.volume)
        }
        
        // 检查是否是更新现有K线（相同时间戳）
        const lastKline = klines[klines.length - 1]
        let updatedKlines: CandleData[]
        
        if (lastKline && lastKline.time === newKline.time) {
          // 更新最后一根K线
          updatedKlines = [...klines.slice(0, -1), newKline]
        } else {
          // 添加新K线
          updatedKlines = [...klines, newKline].slice(-100) // 保留最近100根
        }
        
        newKlineData.set(symbol, updatedKlines)
        
        // 打印详细日志用于调试
        console.log(`[${symbol}] ${lastKline && lastKline.time === newKline.time ? 'Updated' : 'New'} kline:`, {
          time: newKline.time,
          timeISO: new Date(newKline.time * 1000).toISOString(),
          open: newKline.open,
          high: newKline.high,
          low: newKline.low,
          close: newKline.close,
          volume: newKline.volume,
          types: {
            time: typeof newKline.time,
            open: typeof newKline.open,
            high: typeof newKline.high,
            low: typeof newKline.low,
            close: typeof newKline.close
          }
        })
        
        return { klineData: newKlineData }
      })
      break
      
    default:
      console.log('Unknown message type:', message.type, message)
  }
}
