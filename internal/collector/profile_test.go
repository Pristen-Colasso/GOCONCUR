package collector

import (
	"context"
	"strings"
	"testing"
)

func TestCollectGoroutineProfile(t *testing.T) {
	ctx := context.Background()

	// Test with debug=1 (human-readable text)
	prof := CollectGoroutineProfile(ctx, 1)

	if prof.Err != nil {
		t.Fatalf("CollectGoroutineProfile returned unexpected error: %v", prof.Err)
	}

	if len(prof.Data) == 0 {
		t.Fatal("Profile data is empty")
	}

	// Sanity check: the text profile should always start with a standard header
	dataStr := string(prof.Data)
	if !strings.Contains(dataStr, "goroutine profile:") {
		t.Errorf("Expected profile to contain 'goroutine profile:', got: %s", dataStr[:min(100, len(dataStr))])
	}
}

func TestCollectGoroutineProfile_InvalidDebug(t *testing.T) {
	ctx := context.Background()

	// Test with an invalid debug level
	prof := CollectGoroutineProfile(ctx, 5)

	if prof.Err == nil {
		t.Fatal("Expected an error for invalid debug level, but got nil")
	}
}

// min is a helper for Go 1.21+. If using older Go, define it locally or use a simple if.
func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}
