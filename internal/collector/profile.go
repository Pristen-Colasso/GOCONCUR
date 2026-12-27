package collector

import (
	"bytes"
	"context"
	"fmt"
	"runtime/pprof"
	"time"
)

// GoroutineProfile represents a captured goroutine stack trace dump.
type GoroutineProfile struct {
	CaptureTime time.Time
	DebugLevel  int
	Data        []byte // Text format of the profile
	Err         error  // Captured error, if collection failed
}

// CollectGoroutineProfile captures the current goroutine profile.
// The debug parameter controls the output format:
//   - debug=0: binary pprof format (for external tools like `go tool pprof`)
//   - debug=1: human-readable pprof text grouped by identical stack traces
//   - debug=2: text format with additional detail
func CollectGoroutineProfile(ctx context.Context, debug int) *GoroutineProfile {
	start := time.Now()

	prof := &GoroutineProfile{
		CaptureTime: start,
		DebugLevel:  debug,
	}

	// Enforce a sensible default if an invalid debug level is passed
	if debug < 0 || debug > 2 {
		prof.Err = fmt.Errorf("invalid debug level: %d (must be 0, 1, or 2)", debug)
		return prof
	}

	var buf bytes.Buffer
	profile := pprof.Lookup("goroutine")

	if profile == nil {
		prof.Err = fmt.Errorf("goroutine profile not found in runtime")
		return prof
	}

	// Write the profile data into our buffer
	err := profile.WriteTo(&buf, debug)
	if err != nil {
		prof.Err = fmt.Errorf("failed to write profile: %w", err)
		return prof
	}

	prof.Data = buf.Bytes()
	return prof
}
