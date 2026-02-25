package latency

import (
	"math/rand"
	"sync"
	"time"
)

// LatencyProfile defines latency characteristics for a player
type LatencyProfile struct {
	BaseLatency time.Duration // Base latency
	Jitter      time.Duration // Random jitter range
}

// LatencyEngine manages network latency simulation for players
type LatencyEngine struct {
	mu       sync.RWMutex
	profiles map[string]LatencyProfile // player_id -> profile
	rng      *rand.Rand
}

// NewLatencyEngine creates a new latency engine
func NewLatencyEngine() *LatencyEngine {
	return &LatencyEngine{
		profiles: make(map[string]LatencyProfile),
		rng:      rand.New(rand.NewSource(time.Now().UnixNano())),
	}
}

// SetPlayerLatency sets the latency profile for a player
func (le *LatencyEngine) SetPlayerLatency(playerID string, base, jitter time.Duration) {
	le.mu.Lock()
	defer le.mu.Unlock()

	le.profiles[playerID] = LatencyProfile{
		BaseLatency: base,
		Jitter:      jitter,
	}
}

// GetPlayerLatency calculates the current latency for a player
func (le *LatencyEngine) GetPlayerLatency(playerID string) time.Duration {
	le.mu.RLock()
	profile, exists := le.profiles[playerID]
	le.mu.RUnlock()

	if !exists {
		// Default latency: 50ms base, 20ms jitter
		profile = LatencyProfile{
			BaseLatency: 50 * time.Millisecond,
			Jitter:      20 * time.Millisecond,
		}
	}

	// Calculate latency with jitter
	le.mu.Lock()
	jitter := time.Duration(le.rng.Int63n(int64(profile.Jitter)))
	le.mu.Unlock()

	return profile.BaseLatency + jitter
}

// RemovePlayer removes a player's latency profile
func (le *LatencyEngine) RemovePlayer(playerID string) {
	le.mu.Lock()
	defer le.mu.Unlock()
	delete(le.profiles, playerID)
}

// DelayedMessage represents a message with delivery time
type DelayedMessage struct {
	PlayerID    string
	Message     interface{}
	DeliveryTime time.Time
}

// MessageQueue manages delayed message delivery
type MessageQueue struct {
	mu       sync.Mutex
	messages []DelayedMessage
	stopCh   chan struct{}
	deliverFn func(string, interface{})
}

// NewMessageQueue creates a new message queue
func NewMessageQueue(deliverFn func(string, interface{})) *MessageQueue {
	mq := &MessageQueue{
		messages:  make([]DelayedMessage, 0),
		stopCh:    make(chan struct{}),
		deliverFn: deliverFn,
	}
	go mq.run()
	return mq
}

// Enqueue adds a message to the queue
func (mq *MessageQueue) Enqueue(playerID string, message interface{}, delay time.Duration) {
	mq.mu.Lock()
	defer mq.mu.Unlock()

	dm := DelayedMessage{
		PlayerID:    playerID,
		Message:     message,
		DeliveryTime: time.Now().Add(delay),
	}
	mq.messages = append(mq.messages, dm)
}

// run processes the message queue
func (mq *MessageQueue) run() {
	ticker := time.NewTicker(10 * time.Millisecond)
	defer ticker.Stop()

	for {
		select {
		case <-mq.stopCh:
			return
		case <-ticker.C:
			mq.processMessages()
		}
	}
}

// processMessages delivers due messages
func (mq *MessageQueue) processMessages() {
	mq.mu.Lock()
	defer mq.mu.Unlock()

	now := time.Now()
	remaining := make([]DelayedMessage, 0)

	for _, msg := range mq.messages {
		if now.After(msg.DeliveryTime) || now.Equal(msg.DeliveryTime) {
			// Deliver message
			go mq.deliverFn(msg.PlayerID, msg.Message)
		} else {
			remaining = append(remaining, msg)
		}
	}

	mq.messages = remaining
}

// Stop stops the message queue
func (mq *MessageQueue) Stop() {
	close(mq.stopCh)
}
