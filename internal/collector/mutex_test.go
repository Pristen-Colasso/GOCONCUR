package collector

import (
	"context"
	"testing"
)

func TestCollectMutexProfile_Disabled(t *testing.T) {
	ctx := context.Background()
	prof := CollectMutexProfile(ctx, 1)

	if prof.Err != nil {
		t.Fatalf("CollectMutexProfile returned an error for an empty profile: %v", prof.Err)
	}
	if len(prof.Data) == 0 {
		t.Fatal("expected serialized mutex profile data")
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

	if prof.Err != nil {
		t.Fatalf("CollectMutexProfile returned an error: %v", prof.Err)
	}
	if len(prof.Data) == 0 {
		t.Fatal("expected serialized mutex profile data")
	}
}
