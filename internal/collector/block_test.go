package collector

import (
	"context"
	"testing"
)

func TestCollectBlockProfile_Disabled(t *testing.T) {
	ctx := context.Background()
	prof := CollectBlockProfile(ctx, 1)

	if prof.Err != nil {
		t.Fatalf("CollectBlockProfile returned an error for an empty profile: %v", prof.Err)
	}
	if len(prof.Data) == 0 {
		t.Fatal("expected serialized block profile data")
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

	if prof.Err != nil {
		t.Fatalf("CollectBlockProfile returned an error: %v", prof.Err)
	}
	if len(prof.Data) == 0 {
		t.Fatal("expected serialized block profile data")
	}
}
