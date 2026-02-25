import { useEffect, useState } from 'react'
import { useGameStore } from './store/gameStore'
import { useServerStore } from './store/serverStore'
import { MarketView } from './components/MarketView'
import { TradingPanel } from './components/TradingPanel'
import { PortfolioView } from './components/PortfolioView'
import { Header } from './components/Header'
import { Login } from './components/Login'
import { ServerSelect } from './components/ServerSelect'
import { NewsFeed } from './components/NewsFeed'
import { MacroPanel } from './components/MacroPanel'
import { FundRanking } from './components/FundRanking'
import { CEOPanel } from './components/CEOPanel'
import { NewsToast } from './components/NewsToast'
import { InfoCenter } from './components/InfoCenter'
import { LanguageProvider } from './i18n/LanguageContext'
import './App.css'

type ViewType = 'trading' | 'info'

function AppContent() {
  const [playerID, setPlayerID] = useState<string | null>(null)
  const [email, setEmail] = useState<string | null>(null)
  const [currentView, setCurrentView] = useState<ViewType>('trading')
  const [serverConfirmed, setServerConfirmed] = useState(false)
  const { connect, disconnect, connectionStatus, setPlayerID: setStorePlayerID } = useGameStore()
  const { serverHost, clearServer } = useServerStore()

  // 检查本地存储的登录信息
  useEffect(() => {
    const storedPlayerID = localStorage.getItem('playerID')
    const storedEmail = localStorage.getItem('email')
    if (storedPlayerID && storedEmail) {
      setPlayerID(storedPlayerID)
      setEmail(storedEmail)
      setStorePlayerID(storedPlayerID)
    }
    // 如果已有保存的服务器地址，自动确认
    if (serverHost) {
      setServerConfirmed(true)
    }
  }, [setStorePlayerID, serverHost])

  // 连接 WebSocket
  useEffect(() => {
    if (playerID) {
      // 确保先设置playerID到store，再连接
      setStorePlayerID(playerID)
      // 延迟一下确保状态更新
      setTimeout(() => {
        connect()
      }, 100)
      return () => disconnect()
    }
  }, [playerID, connect, disconnect, setStorePlayerID])

  // 处理登录
  const handleLogin = (id: string, username: string) => {
    setPlayerID(id)
    setEmail(username) // 使用用户名作为显示
    setStorePlayerID(id)
    localStorage.setItem('playerID', id)
    localStorage.setItem('email', username)
  }

  // 处理登出
  const handleLogout = () => {
    setPlayerID(null)
    setEmail(null)
    setStorePlayerID('')
    localStorage.removeItem('playerID')
    localStorage.removeItem('email')
    disconnect()
  }

  // 切换服务器
  const handleSwitchServer = () => {
    handleLogout()
    clearServer()
    setServerConfirmed(false)
  }

  // 第一步：选择服务器
  if (!serverConfirmed) {
    return <ServerSelect onConfirm={() => setServerConfirmed(true)} />
  }

  // 第二步：登录
  if (!playerID) {
    return <Login onLogin={handleLogin} onSwitchServer={handleSwitchServer} />
  }

  return (
    <div className="app">
      <Header playerEmail={email || ''} onLogout={handleLogout} />
      
      {/* View switcher */}
      <div className="view-switcher">
        <button
          className={`view-button ${currentView === 'trading' ? 'active' : ''}`}
          onClick={() => setCurrentView('trading')}
        >
          <span className="button-icon">📈</span>
          <span>交易大厅</span>
        </button>
        <button
          className={`view-button ${currentView === 'info' ? 'active' : ''}`}
          onClick={() => setCurrentView('info')}
        >
          <span className="button-icon">📰</span>
          <span>信息中心</span>
        </button>
      </div>

      <NewsToast />
      
      {currentView === 'trading' ? (
        <div className="main-content">
          <div className="left-panel">
            <MarketView />
          </div>
          <div className="center-panel">
            <TradingPanel />
          </div>
          <div className="right-panel">
            <PortfolioView />
            <div style={{ marginTop: '16px', height: '300px' }}>
              <FundRanking />
            </div>
            <div style={{ marginTop: '16px', height: '300px' }}>
              <MacroPanel />
            </div>
            <div style={{ marginTop: '16px', height: '300px' }}>
              <CEOPanel />
            </div>
            <div style={{ marginTop: '16px', height: '300px' }}>
              <NewsFeed />
            </div>
          </div>
        </div>
      ) : (
        <InfoCenter />
      )}
      
      <div className="status-bar">
        <span className={`status-indicator ${connectionStatus}`}>
          {connectionStatus === 'connected' ? '🟢' : connectionStatus === 'connecting' ? '🟡' : '🔴'}
        </span>
        <span>{connectionStatus.toUpperCase()}</span>
      </div>
    </div>
  )
}

function App() {
  return (
    <LanguageProvider>
      <AppContent />
    </LanguageProvider>
  )
}

export default App
