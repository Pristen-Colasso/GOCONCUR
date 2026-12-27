package main

import (
	"context"
	"fmt"
	"math/rand"
	"net/http"
	"sync"
	"sync/atomic"
	"time"

	"github.com/Pristen-Colasso/GOCONCUR/internal/sdk"
)

var (
	activeWorkers  int64
	queuedTasks    int64
	completedTasks int64
)

func main() {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// Start metrics reporter
	go reportMetrics(ctx)

	// Start worker pool
	var wg sync.WaitGroup
	for i := 0; i < 5; i++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			worker(ctx, id)
		}(i)
	}

	// Start HTTP server
	http.HandleFunc("/", handler)
	http.HandleFunc("/task", taskHandler)

	fmt.Println("🚀 HTTP server listening on :8081")
	fmt.Println("   Try: curl http://localhost:8081/task")
	if err := http.ListenAndServe(":8081", nil); err != nil {
		fmt.Printf("Server error: %v\n", err)
	}

	cancel()
	wg.Wait()
}

func handler(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintf(w, "Goconcur HTTP Server Example\n")
	fmt.Fprintf(w, "Active workers: %d\n", atomic.LoadInt64(&activeWorkers))
	fmt.Fprintf(w, "Queued tasks: %d\n", atomic.LoadInt64(&queuedTasks))
	fmt.Fprintf(w, "Completed tasks: %d\n", atomic.LoadInt64(&completedTasks))
}

func taskHandler(w http.ResponseWriter, r *http.Request) {
	atomic.AddInt64(&queuedTasks, 1)
	fmt.Fprintf(w, "Task queued\n")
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

func reportMetrics(ctx context.Context) {
	ticker := time.NewTicker(1 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			sdk.GlobalRegistry.UpdateWorkerPool("http-workers", sdk.WorkerPoolMetrics{
				Name:           "http-workers",
				ActiveWorkers:  int(atomic.LoadInt64(&activeWorkers)),
				QueuedTasks:    int(atomic.LoadInt64(&queuedTasks)),
				CompletedTasks: int(atomic.LoadInt64(&completedTasks)),
				AvgDurationMs:  75.0,
			})
		}
	}
}
