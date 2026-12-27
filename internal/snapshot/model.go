package snapshot

import (
	"time"

	"github.com/Pristen-Colasso/GOCONCUR/internal/collector"
	"github.com/Pristen-Colasso/GOCONCUR/internal/model"
)

type ApplicationInfo struct {
	Name      string
	Version   string
	GoVersion string
	PID       int
}

type CollectionMetadata struct {
	CollectionDuration time.Duration
	CollectorVersion   string
	Errors             []string
}

type Snapshot struct {
	ID        string
	Timestamp time.Time

	Application ApplicationInfo
	Runtime     *model.RuntimeMetrics

	GoroutineProfile *collector.GoroutineProfile
	MutexProfile     *collector.MutexProfile // Phase 7
	BlockProfile     *collector.BlockProfile // Phase 7

	AnalyzedStacks   []model.StackSignature
	MutexContentions []model.MutexContention // Phase 7
	BlockContentions []model.BlockContention // Phase 7

	AppMetrics *model.AppMetrics

	Collection CollectionMetadata
}

func (s *Snapshot) ToView() *model.SnapshotView {
	return &model.SnapshotView{
		ID:               s.ID,
		Timestamp:        s.Timestamp,
		Runtime:          s.Runtime,
		AnalyzedStacks:   s.AnalyzedStacks,
		MutexContentions: s.MutexContentions,
		BlockContentions: s.BlockContentions,
		AppMetrics:       s.AppMetrics,
	}
}

type SnapshotSummary struct {
	ID              string
	Timestamp       time.Time
	GoVersion       string
	GoroutinesTotal int
}
