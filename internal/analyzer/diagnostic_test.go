package analyzer

import (
	"testing"
	"time"

	"github.com/Pristen-Colasso/GOCONCUR/internal/model"
)

func TestSustainedGoroutineGrowthRule(t *testing.T) {
	// Create snapshots with monotonic growth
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
	if finding.Severity != SeverityWarning {
		t.Errorf("Expected severity %s, got %s", SeverityWarning, finding.Severity)
	}

	if finding.Confidence != ConfidenceHigh {
		t.Errorf("Expected confidence %s, got %s", ConfidenceHigh, finding.Confidence)
	}
}

func TestSustainedGoroutineGrowthRule_NoGrowth(t *testing.T) {
	// Create snapshots with no growth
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
			AnalyzedStacks: []StackSignature{
				{
					ID:    sigID,
					Count: 5,
					Frames: []StackFrame{
						{Function: "main.worker", File: "main.go", Line: 10},
					},
				},
			},
		},
		{
			ID:        "snap-2",
			Timestamp: time.Now(),
			AnalyzedStacks: []StackSignature{
				{
					ID:    sigID,
					Count: 15,
					Frames: []StackFrame{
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
	if finding.Severity != SeverityInfo {
		t.Errorf("Expected severity %s, got %s", SeverityInfo, finding.Severity)
	}
}

func TestHighWaitingRatioRule_LowTotal(t *testing.T) {
	// Should not flag if total goroutines is too low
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
			AnalyzedStacks: []StackSignature{
				{
					ID:    "old-sig",
					Count: 10,
					Frames: []StackFrame{
						{Function: "main.old", File: "main.go", Line: 10},
					},
				},
			},
		},
		{
			ID:        "snap-2",
			Timestamp: time.Now(),
			AnalyzedStacks: []StackSignature{
				{
					ID:    "old-sig",
					Count: 10,
					Frames: []StackFrame{
						{Function: "main.old", File: "main.go", Line: 10},
					},
				},
				{
					ID:    "new-sig",
					Count: 8,
					Frames: []StackFrame{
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

func TestDiagnosticEngine(t *testing.T) {
	// Test that the engine runs all rules and aggregates findings
	snapshots := []*model.SnapshotView{
		{
			ID:        "snap-1",
			Timestamp: time.Now().Add(-2 * time.Minute),
			Runtime: &model.RuntimeMetrics{
				GoroutinesTotal:   100,
				GoroutinesWaiting: 85,
			},
			AnalyzedStacks: []StackSignature{
				{
					ID:    "sig-1",
					Count: 10,
					Frames: []StackFrame{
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
			AnalyzedStacks: []StackSignature{
				{
					ID:    "sig-1",
					Count: 15,
					Frames: []StackFrame{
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
			AnalyzedStacks: []StackSignature{
				{
					ID:    "sig-1",
					Count: 20,
					Frames: []StackFrame{
						{Function: "main.worker", File: "main.go", Line: 10},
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
	)

	findings, err := engine.Analyze(snapshots)
	if err != nil {
		t.Fatalf("Analyze failed: %v", err)
	}

	// We expect at least 3 findings:
	// 1. Sustained goroutine growth
	// 2. Growing stack signature
	// 3. High waiting ratio
	if len(findings) < 3 {
		t.Errorf("Expected at least 3 findings, got %d", len(findings))
	}

	// Verify we have findings from different rules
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
}
