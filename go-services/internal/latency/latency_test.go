package latency

import (
	"testing"
	"time"
)

func TestLatencyEngine_Creation(t *testing.T) {
	engine := NewLatencyEngine()
	if engine == nil {
		t.Fatal("Expected engine to be created")
	}
}

func TestLatencyEngine_SetAndGetLatency(t *testing.T) {
	engine := NewLatencyEngine()
	
	playerID := "player1"
	baseLatency := 100 * time.Millisecond
	jitter := 50 * time.Millisecond
	
	engine.SetPlayerLatency(playerID, baseLatency, jitter)
	
	latency := engine.GetPlayerLatency(playerID)
	
	// Latency should be between base and base+jitter
	if latency < baseLatency || latency > baseLatency+jitter {
		t.Errorf("Expected latency between %v and %v, got %v", 
			baseLatency, baseLatency+jitter, latency)
	}
}

func TestLatencyEngine_DefaultLatency(t *testing.T) {
	engine := NewLatencyEngine()
	
	// Get latency for player without profile
	latency := engine.GetPlayerLatency("unknown_player")
	
	// Should return default latency (50ms base + up to 20ms jitter)
	if latency < 50*time.Millisecond || latency > 70*time.Millisecond {
		t.Errorf("Expected default latency between 50ms and 70ms, got %v", latency)
	}
}

func TestLatencyEngine_RemovePlayer(t *testing.T) {
	engine := NewLatencyEngine()
	
	playerID := "player1"
	engine.SetPlayerLatency(playerID, 100*time.Millisecond, 50*time.Millisecond)
	
	engine.RemovePlayer(playerID)
	
	// After removal, should get default latency
	latency := engine.GetPlayerLatency(playerID)
	if latency < 50*time.Millisecond || latency > 70*time.Millisecond {
		t.Errorf("Expected default latency after removal, got %v", latency)
	}
}

func TestMessageQueue_Delivery(t *testing.T) {
	delivered := make(chan bool, 1)
	deliverFn := func(playerID string, message interface{}) {
		delivered <- true
	}
	
	mq := NewMessageQueue(deliverFn)
	defer mq.Stop()
	
	mq.Enqueue("player1", "test message", 50*time.Millisecond)
	
	select {
	case <-delivered:
		// Message delivered successfully
	case <-time.After(200 * time.Millisecond):
		t.Error("Message was not delivered in time")
	}
}
