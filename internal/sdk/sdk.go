package sdk

import (
	"sync"
	"time"
)

// WorkerPoolMetrics holds aggregated metrics for a specific worker pool or task type.
type WorkerPoolMetrics struct {
	Name           string
	ActiveWorkers  int
	QueuedTasks    int
	CompletedTasks int
	FailedTasks    int
	AvgDurationMs  float64
	LastUpdated    time.Time
}

// Registry holds application-level metrics provided by the SDK user.
type Registry struct {
	mu    sync.RWMutex
	pools map[string]*WorkerPoolMetrics
}

// NewRegistry creates a new, empty metrics registry.
func NewRegistry() *Registry {
	return &Registry{
		pools: make(map[string]*WorkerPoolMetrics),
	}
}

// UpdateWorkerPool upserts metrics for a given worker pool name.
// This should be called periodically by the application (e.g., every 1-5 seconds).
func (r *Registry) UpdateWorkerPool(name string, metrics WorkerPoolMetrics) {
	r.mu.Lock()
	defer r.mu.Unlock()
	metrics.LastUpdated = time.Now()
	r.pools[name] = &metrics
}

// GetAllMetrics returns a thread-safe snapshot of all registered metrics.
func (r *Registry) GetAllMetrics() map[string]*WorkerPoolMetrics {
	r.mu.RLock()
	defer r.mu.RUnlock()

	result := make(map[string]*WorkerPoolMetrics, len(r.pools))
	for k, v := range r.pools {
		// Copy the struct to prevent external mutation
		copy := *v
		result[k] = &copy
	}
	return result
}

// GlobalRegistry is the default registry automatically queried by Goconcur snapshots.
var GlobalRegistry = NewRegistry()
