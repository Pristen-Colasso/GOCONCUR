package main

import (
	"context"
	"fmt"
	"math/rand"
	"time"

	"github.com/Pristen-Colasso/GOCONCUR/internal/sdk"
	"github.com/Pristen-Colasso/GOCONCUR/internal/snapshot"
)

func main() {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	fmt.Println("🚀 Starting instrumented worker pool example...")

	go reportMetricsLoop(ctx)
	startWorkerPool(ctx, 3)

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
				fmt.Printf(
					"   • Pool '%s': %d active, %d queued, %d completed\n",
					name,
					metrics.ActiveWorkers,
					metrics.QueuedTasks,
					metrics.CompletedTasks,
				)
			}
		}

		time.Sleep(2 * time.Second)
	}

	fmt.Println("\n✅ Example completed successfully.")
}

func reportMetricsLoop(ctx context.Context) {
	ticker := time.NewTicker(1 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			sdk.GlobalRegistry.UpdateWorkerPool("email-processor", sdk.WorkerPoolMetrics{
				Name:           "email-processor",
				ActiveWorkers:  3,
				QueuedTasks:    rand.Intn(20) + 15,
				CompletedTasks: rand.Intn(1000),
				FailedTasks:    rand.Intn(5),
				AvgDurationMs:  150.5,
			})
		}
	}
}

func startWorkerPool(ctx context.Context, numWorkers int) {
	for i := 0; i < numWorkers; i++ {
		go func() {
			for {
				select {
				case <-ctx.Done():
					return
				default:
					time.Sleep(time.Duration(100+rand.Intn(200)) * time.Millisecond)
				}
			}
		}()
	}
}
