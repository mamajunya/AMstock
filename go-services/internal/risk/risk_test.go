package risk

import (
	"testing"
)

func TestRiskEngine_Creation(t *testing.T) {
	engine := NewRiskEngine()
	if engine == nil {
		t.Fatal("Expected engine to be created")
	}
	
	if engine.defaultLimits.MaxLeverage != 3.0 {
		t.Errorf("Expected default max leverage 3.0, got %f", engine.defaultLimits.MaxLeverage)
	}
}

func TestRiskEngine_CheckOrderRisk_InsufficientCash(t *testing.T) {
	engine := NewRiskEngine()
	
	account := &PlayerAccount{
		PlayerID:  "player1",
		Cash:      5000.0,
		Positions: make(map[string]*Position),
	}
	engine.SetPlayerAccount(account)
	
	// Try to buy $10000 worth with only $5000
	err := engine.CheckOrderRisk("player1", "AAPL", "BUY", 100, 100.0)
	if err == nil {
		t.Error("Expected error for insufficient cash")
	}
}

func TestRiskEngine_CheckOrderRisk_MaxPositionSize(t *testing.T) {
	engine := NewRiskEngine()
	
	account := &PlayerAccount{
		PlayerID:  "player1",
		Cash:      1000000.0,
		Positions: make(map[string]*Position),
	}
	engine.SetPlayerAccount(account)
	
	// Try to buy more than max position size
	err := engine.CheckOrderRisk("player1", "AAPL", "BUY", 20000, 100.0)
	if err == nil {
		t.Error("Expected error for exceeding max position size")
	}
}

func TestRiskEngine_CheckOrderRisk_InsufficientPosition(t *testing.T) {
	engine := NewRiskEngine()
	
	account := &PlayerAccount{
		PlayerID:  "player1",
		Cash:      10000.0,
		Positions: map[string]*Position{
			"AAPL": {Symbol: "AAPL", Quantity: 50, AvgPrice: 100.0},
		},
	}
	engine.SetPlayerAccount(account)
	
	// Try to sell more than owned
	err := engine.CheckOrderRisk("player1", "AAPL", "SELL", 100, 100.0)
	if err == nil {
		t.Error("Expected error for insufficient position")
	}
}

func TestRiskEngine_CheckOrderRisk_Success(t *testing.T) {
	engine := NewRiskEngine()
	
	account := &PlayerAccount{
		PlayerID:  "player1",
		Cash:      20000.0,
		Positions: make(map[string]*Position),
	}
	engine.SetPlayerAccount(account)
	
	// Valid order
	err := engine.CheckOrderRisk("player1", "AAPL", "BUY", 100, 100.0)
	if err != nil {
		t.Errorf("Expected no error, got: %v", err)
	}
}

func TestRiskEngine_UpdatePosition(t *testing.T) {
	engine := NewRiskEngine()
	
	account := &PlayerAccount{
		PlayerID:  "player1",
		Cash:      10000.0,
		Positions: make(map[string]*Position),
	}
	engine.SetPlayerAccount(account)
	
	// Buy 100 shares at $50
	engine.UpdatePosition("player1", "AAPL", 100, 50.0)
	
	updatedAccount, _ := engine.GetPlayerAccount("player1")
	pos := updatedAccount.Positions["AAPL"]
	
	if pos.Quantity != 100 {
		t.Errorf("Expected quantity 100, got %d", pos.Quantity)
	}
	if pos.AvgPrice != 50.0 {
		t.Errorf("Expected avg price 50.0, got %f", pos.AvgPrice)
	}
}

func TestRiskEngine_UpdateCash(t *testing.T) {
	engine := NewRiskEngine()
	
	account := &PlayerAccount{
		PlayerID:  "player1",
		Cash:      10000.0,
		Positions: make(map[string]*Position),
	}
	engine.SetPlayerAccount(account)
	
	engine.UpdateCash("player1", -5000.0)
	
	updatedAccount, _ := engine.GetPlayerAccount("player1")
	if updatedAccount.Cash != 5000.0 {
		t.Errorf("Expected cash 5000.0, got %f", updatedAccount.Cash)
	}
}

func TestRiskEngine_CustomLimits(t *testing.T) {
	engine := NewRiskEngine()
	
	account := &PlayerAccount{
		PlayerID:  "player1",
		Cash:      100000.0,
		Positions: make(map[string]*Position),
	}
	engine.SetPlayerAccount(account)
	
	// Set custom limits
	customLimits := &RiskLimits{
		MaxLeverage:     5.0,
		MaxPositionSize: 5000,
		MaxOrderValue:   50000.0,
		MinCashReserve:  500.0,
	}
	engine.SetPlayerLimits("player1", customLimits)
	
	// This should fail with custom limits
	err := engine.CheckOrderRisk("player1", "AAPL", "BUY", 6000, 100.0)
	if err == nil {
		t.Error("Expected error for exceeding custom max position size")
	}
}
