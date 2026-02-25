import { useGameStore } from '../store/gameStore'
import './MarketView.css'

export function MarketView() {
  const { companies, selectedSymbol, selectSymbol, companyOrder } = useGameStore()
  
  // 确保companies是数组
  const companiesList = companies || []
  
  // 按照初始顺序排序（如果有保存的顺序）
  const sortedCompanies = companyOrder.length > 0
    ? [...companiesList].sort((a, b) => {
        const indexA = companyOrder.indexOf(a.symbol)
        const indexB = companyOrder.indexOf(b.symbol)
        return indexA - indexB
      })
    : companiesList

  return (
    <div className="market-view">
      <div className="panel-header">
        <h2>Market</h2>
        <div className="market-stats">
          <span className="stat">
            <span className="stat-label">Companies:</span>
            <span className="stat-value">{sortedCompanies.length}</span>
          </span>
        </div>
      </div>
      
      <div className="company-list">
        {sortedCompanies.length === 0 ? (
          <div className="empty-state">
            <p>No market data available</p>
            <p className="hint">Waiting for connection...</p>
          </div>
        ) : (
          sortedCompanies.map((company) => (
            <div
              key={company.symbol}
              className={`company-item ${selectedSymbol === company.symbol ? 'selected' : ''} ${company.isBankrupt ? 'bankrupt' : ''}`}
              onClick={() => selectSymbol(company.symbol)}
            >
              <div className="company-header">
                <span className="symbol">
                  {company.symbol}
                  {company.parentCompany && !company.isBankrupt && <span className="subsidiary-badge" title={`子公司 (${company.parentCompany})`}>📎</span>}
                  {company.isBankrupt && <span className="bankrupt-badge">💀</span>}
                </span>
                <span className={`price ${company.change >= 0 ? 'positive' : 'negative'}`}>
                  ${company.price.toFixed(2)}
                </span>
              </div>
              <div className="company-details">
                <span className="name">{company.name}</span>
                <span className={`change ${company.change >= 0 ? 'positive' : 'negative'}`}>
                  {company.change >= 0 ? '+' : ''}{company.changePercent.toFixed(2)}%
                </span>
              </div>
              <div className="company-footer">
                <span className="sector">{company.sector}</span>
                <span className="volume">Vol: {(company.volume / 1000).toFixed(1)}K</span>
              </div>
            </div>
          ))
        )}
      </div>
    </div>
  )
}
