package cli

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/Pristen-Colasso/GOCONCUR/internal/analyzer"
	"github.com/Pristen-Colasso/GOCONCUR/internal/server"
)

func (a *App) runServe(args []string) int {
	if len(args) > 0 {
		fmt.Fprintln(a.Stderr, "Error: serve command takes no arguments")
		return 2
	}

	engine := analyzer.NewDiagnosticEngine(
		&analyzer.SustainedGoroutineGrowthRule{},
		&analyzer.GrowingStackSignatureRule{},
		&analyzer.HighWaitingRatioRule{},
		&analyzer.NewStackSignaturesRule{},
		&analyzer.MutexContentionRule{},
		&analyzer.BlockContentionRule{},
		&analyzer.WorkerPoolSaturationRule{},
		&analyzer.AnomalousMetricDeviationRule{}, // NEW
	)

	srv := server.New(server.Config{
		Addr:           ":8080",
		StorageDir:     a.StorageDir,
		DiagEngine:     engine,
		AllowedOrigins: []string{"*"},
	})

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	go func() {
		<-ctx.Done()
		fmt.Fprintln(a.Stdout, "🛑 Shutting down API server...")
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if err := srv.Shutdown(shutdownCtx); err != nil {
			fmt.Fprintf(a.Stderr, "Error shutting down API server: %v\n", err)
		}
	}()

	if err := srv.Start(); err != nil {
		fmt.Fprintf(a.Stderr, "Error: API server failed: %v\n", err)
		return 1
	}
	return 0
}
