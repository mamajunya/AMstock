package scheduler

import (
	"testing"
	"time"
)

func TestTimeScheduler_Creation(t *testing.T) {
	scheduler := NewTimeScheduler()
	
	if scheduler == nil {
		t.Fatal("Expected scheduler to be created")
	}
	
	if scheduler.tradeTimeScale != 360.0 {
		t.Errorf("Expected trade time scale 360.0, got %f", scheduler.tradeTimeScale)
	}
}

func TestTimeScheduler_RegisterHandler(t *testing.T) {
	scheduler := NewTimeScheduler()
	
	called := false
	handler := func(gameTime time.Time) {
		called = true
	}
	
	scheduler.RegisterHandler(TickTypeMatching, 500*time.Millisecond, handler)
	
	if len(scheduler.handlers[TickTypeMatching]) != 1 {
		t.Errorf("Expected 1 handler, got %d", len(scheduler.handlers[TickTypeMatching]))
	}
}

func TestTimeScheduler_StartStop(t *testing.T) {
	scheduler := NewTimeScheduler()
	
	scheduler.Start()
	if !scheduler.running {
		t.Error("Expected scheduler to be running")
	}
	
	time.Sleep(100 * time.Millisecond)
	
	scheduler.Stop()
	if scheduler.running {
		t.Error("Expected scheduler to be stopped")
	}
}

func TestTimeScheduler_TickTrigger(t *testing.T) {
	scheduler := NewTimeScheduler()
	
	tickCount := 0
	handler := func(gameTime time.Time) {
		tickCount++
	}
	
	// Register handler with very short interval for testing
	scheduler.RegisterHandler(TickTypeMatching, 1*time.Millisecond, handler)
	
	scheduler.Start()
	time.Sleep(200 * time.Millisecond)
	scheduler.Stop()
	
	if tickCount == 0 {
		t.Error("Expected handler to be called at least once")
	}
}
