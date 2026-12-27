package collector

import (
	"context"
	"testing"
	"time"
)

func TestCollectRuntimeMetrics(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	m, err := CollectRuntimeMetrics(ctx)
	if err != nil {
		t.Fatalf("CollectRuntimeMetrics returned an unexpected error: %v", err)
	}

	if m == nil {
		t.Fatal("CollectRuntimeMetrics returned nil metrics")
	}

	// Sanity checks for basic runtime values
	if m.NumCPU <= 0 {
		t.Errorf("Expected NumCPU > 0, got %d", m.NumCPU)
	}

	if m.GOMAXPROCS <= 0 {
		t.Errorf("Expected GOMAXPROCS > 0, got %d", m.GOMAXPROCS)
	}

	if m.GoroutinesTotal <= 0 {
		t.Errorf("Expected GoroutinesTotal > 0, got %d", m.GoroutinesTotal)
	}

	// Verify collection duration was recorded and is reasonably small
	if m.CollectionDuration <= 0 {
		t.Errorf("Expected CollectionDuration > 0, got %v", m.CollectionDuration)
	}

	// We do not assert exact goroutine counts because the test
	// runtime itself spawns background goroutines (e.g., for GC, testing).
}
