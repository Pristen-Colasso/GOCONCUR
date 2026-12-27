package collector

import (
	"bytes"
	"context"
	"fmt"
	"runtime/pprof"
	"time"
)

// BlockProfile represents a captured blocking profile.
type BlockProfile struct {
	CaptureTime time.Time
	DebugLevel  int
	Data        []byte
	Err         error
}

// CollectBlockProfile captures the current blocking profile.
// The profile contains information about where goroutines have been blocked
// for extended periods (channels, I/O, mutex waits, etc.).
// Requires block profiling to be enabled via ConfigureProfiling.
func CollectBlockProfile(ctx context.Context, debug int) *BlockProfile {
	start := time.Now()

	prof := &BlockProfile{
		CaptureTime: start,
		DebugLevel:  debug,
	}

	if debug < 0 || debug > 2 {
		prof.Err = fmt.Errorf("invalid debug level: %d (must be 0, 1, or 2)", debug)
		return prof
	}

	var buf bytes.Buffer
	profile := pprof.Lookup("block")

	if profile == nil {
		prof.Err = fmt.Errorf("block profile not found in runtime")
		return prof
	}

	if profile.Count() == 0 {
		prof.Err = fmt.Errorf("block profile is empty (profiling may not be enabled)")
		return prof
	}

	err := profile.WriteTo(&buf, debug)
	if err != nil {
		prof.Err = fmt.Errorf("failed to write block profile: %w", err)
		return prof
	}

	prof.Data = buf.Bytes()
	return prof
}
