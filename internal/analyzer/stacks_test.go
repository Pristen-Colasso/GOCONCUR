package analyzer

import (
	"bytes"
	"runtime/pprof"
	"testing"
)

func TestParseGoroutineProfile(t *testing.T) {
	var buf bytes.Buffer
	profile := pprof.Lookup("goroutine")
	if profile == nil {
		t.Fatal("goroutine profile not found")
	}
	if err := profile.WriteTo(&buf, 1); err != nil {
		t.Fatalf("write goroutine profile: %v", err)
	}

	signatures, err := ParseGoroutineProfile(buf.Bytes())
	if err != nil {
		t.Fatalf("ParseGoroutineProfile failed: %v", err)
	}
	if len(signatures) == 0 {
		t.Fatal("expected at least one stack signature")
	}

	totalGoroutines := 0
	for _, signature := range signatures {
		totalGoroutines += signature.Count
		if signature.ID == "" {
			t.Error("expected signature ID to be non-empty")
		}
		if len(signature.Frames) == 0 {
			t.Error("expected at least one frame in signature")
		}
	}
	if totalGoroutines == 0 {
		t.Error("expected total goroutine count > 0")
	}
}

func TestParseGoroutineProfileNormalizesAndAggregates(t *testing.T) {
	profile := []byte("goroutine profile: total 5\n" +
		"2 @ 0x123\n" +
		"#\t0x123\tmain.worker+0x10\t/app/main.go:12\n" +
		"\n" +
		"3 @ 0x456\n" +
		"#\t0x456\tmain.worker+0x20\t/app/main.go:14\n")

	signatures, err := ParseGoroutineProfile(profile)
	if err != nil {
		t.Fatalf("ParseGoroutineProfile failed: %v", err)
	}
	if len(signatures) != 1 {
		t.Fatalf("expected one normalized signature, got %d", len(signatures))
	}
	if signatures[0].Count != 5 {
		t.Errorf("expected aggregated count 5, got %d", signatures[0].Count)
	}
	if signatures[0].Frames[0].Function != "main.worker" {
		t.Errorf("expected normalized function main.worker, got %q", signatures[0].Frames[0].Function)
	}
}

func TestParseGoroutineProfileRejectsStackWithoutFrames(t *testing.T) {
	_, err := ParseGoroutineProfile([]byte("goroutine profile: total 1\n1 @ 0x123\n"))
	if err == nil {
		t.Fatal("expected an error for a stack group without frames")
	}
}

func TestParseGoroutineProfileDoesNotSkipAdjacentGroups(t *testing.T) {
	profile := []byte("1 @ 0x123\n" +
		"#\t0x123\tmain.first\t/app/main.go:1\n" +
		"2 @ 0x456\n" +
		"#\t0x456\tmain.second\t/app/main.go:2\n")

	signatures, err := ParseGoroutineProfile(profile)
	if err != nil {
		t.Fatalf("ParseGoroutineProfile failed: %v", err)
	}
	if len(signatures) != 2 {
		t.Fatalf("expected 2 stack signatures, got %d", len(signatures))
	}
}
