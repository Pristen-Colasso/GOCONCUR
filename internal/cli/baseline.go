package cli

import (
	"fmt"

	"github.com/Pristen-Colasso/GOCONCUR/internal/analyzer"
	"github.com/Pristen-Colasso/GOCONCUR/internal/model"
	"github.com/Pristen-Colasso/GOCONCUR/internal/snapshot"
)

func (a *App) runBaseline(args []string) int {
	if len(args) > 0 {
		fmt.Fprintf(a.Stderr, "Error: baseline command takes no arguments\n")
		return 2
	}

	summaries, err := snapshot.List(a.StorageDir)
	if err != nil {
		fmt.Fprintf(a.Stderr, "Error: failed to list snapshots: %v\n", err)
		return 1
	}

	if len(summaries) == 0 {
		fmt.Fprintln(a.Stdout, "No snapshots found. Run 'goconcur snapshot capture' first.")
		return 0
	}

	var views []*model.SnapshotView
	for _, sum := range summaries {
		snap, err := snapshot.Load(a.StorageDir, sum.ID)
		if err != nil {
			continue
		}
		views = append(views, snap.ToView())
	}

	baseline := analyzer.CalculateBaseline(views, 10)
	if baseline == nil {
		fmt.Fprintf(a.Stdout, "Insufficient data for baseline calculation.\n")
		fmt.Fprintf(a.Stdout, "Need at least 10 snapshots, have %d.\n", len(views))
		fmt.Fprintln(a.Stdout, "Continue capturing snapshots to establish baselines.")
		return 0
	}

	fmt.Fprintln(a.Stdout, "📊 Statistical Baselines")
	fmt.Fprintln(a.Stdout, "========================")
	fmt.Fprintf(a.Stdout, "Calculated from %d snapshots\n\n", baseline.GoroutinesTotal.SampleSize)

	printBaseline(a.Stdout, "Goroutines Total", baseline.GoroutinesTotal)
	printBaseline(a.Stdout, "Goroutines Waiting", baseline.GoroutinesWaiting)
	printBaseline(a.Stdout, "Heap Alloc (bytes)", baseline.HeapAllocBytes)
	printBaseline(a.Stdout, "Heap Objects", baseline.HeapObjects)

	fmt.Fprintln(a.Stdout)
	fmt.Fprintln(a.Stdout, "These baselines are used by the diagnostic engine to detect anomalies.")
	fmt.Fprintln(a.Stdout, "Metrics deviating >2 standard deviations from baseline will trigger warnings.")

	return 0
}

func printBaseline(w interface{ Write([]byte) (int, error) }, name string, b analyzer.MetricBaseline) {
	fmt.Fprintf(w, "%s:\n", name)
	fmt.Fprintf(w, "  Mean:     %.2f\n", b.Mean)
	fmt.Fprintf(w, "  Std Dev:  %.2f\n", b.StdDev)
	fmt.Fprintf(w, "  Range:    [%.2f, %.2f]\n", b.Min, b.Max)
	fmt.Fprintf(w, "  Samples:  %d\n\n", b.SampleSize)
}
