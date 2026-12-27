package cli

import (
	"context"
	"fmt"
	"time"

	"github.com/Pristen-Colasso/GOCONCUR/internal/snapshot"
)

func (a *App) runStatus(args []string) int {
	if len(args) > 0 {
		fmt.Fprintln(a.Stderr, "Error: status command takes no arguments")
		return 2
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	snap, err := snapshot.Capture(ctx, "goconcur-cli", a.Version)
	if err != nil {
		fmt.Fprintf(a.Stderr, "Error: failed to capture current runtime state: %v\n", err)
		return 1
	}

	fmt.Fprintf(a.Stdout, "Current Runtime State (%s)\n", snap.Timestamp.Format(time.RFC3339))
	if snap.Runtime != nil {
		fmt.Fprintf(a.Stdout, "  CPUs:            %d\n", snap.Runtime.NumCPU)
		fmt.Fprintf(a.Stdout, "  GOMAXPROCS:      %d\n", snap.Runtime.GOMAXPROCS)
		fmt.Fprintf(a.Stdout, "  Goroutines:      %d (runnable: %d, running: %d, waiting: %d)\n",
			snap.Runtime.GoroutinesTotal,
			snap.Runtime.GoroutinesRunnable,
			snap.Runtime.GoroutinesRunning,
			snap.Runtime.GoroutinesWaiting,
		)
		fmt.Fprintf(a.Stdout, "  Heap Alloc:      %s\n", formatBytes(snap.Runtime.HeapAllocBytes))
		fmt.Fprintf(a.Stdout, "  Heap Objects:    %d\n", snap.Runtime.HeapObjects)
	} else {
		fmt.Fprintln(a.Stdout, "  Runtime metrics unavailable")
	}
	fmt.Fprintf(a.Stdout, "  Stack Signatures: %d\n", len(snap.AnalyzedStacks))
	fmt.Fprintf(a.Stdout, "  Mutex Sites:      %d\n", len(snap.MutexContentions))
	fmt.Fprintf(a.Stdout, "  Block Sites:      %d\n", len(snap.BlockContentions))
	for _, warning := range snap.Collection.Errors {
		fmt.Fprintf(a.Stderr, "Warning: %s\n", warning)
	}
	return 0
}
