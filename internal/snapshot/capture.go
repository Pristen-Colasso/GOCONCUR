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
)

const CollectorVersion = "0.1.0"

// generateID creates a cryptographically random 16-character hex string.
func generateID() (string, error) {
	b := make([]byte, 8)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return hex.EncodeToString(b), nil
}

// Capture gathers current runtime metrics and profiles, assembling them into a Snapshot.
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
		// Record the error but continue. We still want the profile if possible.
		snap.Collection.Errors = append(snap.Collection.Errors, fmt.Sprintf("runtime metrics: %v", err))
	} else {
		snap.Runtime = runtimeMetrics
	}

	// 2. Collect Goroutine Profile
	goroutineProfile := collector.CollectGoroutineProfile(ctx, 1)
	if goroutineProfile.Err != nil {
		snap.Collection.Errors = append(snap.Collection.Errors, fmt.Sprintf("goroutine profile: %v", goroutineProfile.Err))
	} else {
		snap.GoroutineProfile = goroutineProfile
		if len(goroutineProfile.Data) > 0 {
			signatures, err := analyzer.ParseGoroutineProfile(goroutineProfile.Data)
			if err != nil {
				snap.Collection.Errors = append(snap.Collection.Errors, fmt.Sprintf("analyze stacks: %v", err))
			} else {
				snap.AnalyzedStacks = signatures
			}
		}
	}

	snap.Collection.CollectionDuration = time.Since(start)

	return snap, nil
}
