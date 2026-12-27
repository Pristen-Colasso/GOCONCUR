package model

import "time"

// ============================================================================
// Runtime Metrics
// ============================================================================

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

type WorkerPoolMetrics struct {
	Name           string
	ActiveWorkers  int
	QueuedTasks    int
	CompletedTasks int
	FailedTasks    int
	AvgDurationMs  float64
	LastUpdated    time.Time
}
type AppMetrics struct {
	WorkerPools map[string]*WorkerPoolMetrics
}

// ============================================================================
// Stack Analysis
// ============================================================================

type StackFrame struct {
	Function string
	File     string
	Line     int
}

type StackSignature struct {
	ID     string
	Count  int
	Frames []StackFrame
}

// ============================================================================
// Contention Analysis (Mutex and Block Profiles)
// ============================================================================

// MutexContention represents a mutex contention hotspot.
// Count is the number of contention events at this call site.
type MutexContention struct {
	ID     string
	Count  int // Number of contention events
	Frames []StackFrame
}

// BlockContention represents a blocking hotspot.
// DurationNanos is the total nanoseconds blocked at this call site.
type BlockContention struct {
	ID            string
	DurationNanos int64 // Total nanoseconds blocked
	Frames        []StackFrame
}

// ============================================================================
// Diagnostics
// ============================================================================

type Severity string

const (
	SeverityInfo     Severity = "info"
	SeverityWarning  Severity = "warning"
	SeverityHigh     Severity = "high"
	SeverityCritical Severity = "critical"
)

type Confidence string

const (
	ConfidenceLow    Confidence = "low"
	ConfidenceMedium Confidence = "medium"
	ConfidenceHigh   Confidence = "high"
)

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

// ============================================================================
// Snapshot View (for analyzer)
// ============================================================================

type SnapshotView struct {
	ID               string
	Timestamp        time.Time
	Runtime          *RuntimeMetrics
	AnalyzedStacks   []StackSignature
	MutexContentions []MutexContention
	BlockContentions []BlockContention
	AppMetrics       *AppMetrics
}
