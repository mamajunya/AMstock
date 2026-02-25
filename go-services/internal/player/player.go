package player

import (
	"encoding/json"
	"fmt"
	"os"
	"sync"
	"time"
)

// PlayerAccount 玩家账户
type PlayerAccount struct {
	PlayerID  string             `json:"player_id"`
	Cash      float64            `json:"cash"`
	Positions map[string]int     `json:"positions"` // symbol -> quantity
	AvgPrices map[string]float64 `json:"avg_prices"` // symbol -> average price
	Orders    []string           `json:"orders"`    // order IDs
	CreatedAt time.Time          `json:"created_at"`
	UpdatedAt time.Time          `json:"updated_at"`
	Stats     *PlayerStats       `json:"stats"`
}

// PlayerStats 玩家统计
type PlayerStats struct {
	TotalTrades       int     `json:"total_trades"`
	TotalVolume       float64 `json:"total_volume"`
	TotalProfit       float64 `json:"total_profit"`
	WinRate           float64 `json:"win_rate"`
	MaxDrawdown       float64 `json:"max_drawdown"`
	HighestEquity     float64 `json:"highest_equity"`
	LowestEquity      float64 `json:"lowest_equity"`
}

// PlayerService 玩家数据服务
type PlayerService struct {
	accounts map[string]*PlayerAccount // player_id -> account
	mu       sync.RWMutex
	dataFile string
}

// NewPlayerService 创建玩家服务
func NewPlayerService(dataFile string) *PlayerService {
	return &PlayerService{
		accounts: make(map[string]*PlayerAccount),
		dataFile: dataFile,
	}
}

// CreateAccount 创建玩家账户
func (ps *PlayerService) CreateAccount(playerID string, initialCash float64) (*PlayerAccount, error) {
	ps.mu.Lock()
	defer ps.mu.Unlock()

	if _, exists := ps.accounts[playerID]; exists {
		return nil, fmt.Errorf("account already exists")
	}

	account := &PlayerAccount{
		PlayerID:  playerID,
		Cash:      initialCash,
		Positions: make(map[string]int),
		AvgPrices: make(map[string]float64),
		Orders:    []string{},
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
		Stats: &PlayerStats{
			HighestEquity: initialCash,
			LowestEquity:  initialCash,
		},
	}

	ps.accounts[playerID] = account
	return account, nil
}

// GetAccount 获取玩家账户
func (ps *PlayerService) GetAccount(playerID string) (*PlayerAccount, error) {
	ps.mu.RLock()
	defer ps.mu.RUnlock()

	account, exists := ps.accounts[playerID]
	if !exists {
		return nil, fmt.Errorf("account not found")
	}

	return account, nil
}

// GetAccountInterface 获取玩家账户（接口版本）
func (ps *PlayerService) GetAccountInterface(playerID string) (interface{}, error) {
	return ps.GetAccount(playerID)
}

// UpdateCash 更新现金
func (ps *PlayerService) UpdateCash(playerID string, amount float64) error {
	ps.mu.Lock()
	defer ps.mu.Unlock()

	account, exists := ps.accounts[playerID]
	if !exists {
		return fmt.Errorf("account not found")
	}

	account.Cash += amount
	account.UpdatedAt = time.Now()
	return nil
}

// UpdatePosition 更新持仓
func (ps *PlayerService) UpdatePosition(playerID, symbol string, quantity int) error {
	ps.mu.Lock()
	defer ps.mu.Unlock()

	account, exists := ps.accounts[playerID]
	if !exists {
		return fmt.Errorf("account not found")
	}

	if quantity == 0 {
		delete(account.Positions, symbol)
	} else {
		account.Positions[symbol] = quantity
	}

	account.UpdatedAt = time.Now()
	return nil
}

// AddOrder 添加订单
func (ps *PlayerService) AddOrder(playerID, orderID string) error {
	ps.mu.Lock()
	defer ps.mu.Unlock()

	account, exists := ps.accounts[playerID]
	if !exists {
		return fmt.Errorf("account not found")
	}

	account.Orders = append(account.Orders, orderID)
	account.UpdatedAt = time.Now()
	return nil
}

// RemoveOrder 移除订单
func (ps *PlayerService) RemoveOrder(playerID, orderID string) error {
	ps.mu.Lock()
	defer ps.mu.Unlock()

	account, exists := ps.accounts[playerID]
	if !exists {
		return fmt.Errorf("account not found")
	}

	for i, id := range account.Orders {
		if id == orderID {
			account.Orders = append(account.Orders[:i], account.Orders[i+1:]...)
			break
		}
	}

	account.UpdatedAt = time.Now()
	return nil
}

// UpdateStats 更新统计数据
func (ps *PlayerService) UpdateStats(playerID string, trade *TradeStats) error {
	ps.mu.Lock()
	defer ps.mu.Unlock()

	account, exists := ps.accounts[playerID]
	if !exists {
		return fmt.Errorf("account not found")
	}

	stats := account.Stats
	stats.TotalTrades++
	stats.TotalVolume += trade.Volume
	stats.TotalProfit += trade.Profit

	if trade.Profit > 0 {
		stats.WinRate = float64(stats.TotalTrades) / float64(stats.TotalTrades)
	}

	// 计算当前权益
	equity := account.Cash
	stats.HighestEquity = max(stats.HighestEquity, equity)
	stats.LowestEquity = min(stats.LowestEquity, equity)
	stats.MaxDrawdown = max(stats.MaxDrawdown, stats.HighestEquity-equity)

	account.UpdatedAt = time.Now()
	return nil
}

// TradeStats 交易统计
type TradeStats struct {
	Volume float64
	Profit float64
}

// SaveToFile 保存到文件
func (ps *PlayerService) SaveToFile() error {
	ps.mu.RLock()
	defer ps.mu.RUnlock()

	file, err := os.Create(ps.dataFile)
	if err != nil {
		return err
	}
	defer file.Close()

	encoder := json.NewEncoder(file)
	encoder.SetIndent("", "  ")
	return encoder.Encode(ps.accounts)
}

// LoadFromFile 从文件加载
func (ps *PlayerService) LoadFromFile() error {
	file, err := os.Open(ps.dataFile)
	if err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return err
	}
	defer file.Close()

	ps.mu.Lock()
	defer ps.mu.Unlock()

	if err := json.NewDecoder(file).Decode(&ps.accounts); err != nil {
		return err
	}
	
	// 为旧数据初始化 AvgPrices 字段
	for _, account := range ps.accounts {
		if account.AvgPrices == nil {
			account.AvgPrices = make(map[string]float64)
		}
	}
	
	return nil
}

// AutoSave 自动保存
func (ps *PlayerService) AutoSave(interval time.Duration) {
	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	for range ticker.C {
		if err := ps.SaveToFile(); err != nil {
			fmt.Printf("Failed to auto-save player data: %v\n", err)
		}
	}
}

func max(a, b float64) float64 {
	if a > b {
		return a
	}
	return b
}

func min(a, b float64) float64 {
	if a < b {
		return a
	}
	return b
}

// ExecuteTrade 执行交易
func (ps *PlayerService) ExecuteTrade(playerID, symbol string, side string, quantity int, price float64) error {
	ps.mu.Lock()
	defer ps.mu.Unlock()

	account, exists := ps.accounts[playerID]
	if !exists {
		return fmt.Errorf("account not found")
	}

	totalCost := float64(quantity) * price

	if side == "buy" {
		// 买入：检查现金是否足够
		if account.Cash < totalCost {
			return fmt.Errorf("insufficient cash: have %.2f, need %.2f", account.Cash, totalCost)
		}

		// 扣除现金
		account.Cash -= totalCost

		// 更新平均成本
		currentPosition := account.Positions[symbol]
		currentAvgPrice := account.AvgPrices[symbol]
		
		newPosition := currentPosition + quantity
		newAvgPrice := ((currentAvgPrice * float64(currentPosition)) + totalCost) / float64(newPosition)
		
		account.Positions[symbol] = newPosition
		account.AvgPrices[symbol] = newAvgPrice

	} else if side == "sell" {
		// 卖出：检查持仓是否足够
		currentPosition := account.Positions[symbol]
		if currentPosition < quantity {
			return fmt.Errorf("insufficient position: have %d, need %d", currentPosition, quantity)
		}

		// 增加现金
		account.Cash += totalCost

		// 减少持仓
		newPosition := currentPosition - quantity
		if newPosition == 0 {
			delete(account.Positions, symbol)
			delete(account.AvgPrices, symbol)
		} else {
			account.Positions[symbol] = newPosition
			// 平均成本保持不变
		}
	} else {
		return fmt.Errorf("invalid side: %s", side)
	}

	account.UpdatedAt = time.Now()

	// 更新统计
	account.Stats.TotalTrades++
	account.Stats.TotalVolume += totalCost

	return nil
}

// GetPortfolioValue 计算投资组合价值
func (ps *PlayerService) GetPortfolioValue(playerID string, prices map[string]float64) (float64, error) {
	ps.mu.RLock()
	defer ps.mu.RUnlock()

	account, exists := ps.accounts[playerID]
	if !exists {
		return 0, fmt.Errorf("account not found")
	}

	portfolioValue := 0.0
	for symbol, quantity := range account.Positions {
		if price, ok := prices[symbol]; ok {
			portfolioValue += float64(quantity) * price
		}
	}

	return portfolioValue, nil
}
