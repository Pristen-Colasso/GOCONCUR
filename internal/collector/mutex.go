package collector

import (
	"bytes"
	"context"
	"fmt"
	"runtime/pprof"
	"time"
)

// MutexProfile represents a captured mutex contention profile.
type MutexProfile struct {
	CaptureTime time.Time
	DebugLevel  int
	Data        []byte
	Err         error
}

// CollectMutexProfile captures the current mutex contention profile.
// The profile contains information about where goroutines have been waiting
// on mutex locks. Requires mutex profiling to be enabled via ConfigureProfiling.
func CollectMutexProfile(ctx context.Context, debug int) *MutexProfile {
	start := time.Now()

	prof := &MutexProfile{
		CaptureTime: start,
		DebugLevel:  debug,
	}

	if debug < 0 || debug > 2 {
		prof.Err = fmt.Errorf("invalid debug level: %d (must be 0, 1, or 2)", debug)
		return prof
	}

	var buf bytes.Buffer
	profile := pprof.Lookup("mutex")

	if profile == nil {
		prof.Err = fmt.Errorf("mutex profile not found in runtime")
		return prof
	}

	// Check if profiling was enabled
	if profile.Count() == 0 {
		prof.Err = fmt.Errorf("mutex profile is empty (profiling may not be enabled)")
		return prof
	}

	err := profile.WriteTo(&buf, debug)
	if err != nil {
		prof.Err = fmt.Errorf("failed to write mutex profile: %w", err)
		return prof
	}

	prof.Data = buf.Bytes()
	return prof
}
