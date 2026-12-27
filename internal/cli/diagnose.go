package cli

import (
	"fmt"
	"strings"

	"github.com/Pristen-Colasso/GOCONCUR/internal/analyzer"
	"github.com/Pristen-Colasso/GOCONCUR/internal/model"
	"github.com/Pristen-Colasso/GOCONCUR/internal/snapshot"
)

func (a *App) runDiagnose(args []string) int {
	if len(args) > 0 {
		fmt.Fprintf(a.Stderr, "Error: diagnose command takes no arguments\n")
		return 2
	}

	summaries, err := snapshot.List(a.StorageDir)
	if err != nil {
		fmt.Fprintf(a.Stderr, "Error: failed to list snapshots: %v\n", err)
		return 1
	}

	if len(summaries) == 0 {
		fmt.Fprintln(a.Stdout, "No snapshots found. Run 'goconcur snapshot capture' first.")
		return 0
	}

	fmt.Fprintf(a.Stdout, "🔍 Analyzing %d snapshot(s)...\n\n", len(summaries))

	var views []*model.SnapshotView
	for _, sum := range summaries {
		snap, err := snapshot.Load(a.StorageDir, sum.ID)
		if err != nil {
			fmt.Fprintf(a.Stderr, "Warning: failed to load snapshot %s: %v\n", sum.ID, err)
			continue
		}
		views = append(views, snap.ToView())
	}

	if len(views) == 0 {
		fmt.Fprintln(a.Stderr, "Error: no snapshots could be loaded")
		return 1
	}

	engine := analyzer.NewDiagnosticEngine(
		&analyzer.SustainedGoroutineGrowthRule{},
		&analyzer.GrowingStackSignatureRule{},
		&analyzer.HighWaitingRatioRule{},
		&analyzer.NewStackSignaturesRule{},
		&analyzer.MutexContentionRule{},
		&analyzer.BlockContentionRule{},
	)

	findings, err := engine.Analyze(views)
	if err != nil {
		fmt.Fprintf(a.Stderr, "Error: diagnostic analysis failed: %v\n", err)
		return 1
	}

	if len(findings) == 0 {
		fmt.Fprintln(a.Stdout, "✅ No suspicious patterns detected.")
		return 0
	}

	// Group findings by severity
	critical, high, warning, info := 0, 0, 0, 0
	for _, f := range findings {
		switch f.Severity {
		case model.SeverityCritical:
			critical++
		case model.SeverityHigh:
			high++
		case model.SeverityWarning:
			warning++
		case model.SeverityInfo:
			info++
		}
	}

	fmt.Fprintf(a.Stdout, "⚠️  Detected %d finding(s)\n", len(findings))
	fmt.Fprintf(a.Stdout, "   Critical: %d | High: %d | Warning: %d | Info: %d\n\n",
		critical, high, warning, info)
	fmt.Fprintf(a.Stdout, "%s\n\n", strings.Repeat("=", 70))

	for i, f := range findings {
		severityIcon := severityIcon(f.Severity)
		fmt.Fprintf(a.Stdout, "[%d] %s %s\n", i+1, severityIcon, f.Title)
		fmt.Fprintf(a.Stdout, "    Severity: %-10s  Confidence: %s\n", f.Severity, f.Confidence)
		fmt.Fprintf(a.Stdout, "    Rule: %s\n", f.RuleName)
		fmt.Fprintf(a.Stdout, "    Time: %s\n\n", f.Timestamp.Format("2006-01-02 15:04:05"))

		fmt.Fprintf(a.Stdout, "    Description:\n      %s\n\n", f.Description)
		fmt.Fprintf(a.Stdout, "    Why it matters:\n      %s\n\n", f.WhyItMatters)

		fmt.Fprintln(a.Stdout, "    Evidence:")
		for _, ev := range f.Evidence {
			fmt.Fprintf(a.Stdout, "      • %s\n", ev)
		}
		fmt.Fprintln(a.Stdout)

		fmt.Fprintf(a.Stdout, "    Suggested investigation:\n      %s\n\n", f.SuggestedInvestigation)
		fmt.Fprintf(a.Stdout, "    Limitations:\n      %s\n", f.Limitations)

		if len(f.RelatedSignatureIDs) > 0 {
			fmt.Fprintf(a.Stdout, "    Related signatures: %s\n", strings.Join(f.RelatedSignatureIDs, ", "))
		}

		if i < len(findings)-1 {
			fmt.Fprintf(a.Stdout, "\n%s\n\n", strings.Repeat("-", 70))
		}
	}

	return 0
}

func severityIcon(s model.Severity) string {
	switch s {
	case model.SeverityCritical:
		return "🔴"
	case model.SeverityHigh:
		return "🟠"
	case model.SeverityWarning:
		return "🟡"
	case model.SeverityInfo:
		return "🔵"
	default:
		return "⚪"
	}
}
