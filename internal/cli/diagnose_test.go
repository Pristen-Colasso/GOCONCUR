package cli

import (
	"bytes"
	"context"
	"strings"
	"testing"
	"time"

	"github.com/Pristen-Colasso/GOCONCUR/internal/snapshot"
)

func TestDiagnose_NoSnapshots(t *testing.T) {
	tmpDir := t.TempDir()
	var stdout, stderr bytes.Buffer
	app := &App{
		StorageDir: tmpDir,
		Stdout:     &stdout,
		Stderr:     &stderr,
		Version:    "0.1.0-test",
	}

	code := app.runDiagnose(nil)
	if code != 0 {
		t.Fatalf("expected exit code 0 for empty storage, got %d. stderr: %s", code, stderr.String())
	}

	output := stdout.String()
	if !strings.Contains(output, "No snapshots found") {
		t.Errorf("expected 'no snapshots' message, got: %s", output)
	}
}

func TestDiagnose_WithSnapshots(t *testing.T) {
	tmpDir := t.TempDir()
	var stdout, stderr bytes.Buffer
	app := &App{
		StorageDir: tmpDir,
		Stdout:     &stdout,
		Stderr:     &stderr,
		Version:    "0.1.0-test",
	}

	ctx := context.Background()

	// Create 3 snapshots to satisfy minimum snapshot requirements for some rules
	for i := 0; i < 3; i++ {
		snap, err := snapshot.Capture(ctx, "test", "0.1.0")
		if err != nil {
			t.Fatalf("failed to create snapshot: %v", err)
		}
		if err := snapshot.Save(tmpDir, snap); err != nil {
			t.Fatalf("failed to save snapshot: %v", err)
		}
		time.Sleep(20 * time.Millisecond)
	}

	code := app.runDiagnose(nil)
	if code != 0 {
		t.Fatalf("expected exit code 0, got %d. stderr: %s", code, stderr.String())
	}

	output := stdout.String()
	// Should either show findings or "no suspicious patterns"
	if !strings.Contains(output, "finding") && !strings.Contains(output, "No suspicious") {
		t.Errorf("expected findings or clean bill of health, got: %s", output)
	}
	if !strings.Contains(output, "Analyzing") {
		t.Errorf("expected 'Analyzing' message, got: %s", output)
	}
}

func TestDiagnose_WithArgs(t *testing.T) {
	var stdout, stderr bytes.Buffer
	app := &App{
		StorageDir: t.TempDir(),
		Stdout:     &stdout,
		Stderr:     &stderr,
		Version:    "0.1.0-test",
	}

	code := app.runDiagnose([]string{"extra"})
	if code != 2 {
		t.Errorf("expected exit code 2 for extra args, got %d", code)
	}
}
