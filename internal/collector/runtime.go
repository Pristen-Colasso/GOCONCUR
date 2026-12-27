package collector

import (
	"context"
	"runtime"
	"runtime/metrics"
	"time"

	"github.com/Pristen-Colasso/GOCONCUR/internal/model"
)

type RuntimeMetrics = model.RuntimeMetrics

// CollectRuntimeMetrics gathers current runtime statistics.
// It uses a context to allow for future cancellation or timeout enforcement.
func CollectRuntimeMetrics(ctx context.Context) (*RuntimeMetrics, error) {
	start := time.Now()

	// 1. Initialize the result struct with basic, always-available runtime data.
	m := &RuntimeMetrics{
		CollectionTime:  start,
		NumCPU:          runtime.NumCPU(),
		GOMAXPROCS:      runtime.GOMAXPROCS(0),
		GoroutinesTotal: runtime.NumGoroutine(),
	}

	// 2. Gather memory statistics.
	var memStats runtime.MemStats
	runtime.ReadMemStats(&memStats)
	m.HeapAllocBytes = memStats.HeapAlloc
	m.HeapObjects = memStats.HeapObjects

	// 3. Gather detailed scheduler metrics using runtime/metrics.
	// We define the metrics we want. If a metric is not supported in the
	// current Go version, runtime/metrics will safely ignore it or return
	// a zero value, preventing panics.
	samples := make([]metrics.Sample, 4)
	samples[0].Name = "/sched/goroutines:goroutines"
	samples[1].Name = "/sched/goroutines/runnable:goroutines"
	samples[2].Name = "/sched/goroutines/running:goroutines"
	samples[3].Name = "/sched/goroutines/waiting:goroutines"

	// Read the metrics. This is a safe operation in Go 1.16+.
	metrics.Read(samples)

	// Helper function to safely extract uint64 from a metrics.Sample.
	// If the metric was unsupported, the Kind will be KindBad, and we leave the default 0.
	getMetric := func(s metrics.Sample) uint64 {
		if s.Value.Kind() == metrics.KindBad {
			return 0
		}
		return s.Value.Uint64()
	}

	// Assign the gathered metrics. We cast to int for consistency in our struct,
	// as goroutine counts are practically bounded well within int limits.
	m.GoroutinesTotal = int(getMetric(samples[0]))
	m.GoroutinesRunnable = int(getMetric(samples[1]))
	m.GoroutinesRunning = int(getMetric(samples[2]))
	m.GoroutinesWaiting = int(getMetric(samples[3]))

	// If the total goroutines metric was unsupported (KindBad), fallback to runtime.NumGoroutine()
	if m.GoroutinesTotal == 0 {
		m.GoroutinesTotal = runtime.NumGoroutine()
	}

	m.CollectionDuration = time.Since(start)

	return m, nil
}
