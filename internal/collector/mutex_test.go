package collector

import (
	"context"
	"strings"
	"testing"
)

func TestCollectMutexProfile_Disabled(t *testing.T) {
	// Without enabling profiling, the profile should be empty
	ctx := context.Background()
	prof := CollectMutexProfile(ctx, 1)

	// Either we get an error about empty profile, or we get empty data
	// (depends on whether other tests have enabled profiling)
	if prof.Err == nil && len(prof.Data) > 0 {
		// Profiling was enabled by another test, that's fine
		if !strings.Contains(string(prof.Data), "mutex profile:") {
			t.Error("Expected mutex profile header in data")
		}
	}
}

func TestCollectMutexProfile_InvalidDebug(t *testing.T) {
	ctx := context.Background()
	prof := CollectMutexProfile(ctx, 5)

	if prof.Err == nil {
		t.Fatal("Expected error for invalid debug level")
	}
}

func TestCollectMutexProfile_Enabled(t *testing.T) {
	// Enable profiling
	if err := ConfigureProfiling(ProfileConfig{MutexProfileFraction: 1}); err != nil {
		t.Fatalf("Failed to enable mutex profiling: %v", err)
	}
	defer ConfigureProfiling(ProfileConfig{MutexProfileFraction: 0})

	ctx := context.Background()
	prof := CollectMutexProfile(ctx, 1)

	// Profile may still be empty if no contention occurred, but shouldn't error
	// about profiling not being enabled
	if prof.Err != nil && strings.Contains(prof.Err.Error(), "not be enabled") {
		t.Errorf("Unexpected error about profiling not enabled: %v", prof.Err)
	}
}
