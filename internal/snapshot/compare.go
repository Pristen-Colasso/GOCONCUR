package snapshot

import (
	"fmt"
	"sort"
	"time"

	"github.com/Pristen-Colasso/GOCONCUR/internal/analyzer"
	"github.com/Pristen-Colasso/GOCONCUR/internal/model"
)

// Comparison holds the result of comparing two snapshots.
// Snapshot A is considered the "older" or "baseline" snapshot,
// and Snapshot B is the "newer" or "current" snapshot.
type Comparison struct {
	SnapshotAID string
	SnapshotBID string
	TimestampA  time.Time
	TimestampB  time.Time

	RuntimeDiff   RuntimeMetricsDiff
	GoroutineDiff GoroutineDiff
	ProfileDiff   ProfileDiff
}

// RuntimeMetricsDiff holds the absolute differences between runtime metrics.
type RuntimeMetricsDiff struct {
	GoroutinesTotalDelta    int
	GoroutinesRunnableDelta int
	GoroutinesRunningDelta  int
	GoroutinesWaitingDelta  int
	HeapAllocBytesDelta     int64
	HeapObjectsDelta        int64
}

// GoroutineDiff holds high-level goroutine count differences.
type GoroutineDiff struct {
	TotalDelta int
}

// ProfileDiff holds differences derived from the goroutine profiles.
type ProfileDiff struct {
	ProfileAMissing   bool
	ProfileBMissing   bool
	UniqueStacksA     int
	UniqueStacksB     int
	UniqueStacksDelta int
	SignatureDiffs    []SignatureDiff
}

// SignatureDiff describes how one normalized stack signature changed.
type SignatureDiff struct {
	SignatureID string
	CountA      int
	CountB      int
	Delta       int
	Frames      []model.StackFrame
	Status      string
}

// Compare calculates the differences between two snapshots.
func Compare(a, b *Snapshot) (*Comparison, error) {
	if a == nil || b == nil {
		return nil, fmt.Errorf("cannot compare nil snapshots")
	}

	c := &Comparison{
		SnapshotAID: a.ID,
		SnapshotBID: b.ID,
		TimestampA:  a.Timestamp,
		TimestampB:  b.Timestamp,
	}

	// 1. Compare Runtime Metrics
	if a.Runtime != nil && b.Runtime != nil {
		c.RuntimeDiff = RuntimeMetricsDiff{
			GoroutinesTotalDelta:    b.Runtime.GoroutinesTotal - a.Runtime.GoroutinesTotal,
			GoroutinesRunnableDelta: b.Runtime.GoroutinesRunnable - a.Runtime.GoroutinesRunnable,
			GoroutinesRunningDelta:  b.Runtime.GoroutinesRunning - a.Runtime.GoroutinesRunning,
			GoroutinesWaitingDelta:  b.Runtime.GoroutinesWaiting - a.Runtime.GoroutinesWaiting,
			HeapAllocBytesDelta:     int64(b.Runtime.HeapAllocBytes) - int64(a.Runtime.HeapAllocBytes),
			HeapObjectsDelta:        int64(b.Runtime.HeapObjects) - int64(a.Runtime.HeapObjects),
		}
		c.GoroutineDiff.TotalDelta = c.RuntimeDiff.GoroutinesTotalDelta
	}

	// 2. Compare Goroutine Profiles
	var signaturesA, signaturesB []model.StackSignature
	if a.GoroutineProfile == nil {
		c.ProfileDiff.ProfileAMissing = true
	} else {
		var err error
		signaturesA, err = analyzedStacks(a)
		if err != nil {
			return nil, fmt.Errorf("analyze snapshot %q: %w", a.ID, err)
		}
		c.ProfileDiff.UniqueStacksA = len(signaturesA)
	}

	if b.GoroutineProfile == nil {
		c.ProfileDiff.ProfileBMissing = true
	} else {
		var err error
		signaturesB, err = analyzedStacks(b)
		if err != nil {
			return nil, fmt.Errorf("analyze snapshot %q: %w", b.ID, err)
		}
		c.ProfileDiff.UniqueStacksB = len(signaturesB)
	}

	if !c.ProfileDiff.ProfileAMissing && !c.ProfileDiff.ProfileBMissing {
		c.ProfileDiff.UniqueStacksDelta = c.ProfileDiff.UniqueStacksB - c.ProfileDiff.UniqueStacksA
		c.ProfileDiff.SignatureDiffs = compareSignatures(signaturesA, signaturesB)
	}

	return c, nil
}

func analyzedStacks(s *Snapshot) ([]model.StackSignature, error) {
	if s.AnalyzedStacks != nil {
		return s.AnalyzedStacks, nil
	}
	return analyzer.ParseGoroutineProfile(s.GoroutineProfile.Data)
}

func compareSignatures(a, b []model.StackSignature) []SignatureDiff {
	countsA, frames := signatureData(a)
	countsB, framesB := signatureData(b)
	for id, stackFrames := range framesB {
		if _, exists := frames[id]; !exists {
			frames[id] = stackFrames
		}
	}

	allIDs := make(map[string]struct{}, len(countsA)+len(countsB))
	for id := range countsA {
		allIDs[id] = struct{}{}
	}
	for id := range countsB {
		allIDs[id] = struct{}{}
	}

	diffs := make([]SignatureDiff, 0, len(allIDs))
	for id := range allIDs {
		countA, countB := countsA[id], countsB[id]
		delta := countB - countA
		status := "unchanged"
		switch {
		case countA == 0:
			status = "new"
		case countB == 0:
			status = "disappeared"
		case delta > 0:
			status = "grew"
		case delta < 0:
			status = "shrank"
		}
		diffs = append(diffs, SignatureDiff{
			SignatureID: id,
			CountA:      countA,
			CountB:      countB,
			Delta:       delta,
			Frames:      frames[id],
			Status:      status,
		})
	}

	sort.Slice(diffs, func(i, j int) bool {
		rank := func(status string) int {
			switch status {
			case "new":
				return 0
			case "grew":
				return 1
			case "disappeared":
				return 2
			case "shrank":
				return 3
			default:
				return 4
			}
		}
		rankI, rankJ := rank(diffs[i].Status), rank(diffs[j].Status)
		if rankI != rankJ {
			return rankI < rankJ
		}
		deltaI, deltaJ := diffs[i].Delta, diffs[j].Delta
		if deltaI < 0 {
			deltaI = -deltaI
		}
		if deltaJ < 0 {
			deltaJ = -deltaJ
		}
		if deltaI != deltaJ {
			return deltaI > deltaJ
		}
		return diffs[i].SignatureID < diffs[j].SignatureID
	})
	return diffs
}

func signatureData(signatures []model.StackSignature) (map[string]int, map[string][]model.StackFrame) {
	counts := make(map[string]int, len(signatures))
	frames := make(map[string][]analyzer.StackFrame, len(signatures))
	for _, signature := range signatures {
		counts[signature.ID] += signature.Count
		if _, exists := frames[signature.ID]; !exists {
			frames[signature.ID] = signature.Frames
		}
	}
	return counts, frames
}
