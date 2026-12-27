package snapshot

import (
	"fmt"
	"sort"
	"time"

	"github.com/Pristen-Colasso/GOCONCUR/internal/analyzer"
	"github.com/Pristen-Colasso/GOCONCUR/internal/model"
)

type Comparison struct {
	SnapshotAID string
	SnapshotBID string
	TimestampA  time.Time
	TimestampB  time.Time

	RuntimeDiff   RuntimeMetricsDiff
	GoroutineDiff GoroutineDiff
	ProfileDiff   ProfileDiff
	MutexDiff     ContentionDiff // Phase 7
	BlockDiff     ContentionDiff // Phase 7
}

type RuntimeMetricsDiff struct {
	GoroutinesTotalDelta    int
	GoroutinesRunnableDelta int
	GoroutinesRunningDelta  int
	GoroutinesWaitingDelta  int
	HeapAllocBytesDelta     int64
	HeapObjectsDelta        int64
}

type GoroutineDiff struct {
	TotalDelta int
}

type ProfileDiff struct {
	ProfileAMissing   bool
	ProfileBMissing   bool
	UniqueStacksA     int
	UniqueStacksB     int
	UniqueStacksDelta int
	SignatureDiffs    []SignatureDiff
}

// ContentionDiff holds comparison results for mutex or block contentions (Phase 7)
type ContentionDiff struct {
	ProfileAMissing  bool
	ProfileBMissing  bool
	UniqueSitesA     int
	UniqueSitesB     int
	UniqueSitesDelta int
	ContentionDiffs  []ContentionSiteDiff
}

type SignatureDiff struct {
	SignatureID string
	CountA      int
	CountB      int
	Delta       int
	Frames      []model.StackFrame
	Status      string
}

// ContentionSiteDiff holds comparison for a single contention site (Phase 7)
type ContentionSiteDiff struct {
	SiteID string
	ValueA int64 // Count for mutex, nanos for block
	ValueB int64
	Delta  int64
	Frames []model.StackFrame
	Status string // "new", "disappeared", "increased", "decreased", "unchanged"
}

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

	// Goroutine profile comparison
	signaturesA, signaturesB := a.AnalyzedStacks, b.AnalyzedStacks
	if a.GoroutineProfile == nil {
		c.ProfileDiff.ProfileAMissing = true
	} else {
		var err error
		if signaturesA == nil {
			signaturesA, err = analyzer.ParseGoroutineProfile(a.GoroutineProfile.Data)
			if err != nil {
				return nil, fmt.Errorf("analyze snapshot %q: %w", a.ID, err)
			}
		}
		c.ProfileDiff.UniqueStacksA = len(signaturesA)
	}

	if b.GoroutineProfile == nil {
		c.ProfileDiff.ProfileBMissing = true
	} else {
		var err error
		if signaturesB == nil {
			signaturesB, err = analyzer.ParseGoroutineProfile(b.GoroutineProfile.Data)
			if err != nil {
				return nil, fmt.Errorf("analyze snapshot %q: %w", b.ID, err)
			}
		}
		c.ProfileDiff.UniqueStacksB = len(signaturesB)
	}

	if !c.ProfileDiff.ProfileAMissing && !c.ProfileDiff.ProfileBMissing {
		c.ProfileDiff.UniqueStacksDelta = c.ProfileDiff.UniqueStacksB - c.ProfileDiff.UniqueStacksA
		c.ProfileDiff.SignatureDiffs = compareSignatures(signaturesA, signaturesB)
	}

	// Mutex profile comparison (Phase 7)
	c.MutexDiff = compareMutexContentions(a.MutexContentions, b.MutexContentions, a.MutexProfile == nil, b.MutexProfile == nil)

	// Block profile comparison (Phase 7)
	c.BlockDiff = compareBlockContentions(a.BlockContentions, b.BlockContentions, a.BlockProfile == nil, b.BlockProfile == nil)

	return c, nil
}

func compareSignatures(a, b []model.StackSignature) []SignatureDiff {
	mapA := make(map[string]int)
	mapB := make(map[string]int)
	framesMap := make(map[string][]model.StackFrame)

	for _, sig := range a {
		mapA[sig.ID] = sig.Count
		framesMap[sig.ID] = sig.Frames
	}
	for _, sig := range b {
		mapB[sig.ID] = sig.Count
		if _, ok := framesMap[sig.ID]; !ok {
			framesMap[sig.ID] = sig.Frames
		}
	}

	var diffs []SignatureDiff
	allIDs := make(map[string]bool)
	for id := range mapA {
		allIDs[id] = true
	}
	for id := range mapB {
		allIDs[id] = true
	}

	for id := range allIDs {
		countA := mapA[id]
		countB := mapB[id]
		delta := countB - countA

		status := "unchanged"
		if countA == 0 {
			status = "new"
		} else if countB == 0 {
			status = "disappeared"
		} else if delta > 0 {
			status = "grew"
		} else if delta < 0 {
			status = "shrank"
		}

		diffs = append(diffs, SignatureDiff{
			SignatureID: id,
			CountA:      countA,
			CountB:      countB,
			Delta:       delta,
			Frames:      framesMap[id],
			Status:      status,
		})
	}

	sort.Slice(diffs, func(i, j int) bool {
		if diffs[i].Status == "new" && diffs[j].Status != "new" {
			return true
		}
		if diffs[j].Status == "new" && diffs[i].Status != "new" {
			return false
		}
		if diffs[i].Status == "grew" && diffs[j].Status != "grew" {
			return true
		}
		if diffs[j].Status == "grew" && diffs[i].Status != "grew" {
			return false
		}

		absI := diffs[i].Delta
		if absI < 0 {
			absI = -absI
		}
		absJ := diffs[j].Delta
		if absJ < 0 {
			absJ = -absJ
		}
		return absI > absJ
	})

	return diffs
}

// compareMutexContentions compares mutex contention sites between snapshots (Phase 7)
func compareMutexContentions(a, b []model.MutexContention, aMissing, bMissing bool) ContentionDiff {
	diff := ContentionDiff{
		ProfileAMissing: aMissing,
		ProfileBMissing: bMissing,
	}

	if aMissing {
		diff.UniqueSitesA = 0
	} else {
		diff.UniqueSitesA = len(a)
	}

	if bMissing {
		diff.UniqueSitesB = 0
	} else {
		diff.UniqueSitesB = len(b)
	}

	if !aMissing && !bMissing {
		diff.UniqueSitesDelta = diff.UniqueSitesB - diff.UniqueSitesA
		diff.ContentionDiffs = compareContentionSites(a, b)
	}

	return diff
}

// compareBlockContentions compares block contention sites between snapshots (Phase 7)
func compareBlockContentions(a, b []model.BlockContention, aMissing, bMissing bool) ContentionDiff {
	diff := ContentionDiff{
		ProfileAMissing: aMissing,
		ProfileBMissing: bMissing,
	}

	if aMissing {
		diff.UniqueSitesA = 0
	} else {
		diff.UniqueSitesA = len(a)
	}

	if bMissing {
		diff.UniqueSitesB = 0
	} else {
		diff.UniqueSitesB = len(b)
	}

	if !aMissing && !bMissing {
		diff.UniqueSitesDelta = diff.UniqueSitesB - diff.UniqueSitesA
		diff.ContentionDiffs = compareBlockContentionSites(a, b)
	}

	return diff
}

// compareContentionSites compares mutex contention sites (Phase 7)
func compareContentionSites(a, b []model.MutexContention) []ContentionSiteDiff {
	mapA := make(map[string]int64)
	mapB := make(map[string]int64)
	framesMap := make(map[string][]model.StackFrame)

	for _, c := range a {
		mapA[c.ID] = int64(c.Count)
		framesMap[c.ID] = c.Frames
	}
	for _, c := range b {
		mapB[c.ID] = int64(c.Count)
		if _, ok := framesMap[c.ID]; !ok {
			framesMap[c.ID] = c.Frames
		}
	}

	var diffs []ContentionSiteDiff
	allIDs := make(map[string]bool)
	for id := range mapA {
		allIDs[id] = true
	}
	for id := range mapB {
		allIDs[id] = true
	}

	for id := range allIDs {
		valueA := mapA[id]
		valueB := mapB[id]
		delta := valueB - valueA

		status := "unchanged"
		if valueA == 0 {
			status = "new"
		} else if valueB == 0 {
			status = "disappeared"
		} else if delta > 0 {
			status = "increased"
		} else if delta < 0 {
			status = "decreased"
		}

		diffs = append(diffs, ContentionSiteDiff{
			SiteID: id,
			ValueA: valueA,
			ValueB: valueB,
			Delta:  delta,
			Frames: framesMap[id],
			Status: status,
		})
	}

	sort.Slice(diffs, func(i, j int) bool {
		if diffs[i].Status == "new" && diffs[j].Status != "new" {
			return true
		}
		if diffs[j].Status == "new" && diffs[i].Status != "new" {
			return false
		}

		absI := diffs[i].Delta
		if absI < 0 {
			absI = -absI
		}
		absJ := diffs[j].Delta
		if absJ < 0 {
			absJ = -absJ
		}
		return absI > absJ
	})

	return diffs
}

// compareBlockContentionSites compares block contention sites (Phase 7)
func compareBlockContentionSites(a, b []model.BlockContention) []ContentionSiteDiff {
	mapA := make(map[string]int64)
	mapB := make(map[string]int64)
	framesMap := make(map[string][]model.StackFrame)

	for _, c := range a {
		mapA[c.ID] = c.DurationNanos
		framesMap[c.ID] = c.Frames
	}
	for _, c := range b {
		mapB[c.ID] = c.DurationNanos
		if _, ok := framesMap[c.ID]; !ok {
			framesMap[c.ID] = c.Frames
		}
	}

	var diffs []ContentionSiteDiff
	allIDs := make(map[string]bool)
	for id := range mapA {
		allIDs[id] = true
	}
	for id := range mapB {
		allIDs[id] = true
	}

	for id := range allIDs {
		valueA := mapA[id]
		valueB := mapB[id]
		delta := valueB - valueA

		status := "unchanged"
		if valueA == 0 {
			status = "new"
		} else if valueB == 0 {
			status = "disappeared"
		} else if delta > 0 {
			status = "increased"
		} else if delta < 0 {
			status = "decreased"
		}

		diffs = append(diffs, ContentionSiteDiff{
			SiteID: id,
			ValueA: valueA,
			ValueB: valueB,
			Delta:  delta,
			Frames: framesMap[id],
			Status: status,
		})
	}

	sort.Slice(diffs, func(i, j int) bool {
		if diffs[i].Status == "new" && diffs[j].Status != "new" {
			return true
		}
		if diffs[j].Status == "new" && diffs[i].Status != "new" {
			return false
		}

		absI := diffs[i].Delta
		if absI < 0 {
			absI = -absI
		}
		absJ := diffs[j].Delta
		if absJ < 0 {
			absJ = -absJ
		}
		return absI > absJ
	})

	return diffs
}
