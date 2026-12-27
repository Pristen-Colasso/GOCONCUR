package analyzer

import (
	"fmt"
	"sort"

	"github.com/Pristen-Colasso/GOCONCUR/internal/model"
)

// ============================================================================
// Rule 1: Sustained Goroutine Growth
// ============================================================================

type SustainedGoroutineGrowthRule struct {
	MinSnapshots      int
	MinGrowthPercent  float64
	MinGrowthAbsolute int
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

func (r *SustainedGoroutineGrowthRule) Evaluate(snapshots []*model.SnapshotView) ([]model.Finding, error) {
	r.defaults()

	if len(snapshots) < r.MinSnapshots {
		return nil, nil
	}

	sorted := make([]*model.SnapshotView, len(snapshots))
	copy(sorted, snapshots)
	sort.Slice(sorted, func(i, j int) bool {
		return sorted[i].Timestamp.Before(sorted[j].Timestamp)
	})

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

	first := counts[0]
	last := counts[len(counts)-1]
	absoluteGrowth := last - first
	percentGrowth := 0.0
	if first > 0 {
		percentGrowth = (float64(absoluteGrowth) / float64(first)) * 100
	}

	if float64(absoluteGrowth) < float64(r.MinGrowthAbsolute) && percentGrowth < r.MinGrowthPercent {
		return nil, nil
	}

	id, err := generateFindingID()
	if err != nil {
		return nil, err
	}

	finding := model.Finding{
		ID:         id,
		Title:      "Sustained goroutine growth detected",
		Severity:   model.SeverityWarning,
		Confidence: model.ConfidenceHigh,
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

	return []model.Finding{finding}, nil
}

// ============================================================================
// Rule 2: Growing Stack Signature
// ============================================================================

type GrowingStackSignatureRule struct {
	MinAbsoluteGrowth int
	MinPercentGrowth  float64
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

func (r *GrowingStackSignatureRule) Evaluate(snapshots []*model.SnapshotView) ([]model.Finding, error) {
	r.defaults()

	if len(snapshots) < 2 {
		return nil, nil
	}

	sorted := make([]*model.SnapshotView, len(snapshots))
	copy(sorted, snapshots)
	sort.Slice(sorted, func(i, j int) bool {
		return sorted[i].Timestamp.Before(sorted[j].Timestamp)
	})

	sigCounts := make(map[string][]int)
	for _, s := range sorted {
		for _, sig := range s.AnalyzedStacks {
			sigCounts[sig.ID] = append(sigCounts[sig.ID], sig.Count)
		}
	}

	var findings []model.Finding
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

		var frames []model.StackFrame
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

		finding := model.Finding{
			ID:         id,
			Title:      fmt.Sprintf("Stack signature growing: %s", topFunc),
			Severity:   model.SeverityWarning,
			Confidence: model.ConfidenceMedium,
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

type HighWaitingRatioRule struct {
	MinWaitingPercent  float64
	MinTotalGoroutines int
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

func (r *HighWaitingRatioRule) Evaluate(snapshots []*model.SnapshotView) ([]model.Finding, error) {
	r.defaults()

	if len(snapshots) == 0 {
		return nil, nil
	}

	latest := snapshots[len(snapshots)-1]
	if latest.Runtime == nil {
		return nil, nil
	}

	total := latest.Runtime.GoroutinesTotal
	waiting := latest.Runtime.GoroutinesWaiting

	if total < r.MinTotalGoroutines {
		return nil, nil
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

	finding := model.Finding{
		ID:         id,
		Title:      "High percentage of goroutines in waiting state",
		Severity:   model.SeverityInfo,
		Confidence: model.ConfidenceMedium,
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

	return []model.Finding{finding}, nil
}

// ============================================================================
// Rule 4: New Stack Signatures
// ============================================================================

type NewStackSignaturesRule struct {
	MinCountThreshold int
}

func (r *NewStackSignaturesRule) Name() string {
	return "new_stack_signatures"
}

func (r *NewStackSignaturesRule) defaults() {
	if r.MinCountThreshold == 0 {
		r.MinCountThreshold = 5
	}
}

func (r *NewStackSignaturesRule) Evaluate(snapshots []*model.SnapshotView) ([]model.Finding, error) {
	r.defaults()

	if len(snapshots) < 2 {
		return nil, nil
	}

	sorted := make([]*model.SnapshotView, len(snapshots))
	copy(sorted, snapshots)
	sort.Slice(sorted, func(i, j int) bool {
		return sorted[i].Timestamp.Before(sorted[j].Timestamp)
	})

	earlierSigs := make(map[string]bool)
	for i := 0; i < len(sorted)-1; i++ {
		for _, sig := range sorted[i].AnalyzedStacks {
			earlierSigs[sig.ID] = true
		}
	}

	latest := sorted[len(sorted)-1]
	var newSigs []model.StackSignature
	for _, sig := range latest.AnalyzedStacks {
		if !earlierSigs[sig.ID] && sig.Count >= r.MinCountThreshold {
			newSigs = append(newSigs, sig)
		}
	}

	if len(newSigs) == 0 {
		return nil, nil
	}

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

	finding := model.Finding{
		ID:         id,
		Title:      fmt.Sprintf("%d new stack signatures detected", len(newSigs)),
		Severity:   model.SeverityInfo,
		Confidence: model.ConfidenceHigh,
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

	return []model.Finding{finding}, nil
}

// ============================================================================
// Rule 5: High Mutex Contention (NEW in Phase 7)
// ============================================================================

// MutexContentionRule detects high mutex contention at specific code locations.
type MutexContentionRule struct {
	MinContentionEvents int // Minimum contention events to flag (default: 100)
}

func (r *MutexContentionRule) Name() string {
	return "high_mutex_contention"
}

func (r *MutexContentionRule) defaults() {
	if r.MinContentionEvents == 0 {
		r.MinContentionEvents = 100
	}
}

func (r *MutexContentionRule) Evaluate(snapshots []*model.SnapshotView) ([]model.Finding, error) {
	r.defaults()

	if len(snapshots) == 0 {
		return nil, nil
	}

	latest := snapshots[len(snapshots)-1]
	if len(latest.MutexContentions) == 0 {
		return nil, nil
	}

	// Find hotspots with high contention
	var hotspots []model.MutexContention
	for _, c := range latest.MutexContentions {
		if c.Count >= r.MinContentionEvents {
			hotspots = append(hotspots, c)
		}
	}

	if len(hotspots) == 0 {
		return nil, nil
	}

	// Sort by contention count descending
	sort.Slice(hotspots, func(i, j int) bool {
		return hotspots[i].Count > hotspots[j].Count
	})

	var evidence []string
	var sigIDs []string
	for _, h := range hotspots {
		topFunc := "unknown"
		if len(h.Frames) > 0 {
			topFunc = h.Frames[0].Function
		}
		evidence = append(evidence, fmt.Sprintf("Contention hotspot %s (%s): %d events", shortSignatureID(h.ID), topFunc, h.Count))
		sigIDs = append(sigIDs, h.ID)
	}

	id, err := generateFindingID()
	if err != nil {
		return nil, err
	}

	topFunc := "unknown"
	if len(hotspots[0].Frames) > 0 {
		topFunc = hotspots[0].Frames[0].Function
	}

	finding := model.Finding{
		ID:         id,
		Title:      fmt.Sprintf("High mutex contention detected at %s", topFunc),
		Severity:   model.SeverityWarning,
		Confidence: model.ConfidenceHigh,
		Description: fmt.Sprintf(
			"Detected %d mutex contention hotspot(s) with %d or more contention events. The most contended location is %s with %d events.",
			len(hotspots), r.MinContentionEvents, topFunc, hotspots[0].Count,
		),
		WhyItMatters:           "High mutex contention indicates that multiple goroutines are competing for the same locks, which can severely limit concurrency and degrade performance. This often points to overly coarse-grained locking or critical sections that are too long.",
		Evidence:               evidence,
		SnapshotIDs:            []string{latest.ID},
		RelatedSignatureIDs:    sigIDs,
		SuggestedInvestigation: "Inspect the mutex contention hotspots to identify which locks are most contended. Consider: (1) Reducing critical section duration, (2) Using finer-grained locks, (3) Employing lock-free data structures, (4) Using sync.RWMutex for read-heavy workloads. Profile the application under realistic load to ensure the contention is representative.",
		Limitations:            "Mutex profiling is sampling-based and may not capture all contention events. The reported counts are estimates. Additionally, some contention may be unavoidable in highly concurrent applications. Correlate with application performance metrics to determine actual impact.",
		RuleName:               r.Name(),
		Timestamp:              latest.Timestamp,
	}

	return []model.Finding{finding}, nil
}

// ============================================================================
// Rule 6: High Blocking Time (NEW in Phase 7)
// ============================================================================

// BlockContentionRule detects high blocking time at specific code locations.
type BlockContentionRule struct {
	MinBlockDurationNanos int64 // Minimum blocking duration to flag (default: 10ms = 10,000,000 ns)
}

func (r *BlockContentionRule) Name() string {
	return "high_blocking_time"
}

func (r *BlockContentionRule) defaults() {
	if r.MinBlockDurationNanos == 0 {
		r.MinBlockDurationNanos = 10_000_000 // 10ms
	}
}

func (r *BlockContentionRule) Evaluate(snapshots []*model.SnapshotView) ([]model.Finding, error) {
	r.defaults()

	if len(snapshots) == 0 {
		return nil, nil
	}

	latest := snapshots[len(snapshots)-1]
	if len(latest.BlockContentions) == 0 {
		return nil, nil
	}

	// Find hotspots with high blocking time
	var hotspots []model.BlockContention
	for _, c := range latest.BlockContentions {
		if c.DurationNanos >= r.MinBlockDurationNanos {
			hotspots = append(hotspots, c)
		}
	}

	if len(hotspots) == 0 {
		return nil, nil
	}

	// Sort by duration descending
	sort.Slice(hotspots, func(i, j int) bool {
		return hotspots[i].DurationNanos > hotspots[j].DurationNanos
	})

	var evidence []string
	var sigIDs []string
	for _, h := range hotspots {
		topFunc := "unknown"
		if len(h.Frames) > 0 {
			topFunc = h.Frames[0].Function
		}
		durationMs := float64(h.DurationNanos) / 1_000_000
		evidence = append(evidence, fmt.Sprintf("Blocking hotspot %s (%s): %.2f ms", shortSignatureID(h.ID), topFunc, durationMs))
		sigIDs = append(sigIDs, h.ID)
	}

	id, err := generateFindingID()
	if err != nil {
		return nil, err
	}

	topFunc := "unknown"
	if len(hotspots[0].Frames) > 0 {
		topFunc = hotspots[0].Frames[0].Function
	}
	durationMs := float64(hotspots[0].DurationNanos) / 1_000_000

	finding := model.Finding{
		ID:         id,
		Title:      fmt.Sprintf("High blocking time detected at %s", topFunc),
		Severity:   model.SeverityWarning,
		Confidence: model.ConfidenceHigh,
		Description: fmt.Sprintf(
			"Detected %d blocking hotspot(s) with %.2f ms or more total blocking time. The most blocked location is %s with %.2f ms total.",
			len(hotspots), float64(r.MinBlockDurationNanos)/1_000_000, topFunc, durationMs,
		),
		WhyItMatters:           "High blocking time indicates that goroutines are spending significant time waiting on operations (channels, I/O, mutexes, etc.). This can reduce throughput and increase latency. Identifying blocking hotspots helps optimize critical paths.",
		Evidence:               evidence,
		SnapshotIDs:            []string{latest.ID},
		RelatedSignatureIDs:    sigIDs,
		SuggestedInvestigation: "Inspect the blocking hotspots to understand what operations are causing delays. Common causes include: (1) Slow I/O operations, (2) Channel contention, (3) Network latency, (4) Database queries. Consider: using timeouts, batching operations, async patterns, or optimizing the underlying resource. Profile under realistic load conditions.",
		Limitations:            "Block profiling is sampling-based and reports cumulative blocking time, not instantaneous state. The reported durations are totals since profiling was enabled. Some blocking is unavoidable (e.g., waiting for network responses). Correlate with application latency metrics to determine actual user impact.",
		RuleName:               r.Name(),
		Timestamp:              latest.Timestamp,
	}

	return []model.Finding{finding}, nil
}

func shortSignatureID(id string) string {
	if len(id) > 8 {
		return id[:8]
	}
	return id
}

// ============================================================================
// Rule 7: Worker Pool Saturation (NEW in Phase 11)
// ============================================================================

// WorkerPoolSaturationRule detects when a worker pool's queue is consistently
// high relative to its active workers, indicating a bottleneck.
type WorkerPoolSaturationRule struct {
	MinQueueDepth         int     // Minimum queued tasks to flag (default: 10)
	MinQueueToWorkerRatio float64 // Minimum ratio of queued/active to flag (default: 5.0)
}

func (r *WorkerPoolSaturationRule) Name() string {
	return "worker_pool_saturation"
}

func (r *WorkerPoolSaturationRule) defaults() {
	if r.MinQueueDepth == 0 {
		r.MinQueueDepth = 10
	}
	if r.MinQueueToWorkerRatio == 0 {
		r.MinQueueToWorkerRatio = 5.0
	}
}

func (r *WorkerPoolSaturationRule) Evaluate(snapshots []*model.SnapshotView) ([]model.Finding, error) {
	r.defaults()

	if len(snapshots) == 0 {
		return nil, nil
	}

	latest := snapshots[len(snapshots)-1]
	if latest.AppMetrics == nil || len(latest.AppMetrics.WorkerPools) == 0 {
		return nil, nil // No app metrics to analyze
	}

	var saturatedPools []model.WorkerPoolMetrics
	for _, pool := range latest.AppMetrics.WorkerPools {
		if pool.QueuedTasks >= r.MinQueueDepth {
			ratio := 0.0
			if pool.ActiveWorkers > 0 {
				ratio = float64(pool.QueuedTasks) / float64(pool.ActiveWorkers)
			}
			if ratio >= r.MinQueueToWorkerRatio {
				saturatedPools = append(saturatedPools, *pool)
			}
		}
	}

	if len(saturatedPools) == 0 {
		return nil, nil
	}

	// Sort by queue depth descending
	sort.Slice(saturatedPools, func(i, j int) bool {
		return saturatedPools[i].QueuedTasks > saturatedPools[j].QueuedTasks
	})

	var evidence []string
	for _, pool := range saturatedPools {
		ratio := 0.0
		if pool.ActiveWorkers > 0 {
			ratio = float64(pool.QueuedTasks) / float64(pool.ActiveWorkers)
		}
		evidence = append(evidence, fmt.Sprintf("Pool '%s': %d queued, %d active (ratio: %.1f)",
			pool.Name, pool.QueuedTasks, pool.ActiveWorkers, ratio))
	}

	id, err := generateFindingID()
	if err != nil {
		return nil, err
	}

	finding := model.Finding{
		ID:         id,
		Title:      fmt.Sprintf("Worker pool saturation detected (%d pools)", len(saturatedPools)),
		Severity:   model.SeverityHigh,
		Confidence: model.ConfidenceHigh,
		Description: fmt.Sprintf(
			"Detected %d worker pool(s) where the queued task depth is consistently high relative to active workers.",
			len(saturatedPools),
		),
		WhyItMatters:           "When a worker pool's queue grows faster than workers can process tasks, it indicates a bottleneck. This leads to increased latency, potential memory growth from queued items, and eventual system degradation.",
		Evidence:               evidence,
		SnapshotIDs:            []string{latest.ID},
		SuggestedInvestigation: "1. Check if the task production rate has suddenly increased. 2. Profile the worker function to see if task processing time has increased (e.g., slow database queries). 3. Consider scaling the number of workers or implementing backpressure to the task producer.",
		Limitations:            "This rule evaluates a single snapshot. A temporary spike in queue depth is normal during load bursts. Correlate with historical snapshots to confirm sustained saturation.",
		RuleName:               r.Name(),
		Timestamp:              latest.Timestamp,
	}

	return []model.Finding{finding}, nil
}
