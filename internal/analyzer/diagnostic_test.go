package analyzer

import (
	"testing"
	"time"

	"github.com/Pristen-Colasso/GOCONCUR/internal/model"
)

func TestSustainedGoroutineGrowthRule(t *testing.T) {
	snapshots := []*model.SnapshotView{
		{
			ID:        "snap-1",
			Timestamp: time.Now().Add(-3 * time.Minute),
			Runtime: &model.RuntimeMetrics{
				GoroutinesTotal: 100,
			},
		},
		{
			ID:        "snap-2",
			Timestamp: time.Now().Add(-2 * time.Minute),
			Runtime: &model.RuntimeMetrics{
				GoroutinesTotal: 120,
			},
		},
		{
			ID:        "snap-3",
			Timestamp: time.Now().Add(-1 * time.Minute),
			Runtime: &model.RuntimeMetrics{
				GoroutinesTotal: 150,
			},
		},
	}

	rule := &SustainedGoroutineGrowthRule{}
	findings, err := rule.Evaluate(snapshots)
	if err != nil {
		t.Fatalf("Evaluate failed: %v", err)
	}

	if len(findings) == 0 {
		t.Fatal("Expected at least one finding for sustained growth")
	}

	finding := findings[0]
	if finding.Severity != model.SeverityWarning {
		t.Errorf("Expected severity %s, got %s", model.SeverityWarning, finding.Severity)
	}

	if finding.Confidence != model.ConfidenceHigh {
		t.Errorf("Expected confidence %s, got %s", model.ConfidenceHigh, finding.Confidence)
	}
}

func TestSustainedGoroutineGrowthRule_NoGrowth(t *testing.T) {
	snapshots := []*model.SnapshotView{
		{
			ID:        "snap-1",
			Timestamp: time.Now().Add(-2 * time.Minute),
			Runtime: &model.RuntimeMetrics{
				GoroutinesTotal: 100,
			},
		},
		{
			ID:        "snap-2",
			Timestamp: time.Now().Add(-1 * time.Minute),
			Runtime: &model.RuntimeMetrics{
				GoroutinesTotal: 100,
			},
		},
	}

	rule := &SustainedGoroutineGrowthRule{}
	findings, err := rule.Evaluate(snapshots)
	if err != nil {
		t.Fatalf("Evaluate failed: %v", err)
	}

	if len(findings) != 0 {
		t.Errorf("Expected no findings for stable goroutine count, got %d", len(findings))
	}
}

func TestGrowingStackSignatureRule(t *testing.T) {
	sigID := "abc123def456"
	snapshots := []*model.SnapshotView{
		{
			ID:        "snap-1",
			Timestamp: time.Now().Add(-1 * time.Minute),
			AnalyzedStacks: []model.StackSignature{
				{
					ID:    sigID,
					Count: 5,
					Frames: []model.StackFrame{
						{Function: "main.worker", File: "main.go", Line: 10},
					},
				},
			},
		},
		{
			ID:        "snap-2",
			Timestamp: time.Now(),
			AnalyzedStacks: []model.StackSignature{
				{
					ID:    sigID,
					Count: 15,
					Frames: []model.StackFrame{
						{Function: "main.worker", File: "main.go", Line: 10},
					},
				},
			},
		},
	}

	rule := &GrowingStackSignatureRule{}
	findings, err := rule.Evaluate(snapshots)
	if err != nil {
		t.Fatalf("Evaluate failed: %v", err)
	}

	if len(findings) == 0 {
		t.Fatal("Expected at least one finding for growing signature")
	}

	finding := findings[0]
	if finding.Title != "Stack signature growing: main.worker" {
		t.Errorf("Unexpected title: %s", finding.Title)
	}

	if len(finding.RelatedSignatureIDs) == 0 || finding.RelatedSignatureIDs[0] != sigID {
		t.Error("Expected finding to reference the growing signature ID")
	}
}

func TestHighWaitingRatioRule(t *testing.T) {
	snapshots := []*model.SnapshotView{
		{
			ID:        "snap-1",
			Timestamp: time.Now(),
			Runtime: &model.RuntimeMetrics{
				GoroutinesTotal:   100,
				GoroutinesWaiting: 90,
			},
		},
	}

	rule := &HighWaitingRatioRule{}
	findings, err := rule.Evaluate(snapshots)
	if err != nil {
		t.Fatalf("Evaluate failed: %v", err)
	}

	if len(findings) == 0 {
		t.Fatal("Expected at least one finding for high waiting ratio")
	}

	finding := findings[0]
	if finding.Severity != model.SeverityInfo {
		t.Errorf("Expected severity %s, got %s", model.SeverityInfo, finding.Severity)
	}
}

func TestHighWaitingRatioRule_LowTotal(t *testing.T) {
	snapshots := []*model.SnapshotView{
		{
			ID:        "snap-1",
			Timestamp: time.Now(),
			Runtime: &model.RuntimeMetrics{
				GoroutinesTotal:   10,
				GoroutinesWaiting: 9,
			},
		},
	}

	rule := &HighWaitingRatioRule{}
	findings, err := rule.Evaluate(snapshots)
	if err != nil {
		t.Fatalf("Evaluate failed: %v", err)
	}

	if len(findings) != 0 {
		t.Errorf("Expected no findings for low total goroutines, got %d", len(findings))
	}
}

func TestNewStackSignaturesRule(t *testing.T) {
	snapshots := []*model.SnapshotView{
		{
			ID:        "snap-1",
			Timestamp: time.Now().Add(-1 * time.Minute),
			AnalyzedStacks: []model.StackSignature{
				{
					ID:    "old-sig",
					Count: 10,
					Frames: []model.StackFrame{
						{Function: "main.old", File: "main.go", Line: 10},
					},
				},
			},
		},
		{
			ID:        "snap-2",
			Timestamp: time.Now(),
			AnalyzedStacks: []model.StackSignature{
				{
					ID:    "old-sig",
					Count: 10,
					Frames: []model.StackFrame{
						{Function: "main.old", File: "main.go", Line: 10},
					},
				},
				{
					ID:    "new-sig",
					Count: 8,
					Frames: []model.StackFrame{
						{Function: "main.new", File: "main.go", Line: 20},
					},
				},
			},
		},
	}

	rule := &NewStackSignaturesRule{}
	findings, err := rule.Evaluate(snapshots)
	if err != nil {
		t.Fatalf("Evaluate failed: %v", err)
	}

	if len(findings) == 0 {
		t.Fatal("Expected at least one finding for new signatures")
	}

	finding := findings[0]
	if len(finding.RelatedSignatureIDs) == 0 || finding.RelatedSignatureIDs[0] != "new-sig" {
		t.Error("Expected finding to reference the new signature ID")
	}
}

func TestMutexContentionRule(t *testing.T) {
	snapshots := []*model.SnapshotView{
		{
			ID:        "snap-1",
			Timestamp: time.Now(),
			MutexContentions: []model.MutexContention{
				{
					ID:    "mutex-sig-1",
					Count: 150,
					Frames: []model.StackFrame{
						{Function: "sync.(*Mutex).Lock", File: "mutex.go", Line: 100},
						{Function: "main.criticalSection", File: "main.go", Line: 50},
					},
				},
				{
					ID:    "mutex-sig-2",
					Count: 20, // Below threshold
					Frames: []model.StackFrame{
						{Function: "sync.(*Mutex).Lock", File: "mutex.go", Line: 100},
					},
				},
			},
		},
	}

	rule := &MutexContentionRule{}
	findings, err := rule.Evaluate(snapshots)
	if err != nil {
		t.Fatalf("Evaluate failed: %v", err)
	}

	if len(findings) == 0 {
		t.Fatal("Expected at least one finding for high mutex contention")
	}

	finding := findings[0]
	if finding.Severity != model.SeverityWarning {
		t.Errorf("Expected severity %s, got %s", model.SeverityWarning, finding.Severity)
	}

	if len(finding.RelatedSignatureIDs) != 1 {
		t.Errorf("Expected 1 related signature, got %d", len(finding.RelatedSignatureIDs))
	}
}

func TestMutexContentionRule_BelowThreshold(t *testing.T) {
	snapshots := []*model.SnapshotView{
		{
			ID:        "snap-1",
			Timestamp: time.Now(),
			MutexContentions: []model.MutexContention{
				{
					ID:    "mutex-sig-1",
					Count: 50, // Below default threshold of 100
					Frames: []model.StackFrame{
						{Function: "sync.(*Mutex).Lock", File: "mutex.go", Line: 100},
					},
				},
			},
		},
	}

	rule := &MutexContentionRule{}
	findings, err := rule.Evaluate(snapshots)
	if err != nil {
		t.Fatalf("Evaluate failed: %v", err)
	}

	if len(findings) != 0 {
		t.Errorf("Expected no findings for contention below threshold, got %d", len(findings))
	}
}

func TestBlockContentionRule(t *testing.T) {
	snapshots := []*model.SnapshotView{
		{
			ID:        "snap-1",
			Timestamp: time.Now(),
			BlockContentions: []model.BlockContention{
				{
					ID:            "block-sig-1",
					DurationNanos: 15_000_000, // 15ms, above 10ms threshold
					Frames: []model.StackFrame{
						{Function: "runtime.gopark", File: "proc.go", Line: 399},
						{Function: "main.slowOperation", File: "main.go", Line: 100},
					},
				},
				{
					ID:            "block-sig-2",
					DurationNanos: 5_000_000, // 5ms, below threshold
					Frames: []model.StackFrame{
						{Function: "runtime.gopark", File: "proc.go", Line: 399},
					},
				},
			},
		},
	}

	rule := &BlockContentionRule{}
	findings, err := rule.Evaluate(snapshots)
	if err != nil {
		t.Fatalf("Evaluate failed: %v", err)
	}

	if len(findings) == 0 {
		t.Fatal("Expected at least one finding for high blocking time")
	}

	finding := findings[0]
	if finding.Severity != model.SeverityWarning {
		t.Errorf("Expected severity %s, got %s", model.SeverityWarning, finding.Severity)
	}

	if len(finding.RelatedSignatureIDs) != 1 {
		t.Errorf("Expected 1 related signature, got %d", len(finding.RelatedSignatureIDs))
	}
}

func TestBlockContentionRule_BelowThreshold(t *testing.T) {
	snapshots := []*model.SnapshotView{
		{
			ID:        "snap-1",
			Timestamp: time.Now(),
			BlockContentions: []model.BlockContention{
				{
					ID:            "block-sig-1",
					DurationNanos: 5_000_000, // 5ms, below 10ms threshold
					Frames: []model.StackFrame{
						{Function: "runtime.gopark", File: "proc.go", Line: 399},
					},
				},
			},
		},
	}

	rule := &BlockContentionRule{}
	findings, err := rule.Evaluate(snapshots)
	if err != nil {
		t.Fatalf("Evaluate failed: %v", err)
	}

	if len(findings) != 0 {
		t.Errorf("Expected no findings for blocking below threshold, got %d", len(findings))
	}
}

func TestDiagnosticEngine(t *testing.T) {
	snapshots := []*model.SnapshotView{
		{
			ID:        "snap-1",
			Timestamp: time.Now().Add(-2 * time.Minute),
			Runtime: &model.RuntimeMetrics{
				GoroutinesTotal:   100,
				GoroutinesWaiting: 85,
			},
			AnalyzedStacks: []model.StackSignature{
				{
					ID:    "sig-1",
					Count: 10,
					Frames: []model.StackFrame{
						{Function: "main.worker", File: "main.go", Line: 10},
					},
				},
			},
		},
		{
			ID:        "snap-2",
			Timestamp: time.Now().Add(-1 * time.Minute),
			Runtime: &model.RuntimeMetrics{
				GoroutinesTotal:   120,
				GoroutinesWaiting: 100,
			},
			AnalyzedStacks: []model.StackSignature{
				{
					ID:    "sig-1",
					Count: 15,
					Frames: []model.StackFrame{
						{Function: "main.worker", File: "main.go", Line: 10},
					},
				},
			},
		},
		{
			ID:        "snap-3",
			Timestamp: time.Now(),
			Runtime: &model.RuntimeMetrics{
				GoroutinesTotal:   150,
				GoroutinesWaiting: 130,
			},
			AnalyzedStacks: []model.StackSignature{
				{
					ID:    "sig-1",
					Count: 20,
					Frames: []model.StackFrame{
						{Function: "main.worker", File: "main.go", Line: 10},
					},
				},
			},
			MutexContentions: []model.MutexContention{
				{
					ID:    "mutex-1",
					Count: 150,
					Frames: []model.StackFrame{
						{Function: "sync.(*Mutex).Lock", File: "mutex.go", Line: 100},
					},
				},
			},
			BlockContentions: []model.BlockContention{
				{
					ID:            "block-1",
					DurationNanos: 15_000_000,
					Frames: []model.StackFrame{
						{Function: "runtime.gopark", File: "proc.go", Line: 399},
					},
				},
			},
		},
	}

	engine := NewDiagnosticEngine(
		&SustainedGoroutineGrowthRule{},
		&GrowingStackSignatureRule{},
		&HighWaitingRatioRule{},
		&NewStackSignaturesRule{},
		&MutexContentionRule{},
		&BlockContentionRule{},
	)

	findings, err := engine.Analyze(snapshots)
	if err != nil {
		t.Fatalf("Analyze failed: %v", err)
	}

	// We expect at least 5 findings:
	// 1. Sustained goroutine growth
	// 2. Growing stack signature
	// 3. High waiting ratio
	// 4. High mutex contention
	// 5. High blocking time
	if len(findings) < 5 {
		t.Errorf("Expected at least 5 findings, got %d", len(findings))
	}

	ruleNames := make(map[string]bool)
	for _, f := range findings {
		ruleNames[f.RuleName] = true
	}

	if !ruleNames["sustained_goroutine_growth"] {
		t.Error("Expected finding from sustained_goroutine_growth rule")
	}
	if !ruleNames["growing_stack_signature"] {
		t.Error("Expected finding from growing_stack_signature rule")
	}
	if !ruleNames["high_waiting_ratio"] {
		t.Error("Expected finding from high_waiting_ratio rule")
	}
	if !ruleNames["high_mutex_contention"] {
		t.Error("Expected finding from high_mutex_contention rule")
	}
	if !ruleNames["high_blocking_time"] {
		t.Error("Expected finding from high_blocking_time rule")
	}
}

func TestWorkerPoolSaturationRule(t *testing.T) {
	snapshots := []*model.SnapshotView{
		{
			ID:        "snap-1",
			Timestamp: time.Now(),
			AppMetrics: &model.AppMetrics{
				WorkerPools: map[string]*model.WorkerPoolMetrics{
					"email-worker": {
						Name:           "email-worker",
						ActiveWorkers:  2,
						QueuedTasks:    50, // Ratio 25.0, well above 5.0 threshold
						CompletedTasks: 100,
					},
					"healthy-worker": {
						Name:           "healthy-worker",
						ActiveWorkers:  5,
						QueuedTasks:    2, // Ratio 0.4, below threshold
						CompletedTasks: 500,
					},
				},
			},
		},
	}

	rule := &WorkerPoolSaturationRule{}
	findings, err := rule.Evaluate(snapshots)
	if err != nil {
		t.Fatalf("Evaluate failed: %v", err)
	}

	if len(findings) != 1 {
		t.Fatalf("Expected 1 finding, got %d", len(findings))
	}

	finding := findings[0]
	if finding.Severity != model.SeverityHigh {
		t.Errorf("Expected severity High, got %s", finding.Severity)
	}

	if len(finding.Evidence) != 1 {
		t.Errorf("Expected 1 evidence item, got %d", len(finding.Evidence))
	}

	if !contains(finding.Evidence[0], "email-worker") {
		t.Errorf("Expected evidence to mention 'email-worker', got: %s", finding.Evidence[0])
	}
}

func TestWorkerPoolSaturationRule_NoAppMetrics(t *testing.T) {
	snapshots := []*model.SnapshotView{
		{
			ID:        "snap-1",
			Timestamp: time.Now(),
			// No AppMetrics
		},
	}

	rule := &WorkerPoolSaturationRule{}
	findings, err := rule.Evaluate(snapshots)
	if err != nil {
		t.Fatalf("Evaluate failed: %v", err)
	}

	if len(findings) != 0 {
		t.Errorf("Expected 0 findings for missing app metrics, got %d", len(findings))
	}
}

// Helper function
func contains(s, substr string) bool {
	return len(s) >= len(substr) && (s == substr || len(s) > 0 && (s[:len(substr)] == substr || contains(s[1:], substr)))
}
