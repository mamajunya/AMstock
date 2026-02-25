package scheduler

import (
	"sync"
	"time"
)

// TickType represents different types of scheduled ticks
type TickType string

const (
	TickTypeMatching    TickType = "matching"     // 0.5s - Order matching
	TickTypeMarketMaker TickType = "market_maker" // 1s - Market maker updates
	TickTypeAI          TickType = "ai"           // 5s - AI decisions
	TickTypeMacro       TickType = "macro"        // 120s - Macro updates
	TickTypeEconomy     TickType = "economy"      // 360s - Economy cycle
)

// TickHandler is a function that handles a tick event
type TickHandler func(gameTime time.Time)

// TimeScheduler manages game time and triggers scheduled events
type TimeScheduler struct {
	mu sync.RWMutex

	gameStartTime    time.Time
	currentGameTime  time.Time
	lastRealTime     time.Time
	running          bool
	stopCh           chan struct{}

	// Separate time scales for different systems
	tradeTimeScale    float64 // 360 - 10 seconds = 1 hour
	macroTimeScale    float64 // 30 - 2 minutes = 1 hour
	economicTimeScale float64 // 10 - 6 minutes = 1 hour

	// Tick handlers
	handlers map[TickType][]TickHandler
	intervals map[TickType]time.Duration
	lastTicks map[TickType]time.Time
}

// NewTimeScheduler creates a new time scheduler
func NewTimeScheduler() *TimeScheduler {
	now := time.Now()
	return &TimeScheduler{
		gameStartTime:     now,
		currentGameTime:   now,
		lastRealTime:      now,
		tradeTimeScale:    360.0,
		macroTimeScale:    30.0,
		economicTimeScale: 10.0,
		handlers:          make(map[TickType][]TickHandler),
		intervals:         make(map[TickType]time.Duration),
		lastTicks:         make(map[TickType]time.Time),
		stopCh:            make(chan struct{}),
	}
}

// RegisterHandler registers a tick handler for a specific tick type
func (ts *TimeScheduler) RegisterHandler(tickType TickType, interval time.Duration, handler TickHandler) {
	ts.mu.Lock()
	defer ts.mu.Unlock()

	ts.handlers[tickType] = append(ts.handlers[tickType], handler)
	ts.intervals[tickType] = interval
	ts.lastTicks[tickType] = ts.currentGameTime
}

// Start starts the scheduler main loop (20 Hz)
func (ts *TimeScheduler) Start() {
	ts.mu.Lock()
	if ts.running {
		ts.mu.Unlock()
		return
	}
	ts.running = true
	ts.lastRealTime = time.Now()
	ts.mu.Unlock()

	go ts.run()
}

// Stop stops the scheduler
func (ts *TimeScheduler) Stop() {
	ts.mu.Lock()
	defer ts.mu.Unlock()

	if !ts.running {
		return
	}
	ts.running = false
	close(ts.stopCh)
}

// GetGameTime returns the current game time
func (ts *TimeScheduler) GetGameTime() time.Time {
	ts.mu.RLock()
	defer ts.mu.RUnlock()
	return ts.currentGameTime
}

// run is the main scheduler loop
func (ts *TimeScheduler) run() {
	ticker := time.NewTicker(50 * time.Millisecond) // 20 Hz
	defer ticker.Stop()

	for {
		select {
		case <-ts.stopCh:
			return
		case <-ticker.C:
			ts.tick()
		}
	}
}

// tick processes one scheduler tick
func (ts *TimeScheduler) tick() {
	ts.mu.Lock()
	
	now := time.Now()
	realElapsed := now.Sub(ts.lastRealTime)
	ts.lastRealTime = now

	// Update game time based on trade time scale
	gameElapsed := time.Duration(float64(realElapsed) * ts.tradeTimeScale)
	ts.currentGameTime = ts.currentGameTime.Add(gameElapsed)

	// Check which handlers need to be triggered
	handlersToTrigger := make(map[TickType][]TickHandler)
	
	for tickType, handlers := range ts.handlers {
		interval := ts.intervals[tickType]
		lastTick := ts.lastTicks[tickType]
		
		if ts.currentGameTime.Sub(lastTick) >= interval {
			handlersToTrigger[tickType] = handlers
			ts.lastTicks[tickType] = ts.currentGameTime
		}
	}
	
	gameTime := ts.currentGameTime
	ts.mu.Unlock()

	// Trigger handlers outside the lock
	for _, handlers := range handlersToTrigger {
		for _, handler := range handlers {
			go handler(gameTime)
		}
	}
}
