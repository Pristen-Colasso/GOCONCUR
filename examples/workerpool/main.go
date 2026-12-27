package main

import (
	"context"
	"fmt"
	"math/rand"
	"sync"
	"time"

	"github.com/Pristen-Colasso/GOCONCUR/internal/sdk"
	"github.com/Pristen-Colasso/GOCONCUR/internal/snapshot"
)

func main() {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	fmt.Println("🚀 Starting instrumented worker pool example...")

	// 1. Start a background goroutine to periodically update SDK metrics
	go reportMetricsLoop(ctx)

	// 2. Start the worker pool
	startWorkerPool(ctx, "email-processor", 3)

	// 3. Simulate application running and capturing snapshots
	for i := 1; i <= 3; i++ {
		fmt.Printf("\n📸 Capturing snapshot %d...\n", i)
		snap, err := snapshot.Capture(ctx, "example-app", "1.0.0")
		if err != nil {
			fmt.Printf("Error capturing snapshot: %v\n", err)
			continue
		}

		fmt.Printf("✅ Snapshot %s captured\n", snap.ID)
		if snap.AppMetrics != nil {
			for name, metrics := range snap.AppMetrics.WorkerPools {
				fmt.Printf("   • Pool '%s': %d active, %d queued, %d completed\n",
					name, metrics.ActiveWorkers, metrics.QueuedTasks, metrics.CompletedTasks)
			}
		}

		time.Sleep(2 * time.Second)
	}

	fmt.Println("\n✅ Example completed successfully.")
}

// reportMetricsLoop periodically reads the current state and updates the SDK.
// In a real app, this would read from atomic counters or a metrics library like Prometheus.
func reportMetricsLoop(ctx context.Context) {
	ticker := time.NewTicker(1 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			// Simulate reading current state (in reality, these would be atomic.LoadInt64 values)
			sdk.GlobalRegistry.UpdateWorkerPool("email-processor", sdk.WorkerPoolMetrics{
				Name:           "email-processor",
				ActiveWorkers:  3,
				QueuedTasks:    rand.Intn(20) + 15, // Simulate a growing queue (15-35)
				CompletedTasks: rand.Intn(1000),
				FailedTasks:    rand.Intn(5),
				AvgDurationMs:  150.5,
			})
		}
	}
}

// startWorkerPool simulates a basic worker pool.
func startWorkerPool(ctx context.Context, name string, numWorkers int) {
	var wg sync.WaitGroup
	for i := 0; i < numWorkers; i++ {
		wg.Add(1)
		go func(workerID int) {
			defer wg.Done()
			for {
				select {
				case <-ctx.Done():
					return
				default:
					// Simulate work
					time.Sleep(time.Duration(100+rand.Intn(200)) * time.Millisecond)
				}
			}
		}(i)
	}
}
