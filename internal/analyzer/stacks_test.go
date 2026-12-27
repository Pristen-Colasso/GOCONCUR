package analyzer

import (
	"bytes"
	"runtime/pprof"
	"testing"
)

func TestParseGoroutineProfile(t *testing.T) {
	var buf bytes.Buffer
	prof := pprof.Lookup("goroutine")
	if err := prof.WriteTo(&buf, 1); err != nil {
		t.Fatalf("failed to get profile: %v", err)
	}

	sigs, err := ParseGoroutineProfile(buf.Bytes())
	if err != nil {
		t.Fatalf("ParseGoroutineProfile failed: %v", err)
	}

	if len(sigs) == 0 {
		t.Fatal("expected at least one stack signature")
	}

	totalGoroutines := 0
	for _, sig := range sigs {
		totalGoroutines += sig.Count
		if sig.ID == "" {
			t.Error("expected signature ID to be non-empty")
		}
		if len(sig.Frames) == 0 {
			t.Error("expected at least one frame in signature")
		}
	}

	if totalGoroutines == 0 {
		t.Error("expected total goroutine count > 0")
	}
}

func TestParseMutexProfile(t *testing.T) {
	// Test with synthetic data since mutex profile may be empty
	data := []byte(`--- mutex:
cycles/second=1000000000
sampling period=1
45 @ 0x45f8c6 0x45f9a3
#	0x45f9a2	sync.(*Mutex).Lock	/usr/local/go/src/sync/mutex.go:100
#	0x45f8c5	main.criticalSection	/app/main.go:50

23 @ 0x45f8c7 0x45f9a4
#	0x45f9a3	sync.(*Mutex).Lock	/usr/local/go/src/sync/mutex.go:100
#	0x45f8c6	main.anotherSection	/app/main.go:75
`)

	contentions, err := ParseMutexProfile(data)
	if err != nil {
		t.Fatalf("ParseMutexProfile failed: %v", err)
	}

	if len(contentions) != 2 {
		t.Errorf("expected 2 contentions, got %d", len(contentions))
	}

	if contentions[0].Count != 45 {
		t.Errorf("expected count 45, got %d", contentions[0].Count)
	}

	if contentions[0].ID == "" {
		t.Error("expected non-empty ID")
	}

	if len(contentions[0].Frames) == 0 {
		t.Error("expected frames to be parsed")
	}
}

func TestParseBlockProfile(t *testing.T) {
	data := []byte(`--- block:
cycles/second=1000000000
sampling period=0
1500000 @ 0x45f8c6 0x45f9a3
#	0x45f9a2	runtime.gopark	/usr/local/go/src/runtime/proc.go:399
#	0x45f8c5	main.slowOperation	/app/main.go:100

2300000 @ 0x45f8c7 0x45f9a4
#	0x45f9a3	runtime.gopark	/usr/local/go/src/runtime/proc.go:399
#	0x45f8c6	main.anotherSlowOp	/app/main.go:150
`)

	contentions, err := ParseBlockProfile(data)
	if err != nil {
		t.Fatalf("ParseBlockProfile failed: %v", err)
	}

	if len(contentions) != 2 {
		t.Errorf("expected 2 contentions, got %d", len(contentions))
	}

	if contentions[0].DurationNanos != 1500000 {
		t.Errorf("expected duration 1500000, got %d", contentions[0].DurationNanos)
	}

	if contentions[0].ID == "" {
		t.Error("expected non-empty ID")
	}
}

func TestParseMutexProfile_Empty(t *testing.T) {
	data := []byte(`--- mutex:
cycles/second=1000000000
`)

	contentions, err := ParseMutexProfile(data)
	if err != nil {
		t.Fatalf("ParseMutexProfile failed: %v", err)
	}

	if len(contentions) != 0 {
		t.Errorf("expected 0 contentions for empty profile, got %d", len(contentions))
	}
}
