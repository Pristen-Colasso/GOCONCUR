package collector

import (
	"fmt"
	"runtime"
	"sync"
)

// ProfileConfig holds configuration for runtime profiling.
type ProfileConfig struct {
	// MutexProfileFraction sets the sampling rate for mutex contention.
	// A value of 1 samples every contention event. 0 disables (default).
	// Higher values reduce overhead but provide less data.
	MutexProfileFraction int

	// BlockProfileRate sets the average duration of blocking events to sample.
	// A value of 1 samples every blocking event. 0 disables (default).
	// Negative values sample all events.
	BlockProfileRate int
}

var (
	profileConfigMu sync.Mutex
	currentConfig   ProfileConfig
)

// ConfigureProfiling enables or disables mutex and block profiling.
// This must be called early in the application lifecycle to capture meaningful data.
func ConfigureProfiling(cfg ProfileConfig) error {
	profileConfigMu.Lock()
	defer profileConfigMu.Unlock()

	if cfg.MutexProfileFraction < 0 {
		return fmt.Errorf("mutex profile fraction must be >= 0, got %d", cfg.MutexProfileFraction)
	}
	if cfg.BlockProfileRate < 0 && cfg.BlockProfileRate != -1 {
		// Note: negative values are actually allowed by runtime, but we restrict for clarity
		// Actually, runtime allows any int, so let's be permissive
	}

	// Apply mutex profiling
	if cfg.MutexProfileFraction != currentConfig.MutexProfileFraction {
		runtime.SetMutexProfileFraction(cfg.MutexProfileFraction)
	}

	// Apply block profiling
	if cfg.BlockProfileRate != currentConfig.BlockProfileRate {
		runtime.SetBlockProfileRate(cfg.BlockProfileRate)
	}

	currentConfig = cfg
	return nil
}

// GetProfileConfig returns the current profiling configuration.
func GetProfileConfig() ProfileConfig {
	profileConfigMu.Lock()
	defer profileConfigMu.Unlock()
	return currentConfig
}
