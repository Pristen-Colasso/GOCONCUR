package cli

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/Pristen-Colasso/GOCONCUR/internal/snapshot"
)

func (a *App) runSnapshot(args []string) int {
	if len(args) == 0 {
		a.printSnapshotUsage()
		return 2
	}

	subcommand := args[0]
	rest := args[1:]

	switch subcommand {
	case "capture":
		return a.runSnapshotCapture(rest)
	case "list":
		return a.runSnapshotList(rest)
	case "show":
		return a.runSnapshotShow(rest)
	case "compare":
		return a.runSnapshotCompare(rest)
	default:
		fmt.Fprintf(a.Stderr, "Error: unknown snapshot subcommand %q\n\n", subcommand)
		a.printSnapshotUsage()
		return 2
	}
}

func (a *App) printSnapshotUsage() {
	fmt.Fprintln(a.Stderr, "Usage: goconcur snapshot <subcommand> [arguments]")
	fmt.Fprintln(a.Stderr)
	fmt.Fprintln(a.Stderr, "Subcommands:")
	fmt.Fprintln(a.Stderr, "  capture              Capture and save a new snapshot")
	fmt.Fprintln(a.Stderr, "  list                 List all saved snapshots")
	fmt.Fprintln(a.Stderr, "  show <id>            Show details of a snapshot")
	fmt.Fprintln(a.Stderr, "  compare <id1> <id2>  Compare two snapshots")
}

func (a *App) runSnapshotCapture(args []string) int {
	if len(args) > 0 {
		fmt.Fprintf(a.Stderr, "Error: snapshot capture takes no arguments\n")
		return 2
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	fmt.Fprintln(a.Stdout, "📸 Capturing snapshot...")

	snap, err := snapshot.Capture(ctx, "goconcur-cli", a.Version)
	if err != nil {
		fmt.Fprintf(a.Stderr, "Error: failed to capture snapshot: %v\n", err)
		return 1
	}

	if err := snapshot.Save(a.StorageDir, snap); err != nil {
		fmt.Fprintf(a.Stderr, "Error: failed to save snapshot: %v\n", err)
		return 1
	}

	fmt.Fprintf(a.Stdout, "✅ Snapshot captured and saved\n")
	fmt.Fprintf(a.Stdout, "   ID:         %s\n", snap.ID)
	fmt.Fprintf(a.Stdout, "   Timestamp:  %s\n", snap.Timestamp.Format(time.RFC3339))
	if snap.Runtime != nil {
		fmt.Fprintf(a.Stdout, "   Goroutines: %d\n", snap.Runtime.GoroutinesTotal)
	}
	fmt.Fprintf(a.Stdout, "   Signatures: %d\n", len(snap.AnalyzedStacks))
	fmt.Fprintf(a.Stdout, "   Duration:   %v\n", snap.Collection.CollectionDuration)

	if len(snap.Collection.Errors) > 0 {
		fmt.Fprintln(a.Stdout, "   ⚠️  Warnings:")
		for _, e := range snap.Collection.Errors {
			fmt.Fprintf(a.Stdout, "     • %s\n", e)
		}
	}

	return 0
}

func (a *App) runSnapshotList(args []string) int {
	if len(args) > 0 {
		fmt.Fprintf(a.Stderr, "Error: snapshot list takes no arguments\n")
		return 2
	}

	summaries, err := snapshot.List(a.StorageDir)
	if err != nil {
		fmt.Fprintf(a.Stderr, "Error: failed to list snapshots: %v\n", err)
		return 1
	}

	if len(summaries) == 0 {
		fmt.Fprintln(a.Stdout, "No snapshots found.")
		fmt.Fprintf(a.Stdout, "Storage directory: %s\n", a.StorageDir)
		fmt.Fprintln(a.Stdout, "Run 'goconcur snapshot capture' to create one.")
		return 0
	}

	fmt.Fprintf(a.Stdout, "Found %d snapshot(s) in %s\n\n", len(summaries), a.StorageDir)

	// Table header
	fmt.Fprintf(a.Stdout, "%-18s  %-22s  %-10s  %-12s\n", "ID", "TIMESTAMP", "GO VERSION", "GOROUTINES")
	fmt.Fprintf(a.Stdout, "%s\n", strings.Repeat("-", 70))

	for _, s := range summaries {
		fmt.Fprintf(a.Stdout, "%-18s  %-22s  %-10s  %-12d\n",
			s.ID,
			s.Timestamp.Format("2006-01-02 15:04:05"),
			s.GoVersion,
			s.GoroutinesTotal,
		)
	}

	return 0
}

func (a *App) runSnapshotShow(args []string) int {
	if len(args) != 1 {
		fmt.Fprintf(a.Stderr, "Error: snapshot show requires exactly one snapshot ID\n")
		fmt.Fprintln(a.Stderr, "Usage: goconcur snapshot show <id>")
		return 2
	}

	id := args[0]
	snap, err := snapshot.Load(a.StorageDir, id)
	if err != nil {
		fmt.Fprintf(a.Stderr, "Error: %v\n", err)
		return 1
	}

	fmt.Fprintf(a.Stdout, "Snapshot: %s\n", snap.ID)
	fmt.Fprintf(a.Stdout, "%s\n\n", strings.Repeat("=", 60))

	fmt.Fprintln(a.Stdout, "Application:")
	fmt.Fprintf(a.Stdout, "  Name:       %s\n", snap.Application.Name)
	fmt.Fprintf(a.Stdout, "  Version:    %s\n", snap.Application.Version)
	fmt.Fprintf(a.Stdout, "  Go Version: %s\n", snap.Application.GoVersion)
	fmt.Fprintf(a.Stdout, "  PID:        %d\n", snap.Application.PID)
	fmt.Fprintln(a.Stdout)

	fmt.Fprintln(a.Stdout, "Collection:")
	fmt.Fprintf(a.Stdout, "  Timestamp:  %s\n", snap.Timestamp.Format(time.RFC3339))
	fmt.Fprintf(a.Stdout, "  Duration:   %v\n", snap.Collection.CollectionDuration)
	fmt.Fprintf(a.Stdout, "  Collector:  %s\n", snap.Collection.CollectorVersion)
	if len(snap.Collection.Errors) > 0 {
		fmt.Fprintln(a.Stdout, "  Warnings:")
		for _, e := range snap.Collection.Errors {
			fmt.Fprintf(a.Stdout, "    • %s\n", e)
		}
	}
	fmt.Fprintln(a.Stdout)

	if snap.Runtime != nil {
		r := snap.Runtime
		fmt.Fprintln(a.Stdout, "Runtime Metrics:")
		fmt.Fprintf(a.Stdout, "  CPUs:            %d\n", r.NumCPU)
		fmt.Fprintf(a.Stdout, "  GOMAXPROCS:      %d\n", r.GOMAXPROCS)
		fmt.Fprintf(a.Stdout, "  Goroutines:      %d (runnable: %d, running: %d, waiting: %d)\n",
			r.GoroutinesTotal, r.GoroutinesRunnable, r.GoroutinesRunning, r.GoroutinesWaiting)
		fmt.Fprintf(a.Stdout, "  Heap Alloc:      %s\n", formatBytes(r.HeapAllocBytes))
		fmt.Fprintf(a.Stdout, "  Heap Objects:    %d\n", r.HeapObjects)
		fmt.Fprintln(a.Stdout)
	}

	fmt.Fprintln(a.Stdout, "Profile Summary:")
	fmt.Fprintf(a.Stdout, "  Stack Signatures: %d\n", len(snap.AnalyzedStacks))
	fmt.Fprintf(a.Stdout, "  Mutex Sites:      %d\n", len(snap.MutexContentions))
	fmt.Fprintf(a.Stdout, "  Block Sites:      %d\n", len(snap.BlockContentions))

	// Show top 5 stack signatures by goroutine count
	if len(snap.AnalyzedStacks) > 0 {
		fmt.Fprintln(a.Stdout)
		fmt.Fprintln(a.Stdout, "Top Stack Signatures (by goroutine count):")
		limit := 5
		if len(snap.AnalyzedStacks) < limit {
			limit = len(snap.AnalyzedStacks)
		}
		for i := 0; i < limit; i++ {
			sig := snap.AnalyzedStacks[i]
			topFunc := "unknown"
			if len(sig.Frames) > 0 {
				topFunc = sig.Frames[0].Function
			}
			fmt.Fprintf(a.Stdout, "  [%s] %d goroutines — %s\n",
				sig.ID[:8], sig.Count, topFunc)
		}
	}

	return 0
}

func (a *App) runSnapshotCompare(args []string) int {
	if len(args) != 2 {
		fmt.Fprintf(a.Stderr, "Error: snapshot compare requires exactly two snapshot IDs\n")
		fmt.Fprintln(a.Stderr, "Usage: goconcur snapshot compare <id1> <id2>")
		return 2
	}

	idA, idB := args[0], args[1]

	snapA, err := snapshot.Load(a.StorageDir, idA)
	if err != nil {
		fmt.Fprintf(a.Stderr, "Error loading snapshot A (%s): %v\n", idA, err)
		return 1
	}

	snapB, err := snapshot.Load(a.StorageDir, idB)
	if err != nil {
		fmt.Fprintf(a.Stderr, "Error loading snapshot B (%s): %v\n", idB, err)
		return 1
	}

	comp, err := snapshot.Compare(snapA, snapB)
	if err != nil {
		fmt.Fprintf(a.Stderr, "Error: failed to compare snapshots: %v\n", err)
		return 1
	}

	fmt.Fprintf(a.Stdout, "Comparing Snapshots\n")
	fmt.Fprintf(a.Stdout, "%s\n\n", strings.Repeat("=", 60))
	fmt.Fprintf(a.Stdout, "  A: %s (%s)\n", comp.SnapshotAID, comp.TimestampA.Format(time.RFC3339))
	fmt.Fprintf(a.Stdout, "  B: %s (%s)\n\n", comp.SnapshotBID, comp.TimestampB.Format(time.RFC3339))

	// Runtime metrics diff
	if snapA.Runtime != nil && snapB.Runtime != nil {
		fmt.Fprintln(a.Stdout, "Runtime Metrics:")
		fmt.Fprintf(a.Stdout, "  %-20s  %-10s  %-10s  %-10s\n", "METRIC", "SNAP A", "SNAP B", "DELTA")
		fmt.Fprintf(a.Stdout, "  %s\n", strings.Repeat("-", 55))
		printMetricRow(a.Stdout, "Goroutines", snapA.Runtime.GoroutinesTotal, snapB.Runtime.GoroutinesTotal, comp.RuntimeDiff.GoroutinesTotalDelta)
		printMetricRow(a.Stdout, "  Runnable", snapA.Runtime.GoroutinesRunnable, snapB.Runtime.GoroutinesRunnable, comp.RuntimeDiff.GoroutinesRunnableDelta)
		printMetricRow(a.Stdout, "  Running", snapA.Runtime.GoroutinesRunning, snapB.Runtime.GoroutinesRunning, comp.RuntimeDiff.GoroutinesRunningDelta)
		printMetricRow(a.Stdout, "  Waiting", snapA.Runtime.GoroutinesWaiting, snapB.Runtime.GoroutinesWaiting, comp.RuntimeDiff.GoroutinesWaitingDelta)
		fmt.Fprintln(a.Stdout)
	}

	// Profile diff
	if !comp.ProfileDiff.ProfileAMissing && !comp.ProfileDiff.ProfileBMissing {
		fmt.Fprintln(a.Stdout, "Stack Signatures:")
		fmt.Fprintf(a.Stdout, "  Unique signatures: %d → %d (delta: %+d)\n\n",
			comp.ProfileDiff.UniqueStacksA,
			comp.ProfileDiff.UniqueStacksB,
			comp.ProfileDiff.UniqueStacksDelta)

		if len(comp.ProfileDiff.SignatureDiffs) > 0 {
			fmt.Fprintln(a.Stdout, "Top Signature Changes:")
			limit := 5
			if len(comp.ProfileDiff.SignatureDiffs) < limit {
				limit = len(comp.ProfileDiff.SignatureDiffs)
			}
			for i := 0; i < limit; i++ {
				diff := comp.ProfileDiff.SignatureDiffs[i]
				topFunc := "unknown"
				if len(diff.Frames) > 0 {
					topFunc = diff.Frames[0].Function
				}
				fmt.Fprintf(a.Stdout, "  [%s] %-11s  %d → %d (Δ %+d)  %s\n",
					diff.SignatureID[:8], diff.Status, diff.CountA, diff.CountB, diff.Delta, topFunc)
			}
		}
	} else {
		fmt.Fprintln(a.Stdout, "Profile comparison unavailable (one or both profiles missing)")
	}

	return 0
}

func printMetricRow(w interface{ Write([]byte) (int, error) }, name string, a, b, delta int) {
	fmt.Fprintf(w, "  %-20s  %-10d  %-10d  %+d\n", name, a, b, delta)
}

func formatBytes(bytes uint64) string {
	const unit = 1024
	units := [...]string{"B", "KiB", "MiB", "GiB", "TiB", "PiB", "EiB"}
	if bytes < unit {
		return fmt.Sprintf("%d B", bytes)
	}

	size := float64(bytes)
	unitIndex := 0
	for size >= unit && unitIndex < len(units)-1 {
		size /= unit
		unitIndex++
	}
	return fmt.Sprintf("%.1f %s", size, units[unitIndex])
}
