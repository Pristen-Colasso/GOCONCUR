package cli

import (
	"fmt"
	"io"
	"os"
	"strings"
)

// App holds CLI-wide configuration and dependencies.
type App struct {
	StorageDir string
	Stdout     io.Writer
	Stderr     io.Writer
	Version    string
}

// NewApp creates a new CLI application with defaults.
func NewApp(version string) *App {
	storageDir := os.Getenv("GOCONCUR_STORAGE_DIR")
	if storageDir == "" {
		storageDir = ".goconcur/snapshots"
	}

	return &App{
		StorageDir: storageDir,
		Stdout:     os.Stdout,
		Stderr:     os.Stderr,
		Version:    version,
	}
}

// Run parses arguments and dispatches to the appropriate command.
// Returns an exit code (0 = success, 1 = error, 2 = usage error).
func (a *App) Run(args []string) int {
	if len(args) < 1 {
		a.printUsage()
		return 2
	}

	// Extract global flags first
	cmdArgs := a.extractGlobalFlags(args)

	if len(cmdArgs) == 0 {
		a.printUsage()
		return 2
	}

	command := cmdArgs[0]
	rest := cmdArgs[1:]

	switch command {
	case "baseline":
		return a.runBaseline(rest)
	case "status":
		return a.runStatus(rest)
	case "snapshot":
		return a.runSnapshot(rest)
	case "diagnose":
		return a.runDiagnose(rest)
	case "serve":
		return a.runServe(rest)
	case "version":
		return a.runVersion(rest)
	case "help":
		if len(rest) == 0 {
			a.printUsage()
			return 0
		}
		if len(rest) > 1 {
			fmt.Fprintln(a.Stderr, "Error: help takes at most one topic")
			return 2
		}
		return a.runHelp(rest[0])
	default:
		fmt.Fprintf(a.Stderr, "Error: unknown command %q\n\n", command)
		a.printUsage()
		return 2
	}
}

// extractGlobalFlags pulls out flags that apply to all commands (like --storage-dir).
// Returns the remaining arguments with global flags removed.
func (a *App) extractGlobalFlags(args []string) []string {
	var remaining []string
	for i := 0; i < len(args); i++ {
		arg := args[i]
		if strings.HasPrefix(arg, "--storage-dir=") {
			a.StorageDir = strings.TrimPrefix(arg, "--storage-dir=")
			continue
		}
		if arg == "--storage-dir" && i+1 < len(args) {
			a.StorageDir = args[i+1]
			i++ // skip next arg
			continue
		}
		remaining = append(remaining, arg)
	}
	return remaining
}

func (a *App) printUsage() {
	fmt.Fprintln(a.Stdout, "Goconcur — Go Concurrency Intelligence & Diagnostics Platform")
	fmt.Fprintln(a.Stdout)
	fmt.Fprintln(a.Stdout, "Usage:")
	fmt.Fprintln(a.Stdout, "  goconcur <command> [arguments]")
	fmt.Fprintln(a.Stdout)
	fmt.Fprintln(a.Stdout, "Commands:")
	fmt.Fprintln(a.Stdout, "  status                Show current runtime state")
	fmt.Fprintln(a.Stdout, "  snapshot capture      Capture and save a new snapshot")
	fmt.Fprintln(a.Stdout, "  snapshot list         List all saved snapshots")
	fmt.Fprintln(a.Stdout, "  snapshot show <id>    Show details of a snapshot")
	fmt.Fprintln(a.Stdout, "  snapshot compare <a> <b>  Compare two snapshots")
	fmt.Fprintln(a.Stdout, "  diagnose              Run diagnostic engine on snapshots")
	fmt.Fprintln(a.Stdout, "  serve                 Start the API server for the web dashboard")
	fmt.Fprintln(a.Stdout, "  version               Show version information")
	fmt.Fprintln(a.Stdout, "  help <command>        Show help for a command")
	fmt.Fprintln(a.Stdout)
	fmt.Fprintln(a.Stdout, "Global Flags:")
	fmt.Fprintln(a.Stdout, "  --storage-dir <path>  Snapshot storage directory (default: .goconcur/snapshots)")
	fmt.Fprintln(a.Stdout)
	fmt.Fprintln(a.Stdout, "Environment Variables:")
	fmt.Fprintln(a.Stdout, "  GOCONCUR_STORAGE_DIR  Default snapshot storage directory")
	fmt.Fprintln(a.Stdout, "  baseline              Show current statistical baselines")
}
