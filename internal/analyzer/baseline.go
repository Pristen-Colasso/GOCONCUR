package analyzer

import (
	"math"
	"time"

	"github.com/Pristen-Colasso/GOCONCUR/internal/model"
)

// MetricBaseline holds statistical baseline for a single metric.
type MetricBaseline struct {
	MetricName  string
	Mean        float64
	StdDev      float64
	Min         float64
	Max         float64
	SampleSize  int
	LastUpdated time.Time
}

// BaselineSet holds baselines for all key metrics.
type BaselineSet struct {
	GoroutinesTotal   MetricBaseline
	GoroutinesWaiting MetricBaseline
	HeapAllocBytes    MetricBaseline
	HeapObjects       MetricBaseline
	LastUpdated       time.Time
}

// CalculateBaseline computes statistical baselines from historical snapshots.
// Requires at least minSamples snapshots to establish a baseline.
func CalculateBaseline(snapshots []*model.SnapshotView, minSamples int) *BaselineSet {
	if len(snapshots) < minSamples {
		return nil // Not enough data
	}

	// Collect metric values
	var goroutinesTotal, goroutinesWaiting []float64
	var heapAlloc, heapObjects []float64

	for _, snap := range snapshots {
		if snap.Runtime == nil {
			continue
		}
		goroutinesTotal = append(goroutinesTotal, float64(snap.Runtime.GoroutinesTotal))
		goroutinesWaiting = append(goroutinesWaiting, float64(snap.Runtime.GoroutinesWaiting))
		heapAlloc = append(heapAlloc, float64(snap.Runtime.HeapAllocBytes))
		heapObjects = append(heapObjects, float64(snap.Runtime.HeapObjects))
	}

	if len(goroutinesTotal) < minSamples {
		return nil
	}

	// Calculate baselines
	baseline := &BaselineSet{
		GoroutinesTotal:   calculateMetricBaseline("goroutines_total", goroutinesTotal),
		GoroutinesWaiting: calculateMetricBaseline("goroutines_waiting", goroutinesWaiting),
		HeapAllocBytes:    calculateMetricBaseline("heap_alloc_bytes", heapAlloc),
		HeapObjects:       calculateMetricBaseline("heap_objects", heapObjects),
		LastUpdated:       time.Now(),
	}

	return baseline
}

// calculateMetricBaseline computes mean, stddev, min, max for a slice of values.
func calculateMetricBaseline(name string, values []float64) MetricBaseline {
	if len(values) == 0 {
		return MetricBaseline{MetricName: name}
	}

	// Calculate mean
	sum := 0.0
	min := values[0]
	max := values[0]
	for _, v := range values {
		sum += v
		if v < min {
			min = v
		}
		if v > max {
			max = v
		}
	}
	mean := sum / float64(len(values))

	// Calculate standard deviation
	sumSquaredDiff := 0.0
	for _, v := range values {
		diff := v - mean
		sumSquaredDiff += diff * diff
	}
	variance := sumSquaredDiff / float64(len(values))
	stddev := math.Sqrt(variance)

	return MetricBaseline{
		MetricName:  name,
		Mean:        mean,
		StdDev:      stddev,
		Min:         min,
		Max:         max,
		SampleSize:  len(values),
		LastUpdated: time.Now(),
	}
}

// CalculateZScore computes how many standard deviations a value is from the mean.
// Returns 0 if stddev is 0 (to avoid division by zero).
func CalculateZScore(value float64, baseline MetricBaseline) float64 {
	if baseline.StdDev == 0 {
		return 0 // No variance, can't calculate Z-score
	}
	return (value - baseline.Mean) / baseline.StdDev
}
