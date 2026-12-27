package cli

import "fmt"

func (a *App) runVersion(args []string) int {
	if len(args) > 0 {
		fmt.Fprintln(a.Stderr, "Error: version command takes no arguments")
		return 2
	}

	fmt.Fprintf(a.Stdout, "goconcur version %s\n", a.Version)
	return 0
}

func (a *App) runHelp(topic string) int {
	switch topic {
	case "status":
		fmt.Fprintln(a.Stdout, "Usage: goconcur status")
		fmt.Fprintln(a.Stdout)
		fmt.Fprintln(a.Stdout, "Captures a fresh snapshot of the current process and displays runtime metrics.")
	case "snapshot":
		fmt.Fprintln(a.Stdout, "Usage: goconcur snapshot <subcommand> [arguments]")
		fmt.Fprintln(a.Stdout)
		fmt.Fprintln(a.Stdout, "Capture, list, inspect, or compare saved snapshots.")
		fmt.Fprintln(a.Stdout, "Run 'goconcur snapshot' to see available subcommands.")
	case "diagnose":
		fmt.Fprintln(a.Stdout, "Usage: goconcur diagnose")
		fmt.Fprintln(a.Stdout)
		fmt.Fprintln(a.Stdout, "Runs the diagnostic engine against saved snapshots and reports findings.")
	case "serve":
		fmt.Fprintln(a.Stdout, "Usage: goconcur serve")
		fmt.Fprintln(a.Stdout)
		fmt.Fprintln(a.Stdout, "Starts the API server for the web dashboard.")
	case "version":
		fmt.Fprintln(a.Stdout, "Usage: goconcur version")
		fmt.Fprintln(a.Stdout)
		fmt.Fprintln(a.Stdout, "Displays the Goconcur version.")
	default:
		fmt.Fprintf(a.Stderr, "Unknown help topic: %q\n\n", topic)
		a.printUsage()
		return 2
	}
	return 0
}
