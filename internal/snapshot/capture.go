package snapshot

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"os"
	"runtime"
	"time"

	"github.com/Pristen-Colasso/GOCONCUR/internal/analyzer"
	"github.com/Pristen-Colasso/GOCONCUR/internal/collector"
	"github.com/Pristen-Colasso/GOCONCUR/internal/model"
	"github.com/Pristen-Colasso/GOCONCUR/internal/sdk"
)

const CollectorVersion = "0.2.0" // Bumped for Phase 7

func generateID() (string, error) {
	b := make([]byte, 8)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return hex.EncodeToString(b), nil
}

func Capture(ctx context.Context, appName, appVersion string) (*Snapshot, error) {
	start := time.Now()

	id, err := generateID()
	if err != nil {
		return nil, fmt.Errorf("generate snapshot id: %w", err)
	}

	snap := &Snapshot{
		ID:        id,
		Timestamp: start,
		Application: ApplicationInfo{
			Name:      appName,
			Version:   appVersion,
			GoVersion: runtime.Version(),
			PID:       os.Getpid(),
		},
		Collection: CollectionMetadata{
			CollectorVersion: CollectorVersion,
		},
	}

	// 1. Collect Runtime Metrics
	runtimeMetrics, err := collector.CollectRuntimeMetrics(ctx)
	if err != nil {
		snap.Collection.Errors = append(snap.Collection.Errors, fmt.Sprintf("runtime metrics: %v", err))
	} else {
		snap.Runtime = runtimeMetrics
	}

	poolMetrics := sdk.GlobalRegistry.GetAllMetrics()
	if len(poolMetrics) > 0 {
		workerPools := make(map[string]*model.WorkerPoolMetrics, len(poolMetrics))

		for name, metrics := range poolMetrics {
			if metrics == nil {
				continue
			}

			workerPools[name] = &model.WorkerPoolMetrics{
				Name:           name,
				ActiveWorkers:  metrics.ActiveWorkers,
				QueuedTasks:    metrics.QueuedTasks,
				CompletedTasks: metrics.CompletedTasks,
				FailedTasks:    metrics.FailedTasks,
				AvgDurationMs:  metrics.AvgDurationMs,
				LastUpdated:    metrics.LastUpdated,
			}
		}

		if len(workerPools) > 0 {
			snap.AppMetrics = &model.AppMetrics{
				WorkerPools: workerPools,
			}
		}
	}
	// 2. Collect Goroutine Profile
	goroutineProfile := collector.CollectGoroutineProfile(ctx, 1)
	if goroutineProfile.Err != nil {
		snap.Collection.Errors = append(snap.Collection.Errors, fmt.Sprintf("goroutine profile: %v", goroutineProfile.Err))
	} else {
		snap.GoroutineProfile = goroutineProfile

		if len(goroutineProfile.Data) > 0 {
			sigs, err := analyzer.ParseGoroutineProfile(goroutineProfile.Data)
			if err != nil {
				snap.Collection.Errors = append(snap.Collection.Errors, fmt.Sprintf("analyze goroutine stacks: %v", err))
			} else {
				snap.AnalyzedStacks = sigs
			}
		}
	}

	// 3. Collect Mutex Profile (Phase 7)
	mutexProfile := collector.CollectMutexProfile(ctx, 1)
	if mutexProfile.Err != nil {
		snap.Collection.Errors = append(snap.Collection.Errors, fmt.Sprintf("mutex profile: %v", mutexProfile.Err))
	} else {
		snap.MutexProfile = mutexProfile

		if len(mutexProfile.Data) > 0 {
			contentions, err := analyzer.ParseMutexProfile(mutexProfile.Data)
			if err != nil {
				snap.Collection.Errors = append(snap.Collection.Errors, fmt.Sprintf("analyze mutex profile: %v", err))
			} else {
				snap.MutexContentions = contentions
			}
		}
	}

	// 4. Collect Block Profile (Phase 7)
	blockProfile := collector.CollectBlockProfile(ctx, 1)
	if blockProfile.Err != nil {
		snap.Collection.Errors = append(snap.Collection.Errors, fmt.Sprintf("block profile: %v", blockProfile.Err))
	} else {
		snap.BlockProfile = blockProfile

		if len(blockProfile.Data) > 0 {
			contentions, err := analyzer.ParseBlockProfile(blockProfile.Data)
			if err != nil {
				snap.Collection.Errors = append(snap.Collection.Errors, fmt.Sprintf("analyze block profile: %v", err))
			} else {
				snap.BlockContentions = contentions
			}
		}
	}

	snap.Collection.CollectionDuration = time.Since(start)

	return snap, nil
}
