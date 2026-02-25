import { useEffect, useRef, useMemo, useState } from 'react'
import { createChart, IChartApi, ISeriesApi, UTCTimestamp } from 'lightweight-charts'
import { useGameStore } from '../store/gameStore'
import { useServerStore } from '../store/serverStore'
import './Chart.css'

interface ChartProps {
  symbol: string
  chartType: 'candlestick' | 'line'
}

export function Chart({ symbol, chartType }: ChartProps) {
  const chartContainerRef = useRef<HTMLDivElement>(null)
  const chartRef = useRef<IChartApi | null>(null)
  const candlestickSeriesRef = useRef<ISeriesApi<'Candlestick'> | null>(null)
  const baselineSeriesRef = useRef<ISeriesApi<'Baseline'> | null>(null)
  const [isLoadingHistory, setIsLoadingHistory] = useState(false)
  const [hasMoreHistory, setHasMoreHistory] = useState(true)
  const hasSetInitialRange = useRef(false)
  const userHasInteracted = useRef(false)
  
  console.log(`[Chart] Rendering with symbol: ${symbol}, chartType: ${chartType}`)
  
  // 订阅K线数据（后端生成，时间戳已经是游戏时间）
  const klineDataMap = useGameStore((state) => state.klineData)
  const priceHistoryMap = useGameStore((state) => state.priceHistory)
  const companies = useGameStore((state) => state.companies)
  const company = companies.find(c => c.symbol === symbol)
  
  // 直接使用后端发送的K线数据（时间戳已经是游戏时间，无需转换）
  // 本地时区偏移（秒），lightweight-charts 用 UTC 显示，加上偏移让它显示本地时间
  const tzOffsetSec = -(new Date().getTimezoneOffset() * 60)

  const klineData = useMemo(() => {
    const data = klineDataMap.get(symbol) || []
    return data.map(k => ({ ...k, time: k.time + tzOffsetSec }))
  }, [klineDataMap, symbol, tzOffsetSec])
  
  const priceHistory = useMemo(() => {
    const data = priceHistoryMap.get(symbol) || []
    
    if (data.length === 0 && klineData.length > 0) {
      return klineData.map(kline => ({
        time: kline.time,
        price: kline.close
      }))
    }
    
    return data.map(p => ({ ...p, time: p.time + tzOffsetSec }))
  }, [priceHistoryMap, symbol, klineData, tzOffsetSec])

  useEffect(() => {
    if (!chartContainerRef.current) return

    const chart = createChart(chartContainerRef.current, {
      width: chartContainerRef.current.clientWidth,
      height: chartContainerRef.current.clientHeight,
      layout: {
        background: { color: '#ffffff' },
        textColor: '#333',
      },
      grid: {
        vertLines: { color: '#f0f0f0' },
        horzLines: { color: '#f0f0f0' },
      },
      timeScale: {
        timeVisible: true,
        secondsVisible: true,
      },
    })

    chartRef.current = chart

    const candlestickSeries = chart.addCandlestickSeries({
      upColor: '#10b981',
      downColor: '#ef4444',
      borderUpColor: '#10b981',
      borderDownColor: '#ef4444',
      wickUpColor: '#10b981',
      wickDownColor: '#ef4444',
    })

    candlestickSeriesRef.current = candlestickSeries

    const timeScale = chart.timeScale()
    const handleVisibleRangeChange = () => {
      userHasInteracted.current = true
    }
    
    timeScale.subscribeVisibleLogicalRangeChange(handleVisibleRangeChange)

    const handleResize = () => {
      if (chartContainerRef.current && chartRef.current) {
        chartRef.current.applyOptions({
          width: chartContainerRef.current.clientWidth,
          height: chartContainerRef.current.clientHeight,
        })
      }
    }

    window.addEventListener('resize', handleResize)

    return () => {
      window.removeEventListener('resize', handleResize)
      timeScale.unsubscribeVisibleLogicalRangeChange(handleVisibleRangeChange)
      candlestickSeriesRef.current = null
      baselineSeriesRef.current = null
      chart.remove()
    }
  }, [symbol])

  // 懒加载历史数据
  useEffect(() => {
    if (!chartRef.current) return

    const handleVisibleLogicalRangeChange = () => {
      if (isLoadingHistory || !hasMoreHistory) return
      
      const timeScale = chartRef.current?.timeScale()
      if (!timeScale) return

      const logicalRange = timeScale.getVisibleLogicalRange()
      if (!logicalRange) return

      if (logicalRange.from < 5) {
        loadMoreHistory()
      }
    }

    const timeScale = chartRef.current.timeScale()
    timeScale.subscribeVisibleLogicalRangeChange(handleVisibleLogicalRangeChange)

    return () => {
      timeScale.unsubscribeVisibleLogicalRangeChange(handleVisibleLogicalRangeChange)
    }
  }, [symbol, isLoadingHistory, hasMoreHistory, klineData])

  const loadMoreHistory = async () => {
    if (isLoadingHistory || !hasMoreHistory) return
    
    setIsLoadingHistory(true)
    console.log(`[Chart ${symbol}] Loading more history...`)

    try {
      if (klineData.length === 0) {
        setIsLoadingHistory(false)
        return
      }

      const oldestTime = klineData[0].time
      const endTime = oldestTime - 1
      const startTime = endTime - (12 * 3600)

      console.log(`[Chart ${symbol}] Fetching history from ${new Date(startTime * 1000).toISOString()} to ${new Date(endTime * 1000).toISOString()}`)

      const response = await fetch(
        `${useServerStore.getState().getApiUrl()}/klines/history?symbol=${symbol}&start_time=${startTime}&end_time=${endTime}&limit=500`
      )

      if (!response.ok) {
        throw new Error(`HTTP error! status: ${response.status}`)
      }

      const data = await response.json()
      const rawKlines = data.klines || []

      console.log(`[Chart ${symbol}] Loaded ${rawKlines.length} older klines`)

      if (rawKlines.length === 0) {
        setHasMoreHistory(false)
        console.log(`[Chart ${symbol}] No more history available`)
      } else {
        const olderKlines = rawKlines.map((k: any) => ({
          time: k.Timestamp || k.timestamp,
          open: k.Open || k.open,
          high: k.High || k.high,
          low: k.Low || k.low,
          close: k.Close || k.close,
          volume: k.Volume || k.volume
        }))
        
        console.log(`[Chart ${symbol}] Transformed first kline:`, olderKlines[0])
        useGameStore.getState().prependKLineData(symbol, olderKlines)
      }
    } catch (error) {
      console.error(`[Chart ${symbol}] Failed to load history:`, error)
    } finally {
      setIsLoadingHistory(false)
    }
  }

  // 切换图表类型
  useEffect(() => {
    if (!chartRef.current) return

    hasSetInitialRange.current = false
    userHasInteracted.current = false

    try {
      if (candlestickSeriesRef.current) {
        chartRef.current.removeSeries(candlestickSeriesRef.current)
        candlestickSeriesRef.current = null
      }
    } catch (e) {
      candlestickSeriesRef.current = null
    }
    
    try {
      if (baselineSeriesRef.current) {
        chartRef.current.removeSeries(baselineSeriesRef.current)
        baselineSeriesRef.current = null
      }
    } catch (e) {
      baselineSeriesRef.current = null
    }

    if (chartType === 'candlestick') {
      const candlestickSeries = chartRef.current.addCandlestickSeries({
        upColor: '#10b981',
        downColor: '#ef4444',
        borderUpColor: '#10b981',
        borderDownColor: '#ef4444',
        wickUpColor: '#10b981',
        wickDownColor: '#ef4444',
      })
      candlestickSeriesRef.current = candlestickSeries
    } else {
      const baselineSeries = chartRef.current.addBaselineSeries({
        baseValue: { type: 'price', price: priceHistory.length > 0 ? priceHistory[0].price : 0 },
        topLineColor: '#10b981',
        topFillColor1: 'rgba(16, 185, 129, 0.28)',
        topFillColor2: 'rgba(16, 185, 129, 0.05)',
        bottomLineColor: '#ef4444',
        bottomFillColor1: 'rgba(239, 68, 68, 0.05)',
        bottomFillColor2: 'rgba(239, 68, 68, 0.28)',
        lineWidth: 2,
      })
      baselineSeriesRef.current = baselineSeries
    }
  }, [chartType, symbol])

  // 更新图表数据
  useEffect(() => {
    if (!chartRef.current) return

    if (chartType === 'candlestick' && candlestickSeriesRef.current) {
      if (klineData.length === 0) return
      
      const chartData = klineData.map(candle => ({
        time: candle.time as UTCTimestamp,
        open: candle.open,
        high: candle.high,
        low: candle.low,
        close: candle.close,
      }))

      try {
        candlestickSeriesRef.current.setData(chartData)
        
        if (!hasSetInitialRange.current && !userHasInteracted.current && chartData.length > 0) {
          const lastTime = chartData[chartData.length - 1].time as number
          const firstVisibleTime = lastTime - (12 * 60)
          
          chartRef.current.timeScale().setVisibleRange({
            from: firstVisibleTime as UTCTimestamp,
            to: (lastTime + 60) as UTCTimestamp
          })
          
          hasSetInitialRange.current = true
        }
      } catch (e) {
        console.log(`[Chart ${symbol}] Candlestick setData failed (series may be disposed)`)
      }
    } else if (chartType === 'line' && baselineSeriesRef.current) {
      if (priceHistory.length === 0) return
      
      const lineData = priceHistory.map(point => ({
        time: point.time as UTCTimestamp,
        value: point.price
      }))

      try {
        const prices = priceHistory.map(p => p.price)
        const maxPrice = Math.max(...prices)
        const minPrice = Math.min(...prices)
        const midPrice = (maxPrice + minPrice) / 2
        
        baselineSeriesRef.current.applyOptions({
          baseValue: { type: 'price', price: midPrice }
        })
        
        baselineSeriesRef.current.setData(lineData)
        
        if (!hasSetInitialRange.current && !userHasInteracted.current && lineData.length > 0) {
          const lastTime = lineData[lineData.length - 1].time as number
          const firstVisibleTime = lastTime - (12 * 60)
          
          chartRef.current.timeScale().setVisibleRange({
            from: firstVisibleTime as UTCTimestamp,
            to: (lastTime + 60) as UTCTimestamp
          })
          
          hasSetInitialRange.current = true
        }
      } catch (e) {
        console.log(`[Chart ${symbol}] Baseline setData failed (series may be disposed)`)
      }
    }
  }, [klineData, priceHistory, symbol, chartType])

  // 实时更新最新数据点
  useEffect(() => {
    if (chartType === 'candlestick') {
      if (klineData.length === 0 || !candlestickSeriesRef.current) return
      
      const latestCandle = klineData[klineData.length - 1]
      
      try {
        candlestickSeriesRef.current.update({
          time: latestCandle.time as UTCTimestamp,
          open: latestCandle.open,
          high: latestCandle.high,
          low: latestCandle.low,
          close: latestCandle.close,
        })
      } catch (e) {
        // Series可能已被销毁
      }
    } else if (chartType === 'line') {
      if (priceHistory.length < 1 || !baselineSeriesRef.current) return
      
      const latestPoint = priceHistory[priceHistory.length - 1]
      
      try {
        baselineSeriesRef.current.update({
          time: latestPoint.time as UTCTimestamp,
          value: latestPoint.price
        })
      } catch (e) {
        // Series可能已被销毁
      }
    }
  }, [klineData, priceHistory, symbol, chartType])

  return (
    <div className="chart-container">
      <div ref={chartContainerRef} className="chart" />
      {isLoadingHistory && (
        <div style={{
          position: 'absolute',
          top: '10px',
          left: '10px',
          background: 'rgba(59, 130, 246, 0.9)',
          color: 'white',
          padding: '8px 12px',
          borderRadius: '4px',
          fontSize: '12px',
          fontWeight: 'bold',
          zIndex: 10
        }}>
          加载历史数据中...
        </div>
      )}
      {((chartType === 'candlestick' && klineData.length === 0) || (chartType === 'line' && priceHistory.length === 0)) && (
        <div style={{ 
          position: 'absolute', 
          top: '50%', 
          left: '50%', 
          transform: 'translate(-50%, -50%)',
          color: '#999',
          textAlign: 'center'
        }}>
          <div>等待{chartType === 'candlestick' ? 'K线' : '价格'}数据...</div>
          {chartType === 'candlestick' && (
            <div style={{ fontSize: '12px', marginTop: '8px', color: '#aaa' }}>
              后端每收集10个价格点生成一根K线（约5秒）
            </div>
          )}
          {chartType === 'line' && (
            <div style={{ fontSize: '12px', marginTop: '8px', color: '#aaa' }}>
              等待 {symbol} 的价格数据...
            </div>
          )}
        </div>
      )}

      {company && (
        <div style={{
          position: 'absolute',
          bottom: '10px',
          left: '10px',
          fontSize: '12px',
          color: '#666',
          background: 'rgba(255,255,255,0.8)',
          padding: '5px 10px',
          borderRadius: '4px'
        }}>
          {chartType === 'candlestick' ? `K线数: ${klineData.length}` : `数据点: ${priceHistory.length}`} | 
          当前价格: ${company.price.toFixed(2)} | 
          涨跌: <span style={{ color: company.changePercent >= 0 ? '#10b981' : '#ef4444' }}>
            {company.changePercent >= 0 ? '+' : ''}{company.changePercent.toFixed(2)}%
          </span>
        </div>
      )}
    </div>
  )
}
