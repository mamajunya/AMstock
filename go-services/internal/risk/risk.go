package risk

import (
	"fmt"
	"sync"
)

// Position represents a player's position in a symbol
type Position struct {
	Symbol   string
	Quantity int64
	AvgPrice float64
}

// PlayerAccount represents a player's account state
type PlayerAccount struct {
	PlayerID  string
	Cash      float64
	Positions map[string]*Position
	Leverage  float64
}

// RiskLimits defines risk limits for a player
type RiskLimits struct {
	MaxLeverage      float64 // Maximum leverage allowed
	MaxPositionSize  int64   // Maximum position size per symbol
	MaxOrderValue    float64 // Maximum single order value
	MinCashReserve   float64 // Minimum cash reserve required
}

// RiskEngine manages risk checks for orders
type RiskEngine struct {
	mu       sync.RWMutex
	accounts map[string]*PlayerAccount
	limits   map[string]*RiskLimits
	defaultLimits *RiskLimits
}

// NewRiskEngine creates a new risk engine
func NewRiskEngine() *RiskEngine {
	return &RiskEngine{
		accounts: make(map[string]*PlayerAccount),
		limits:   make(map[string]*RiskLimits),
		defaultLimits: &RiskLimits{
			MaxLeverage:     3.0,
			MaxPositionSize: 10000,
			MaxOrderValue:   100000.0,
			MinCashReserve:  1000.0,
		},
	}
}

// SetPlayerAccount sets or updates a player's account
func (re *RiskEngine) SetPlayerAccount(account *PlayerAccount) {
	re.mu.Lock()
	defer re.mu.Unlock()
	re.accounts[account.PlayerID] = account
}

// SetPlayerLimits sets custom risk limits for a player
func (re *RiskEngine) SetPlayerLimits(playerID string, limits *RiskLimits) {
	re.mu.Lock()
	defer re.mu.Unlock()
	re.limits[playerID] = limits
}

// CheckOrderRisk checks if an order passes risk checks
func (re *RiskEngine) CheckOrderRisk(playerID, symbol string, side string, quantity int64, price float64) error {
	re.mu.RLock()
	defer re.mu.RUnlock()

	account, exists := re.accounts[playerID]
	if !exists {
		return fmt.Errorf("player account not found")
	}

	limits := re.defaultLimits
	if customLimits, ok := re.limits[playerID]; ok {
		limits = customLimits
	}

	orderValue := float64(quantity) * price

	// Check 1: Maximum order value
	if orderValue > limits.MaxOrderValue {
		return fmt.Errorf("order value %.2f exceeds maximum %.2f", orderValue, limits.MaxOrderValue)
	}

	// Check 2: Maximum position size
	currentPosition := int64(0)
	if pos, ok := account.Positions[symbol]; ok {
		currentPosition = pos.Quantity
	}

	var newPosition int64
	if side == "BUY" {
		newPosition = currentPosition + quantity
	} else {
		newPosition = currentPosition - quantity
	}

	if abs(newPosition) > limits.MaxPositionSize {
		return fmt.Errorf("position size %d exceeds maximum %d", abs(newPosition), limits.MaxPositionSize)
	}

	// Check 3: Leverage check
	if side == "BUY" {
		requiredCash := orderValue
		if account.Cash < requiredCash {
			// Calculate leverage
			totalPositionValue := re.calculateTotalPositionValue(account)
			totalValue := totalPositionValue + orderValue
			equity := account.Cash + totalPositionValue
			
			if equity <= 0 {
				return fmt.Errorf("insufficient equity")
			}
			
			leverage := totalValue / equity
			if leverage > limits.MaxLeverage {
				return fmt.Errorf("leverage %.2f exceeds maximum %.2f", leverage, limits.MaxLeverage)
			}
		}
	}

	// Check 4: Minimum cash reserve
	if side == "BUY" {
		remainingCash := account.Cash - orderValue
		if remainingCash < limits.MinCashReserve {
			return fmt.Errorf("remaining cash %.2f below minimum reserve %.2f", 
				remainingCash, limits.MinCashReserve)
		}
	}

	// Check 5: Selling more than owned
	if side == "SELL" {
		if currentPosition < quantity {
			return fmt.Errorf("insufficient position: have %d, trying to sell %d", 
				currentPosition, quantity)
		}
	}

	return nil
}

// calculateTotalPositionValue calculates the total value of all positions
func (re *RiskEngine) calculateTotalPositionValue(account *PlayerAccount) float64 {
	total := 0.0
	for _, pos := range account.Positions {
		total += float64(pos.Quantity) * pos.AvgPrice
	}
	return total
}

// GetPlayerAccount returns a player's account
func (re *RiskEngine) GetPlayerAccount(playerID string) (*PlayerAccount, error) {
	re.mu.RLock()
	defer re.mu.RUnlock()

	account, exists := re.accounts[playerID]
	if !exists {
		return nil, fmt.Errorf("player account not found")
	}
	return account, nil
}

// UpdatePosition updates a player's position after a trade
func (re *RiskEngine) UpdatePosition(playerID, symbol string, quantity int64, price float64) {
	re.mu.Lock()
	defer re.mu.Unlock()

	account, exists := re.accounts[playerID]
	if !exists {
		return
	}

	pos, exists := account.Positions[symbol]
	if !exists {
		pos = &Position{Symbol: symbol}
		account.Positions[symbol] = pos
	}

	// Update position
	if quantity > 0 {
		// Buy: update average price
		totalCost := float64(pos.Quantity)*pos.AvgPrice + float64(quantity)*price
		pos.Quantity += quantity
		if pos.Quantity > 0 {
			pos.AvgPrice = totalCost / float64(pos.Quantity)
		}
	} else {
		// Sell: reduce position
		pos.Quantity += quantity // quantity is negative for sells
		if pos.Quantity == 0 {
			delete(account.Positions, symbol)
		}
	}
}

// UpdateCash updates a player's cash balance
func (re *RiskEngine) UpdateCash(playerID string, amount float64) {
	re.mu.Lock()
	defer re.mu.Unlock()

	account, exists := re.accounts[playerID]
	if !exists {
		return
	}

	account.Cash += amount
}

func abs(x int64) int64 {
	if x < 0 {
		return -x
	}
	return x
}
