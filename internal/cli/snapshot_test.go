package cli

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/Pristen-Colasso/GOCONCUR/internal/snapshot"
)

func TestSnapshotCapture(t *testing.T) {
	tmpDir := t.TempDir()
	app := newTestApp()
	app.StorageDir = tmpDir

	code := app.runSnapshotCapture(nil)
	if code != 0 {
		t.Fatalf("expected exit code 0, got %d. stderr: %s", code, app.stderrString())
	}

	output := app.stdoutString()
	if !strings.Contains(output, "Snapshot captured") {
		t.Errorf("expected success message, got: %s", output)
	}
	if !strings.Contains(output, "ID:") {
		t.Error("expected snapshot ID in output")
	}
}

func TestSnapshotCapture_WithArgs(t *testing.T) {
	app := newTestApp()
	code := app.runSnapshotCapture([]string{"extra"})
	if code != 2 {
		t.Errorf("expected exit code 2 for extra args, got %d", code)
	}
}

func TestSnapshotList_Empty(t *testing.T) {
	tmpDir := t.TempDir()
	app := newTestApp()
	app.StorageDir = tmpDir

	code := app.runSnapshotList(nil)
	if code != 0 {
		t.Fatalf("expected exit code 0, got %d", code)
	}

	output := app.stdoutString()
	if !strings.Contains(output, "No snapshots found") {
		t.Errorf("expected 'no snapshots' message, got: %s", output)
	}
}

func TestSnapshotList_WithSnapshots(t *testing.T) {
	tmpDir := t.TempDir()
	app := newTestApp()
	app.StorageDir = tmpDir

	// Create a snapshot first
	ctx := context.Background()
	snap, err := snapshot.Capture(ctx, "test", "0.1.0")
	if err != nil {
		t.Fatalf("failed to create snapshot: %v", err)
	}
	if err := snapshot.Save(tmpDir, snap); err != nil {
		t.Fatalf("failed to save snapshot: %v", err)
	}

	code := app.runSnapshotList(nil)
	if code != 0 {
		t.Fatalf("expected exit code 0, got %d. stderr: %s", code, app.stderrString())
	}

	output := app.stdoutString()
	if !strings.Contains(output, "Found 1 snapshot") {
		t.Errorf("expected 'Found 1 snapshot', got: %s", output)
	}
	if !strings.Contains(output, snap.ID) {
		t.Errorf("expected snapshot ID %s in output, got: %s", snap.ID, output)
	}
}

func TestSnapshotShow(t *testing.T) {
	tmpDir := t.TempDir()
	app := newTestApp()
	app.StorageDir = tmpDir

	ctx := context.Background()
	snap, err := snapshot.Capture(ctx, "test-app", "1.2.3")
	if err != nil {
		t.Fatalf("failed to create snapshot: %v", err)
	}
	if err := snapshot.Save(tmpDir, snap); err != nil {
		t.Fatalf("failed to save snapshot: %v", err)
	}

	code := app.runSnapshotShow([]string{snap.ID})
	if code != 0 {
		t.Fatalf("expected exit code 0, got %d. stderr: %s", code, app.stderrString())
	}

	output := app.stdoutString()
	if !strings.Contains(output, snap.ID) {
		t.Errorf("expected snapshot ID in output")
	}
	if !strings.Contains(output, "test-app") {
		t.Errorf("expected app name in output")
	}
	if !strings.Contains(output, "1.2.3") {
		t.Errorf("expected app version in output")
	}
}

func TestSnapshotShow_NotFound(t *testing.T) {
	tmpDir := t.TempDir()
	app := newTestApp()
	app.StorageDir = tmpDir

	code := app.runSnapshotShow([]string{"nonexistent"})
	if code != 1 {
		t.Errorf("expected exit code 1 for missing snapshot, got %d", code)
	}
}

func TestSnapshotShow_WrongArgCount(t *testing.T) {
	app := newTestApp()

	code := app.runSnapshotShow(nil)
	if code != 2 {
		t.Errorf("expected exit code 2 for no args, got %d", code)
	}

	code = app.runSnapshotShow([]string{"a", "b"})
	if code != 2 {
		t.Errorf("expected exit code 2 for too many args, got %d", code)
	}
}

func TestSnapshotCompare(t *testing.T) {
	tmpDir := t.TempDir()
	app := newTestApp()
	app.StorageDir = tmpDir

	ctx := context.Background()

	snap1, err := snapshot.Capture(ctx, "test", "0.1.0")
	if err != nil {
		t.Fatalf("failed to create snapshot 1: %v", err)
	}
	if err := snapshot.Save(tmpDir, snap1); err != nil {
		t.Fatalf("failed to save snapshot 1: %v", err)
	}

	time.Sleep(50 * time.Millisecond)

	snap2, err := snapshot.Capture(ctx, "test", "0.1.0")
	if err != nil {
		t.Fatalf("failed to create snapshot 2: %v", err)
	}
	if err := snapshot.Save(tmpDir, snap2); err != nil {
		t.Fatalf("failed to save snapshot 2: %v", err)
	}

	code := app.runSnapshotCompare([]string{snap1.ID, snap2.ID})
	if code != 0 {
		t.Fatalf("expected exit code 0, got %d. stderr: %s", code, app.stderrString())
	}

	output := app.stdoutString()
	if !strings.Contains(output, "Comparing Snapshots") {
		t.Errorf("expected comparison header, got: %s", output)
	}
	if !strings.Contains(output, snap1.ID) || !strings.Contains(output, snap2.ID) {
		t.Errorf("expected both snapshot IDs in output")
	}
}

func TestSnapshotCompare_WrongArgCount(t *testing.T) {
	app := newTestApp()

	code := app.runSnapshotCompare([]string{"only-one"})
	if code != 2 {
		t.Errorf("expected exit code 2 for one arg, got %d", code)
	}
}

func TestSnapshot_NoSubcommand(t *testing.T) {
	app := newTestApp()
	code := app.Run([]string{"snapshot"})
	if code != 2 {
		t.Errorf("expected exit code 2 for no subcommand, got %d", code)
	}
}

func TestSnapshot_UnknownSubcommand(t *testing.T) {
	app := newTestApp()
	code := app.Run([]string{"snapshot", "bogus"})
	if code != 2 {
		t.Errorf("expected exit code 2 for unknown subcommand, got %d", code)
	}
}
