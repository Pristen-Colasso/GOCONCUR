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

	go reportMetrics(ctx)

	var wg sync.WaitGroup
	startWorkerPool(ctx, 5, &wg)

	mux := http.NewServeMux()
	mux.HandleFunc("/", handler)
	mux.HandleFunc("/task", taskHandler)

	server := &http.Server{
		Addr:    ":8081",
		Handler: mux,
	}

	fmt.Println("🚀 HTTP server listening on :8081")
	fmt.Println("   Try: curl http://localhost:8081/task")

	if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		fmt.Printf("Server error: %v\n", err)
	}

	cancel()
	wg.Wait()
}

func handler(w http.ResponseWriter, _ *http.Request) {
	fmt.Fprintln(w, "Goconcur HTTP Server Example")
	fmt.Fprintf(w, "Active workers: %d\n", atomic.LoadInt64(&activeWorkers))
	fmt.Fprintf(w, "Queued tasks: %d\n", atomic.LoadInt64(&queuedTasks))
	fmt.Fprintf(w, "Completed tasks: %d\n", atomic.LoadInt64(&completedTasks))
}

func taskHandler(w http.ResponseWriter, _ *http.Request) {
	atomic.AddInt64(&queuedTasks, 1)
	fmt.Fprintln(w, "Task queued")
}

func startWorkerPool(ctx context.Context, numWorkers int, wg *sync.WaitGroup) {
	for i := 0; i < numWorkers; i++ {
		wg.Add(1)

		go func() {
			defer wg.Done()
			worker(ctx)
		}()
	}
}

func worker(ctx context.Context) {
	atomic.AddInt64(&activeWorkers, 1)
	defer atomic.AddInt64(&activeWorkers, -1)

	for {
		select {
		case <-ctx.Done():
			return
		default:
			if atomic.LoadInt64(&queuedTasks) == 0 {
				time.Sleep(20 * time.Millisecond)
				continue
			}

			if atomic.AddInt64(&queuedTasks, -1) >= 0 {
				time.Sleep(time.Duration(100+rand.Intn(200)) * time.Millisecond)
				atomic.AddInt64(&completedTasks, 1)
			} else {
				atomic.AddInt64(&queuedTasks, 1)
			}
		}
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
