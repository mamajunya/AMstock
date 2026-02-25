package marketmaker

import (
	"math"
	"sync"
	"time"
)

// MarketMakerConfig defines configuration for market maker
type MarketMakerConfig struct {
	TargetSpread      float64 // Target bid-ask spread (e.g., 0.01 = 1%)
	MaxInventory      int64   // Maximum inventory position
	InventoryHalfLife time.Duration // Time for inventory penalty to halve
	QuoteSize         int64   // Size of each quote
	MinPrice          float64 // Minimum price to quote
	MaxPrice          float64 // Maximum price to quote
}

// Quote represents a bid or ask quote
type Quote struct {
	Symbol    string
	Side      string // "BUY" or "SELL"
	Price     float64
	Quantity  int64
	Timestamp time.Time
}

// MarketMakerEngine manages market making for multiple symbols
type MarketMakerEngine struct {
	mu        sync.RWMutex
	configs   map[string]*MarketMakerConfig
	inventory map[string]int64 // symbol -> current inventory
	lastPrices map[string]float64 // symbol -> last traded price
	quotes    map[string][]Quote // symbol -> active quotes
}

// NewMarketMakerEngine creates a new market maker engine
func NewMarketMakerEngine() *MarketMakerEngine {
	return &MarketMakerEngine{
		configs:    make(map[string]*MarketMakerConfig),
		inventory:  make(map[string]int64),
		lastPrices: make(map[string]float64),
		quotes:     make(map[string][]Quote),
	}
}

// SetConfig sets the market maker configuration for a symbol
func (mme *MarketMakerEngine) SetConfig(symbol string, config *MarketMakerConfig) {
	mme.mu.Lock()
	defer mme.mu.Unlock()
	mme.configs[symbol] = config
}

// UpdatePrice updates the last traded price for a symbol
func (mme *MarketMakerEngine) UpdatePrice(symbol string, price float64) {
	mme.mu.Lock()
	defer mme.mu.Unlock()
	mme.lastPrices[symbol] = price
}

// UpdateInventory updates the inventory for a symbol
func (mme *MarketMakerEngine) UpdateInventory(symbol string, quantity int64) {
	mme.mu.Lock()
	defer mme.mu.Unlock()
	mme.inventory[symbol] += quantity
}

// GetInventory returns the current inventory for a symbol
func (mme *MarketMakerEngine) GetInventory(symbol string) int64 {
	mme.mu.RLock()
	defer mme.mu.RUnlock()
	return mme.inventory[symbol]
}

// GenerateQuotes generates bid and ask quotes for a symbol
func (mme *MarketMakerEngine) GenerateQuotes(symbol string) ([]Quote, error) {
	mme.mu.Lock()
	defer mme.mu.Unlock()

	config, exists := mme.configs[symbol]
	if !exists {
		// Use default config
		config = &MarketMakerConfig{
			TargetSpread:      0.01,
			MaxInventory:      1000,
			InventoryHalfLife: 5 * time.Minute,
			QuoteSize:         100,
			MinPrice:          1.0,
			MaxPrice:          10000.0,
		}
	}

	lastPrice, exists := mme.lastPrices[symbol]
	if !exists {
		// No price data yet
		return nil, nil
	}

	inventory := mme.inventory[symbol]
	
	// Calculate inventory skew
	// Positive inventory -> widen ask, tighten bid (encourage selling)
	// Negative inventory -> widen bid, tighten ask (encourage buying)
	inventoryRatio := float64(inventory) / float64(config.MaxInventory)
	inventorySkew := inventoryRatio * config.TargetSpread

	// Calculate bid and ask prices with asymmetric spread
	halfSpread := config.TargetSpread / 2.0
	bidPrice := lastPrice * (1.0 - halfSpread - inventorySkew)
	askPrice := lastPrice * (1.0 + halfSpread + inventorySkew)

	// Clamp prices
	bidPrice = math.Max(bidPrice, config.MinPrice)
	askPrice = math.Min(askPrice, config.MaxPrice)

	// Check if we need emergency liquidation
	needsLiquidation := math.Abs(float64(inventory)) > float64(config.MaxInventory)*0.9

	quotes := make([]Quote, 0, 2)

	// Generate bid quote (we buy)
	if !needsLiquidation || inventory < 0 {
		quotes = append(quotes, Quote{
			Symbol:    symbol,
			Side:      "BUY",
			Price:     bidPrice,
			Quantity:  config.QuoteSize,
			Timestamp: time.Now(),
		})
	}

	// Generate ask quote (we sell)
	if !needsLiquidation || inventory > 0 {
		quotes = append(quotes, Quote{
			Symbol:    symbol,
			Side:      "SELL",
			Price:     askPrice,
			Quantity:  config.QuoteSize,
			Timestamp: time.Now(),
		})
	}

	// If needs liquidation, add aggressive liquidation quotes
	if needsLiquidation {
		if inventory > 0 {
			// Need to sell aggressively
			liquidationQuote := Quote{
				Symbol:    symbol,
				Side:      "SELL",
				Price:     lastPrice * 0.99, // 1% below market
				Quantity:  int64(math.Abs(float64(inventory)) * 0.5), // Liquidate half
				Timestamp: time.Now(),
			}
			quotes = append(quotes, liquidationQuote)
		} else {
			// Need to buy aggressively
			liquidationQuote := Quote{
				Symbol:    symbol,
				Side:      "BUY",
				Price:     lastPrice * 1.01, // 1% above market
				Quantity:  int64(math.Abs(float64(inventory)) * 0.5), // Cover half
				Timestamp: time.Now(),
			}
			quotes = append(quotes, liquidationQuote)
		}
	}

	mme.quotes[symbol] = quotes
	return quotes, nil
}

// GetActiveQuotes returns the active quotes for a symbol
func (mme *MarketMakerEngine) GetActiveQuotes(symbol string) []Quote {
	mme.mu.RLock()
	defer mme.mu.RUnlock()
	return mme.quotes[symbol]
}

// ClearQuotes clears all quotes for a symbol
func (mme *MarketMakerEngine) ClearQuotes(symbol string) {
	mme.mu.Lock()
	defer mme.mu.Unlock()
	delete(mme.quotes, symbol)
}

// GetInventoryRisk calculates the inventory risk for a symbol
func (mme *MarketMakerEngine) GetInventoryRisk(symbol string) float64 {
	mme.mu.RLock()
	defer mme.mu.RUnlock()

	config, exists := mme.configs[symbol]
	if !exists {
		return 0.0
	}

	inventory := mme.inventory[symbol]
	return math.Abs(float64(inventory)) / float64(config.MaxInventory)
}
