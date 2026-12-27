package analyzer

import (
	"fmt"
	"sort"

	"github.com/Pristen-Colasso/GOCONCUR/internal/model"
)

// ============================================================================
// Rule 1: Sustained Goroutine Growth
// ============================================================================

// SustainedGoroutineGrowthRule detects when goroutine count has been consistently
// increasing across multiple snapshots without returning to baseline.
type SustainedGoroutineGrowthRule struct {
	MinSnapshots      int     // Minimum number of snapshots to analyze (default: 3)
	MinGrowthPercent  float64 // Minimum growth percentage to flag (default: 20%)
	MinGrowthAbsolute int     // Minimum absolute growth to flag (default: 10)
}

func (r *SustainedGoroutineGrowthRule) Name() string {
	return "sustained_goroutine_growth"
}

func (r *SustainedGoroutineGrowthRule) defaults() {
	if r.MinSnapshots == 0 {
		r.MinSnapshots = 3
	}
	if r.MinGrowthPercent == 0 {
		r.MinGrowthPercent = 20.0
	}
	if r.MinGrowthAbsolute == 0 {
		r.MinGrowthAbsolute = 10
	}
}

func (r *SustainedGoroutineGrowthRule) Evaluate(snapshots []*model.SnapshotView) ([]Finding, error) {
	r.defaults()

	if len(snapshots) < r.MinSnapshots {
		return nil, nil // Not enough data
	}

	// Sort snapshots by timestamp (oldest first)
	sorted := make([]*model.SnapshotView, len(snapshots))
	copy(sorted, snapshots)
	sort.Slice(sorted, func(i, j int) bool {
		return sorted[i].Timestamp.Before(sorted[j].Timestamp)
	})

	// Check for monotonic growth
	var counts []int
	var ids []string
	for _, s := range sorted {
		if s.Runtime == nil {
			continue
		}
		counts = append(counts, s.Runtime.GoroutinesTotal)
		ids = append(ids, s.ID)
	}

	if len(counts) < r.MinSnapshots {
		return nil, nil
	}

	// Check if each snapshot has more goroutines than the previous
	monotonic := true
	for i := 1; i < len(counts); i++ {
		if counts[i] <= counts[i-1] {
			monotonic = false
			break
		}
	}

	if !monotonic {
		return nil, nil
	}

	// Calculate growth
	first := counts[0]
	last := counts[len(counts)-1]
	absoluteGrowth := last - first
	percentGrowth := 0.0
	if first > 0 {
		percentGrowth = (float64(absoluteGrowth) / float64(first)) * 100
	}

	// Check if growth meets thresholds
	if float64(absoluteGrowth) < float64(r.MinGrowthAbsolute) && percentGrowth < r.MinGrowthPercent {
		return nil, nil
	}

	// Generate finding
	id, err := generateFindingID()
	if err != nil {
		return nil, err
	}

	finding := Finding{
		ID:         id,
		Title:      "Sustained goroutine growth detected",
		Severity:   SeverityWarning,
		Confidence: ConfidenceHigh,
		Description: fmt.Sprintf(
			"Goroutine count has increased monotonically across %d snapshots, growing from %d to %d (+%d, +%.1f%%).",
			len(counts), first, last, absoluteGrowth, percentGrowth,
		),
		WhyItMatters: "Persistent goroutine growth may indicate accumulating work or goroutines that are not terminating. This can lead to increased memory usage and potential performance degradation over time.",
		Evidence: []string{
			fmt.Sprintf("Initial goroutine count: %d", first),
			fmt.Sprintf("Final goroutine count: %d", last),
			fmt.Sprintf("Absolute growth: +%d", absoluteGrowth),
			fmt.Sprintf("Percentage growth: +%.1f%%", percentGrowth),
			fmt.Sprintf("Snapshots analyzed: %d", len(counts)),
		},
		SnapshotIDs:            ids,
		SuggestedInvestigation: "Inspect goroutine profiles to identify which stack signatures are growing. Look for patterns where goroutines are created but not terminating, such as blocked channel operations or unclosed resources.",
		Limitations:            "This finding indicates growth but does not prove a leak. Goroutine counts can legitimately increase during load spikes. Correlate with application behavior and check if counts stabilize under steady load.",
		RuleName:               r.Name(),
		Timestamp:              sorted[len(sorted)-1].Timestamp,
	}

	return []Finding{finding}, nil
}

// ============================================================================
// Rule 2: Growing Stack Signature
// ============================================================================

// GrowingStackSignatureRule detects when a specific stack signature's goroutine
// count is increasing significantly across snapshots.
type GrowingStackSignatureRule struct {
	MinAbsoluteGrowth int     // Minimum absolute growth to flag (default: 5)
	MinPercentGrowth  float64 // Minimum percentage growth to flag (default: 100%)
}

func (r *GrowingStackSignatureRule) Name() string {
	return "growing_stack_signature"
}

func (r *GrowingStackSignatureRule) defaults() {
	if r.MinAbsoluteGrowth == 0 {
		r.MinAbsoluteGrowth = 5
	}
	if r.MinPercentGrowth == 0 {
		r.MinPercentGrowth = 100.0
	}
}

func (r *GrowingStackSignatureRule) Evaluate(snapshots []*model.SnapshotView) ([]Finding, error) {
	r.defaults()

	if len(snapshots) < 2 {
		return nil, nil
	}

	// Sort snapshots by timestamp
	sorted := make([]*model.SnapshotView, len(snapshots))
	copy(sorted, snapshots)
	sort.Slice(sorted, func(i, j int) bool {
		return sorted[i].Timestamp.Before(sorted[j].Timestamp)
	})

	// Build a map of signature ID -> counts across snapshots
	sigCounts := make(map[string][]int)
	for _, s := range sorted {
		for _, sig := range s.AnalyzedStacks {
			sigCounts[sig.ID] = append(sigCounts[sig.ID], sig.Count)
		}
	}

	var findings []Finding
	for sigID, counts := range sigCounts {
		if len(counts) < 2 {
			continue
		}

		first := counts[0]
		last := counts[len(counts)-1]
		absoluteGrowth := last - first

		if absoluteGrowth < r.MinAbsoluteGrowth {
			continue
		}

		percentGrowth := 0.0
		if first > 0 {
			percentGrowth = (float64(absoluteGrowth) / float64(first)) * 100
		}

		if percentGrowth < r.MinPercentGrowth && absoluteGrowth < r.MinAbsoluteGrowth {
			continue
		}

		// Find the frames for this signature
		var frames []StackFrame
		for _, s := range sorted {
			for _, sig := range s.AnalyzedStacks {
				if sig.ID == sigID {
					frames = sig.Frames
					break
				}
			}
			if len(frames) > 0 {
				break
			}
		}

		topFunc := "unknown"
		if len(frames) > 0 {
			topFunc = frames[0].Function
		}

		id, err := generateFindingID()
		if err != nil {
			return nil, err
		}

		finding := Finding{
			ID:         id,
			Title:      fmt.Sprintf("Stack signature growing: %s", topFunc),
			Severity:   SeverityWarning,
			Confidence: ConfidenceMedium,
			Description: fmt.Sprintf(
				"Stack signature %s (top function: %s) has grown from %d to %d goroutines (+%d, +%.1f%%) across %d snapshots.",
				shortSignatureID(sigID), topFunc, first, last, absoluteGrowth, percentGrowth, len(counts),
			),
			WhyItMatters: "A growing stack signature indicates that goroutines are accumulating at a specific code location. This often points to a resource leak, blocked operation, or unbounded goroutine creation.",
			Evidence: []string{
				fmt.Sprintf("Signature ID: %s", sigID),
				fmt.Sprintf("Top function: %s", topFunc),
				fmt.Sprintf("Initial count: %d", first),
				fmt.Sprintf("Final count: %d", last),
				fmt.Sprintf("Growth: +%d (+%.1f%%)", absoluteGrowth, percentGrowth),
			},
			SnapshotIDs: func() []string {
				var ids []string
				for _, s := range sorted {
					ids = append(ids, s.ID)
				}
				return ids
			}(),
			RelatedSignatureIDs:    []string{sigID},
			SuggestedInvestigation: fmt.Sprintf("Inspect the full stack trace for signature %s. Look for blocking operations (channel receives, mutex locks, I/O waits) that might prevent goroutines from completing. Check if goroutines are being created in a loop without proper lifecycle management.", shortSignatureID(sigID)),
			Limitations:            "This finding indicates accumulation at a specific code location but does not prove a leak. The goroutines may be legitimately waiting for work or resources. Correlate with application logic to determine if this is expected behavior.",
			RuleName:               r.Name(),
			Timestamp:              sorted[len(sorted)-1].Timestamp,
		}

		findings = append(findings, finding)
	}

	return findings, nil
}

// ============================================================================
// Rule 3: High Waiting Goroutine Ratio
// ============================================================================

// HighWaitingRatioRule detects when a large percentage of goroutines are in a
// waiting state, which may indicate bottlenecks or blocked operations.
type HighWaitingRatioRule struct {
	MinWaitingPercent  float64 // Minimum waiting percentage to flag (default: 80%)
	MinTotalGoroutines int     // Minimum total goroutines to avoid false positives (default: 50)
}

func (r *HighWaitingRatioRule) Name() string {
	return "high_waiting_ratio"
}

func (r *HighWaitingRatioRule) defaults() {
	if r.MinWaitingPercent == 0 {
		r.MinWaitingPercent = 80.0
	}
	if r.MinTotalGoroutines == 0 {
		r.MinTotalGoroutines = 50
	}
}

func (r *HighWaitingRatioRule) Evaluate(snapshots []*model.SnapshotView) ([]Finding, error) {
	r.defaults()

	if len(snapshots) == 0 {
		return nil, nil
	}

	// Use the most recent snapshot
	latest := snapshots[len(snapshots)-1]
	if latest.Runtime == nil {
		return nil, nil
	}

	total := latest.Runtime.GoroutinesTotal
	waiting := latest.Runtime.GoroutinesWaiting

	if total < r.MinTotalGoroutines {
		return nil, nil // Too few goroutines to be meaningful
	}

	waitingPercent := 0.0
	if total > 0 {
		waitingPercent = (float64(waiting) / float64(total)) * 100
	}

	if waitingPercent < r.MinWaitingPercent {
		return nil, nil
	}

	id, err := generateFindingID()
	if err != nil {
		return nil, err
	}

	finding := Finding{
		ID:         id,
		Title:      "High percentage of goroutines in waiting state",
		Severity:   SeverityInfo,
		Confidence: ConfidenceMedium,
		Description: fmt.Sprintf(
			"%.1f%% of goroutines (%d out of %d) are in a waiting state.",
			waitingPercent, waiting, total,
		),
		WhyItMatters: "A high waiting ratio may indicate bottlenecks, blocked operations, or resource contention. While some waiting is normal (e.g., waiting for I/O or work), an unusually high ratio can suggest that goroutines are not making progress.",
		Evidence: []string{
			fmt.Sprintf("Total goroutines: %d", total),
			fmt.Sprintf("Waiting goroutines: %d", waiting),
			fmt.Sprintf("Waiting percentage: %.1f%%", waitingPercent),
		},
		SnapshotIDs:            []string{latest.ID},
		SuggestedInvestigation: "Inspect goroutine profiles to understand what these goroutines are waiting on. Common causes include: blocked channel operations, mutex contention, network I/O waits, or waiting for external resources. Check if this ratio is typical for your application's workload.",
		Limitations:            "A high waiting ratio is not inherently problematic. Many Go applications legitimately have most goroutines waiting (e.g., for HTTP requests, database queries). This finding is informational and should be correlated with application behavior and performance metrics.",
		RuleName:               r.Name(),
		Timestamp:              latest.Timestamp,
	}

	return []Finding{finding}, nil
}

// ============================================================================
// Rule 4: New Stack Signatures
// ============================================================================

// NewStackSignaturesRule detects when new stack signatures appear that weren't
// present in earlier snapshots, especially if they have significant goroutine counts.
type NewStackSignaturesRule struct {
	MinCountThreshold int // Minimum goroutine count for a new signature to be flagged (default: 5)
}

func (r *NewStackSignaturesRule) Name() string {
	return "new_stack_signatures"
}

func (r *NewStackSignaturesRule) defaults() {
	if r.MinCountThreshold == 0 {
		r.MinCountThreshold = 5
	}
}

func (r *NewStackSignaturesRule) Evaluate(snapshots []*model.SnapshotView) ([]Finding, error) {
	r.defaults()

	if len(snapshots) < 2 {
		return nil, nil
	}

	// Sort snapshots by timestamp
	sorted := make([]*model.SnapshotView, len(snapshots))
	copy(sorted, snapshots)
	sort.Slice(sorted, func(i, j int) bool {
		return sorted[i].Timestamp.Before(sorted[j].Timestamp)
	})

	// Collect all signature IDs from earlier snapshots
	earlierSigs := make(map[string]bool)
	for i := 0; i < len(sorted)-1; i++ {
		for _, sig := range sorted[i].AnalyzedStacks {
			earlierSigs[sig.ID] = true
		}
	}

	// Find new signatures in the latest snapshot
	latest := sorted[len(sorted)-1]
	var newSigs []StackSignature
	for _, sig := range latest.AnalyzedStacks {
		if !earlierSigs[sig.ID] && sig.Count >= r.MinCountThreshold {
			newSigs = append(newSigs, sig)
		}
	}

	if len(newSigs) == 0 {
		return nil, nil
	}

	// Build evidence
	var evidence []string
	var sigIDs []string
	for _, sig := range newSigs {
		topFunc := "unknown"
		if len(sig.Frames) > 0 {
			topFunc = sig.Frames[0].Function
		}
		evidence = append(evidence, fmt.Sprintf("New signature %s (%s): %d goroutines", shortSignatureID(sig.ID), topFunc, sig.Count))
		sigIDs = append(sigIDs, sig.ID)
	}

	id, err := generateFindingID()
	if err != nil {
		return nil, err
	}

	finding := Finding{
		ID:         id,
		Title:      fmt.Sprintf("%d new stack signatures detected", len(newSigs)),
		Severity:   SeverityInfo,
		Confidence: ConfidenceHigh,
		Description: fmt.Sprintf(
			"%d new stack signatures appeared in the latest snapshot that were not present in earlier observations.",
			len(newSigs),
		),
		WhyItMatters: "New stack signatures indicate that new code paths are being exercised or new types of goroutines are being created. While this can be normal (e.g., during initialization or load changes), it can also indicate unexpected behavior or resource leaks.",
		Evidence:     evidence,
		SnapshotIDs: func() []string {
			var ids []string
			for _, s := range sorted {
				ids = append(ids, s.ID)
			}
			return ids
		}(),
		RelatedSignatureIDs:    sigIDs,
		SuggestedInvestigation: "Inspect the full stack traces for these new signatures. Determine if they represent expected behavior (e.g., new worker pools, initialization routines) or unexpected goroutine creation. Check if these signatures persist in future snapshots or if they are transient.",
		Limitations:            "New stack signatures are not inherently problematic. Applications often create new types of goroutines during different phases of execution. This finding is informational and should be evaluated in the context of application behavior and deployment changes.",
		RuleName:               r.Name(),
		Timestamp:              latest.Timestamp,
	}

	return []Finding{finding}, nil
}

func shortSignatureID(id string) string {
	if len(id) > 8 {
		return id[:8]
	}
	return id
}
