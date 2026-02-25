package room

import (
	"fmt"
	"sync"
	"time"

	"github.com/amstock/go-services/internal/latency"
	"github.com/amstock/go-services/internal/marketmaker"
	"github.com/amstock/go-services/internal/risk"
	"github.com/amstock/go-services/internal/scheduler"
)

// Player represents a connected player
type Player struct {
	ID         string
	Connection interface{} // WebSocket connection
	Account    *risk.PlayerAccount
}

// MarketData represents market data to broadcast
type MarketData struct {
	Symbol    string
	Price     float64
	Volume    int64
	Timestamp time.Time
}

// RoomServer manages a game room instance
type RoomServer struct {
	mu sync.RWMutex

	roomID    string
	players   map[string]*Player
	running   bool
	stopCh    chan struct{}

	// Engines
	scheduler         *scheduler.TimeScheduler
	riskEngine        *risk.RiskEngine
	marketMakerEngine *marketmaker.MarketMakerEngine
	latencyEngine     *latency.LatencyEngine
	messageQueue      *latency.MessageQueue

	// External service clients (would be gRPC/HTTP clients in production)
	exchangeClient interface{} // gRPC client to Rust exchange
	aiClient       interface{} // HTTP client to Python AI service

	// Market state
	marketData map[string]*MarketData
}

// NewRoomServer creates a new room server
func NewRoomServer(roomID string) *RoomServer {
	rs := &RoomServer{
		roomID:            roomID,
		players:           make(map[string]*Player),
		stopCh:            make(chan struct{}),
		scheduler:         scheduler.NewTimeScheduler(),
		riskEngine:        risk.NewRiskEngine(),
		marketMakerEngine: marketmaker.NewMarketMakerEngine(),
		latencyEngine:     latency.NewLatencyEngine(),
		marketData:        make(map[string]*MarketData),
	}

	// Create message queue with delivery function
	rs.messageQueue = latency.NewMessageQueue(rs.deliverMessage)

	return rs
}

// Initialize initializes the room and starts all engines
func (rs *RoomServer) Initialize() error {
	rs.mu.Lock()
	defer rs.mu.Unlock()

	// Register tick handlers
	rs.scheduler.RegisterHandler(scheduler.TickTypeMatching, 500*time.Millisecond, rs.onMatchingTick)
	rs.scheduler.RegisterHandler(scheduler.TickTypeMarketMaker, 1*time.Second, rs.onMarketMakerTick)
	rs.scheduler.RegisterHandler(scheduler.TickTypeAI, 5*time.Second, rs.onAITick)
	rs.scheduler.RegisterHandler(scheduler.TickTypeMacro, 120*time.Second, rs.onMacroTick)
	rs.scheduler.RegisterHandler(scheduler.TickTypeEconomy, 360*time.Second, rs.onEconomyTick)

	// TODO: Load initial company and market data
	// TODO: Attempt to recover from event log

	return nil
}

// Start starts the room server
func (rs *RoomServer) Start() error {
	rs.mu.Lock()
	if rs.running {
		rs.mu.Unlock()
		return fmt.Errorf("room already running")
	}
	rs.running = true
	rs.mu.Unlock()

	// Start time scheduler
	rs.scheduler.Start()

	return nil
}

// Stop stops the room server
func (rs *RoomServer) Stop() {
	rs.mu.Lock()
	defer rs.mu.Unlock()

	if !rs.running {
		return
	}

	rs.running = false
	rs.scheduler.Stop()
	rs.messageQueue.Stop()
	close(rs.stopCh)
}

// AddPlayer adds a player to the room
func (rs *RoomServer) AddPlayer(player *Player) error {
	rs.mu.Lock()
	defer rs.mu.Unlock()

	if _, exists := rs.players[player.ID]; exists {
		return fmt.Errorf("player already in room")
	}

	rs.players[player.ID] = player

	// Initialize player account in risk engine
	rs.riskEngine.SetPlayerAccount(player.Account)

	// Set default latency
	rs.latencyEngine.SetPlayerLatency(player.ID, 50*time.Millisecond, 20*time.Millisecond)

	return nil
}

// RemovePlayer removes a player from the room
func (rs *RoomServer) RemovePlayer(playerID string) {
	rs.mu.Lock()
	defer rs.mu.Unlock()

	delete(rs.players, playerID)
	rs.latencyEngine.RemovePlayer(playerID)
}

// SubmitOrder submits an order from a player
func (rs *RoomServer) SubmitOrder(playerID, symbol, side string, quantity int64, price float64) error {
	// Check risk
	err := rs.riskEngine.CheckOrderRisk(playerID, symbol, side, quantity, price)
	if err != nil {
		return fmt.Errorf("risk check failed: %w", err)
	}

	// TODO: Submit order to exchange engine via gRPC
	// For now, just log
	fmt.Printf("Order submitted: player=%s symbol=%s side=%s qty=%d price=%.2f\n",
		playerID, symbol, side, quantity, price)

	return nil
}

// Broadcast broadcasts a message to all players with latency
func (rs *RoomServer) Broadcast(message interface{}) {
	rs.mu.RLock()
	players := make([]*Player, 0, len(rs.players))
	for _, player := range rs.players {
		players = append(players, player)
	}
	rs.mu.RUnlock()

	// Send to each player with their latency
	for _, player := range players {
		delay := rs.latencyEngine.GetPlayerLatency(player.ID)
		rs.messageQueue.Enqueue(player.ID, message, delay)
	}
}

// deliverMessage delivers a message to a specific player
func (rs *RoomServer) deliverMessage(playerID string, message interface{}) {
	rs.mu.RLock()
	player, exists := rs.players[playerID]
	rs.mu.RUnlock()

	if !exists {
		return
	}

	// TODO: Send message via WebSocket connection
	fmt.Printf("Delivering message to player %s: %v\n", player.ID, message)
}

// Tick handlers

func (rs *RoomServer) onMatchingTick(gameTime time.Time) {
	// TODO: Trigger matching in exchange engine
	fmt.Printf("[%s] Matching tick at game time %s\n", rs.roomID, gameTime.Format(time.RFC3339))
}

func (rs *RoomServer) onMarketMakerTick(gameTime time.Time) {
	// Generate quotes for all symbols
	symbols := []string{"AAPL", "GOOGL", "MSFT"} // TODO: Get from market data
	
	for _, symbol := range symbols {
		quotes, err := rs.marketMakerEngine.GenerateQuotes(symbol)
		if err != nil {
			continue
		}

		// TODO: Submit quotes to exchange engine
		for _, quote := range quotes {
			fmt.Printf("[%s] MM Quote: %s %s %.2f x %d\n",
				rs.roomID, quote.Symbol, quote.Side, quote.Price, quote.Quantity)
		}
	}
}

func (rs *RoomServer) onAITick(gameTime time.Time) {
	// TODO: Call AI orchestrator to get AI decisions
	fmt.Printf("[%s] AI tick at game time %s\n", rs.roomID, gameTime.Format(time.RFC3339))
}

func (rs *RoomServer) onMacroTick(gameTime time.Time) {
	// TODO: Call macro engine for policy updates
	fmt.Printf("[%s] Macro tick at game time %s\n", rs.roomID, gameTime.Format(time.RFC3339))
}

func (rs *RoomServer) onEconomyTick(gameTime time.Time) {
	// TODO: Call economy engine for company updates
	fmt.Printf("[%s] Economy tick at game time %s\n", rs.roomID, gameTime.Format(time.RFC3339))
}

// GetRoomID returns the room ID
func (rs *RoomServer) GetRoomID() string {
	return rs.roomID
}

// GetPlayerCount returns the number of players in the room
func (rs *RoomServer) GetPlayerCount() int {
	rs.mu.RLock()
	defer rs.mu.RUnlock()
	return len(rs.players)
}

// UpdateMarketData updates market data for a symbol
func (rs *RoomServer) UpdateMarketData(symbol string, price float64, volume int64) {
	rs.mu.Lock()
	rs.marketData[symbol] = &MarketData{
		Symbol:    symbol,
		Price:     price,
		Volume:    volume,
		Timestamp: time.Now(),
	}
	rs.mu.Unlock()

	// Update market maker engine
	rs.marketMakerEngine.UpdatePrice(symbol, price)

	// Broadcast to players
	rs.Broadcast(rs.marketData[symbol])
}
