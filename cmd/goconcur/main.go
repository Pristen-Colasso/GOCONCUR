package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/Pristen-Colasso/GOCONCUR/internal/analyzer"
	"github.com/Pristen-Colasso/GOCONCUR/internal/model"
	"github.com/Pristen-Colasso/GOCONCUR/internal/snapshot"
)

func main() {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)

	fmt.Println("🚀 Goconcur: Go Concurrency Intelligence & Diagnostics Platform")
	fmt.Println("Press Ctrl+C to exit.")
	fmt.Println("==================================================")

	const storageDir = ".goconcur/snapshots"

	// Capture 3 snapshots to have enough data for diagnostics
	for i := 1; i <= 3; i++ {
		fmt.Printf("\n📸 [Phase 3] Capturing snapshot %d...\n", i)
		snap, err := snapshot.Capture(ctx, "goconcur-demo", "0.1.0")
		if err != nil {
			log.Printf("⚠️  Failed to capture snapshot %d: %v\n", i, err)
			continue
		}

		if err := snapshot.Save(storageDir, snap); err != nil {
			log.Printf("⚠️  Failed to save snapshot %d: %v\n", i, err)
		} else {
			fmt.Printf("✅ Snapshot %d saved: ID=%s (Goroutines: %d, Signatures: %d)\n",
				i, snap.ID, snap.Runtime.GoroutinesTotal, len(snap.AnalyzedStacks))
		}

		if i < 3 {
			time.Sleep(100 * time.Millisecond)
		}
	}

	// --- PHASE 6: Run Diagnostic Engine ---
	fmt.Println("\n🔍 [Phase 6] Running diagnostic engine...")

	// Load all snapshots
	summaries, err := snapshot.List(storageDir)
	if err != nil {
		log.Printf("⚠️  Failed to list snapshots: %v\n", err)
	} else {
		var snapshots []*model.SnapshotView
		for _, sum := range summaries {
			snap, err := snapshot.Load(storageDir, sum.ID)
			if err != nil {
				log.Printf("⚠️  Failed to load snapshot %s: %v\n", sum.ID, err)
				continue
			}
			snapshots = append(snapshots, snap.ToView())
		}

		// Create diagnostic engine with all rules
		engine := analyzer.NewDiagnosticEngine(
			&analyzer.SustainedGoroutineGrowthRule{},
			&analyzer.GrowingStackSignatureRule{},
			&analyzer.HighWaitingRatioRule{},
			&analyzer.NewStackSignaturesRule{},
		)

		// Analyze
		findings, err := engine.Analyze(snapshots)
		if err != nil {
			log.Printf("⚠️  Diagnostic analysis failed: %v\n", err)
		} else {
			if len(findings) == 0 {
				fmt.Println("✅ No suspicious patterns detected.")
			} else {
				fmt.Printf("⚠️  Detected %d potential issues:\n\n", len(findings))

				for i, finding := range findings {
					fmt.Printf("Finding %d: %s\n", i+1, finding.Title)
					fmt.Printf("  Severity: %s | Confidence: %s\n", finding.Severity, finding.Confidence)
					fmt.Printf("  Rule: %s\n", finding.RuleName)
					fmt.Printf("  Description: %s\n", finding.Description)
					fmt.Printf("  Why it matters: %s\n", finding.WhyItMatters)
					fmt.Printf("  Evidence:\n")
					for _, ev := range finding.Evidence {
						fmt.Printf("    • %s\n", ev)
					}
					fmt.Printf("  Suggested investigation: %s\n", finding.SuggestedInvestigation)
					fmt.Printf("  Limitations: %s\n", finding.Limitations)
					fmt.Printf("  Related snapshots: %v\n", finding.SnapshotIDs)
					if len(finding.RelatedSignatureIDs) > 0 {
						fmt.Printf("  Related signatures: %v\n", finding.RelatedSignatureIDs)
					}
					fmt.Println()
				}
			}
		}
	}

	fmt.Println("==================================================")

	// --- Graceful Shutdown ---
	fmt.Println("\nWaiting for Ctrl+C to exit...")
	select {
	case <-ctx.Done():
		fmt.Println("\nContext cancelled. Shutting down...")
	case sig := <-sigChan:
		fmt.Printf("\nReceived signal: %v. Initiating graceful shutdown...\n", sig)
		cancel()
	}

	fmt.Println("✅ Goconcur stopped cleanly.")
}
