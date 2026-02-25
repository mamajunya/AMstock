package room

import (
	"testing"
	"time"

	"github.com/amstock/go-services/internal/risk"
)

func TestRoomServer_Creation(t *testing.T) {
	room := NewRoomServer("room1")
	if room == nil {
		t.Fatal("Expected room to be created")
	}
	
	if room.roomID != "room1" {
		t.Errorf("Expected room ID 'room1', got '%s'", room.roomID)
	}
}

func TestRoomServer_Initialize(t *testing.T) {
	room := NewRoomServer("room1")
	
	err := room.Initialize()
	if err != nil {
		t.Errorf("Expected no error, got %v", err)
	}
}

func TestRoomServer_StartStop(t *testing.T) {
	room := NewRoomServer("room1")
	room.Initialize()
	
	err := room.Start()
	if err != nil {
		t.Errorf("Expected no error, got %v", err)
	}
	
	if !room.running {
		t.Error("Expected room to be running")
	}
	
	time.Sleep(100 * time.Millisecond)
	
	room.Stop()
	if room.running {
		t.Error("Expected room to be stopped")
	}
}

func TestRoomServer_AddPlayer(t *testing.T) {
	room := NewRoomServer("room1")
	
	player := &Player{
		ID: "player1",
		Account: &risk.PlayerAccount{
			PlayerID:  "player1",
			Cash:      10000.0,
			Positions: make(map[string]*risk.Position),
		},
	}
	
	err := room.AddPlayer(player)
	if err != nil {
		t.Errorf("Expected no error, got %v", err)
	}
	
	if room.GetPlayerCount() != 1 {
		t.Errorf("Expected 1 player, got %d", room.GetPlayerCount())
	}
}

func TestRoomServer_AddPlayer_Duplicate(t *testing.T) {
	room := NewRoomServer("room1")
	
	player := &Player{
		ID: "player1",
		Account: &risk.PlayerAccount{
			PlayerID:  "player1",
			Cash:      10000.0,
			Positions: make(map[string]*risk.Position),
		},
	}
	
	room.AddPlayer(player)
	err := room.AddPlayer(player)
	
	if err == nil {
		t.Error("Expected error for duplicate player")
	}
}

func TestRoomServer_RemovePlayer(t *testing.T) {
	room := NewRoomServer("room1")
	
	player := &Player{
		ID: "player1",
		Account: &risk.PlayerAccount{
			PlayerID:  "player1",
			Cash:      10000.0,
			Positions: make(map[string]*risk.Position),
		},
	}
	
	room.AddPlayer(player)
	room.RemovePlayer("player1")
	
	if room.GetPlayerCount() != 0 {
		t.Errorf("Expected 0 players, got %d", room.GetPlayerCount())
	}
}

func TestRoomServer_SubmitOrder(t *testing.T) {
	room := NewRoomServer("room1")
	
	player := &Player{
		ID: "player1",
		Account: &risk.PlayerAccount{
			PlayerID:  "player1",
			Cash:      10000.0,
			Positions: make(map[string]*risk.Position),
		},
	}
	
	room.AddPlayer(player)
	
	// Submit valid order
	err := room.SubmitOrder("player1", "AAPL", "BUY", 10, 100.0)
	if err != nil {
		t.Errorf("Expected no error, got %v", err)
	}
}

func TestRoomServer_SubmitOrder_RiskCheck(t *testing.T) {
	room := NewRoomServer("room1")
	
	player := &Player{
		ID: "player1",
		Account: &risk.PlayerAccount{
			PlayerID:  "player1",
			Cash:      1000.0, // Not enough cash
			Positions: make(map[string]*risk.Position),
		},
	}
	
	room.AddPlayer(player)
	
	// Submit order that should fail risk check
	err := room.SubmitOrder("player1", "AAPL", "BUY", 100, 100.0)
	if err == nil {
		t.Error("Expected error for insufficient cash")
	}
}

func TestRoomServer_UpdateMarketData(t *testing.T) {
	room := NewRoomServer("room1")
	
	room.UpdateMarketData("AAPL", 150.0, 1000)
	
	if room.marketData["AAPL"].Price != 150.0 {
		t.Errorf("Expected price 150.0, got %f", room.marketData["AAPL"].Price)
	}
}

func TestRoomServer_Broadcast(t *testing.T) {
	room := NewRoomServer("room1")
	room.Initialize()
	
	player := &Player{
		ID: "player1",
		Account: &risk.PlayerAccount{
			PlayerID:  "player1",
			Cash:      10000.0,
			Positions: make(map[string]*risk.Position),
		},
	}
	
	room.AddPlayer(player)
	
	// Broadcast should not panic
	room.Broadcast("test message")
	
	time.Sleep(100 * time.Millisecond)
}
