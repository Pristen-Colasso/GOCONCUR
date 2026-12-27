# 🔍 Goconcur

> **Go Concurrency Intelligence & Diagnostics Platform**

Goconcur helps Go developers understand, monitor, and diagnose concurrency behavior in their applications. It provides runtime metrics, goroutine profiling, snapshot comparison, and intelligent diagnostics—all through a clean CLI and a modern web dashboard.

---

## ⚡ Features

- 📊 **Runtime Metrics**: Real-time goroutine counts, memory stats, and CPU usage.
- 🔬 **Goroutine Profiling**: Stack trace capture, normalization, and signature analysis.
- 📸 **Snapshot Engine**: Historical observations with powerful diff and comparison capabilities.
- 🧠 **Diagnostic Intelligence**: Rule-based and statistical anomaly detection (Z-score baselines).
- 🔒 **Mutex & Block Profiling**: Deep synchronization contention analysis.
- 💻 **CLI & Web Dashboard**: Seamless terminal workflows and a modern Next.js visual interface.
- 🛠️ **SDK Instrumentation**: Application-level worker pool and task lifecycle tracking.

---

## 🚀 Quick Start

### 📦 Installation

```bash
# Clone the repository
git clone https://github.com/Pristen-Colasso/GOCONCUR.git
cd GOCONCUR

# Build the CLI binary
go build -o bin/goconcur ./cmd/goconcur

# (Optional) Build the web dashboard
cd web/dashboard
npm install
npm run build
cd ../..
```

### ⚡ Basic Usage

```bash
# Capture current runtime state
./bin/goconcur status

# Capture and save a snapshot
./bin/goconcur snapshot capture

# List all saved snapshots
./bin/goconcur snapshot list

# Compare two snapshots
./bin/goconcur snapshot compare <id1> <id2>

# Run the diagnostic engine
./bin/goconcur diagnose

# Show statistical baselines
./bin/goconcur baseline
```

### 🌐 Web Dashboard

```bash
# Terminal 1: Start the Go API server
./bin/goconcur serve

# Terminal 2: Start the Next.js dashboard
cd web/dashboard
npm run dev

# Open your browser to http://localhost:3000
```

## 🛠️ SDK Instrumentation
Instrument your application to expose application-level worker pool metrics to Goconcur:

```go
package main

import (
    "time"
    "github.com/Pristen-Colasso/GOCONCUR/internal/sdk"
)

func main() {
    // Periodically update worker pool metrics in the background
    go func() {
        ticker := time.NewTicker(1 * time.Second)
        defer ticker.Stop()
        
        for range ticker.C {
            sdk.GlobalRegistry.UpdateWorkerPool("email-processor", sdk.WorkerPoolMetrics{
                Name:           "email-processor",
                ActiveWorkers:  getActiveWorkerCount(),
                QueuedTasks:    getQueueDepth(),
                CompletedTasks: getCompletedCount(),
                AvgDurationMs:  getAverageDuration(),
            })
        }
    }()

    // Your application logic...
}
```

## 🏗️ Architecture

```text
┌─────────────────────────────────────────────────────────────────┐
│                        Goconcur Platform                        │
├─────────────────────────────────────────────────────────────────┤
│  CLI (cmd/goconcur)             │  Web Dashboard (web/dashboard)│
├─────────────────────────────────────────────────────────────────┤
│                    HTTP API (internal/server)                   │
├─────────────────────────────────────────────────────────────────┤
│  Diagnostic Engine      │  Snapshot Engine      │  Analyzer     │
│  (internal/analyzer)    │  (internal/snapshot)  │  (stacks,     │
│                         │                       │   baselines)  │
├─────────────────────────────────────────────────────────────────┤
│                  Collector (internal/collector)                 │
│  Runtime Metrics  │  Goroutine Profile  │  Mutex / Block        │
├─────────────────────────────────────────────────────────────────┤
│            Go Runtime (runtime, runtime/pprof, runtime/trace)   │
└─────────────────────────────────────────────────────────────────┘
```

## 👨‍💻 Development

### Running Tests

```bash
# Run all unit tests
go test ./...

# Run tests with the race detector
go test -race ./...

# Run performance benchmarks
go test -bench=. -benchmem ./...

# Run end-to-end integration tests
go test -v ./tests/...
```

## 📋 Diagnostic Rules
Goconcur includes a robust, explainable rules engine:

1. 📈 **Sustained Goroutine Growth**: Detects monotonic goroutine count increases over time.
2. 🧱 **Growing Stack Signature**: Identifies specific stack patterns that are accumulating.
3. ⏳ **High Waiting Ratio**: Flags when an abnormal percentage of goroutines are blocked.
4. 🆕 **New Stack Signatures**: Detects the sudden appearance of new goroutine types.
5. 🔒 **Mutex Contention**: Identifies lock hotspots and synchronization bottlenecks.
6. 🛑 **Block Contention**: Finds blocking operation hotspots (channels, I/O, etc.).
7. 🏭 **Worker Pool Saturation**: Detects queue buildup relative to active workers (via SDK).
8. 📉 **Anomalous Metric Deviation**: Statistical anomaly detection using Z-score baselines.

---

---

