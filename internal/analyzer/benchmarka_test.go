package analyzer

import (
	"testing"
	"time"

	"github.com/Pristen-Colasso/GOCONCUR/internal/model"
)

func BenchmarkParseGoroutineProfile(b *testing.B) {
	// Generate a realistic profile
	data := generateTestProfile(100) // 100 unique stacks
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, err := ParseGoroutineProfile(data)
		if err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkCalculateBaseline(b *testing.B) {
	snapshots := make([]*model.SnapshotView, 100)
	for i := 0; i < 100; i++ {
		snapshots[i] = &model.SnapshotView{
			ID:        "snap",
			Timestamp: time.Now(),
			Runtime: &model.RuntimeMetrics{
				GoroutinesTotal:   100 + i,
				GoroutinesWaiting: 80 + i,
				HeapAllocBytes:    uint64(1000000 + i*1000),
				HeapObjects:       uint64(10000 + i*10),
			},
		}
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		CalculateBaseline(snapshots, 10)
	}
}

// generateTestProfile creates a synthetic goroutine profile for benchmarking.
func generateTestProfile(numStacks int) []byte {
	profile := "--- goroutine profile: total 1000\n"
	for i := 0; i < numStacks; i++ {
		profile += "10 @ 0x400000 0x400001 0x400002\n"
		profile += "#\t0x400002\tmain.worker\t/app/main.go:100\n"
		profile += "#\t0x400001\truntime.goexit\t/usr/local/go/src/runtime/asm_amd64.s:123\n"
		profile += "#\t0x400000\truntime.main\t/usr/local/go/src/runtime/proc.go:250\n"
	}
	return []byte(profile)
}
