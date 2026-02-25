import { useGameStore } from '../store/gameStore'
import { useLanguage } from '../i18n/LanguageContext'
import './Header.css'

interface HeaderProps {
  playerEmail: string
  onLogout: () => void
}

export function Header({ playerEmail, onLogout }: HeaderProps) {
  const { account, connectionStatus, currentGameTime, companies } = useGameStore()
  const { language, setLanguage, t } = useLanguage()

  // 实时计算持仓价值和总资产
  const calculatePortfolioValue = () => {
    if (!account || !account.positions) return 0
    
    let totalValue = 0
    for (const [symbol, quantity] of Object.entries(account.positions)) {
      if (quantity > 0) {
        // 从companies中获取当前价格
        const company = companies.find(c => c.symbol === symbol)
        if (company) {
          totalValue += company.price * quantity
        }
      }
    }
    return totalValue
  }

  const portfolioValue = calculatePortfolioValue()
  const totalValue = (account?.cash || 0) + portfolioValue
  
  // 计算盈亏
  const calculateProfitLoss = () => {
    if (!account || !account.positions || !account.avg_prices) return { amount: 0, percent: 0 }
    
    let totalCost = 0
    let currentValue = 0
    
    for (const [symbol, quantity] of Object.entries(account.positions)) {
      if (quantity > 0) {
        const avgPrice = account.avg_prices[symbol] || 0
        const company = companies.find(c => c.symbol === symbol)
        const currentPrice = company?.price || 0
        
        totalCost += avgPrice * quantity
        currentValue += currentPrice * quantity
      }
    }
    
    const profitAmount = currentValue - totalCost
    const profitPercent = totalCost > 0 ? (profitAmount / totalCost) * 100 : 0
    
    return { amount: profitAmount, percent: profitPercent }
  }
  
  const profitLoss = calculateProfitLoss()

  // 格式化游戏时间
  const formatGameTime = (timestamp: number | null) => {
    if (!timestamp) return language === 'zh' ? '等待数据...' : 'Waiting...'
    
    const date = new Date(timestamp * 1000)
    return date.toLocaleString('zh-CN', {
      year: 'numeric',
      month: '2-digit',
      day: '2-digit',
      hour: '2-digit',
      minute: '2-digit',
      second: '2-digit',
      hour12: false
    })
  }

  const toggleLanguage = () => {
    setLanguage(language === 'zh' ? 'en' : 'zh')
  }

  return (
    <header className="header">
      <div className="header-left">
        <h1 className="logo">AMstock</h1>
        <span className="tagline">
          {language === 'zh' ? 'AI驱动的金融模拟器' : 'AI-Driven Financial Simulator'}
        </span>
      </div>
      
      <div className="header-center">
        <div className="game-time">
          <span className="label">{language === 'zh' ? '游戏时间' : 'Game Time'}:</span>
          <span className="value">{formatGameTime(currentGameTime)}</span>
          <span className="time-scale">(360x)</span>
        </div>
      </div>
      
      <div className="header-right">
        {account && (
          <div className="player-info">
            <div className="info-item">
              <span className="label">{t('header.cash')}:</span>
              <span className="value">${account.cash?.toLocaleString(undefined, { minimumFractionDigits: 2, maximumFractionDigits: 2 }) || '0.00'}</span>
            </div>
            <div className="info-item">
              <span className="label">{t('header.portfolio')}:</span>
              <span className="value">${portfolioValue.toLocaleString(undefined, { minimumFractionDigits: 2, maximumFractionDigits: 2 })}</span>
            </div>
            <div className="info-item">
              <span className="label">{t('header.total')}:</span>
              <span className="value total">${totalValue.toLocaleString(undefined, { minimumFractionDigits: 2, maximumFractionDigits: 2 })}</span>
            </div>
            <div className="info-item">
              <span className="label">{language === 'zh' ? '盈亏' : 'P/L'}:</span>
              <span className={`value ${profitLoss.amount >= 0 ? 'profit' : 'loss'}`}>
                {profitLoss.amount >= 0 ? '+' : ''}${profitLoss.amount.toLocaleString(undefined, { minimumFractionDigits: 2, maximumFractionDigits: 2 })}
                ({profitLoss.amount >= 0 ? '+' : ''}{profitLoss.percent.toFixed(2)}%)
              </span>
            </div>
          </div>
        )}
        
        <div className="user-section">
          <button className="language-toggle" onClick={toggleLanguage} title={language === 'zh' ? '切换语言' : 'Switch Language'}>
            {language === 'zh' ? '🇨🇳 中文' : '🇺🇸 EN'}
          </button>
          <span className="player-email">{playerEmail}</span>
          <button className="logout-button" onClick={onLogout}>
            {language === 'zh' ? '登出' : 'Logout'}
          </button>
        </div>
        
        <div className={`connection-status ${connectionStatus}`}>
          {connectionStatus === 'connected' ? '🟢' : connectionStatus === 'connecting' ? '🟡' : '🔴'}
        </div>
      </div>
    </header>
  )
}
