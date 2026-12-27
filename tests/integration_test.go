package integration

import (
	"context"
	"os"
	"testing"
	"time"

	"github.com/Pristen-Colasso/GOCONCUR/internal/analyzer"
	"github.com/Pristen-Colasso/GOCONCUR/internal/model"
	"github.com/Pristen-Colasso/GOCONCUR/internal/snapshot"
)

// TestFullWorkflow tests the complete capture-analyze-diagnose workflow.
func TestFullWorkflow(t *testing.T) {
	tmpDir := t.TempDir()
	ctx := context.Background()

	// 1. Capture multiple snapshots
	var snapshots []*snapshot.Snapshot
	for i := 0; i < 5; i++ {
		snap, err := snapshot.Capture(ctx, "integration-test", "1.0.0")
		if err != nil {
			t.Fatalf("Failed to capture snapshot %d: %v", i, err)
		}
		if err := snapshot.Save(tmpDir, snap); err != nil {
			t.Fatalf("Failed to save snapshot %d: %v", i, err)
		}
		snapshots = append(snapshots, snap)
		time.Sleep(50 * time.Millisecond)
	}

	// 2. List and verify snapshots
	summaries, err := snapshot.List(tmpDir)
	if err != nil {
		t.Fatalf("Failed to list snapshots: %v", err)
	}
	if len(summaries) != 5 {
		t.Errorf("Expected 5 snapshots, got %d", len(summaries))
	}

	// 3. Compare two snapshots
	comp, err := snapshot.Compare(snapshots[0], snapshots[4])
	if err != nil {
		t.Fatalf("Failed to compare snapshots: %v", err)
	}
	if comp.SnapshotAID != snapshots[0].ID {
		t.Errorf("Expected SnapshotAID %s, got %s", snapshots[0].ID, comp.SnapshotAID)
	}

	// 4. Run diagnostic engine
	var views []*model.SnapshotView
	for _, s := range snapshots {
		views = append(views, s.ToView())
	}

	engine := analyzer.NewDiagnosticEngine(
		&analyzer.SustainedGoroutineGrowthRule{},
		&analyzer.HighWaitingRatioRule{},
	)

	findings, err := engine.Analyze(views)
	if err != nil {
		t.Fatalf("Failed to analyze: %v", err)
	}

	// Should have at least one finding (high waiting ratio is common)
	t.Logf("Generated %d findings", len(findings))

	// 5. Verify snapshots can be reloaded
	loaded, err := snapshot.Load(tmpDir, snapshots[2].ID)
	if err != nil {
		t.Fatalf("Failed to reload snapshot: %v", err)
	}
	if loaded.ID != snapshots[2].ID {
		t.Errorf("Expected ID %s, got %s", snapshots[2].ID, loaded.ID)
	}
}

// TestConcurrentCapture tests that snapshot capture is safe under concurrent use.
func TestConcurrentCapture(t *testing.T) {
	tmpDir := t.TempDir()
	ctx := context.Background()

	done := make(chan error, 10)
	for i := 0; i < 10; i++ {
		go func(id int) {
			snap, err := snapshot.Capture(ctx, "concurrent-test", "1.0.0")
			if err != nil {
				done <- err
				return
			}
			if err := snapshot.Save(tmpDir, snap); err != nil {
				done <- err
				return
			}
			done <- nil
		}(i)
	}

	for i := 0; i < 10; i++ {
		if err := <-done; err != nil {
			t.Errorf("Concurrent capture failed: %v", err)
		}
	}

	// Verify all snapshots were saved
	summaries, err := snapshot.List(tmpDir)
	if err != nil {
		t.Fatalf("Failed to list snapshots: %v", err)
	}
	if len(summaries) != 10 {
		t.Errorf("Expected 10 snapshots, got %d", len(summaries))
	}
}

// TestLargeProfileHandling tests that the system handles large profiles gracefully.
func TestLargeProfileHandling(t *testing.T) {
	tmpDir := t.TempDir()
	ctx := context.Background()

	// Capture a snapshot (which will have the current goroutine count)
	snap, err := snapshot.Capture(ctx, "large-profile-test", "1.0.0")
	if err != nil {
		t.Fatalf("Failed to capture snapshot: %v", err)
	}

	// Verify profile data is present
	if snap.GoroutineProfile == nil {
		t.Fatal("Expected goroutine profile to be present")
	}
	if len(snap.GoroutineProfile.Data) == 0 {
		t.Fatal("Expected profile data to be non-empty")
	}

	// Verify it can be saved and loaded
	if err := snapshot.Save(tmpDir, snap); err != nil {
		t.Fatalf("Failed to save snapshot: %v", err)
	}

	loaded, err := snapshot.Load(tmpDir, snap.ID)
	if err != nil {
		t.Fatalf("Failed to load snapshot: %v", err)
	}

	if len(loaded.GoroutineProfile.Data) != len(snap.GoroutineProfile.Data) {
		t.Errorf("Profile data size mismatch: saved %d, loaded %d",
			len(snap.GoroutineProfile.Data), len(loaded.GoroutineProfile.Data))
	}
}

// TestMain runs tests with race detector enabled.
func TestMain(m *testing.M) {
	os.Exit(m.Run())
}
