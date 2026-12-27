package collector

import (
	"context"
	"strings"
	"testing"
)

func TestCollectBlockProfile_Disabled(t *testing.T) {
	ctx := context.Background()
	prof := CollectBlockProfile(ctx, 1)

	if prof.Err == nil && len(prof.Data) > 0 {
		if !strings.Contains(string(prof.Data), "block profile:") {
			t.Error("Expected block profile header in data")
		}
	}
}

func TestCollectBlockProfile_InvalidDebug(t *testing.T) {
	ctx := context.Background()
	prof := CollectBlockProfile(ctx, 5)

	if prof.Err == nil {
		t.Fatal("Expected error for invalid debug level")
	}
}

func TestCollectBlockProfile_Enabled(t *testing.T) {
	if err := ConfigureProfiling(ProfileConfig{BlockProfileRate: 1}); err != nil {
		t.Fatalf("Failed to enable block profiling: %v", err)
	}
	defer ConfigureProfiling(ProfileConfig{BlockProfileRate: 0})

	ctx := context.Background()
	prof := CollectBlockProfile(ctx, 1)

	if prof.Err != nil && strings.Contains(prof.Err.Error(), "not be enabled") {
		t.Errorf("Unexpected error about profiling not enabled: %v", prof.Err)
	}
}
