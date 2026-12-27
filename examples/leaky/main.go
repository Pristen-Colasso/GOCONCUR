package main

import (
	"context"
	"fmt"
	"time"
)

func main() {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	fmt.Println("🐛 Starting leaky example (intentional goroutine leak)")
	fmt.Println("   This will create goroutines that never exit.")

	// Intentionally leak goroutines
	for i := 0; i < 10; i++ {
		go leakyWorker(ctx, i)
		time.Sleep(500 * time.Millisecond)
	}

	fmt.Println("\n✅ Created 10 leaking goroutines")
	fmt.Println("   Run 'goconcur diagnose' to see the detection")

	// Keep main alive long enough to capture snapshots
	time.Sleep(10 * time.Second)
}

func leakyWorker(ctx context.Context, id int) {
	// This goroutine will never exit
	ch := make(chan int)
	for range ctx.Done() {
		ch <- id // Block forever, simulating a leak
	}
}
