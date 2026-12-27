package analyzer

import (
	"crypto/rand"
	"encoding/hex"

	"github.com/Pristen-Colasso/GOCONCUR/internal/model"
)

// Rule is the interface for diagnostic rules.
type Rule interface {
	Name() string
	Evaluate(snapshots []*model.SnapshotView) ([]model.Finding, error)
}

// DiagnosticEngine applies rules to historical snapshots and produces findings.
type DiagnosticEngine struct {
	rules []Rule
}

// NewDiagnosticEngine creates a new engine with the given rules.
func NewDiagnosticEngine(rules ...Rule) *DiagnosticEngine {
	return &DiagnosticEngine{rules: rules}
}

// Analyze runs all rules against the provided snapshots and returns findings.
func (e *DiagnosticEngine) Analyze(snapshots []*model.SnapshotView) ([]model.Finding, error) {
	var allFindings []model.Finding
	for _, rule := range e.rules {
		findings, err := rule.Evaluate(snapshots)
		if err != nil {
			// Log the error but continue with other rules
			continue
		}
		allFindings = append(allFindings, findings...)
	}
	return allFindings, nil
}

// generateFindingID creates a unique ID for a finding.
func generateFindingID() (string, error) {
	b := make([]byte, 8)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return "f-" + hex.EncodeToString(b), nil
}
