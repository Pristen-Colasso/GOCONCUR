package analyzer

import (
	"fmt"

	"github.com/Pristen-Colasso/GOCONCUR/internal/model"
)

// AnomalousMetricDeviationRule detects when metrics deviate significantly
// from their historical baseline.
type AnomalousMetricDeviationRule struct {
	MinSamples      int     // Minimum snapshots to establish baseline (default: 10)
	ZScoreThreshold float64 // Z-score threshold for anomaly (default: 2.0)
}

func (r *AnomalousMetricDeviationRule) Name() string {
	return "anomalous_metric_deviation"
}

func (r *AnomalousMetricDeviationRule) defaults() {
	if r.MinSamples == 0 {
		r.MinSamples = 10
	}
	if r.ZScoreThreshold == 0 {
		r.ZScoreThreshold = 2.0
	}
}

func (r *AnomalousMetricDeviationRule) Evaluate(snapshots []*model.SnapshotView) ([]model.Finding, error) {
	r.defaults()

	if len(snapshots) < r.MinSamples {
		return nil, nil // Not enough data for baseline
	}

	// Calculate baseline from all snapshots
	baseline := CalculateBaseline(snapshots, r.MinSamples)
	if baseline == nil {
		return nil, nil
	}

	// Get the latest snapshot to check for anomalies
	latest := snapshots[len(snapshots)-1]
	if latest.Runtime == nil {
		return nil, nil
	}

	var anomalies []anomaly
	checks := []struct {
		name     string
		current  float64
		baseline MetricBaseline
	}{
		{"Goroutines Total", float64(latest.Runtime.GoroutinesTotal), baseline.GoroutinesTotal},
		{"Goroutines Waiting", float64(latest.Runtime.GoroutinesWaiting), baseline.GoroutinesWaiting},
		{"Heap Alloc (bytes)", float64(latest.Runtime.HeapAllocBytes), baseline.HeapAllocBytes},
		{"Heap Objects", float64(latest.Runtime.HeapObjects), baseline.HeapObjects},
	}

	for _, check := range checks {
		zscore := CalculateZScore(check.current, check.baseline)
		if zscore > r.ZScoreThreshold || zscore < -r.ZScoreThreshold {
			anomalies = append(anomalies, anomaly{
				MetricName: check.name,
				Current:    check.current,
				Baseline:   check.baseline,
				ZScore:     zscore,
			})
		}
	}

	if len(anomalies) == 0 {
		return nil, nil
	}

	// Generate finding
	id, err := generateFindingID()
	if err != nil {
		return nil, err
	}

	var evidence []string
	for _, a := range anomalies {
		direction := "above"
		if a.ZScore < 0 {
			direction = "below"
		}
		evidence = append(evidence, fmt.Sprintf(
			"%s: %.2f (baseline: %.2f ± %.2f, Z-score: %.2f, %s mean)",
			a.MetricName, a.Current, a.Baseline.Mean, a.Baseline.StdDev, a.ZScore, direction,
		))
	}

	finding := model.Finding{
		ID:         id,
		Title:      fmt.Sprintf("Anomalous metric deviation detected (%d metrics)", len(anomalies)),
		Severity:   model.SeverityWarning,
		Confidence: model.ConfidenceHigh,
		Description: fmt.Sprintf(
			"Detected %d metric(s) deviating significantly (>%.1f standard deviations) from their historical baseline.",
			len(anomalies), r.ZScoreThreshold,
		),
		WhyItMatters:           "Statistical anomalies often indicate behavioral changes that threshold-based rules might miss. A sudden deviation from established patterns can signal performance degradation, resource leaks, or unexpected workload changes.",
		Evidence:               evidence,
		SnapshotIDs:            []string{latest.ID},
		SuggestedInvestigation: "1. Check if there was a recent deployment or configuration change. 2. Correlate with application logs to identify triggering events. 3. Compare with previous snapshots to understand the timeline of the deviation. 4. If the deviation persists, investigate the root cause using goroutine profiles and stack signature analysis.",
		Limitations:            "This rule requires at least 10 historical snapshots to establish a reliable baseline. Early in the application lifecycle, baselines may be unstable. Additionally, legitimate workload changes (e.g., traffic spikes) will trigger this rule even if they are not problematic.",
		RuleName:               r.Name(),
		Timestamp:              latest.Timestamp,
	}

	return []model.Finding{finding}, nil
}

// anomaly represents a single metric deviation.
type anomaly struct {
	MetricName string
	Current    float64
	Baseline   MetricBaseline
	ZScore     float64
}
