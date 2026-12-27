package model

import "time"

// RuntimeMetrics holds a structured snapshot of the Go runtime state.
type RuntimeMetrics struct {
	CollectionTime     time.Time
	CollectionDuration time.Duration

	NumCPU     int
	GOMAXPROCS int

	GoroutinesTotal    int
	GoroutinesRunnable int
	GoroutinesRunning  int
	GoroutinesWaiting  int

	HeapAllocBytes uint64
	HeapObjects    uint64
}

// StackFrame represents a single frame in a goroutine's stack trace.
type StackFrame struct {
	Function string
	File     string
	Line     int
}

// StackSignature represents a normalized stack trace pattern and its count.
type StackSignature struct {
	ID     string
	Count  int
	Frames []StackFrame
}

// Severity indicates how serious a finding is.
type Severity string

const (
	SeverityInfo     Severity = "info"
	SeverityWarning  Severity = "warning"
	SeverityHigh     Severity = "high"
	SeverityCritical Severity = "critical"
)

// Confidence indicates how sure we are about a finding.
type Confidence string

const (
	ConfidenceLow    Confidence = "low"
	ConfidenceMedium Confidence = "medium"
	ConfidenceHigh   Confidence = "high"
)

// Finding represents a diagnostic observation with full context.
type Finding struct {
	ID                     string
	Title                  string
	Severity               Severity
	Confidence             Confidence
	Description            string
	WhyItMatters           string
	Evidence               []string
	SnapshotIDs            []string
	RelatedSignatureIDs    []string
	SuggestedInvestigation string
	Limitations            string
	RuleName               string
	Timestamp              time.Time
}

// SnapshotView contains the snapshot data needed by diagnostic rules.
type SnapshotView struct {
	ID             string
	Timestamp      time.Time
	Runtime        *RuntimeMetrics
	AnalyzedStacks []StackSignature
}
