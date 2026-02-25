package marketmaker

import (
	"testing"
	"time"
)

func TestMarketMakerEngine_Creation(t *testing.T) {
	engine := NewMarketMakerEngine()
	if engine == nil {
		t.Fatal("Expected engine to be created")
	}
}

func TestMarketMakerEngine_SetConfig(t *testing.T) {
	engine := NewMarketMakerEngine()
	
	config := &MarketMakerConfig{
		TargetSpread:      0.02,
		MaxInventory:      500,
		InventoryHalfLife: 10 * time.Minute,
		QuoteSize:         50,
		MinPrice:          10.0,
		MaxPrice:          1000.0,
	}
	
	engine.SetConfig("AAPL", config)
	
	if engine.configs["AAPL"].TargetSpread != 0.02 {
		t.Errorf("Expected target spread 0.02, got %f", engine.configs["AAPL"].TargetSpread)
	}
}

func TestMarketMakerEngine_UpdatePrice(t *testing.T) {
	engine := NewMarketMakerEngine()
	
	engine.UpdatePrice("AAPL", 150.0)
	
	if engine.lastPrices["AAPL"] != 150.0 {
		t.Errorf("Expected price 150.0, got %f", engine.lastPrices["AAPL"])
	}
}

func TestMarketMakerEngine_UpdateInventory(t *testing.T) {
	engine := NewMarketMakerEngine()
	
	engine.UpdateInventory("AAPL", 100)
	engine.UpdateInventory("AAPL", 50)
	
	inventory := engine.GetInventory("AAPL")
	if inventory != 150 {
		t.Errorf("Expected inventory 150, got %d", inventory)
	}
}

func TestMarketMakerEngine_GenerateQuotes_NoPrice(t *testing.T) {
	engine := NewMarketMakerEngine()
	
	quotes, err := engine.GenerateQuotes("AAPL")
	if err != nil {
		t.Errorf("Expected no error, got %v", err)
	}
	if quotes != nil {
		t.Error("Expected nil quotes when no price data")
	}
}

func TestMarketMakerEngine_GenerateQuotes_Basic(t *testing.T) {
	engine := NewMarketMakerEngine()
	
	config := &MarketMakerConfig{
		TargetSpread:      0.01,
		MaxInventory:      1000,
		InventoryHalfLife: 5 * time.Minute,
		QuoteSize:         100,
		MinPrice:          1.0,
		MaxPrice:          10000.0,
	}
	engine.SetConfig("AAPL", config)
	engine.UpdatePrice("AAPL", 100.0)
	
	quotes, err := engine.GenerateQuotes("AAPL")
	if err != nil {
		t.Errorf("Expected no error, got %v", err)
	}
	
	if len(quotes) != 2 {
		t.Errorf("Expected 2 quotes, got %d", len(quotes))
	}
	
	// Check bid quote
	bidQuote := quotes[0]
	if bidQuote.Side != "BUY" {
		t.Errorf("Expected BUY side, got %s", bidQuote.Side)
	}
	if bidQuote.Price >= 100.0 {
		t.Errorf("Expected bid price < 100.0, got %f", bidQuote.Price)
	}
	
	// Check ask quote
	askQuote := quotes[1]
	if askQuote.Side != "SELL" {
		t.Errorf("Expected SELL side, got %s", askQuote.Side)
	}
	if askQuote.Price <= 100.0 {
		t.Errorf("Expected ask price > 100.0, got %f", askQuote.Price)
	}
}

func TestMarketMakerEngine_GenerateQuotes_WithInventory(t *testing.T) {
	engine := NewMarketMakerEngine()
	
	config := &MarketMakerConfig{
		TargetSpread:      0.01,
		MaxInventory:      1000,
		InventoryHalfLife: 5 * time.Minute,
		QuoteSize:         100,
		MinPrice:          1.0,
		MaxPrice:          10000.0,
	}
	engine.SetConfig("AAPL", config)
	engine.UpdatePrice("AAPL", 100.0)
	engine.UpdateInventory("AAPL", 500) // Positive inventory
	
	quotes, err := engine.GenerateQuotes("AAPL")
	if err != nil {
		t.Errorf("Expected no error, got %v", err)
	}
	
	if len(quotes) < 2 {
		t.Errorf("Expected at least 2 quotes, got %d", len(quotes))
	}
	
	// With positive inventory, ask should be wider than bid
	bidQuote := quotes[0]
	askQuote := quotes[1]
	
	bidSpread := 100.0 - bidQuote.Price
	askSpread := askQuote.Price - 100.0
	
	if askSpread <= bidSpread {
		t.Error("Expected ask spread > bid spread with positive inventory")
	}
}

func TestMarketMakerEngine_GenerateQuotes_EmergencyLiquidation(t *testing.T) {
	engine := NewMarketMakerEngine()
	
	config := &MarketMakerConfig{
		TargetSpread:      0.01,
		MaxInventory:      1000,
		InventoryHalfLife: 5 * time.Minute,
		QuoteSize:         100,
		MinPrice:          1.0,
		MaxPrice:          10000.0,
	}
	engine.SetConfig("AAPL", config)
	engine.UpdatePrice("AAPL", 100.0)
	engine.UpdateInventory("AAPL", 950) // 95% of max inventory
	
	quotes, err := engine.GenerateQuotes("AAPL")
	if err != nil {
		t.Errorf("Expected no error, got %v", err)
	}
	
	// Should have liquidation quote
	if len(quotes) < 2 {
		t.Errorf("Expected at least 2 quotes for liquidation, got %d", len(quotes))
	}
}

func TestMarketMakerEngine_GetInventoryRisk(t *testing.T) {
	engine := NewMarketMakerEngine()
	
	config := &MarketMakerConfig{
		MaxInventory: 1000,
	}
	engine.SetConfig("AAPL", config)
	engine.UpdateInventory("AAPL", 500)
	
	risk := engine.GetInventoryRisk("AAPL")
	if risk != 0.5 {
		t.Errorf("Expected risk 0.5, got %f", risk)
	}
}

func TestMarketMakerEngine_ClearQuotes(t *testing.T) {
	engine := NewMarketMakerEngine()
	
	engine.UpdatePrice("AAPL", 100.0)
	engine.GenerateQuotes("AAPL")
	
	engine.ClearQuotes("AAPL")
	
	quotes := engine.GetActiveQuotes("AAPL")
	if quotes != nil {
		t.Error("Expected quotes to be cleared")
	}
}
