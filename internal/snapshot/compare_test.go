package snapshot

import (
	"testing"
	"time"

	"github.com/Pristen-Colasso/GOCONCUR/internal/analyzer"
	"github.com/Pristen-Colasso/GOCONCUR/internal/collector"
)

func TestCompare(t *testing.T) {
	a := &Snapshot{
		ID:        "snap-a",
		Timestamp: time.Now().Add(-1 * time.Minute),
		Runtime: &collector.RuntimeMetrics{
			GoroutinesTotal:    10,
			GoroutinesRunnable: 2,
			GoroutinesRunning:  1,
			GoroutinesWaiting:  7,
			HeapAllocBytes:     1000,
			HeapObjects:        100,
		},
		GoroutineProfile: &collector.GoroutineProfile{
			Data: []byte(`goroutine profile: total 10
5 @ 0x402345 0x402345
#	0x402344	main.main	/path/to/main.go:10

5 @ 0x402346 0x402346
#	0x402344	runtime.goexit	/usr/local/go/src/runtime/asm_amd64.s:123
`),
		},
	}

	b := &Snapshot{
		ID:        "snap-b",
		Timestamp: time.Now(),
		Runtime: &collector.RuntimeMetrics{
			GoroutinesTotal:    15,
			GoroutinesRunnable: 3,
			GoroutinesRunning:  2,
			GoroutinesWaiting:  10,
			HeapAllocBytes:     1500,
			HeapObjects:        150,
		},
		GoroutineProfile: &collector.GoroutineProfile{
			Data: []byte(`goroutine profile: total 15
5 @ 0x402345 0x402345
#	0x402344	main.main	/path/to/main.go:10

5 @ 0x402346 0x402346
#	0x402344	runtime.goexit	/usr/local/go/src/runtime/asm_amd64.s:123

5 @ 0x402347 0x402347
#	0x402344	main.worker	/path/to/main.go:20
`),
		},
	}

	c, err := Compare(a, b)
	if err != nil {
		t.Fatalf("Compare failed: %v", err)
	}

	if c.RuntimeDiff.GoroutinesTotalDelta != 5 {
		t.Errorf("Expected GoroutinesTotalDelta 5, got %d", c.RuntimeDiff.GoroutinesTotalDelta)
	}

	if c.ProfileDiff.UniqueStacksA != 2 {
		t.Errorf("Expected UniqueStacksA 2, got %d", c.ProfileDiff.UniqueStacksA)
	}

	if c.ProfileDiff.UniqueStacksB != 3 {
		t.Errorf("Expected UniqueStacksB 3, got %d", c.ProfileDiff.UniqueStacksB)
	}

	if c.ProfileDiff.UniqueStacksDelta != 1 {
		t.Errorf("Expected UniqueStacksDelta 1, got %d", c.ProfileDiff.UniqueStacksDelta)
	}

	if len(c.ProfileDiff.SignatureDiffs) != 3 {
		t.Fatalf("Expected 3 signature diffs, got %d", len(c.ProfileDiff.SignatureDiffs))
	}
	if c.ProfileDiff.SignatureDiffs[0].Status != "new" {
		t.Errorf("Expected new signature to sort first, got %q", c.ProfileDiff.SignatureDiffs[0].Status)
	}
	if c.ProfileDiff.SignatureDiffs[0].CountB != 5 {
		t.Errorf("Expected new signature count 5, got %d", c.ProfileDiff.SignatureDiffs[0].CountB)
	}
}

func TestCompare_MissingProfiles(t *testing.T) {
	a := &Snapshot{ID: "a", Timestamp: time.Now()}
	b := &Snapshot{ID: "b", Timestamp: time.Now()}

	c, err := Compare(a, b)
	if err != nil {
		t.Fatalf("Compare failed: %v", err)
	}

	if !c.ProfileDiff.ProfileAMissing || !c.ProfileDiff.ProfileBMissing {
		t.Error("Expected both profiles to be marked as missing")
	}

	if c.ProfileDiff.UniqueStacksDelta != 0 {
		t.Errorf("Expected UniqueStacksDelta 0 when profiles are missing, got %d", c.ProfileDiff.UniqueStacksDelta)
	}
}

func TestCompareSignaturesStatuses(t *testing.T) {
	signature := func(id string, count int) analyzer.StackSignature {
		return analyzer.StackSignature{ID: id, Count: count}
	}
	diffs := compareSignatures(
		[]analyzer.StackSignature{
			signature("grew", 1),
			signature("shrank", 4),
			signature("disappeared", 2),
			signature("unchanged", 3),
		},
		[]analyzer.StackSignature{
			signature("grew", 2),
			signature("shrank", 1),
			signature("new", 1),
			signature("unchanged", 3),
		},
	)

	statuses := make(map[string]string, len(diffs))
	for _, diff := range diffs {
		statuses[diff.SignatureID] = diff.Status
	}
	expected := map[string]string{
		"grew":        "grew",
		"shrank":      "shrank",
		"disappeared": "disappeared",
		"new":         "new",
		"unchanged":   "unchanged",
	}
	for id, status := range expected {
		if statuses[id] != status {
			t.Errorf("signature %q: expected status %q, got %q", id, status, statuses[id])
		}
	}
}
