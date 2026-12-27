package snapshot

import (
	"time"

	"github.com/Pristen-Colasso/GOCONCUR/internal/collector"
	"github.com/Pristen-Colasso/GOCONCUR/internal/model"
)

// ApplicationInfo holds metadata about the monitored application.
type ApplicationInfo struct {
	Name      string
	Version   string
	GoVersion string
	PID       int
}

// CollectionMetadata holds information about the snapshot collection process itself.
type CollectionMetadata struct {
	CollectionDuration time.Duration
	CollectorVersion   string
	Errors             []string // Records partial failures (e.g., metrics OK, profile failed)
}

// Snapshot represents a complete, structured observation of the runtime state.
type Snapshot struct {
	ID        string
	Timestamp time.Time

	Application ApplicationInfo
	Runtime     *model.RuntimeMetrics

	GoroutineProfile *collector.GoroutineProfile
	AnalyzedStacks   []model.StackSignature

	Collection CollectionMetadata
}

// ToView converts a Snapshot to the lightweight representation used by rules.
func (s *Snapshot) ToView() *model.SnapshotView {
	return &model.SnapshotView{
		ID:             s.ID,
		Timestamp:      s.Timestamp,
		Runtime:        s.Runtime,
		AnalyzedStacks: s.AnalyzedStacks,
	}
}

// SnapshotSummary is a lightweight representation used for listing snapshots
// without loading the heavy profile data into memory.
type SnapshotSummary struct {
	ID              string
	Timestamp       time.Time
	GoVersion       string
	GoroutinesTotal int
}
