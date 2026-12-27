package collector

import (
	"context"
	"testing"
)

func BenchmarkCollectRuntimeMetrics(b *testing.B) {
	ctx := context.Background()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, err := CollectRuntimeMetrics(ctx)
		if err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkCollectGoroutineProfile(b *testing.B) {
	ctx := context.Background()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		prof := CollectGoroutineProfile(ctx, 1)
		if prof.Err != nil {
			b.Fatal(prof.Err)
		}
	}
}

func BenchmarkCollectMutexProfile(b *testing.B) {
	ctx := context.Background()
	// Enable profiling for accurate benchmark
	ConfigureProfiling(ProfileConfig{MutexProfileFraction: 1})
	defer ConfigureProfiling(ProfileConfig{MutexProfileFraction: 0})

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		prof := CollectMutexProfile(ctx, 1)
		if prof.Err != nil {
			b.Fatal(prof.Err)
		}
	}
}

func BenchmarkCollectBlockProfile(b *testing.B) {
	ctx := context.Background()
	ConfigureProfiling(ProfileConfig{BlockProfileRate: 1})
	defer ConfigureProfiling(ProfileConfig{BlockProfileRate: 0})

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		prof := CollectBlockProfile(ctx, 1)
		if prof.Err != nil {
			b.Fatal(prof.Err)
		}
	}
}
