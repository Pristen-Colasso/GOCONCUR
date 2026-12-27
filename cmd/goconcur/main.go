package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"os/signal"
	"sync"
	"syscall"
	"time"

	"github.com/Pristen-Colasso/GOCONCUR/internal/analyzer"
	"github.com/Pristen-Colasso/GOCONCUR/internal/collector"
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

	// Phase 7: Enable mutex and block profiling
	fmt.Println("\n⚙️  [Phase 7] Enabling mutex and block profiling...")
	if err := collector.ConfigureProfiling(collector.ProfileConfig{
		MutexProfileFraction: 1, // Sample every mutex contention
		BlockProfileRate:     1, // Sample every blocking event
	}); err != nil {
		log.Printf("⚠️  Failed to enable profiling: %v\n", err)
	} else {
		fmt.Println("✅ Profiling enabled (mutex and block)")
	}

	const storageDir = ".goconcur/snapshots"

	// Simulate some concurrent work to generate contention data
	fmt.Println("\n🔧 Simulating concurrent workload...")
	simulateWorkload()

	// Capture 3 snapshots
	for i := 1; i <= 3; i++ {
		fmt.Printf("\n📸 [Phase 3] Capturing snapshot %d...\n", i)
		snap, err := snapshot.Capture(ctx, "goconcur-demo", "0.2.0")
		if err != nil {
			log.Printf("⚠️  Failed to capture snapshot %d: %v\n", i, err)
			continue
		}

		if err := snapshot.Save(storageDir, snap); err != nil {
			log.Printf("⚠️  Failed to save snapshot %d: %v\n", i, err)
		} else {
			fmt.Printf("✅ Snapshot %d saved: ID=%s\n", i, snap.ID)
			fmt.Printf("   • Goroutines: %d, Signatures: %d\n",
				snap.Runtime.GoroutinesTotal, len(snap.AnalyzedStacks))
			fmt.Printf("   • Mutex contentions: %d sites\n", len(snap.MutexContentions))
			fmt.Printf("   • Block contentions: %d sites\n", len(snap.BlockContentions))
		}

		if i < 3 {
			simulateWorkload()
			time.Sleep(100 * time.Millisecond)
		}
	}

	// Run diagnostic engine
	fmt.Println("\n🔍 [Phase 6] Running diagnostic engine...")

	summaries, err := snapshot.List(storageDir)
	if err != nil {
		log.Printf("⚠️  Failed to list snapshots: %v\n", err)
	} else {
		var views []*model.SnapshotView
		for _, sum := range summaries {
			snap, err := snapshot.Load(storageDir, sum.ID)
			if err != nil {
				log.Printf("⚠️  Failed to load snapshot %s: %v\n", sum.ID, err)
				continue
			}
			views = append(views, snap.ToView())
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

// simulateWorkload creates some mutex and blocking contention for demonstration
func simulateWorkload() {
	var mu sync.Mutex
	var wg sync.WaitGroup

	// Create mutex contention
	for i := 0; i < 10; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := 0; j < 100; j++ {
				mu.Lock()
				time.Sleep(time.Microsecond) // Hold lock briefly
				mu.Unlock()
			}
		}()
	}

	// Create some blocking (channel operations)
	ch := make(chan int, 10)
	for i := 0; i < 5; i++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			for j := 0; j < 20; j++ {
				ch <- j
				time.Sleep(time.Microsecond)
			}
		}(i)
	}

	wg.Wait()
}
