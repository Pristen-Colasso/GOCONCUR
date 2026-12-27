package cli

import (
	"bytes"
	"strings"
	"testing"
)

func TestApp_Run_NoArgs(t *testing.T) {
	app := newTestApp()
	code := app.Run(nil)

	if code != 2 {
		t.Errorf("expected exit code 2 for no args, got %d", code)
	}

	if !strings.Contains(app.stdoutString(), "Usage:") {
		t.Error("expected usage message in output")
	}
}

func TestApp_Run_UnknownCommand(t *testing.T) {
	app := newTestApp()
	code := app.Run([]string{"nonexistent"})

	if code != 2 {
		t.Errorf("expected exit code 2 for unknown command, got %d", code)
	}

	if !strings.Contains(app.stderrString(), "unknown command") {
		t.Error("expected 'unknown command' error in stderr")
	}
}

func TestApp_Run_Version(t *testing.T) {
	app := newTestApp()
	code := app.Run([]string{"version"})

	if code != 0 {
		t.Errorf("expected exit code 0, got %d", code)
	}

	if !strings.Contains(app.stdoutString(), "0.1.0-test") {
		t.Errorf("expected version in output, got: %s", app.stdoutString())
	}
}

func TestApp_Run_Help(t *testing.T) {
	app := newTestApp()
	code := app.Run([]string{"help"})

	if code != 0 {
		t.Errorf("expected exit code 0, got %d", code)
	}

	if !strings.Contains(app.stdoutString(), "Usage:") {
		t.Error("expected usage in help output")
	}
}

func TestApp_Run_HelpTopic(t *testing.T) {
	app := newTestApp()
	code := app.Run([]string{"help", "status"})

	if code != 0 {
		t.Errorf("expected exit code 0, got %d", code)
	}

	if !strings.Contains(app.stdoutString(), "status") {
		t.Error("expected status help content")
	}
}

func TestApp_Run_HelpUnknownTopic(t *testing.T) {
	app := newTestApp()
	code := app.Run([]string{"help", "nonexistent"})

	if code != 2 {
		t.Errorf("expected exit code 2 for unknown help topic, got %d", code)
	}
}

func TestApp_ExtractGlobalFlags_StorageDir(t *testing.T) {
	app := newTestApp()
	remaining := app.extractGlobalFlags([]string{"--storage-dir", "/tmp/test", "version"})

	if app.StorageDir != "/tmp/test" {
		t.Errorf("expected storage dir /tmp/test, got %s", app.StorageDir)
	}

	if len(remaining) != 1 || remaining[0] != "version" {
		t.Errorf("expected remaining args [version], got %v", remaining)
	}
}

func TestApp_ExtractGlobalFlags_StorageDirEquals(t *testing.T) {
	app := newTestApp()
	remaining := app.extractGlobalFlags([]string{"--storage-dir=/tmp/other", "version"})

	if app.StorageDir != "/tmp/other" {
		t.Errorf("expected storage dir /tmp/other, got %s", app.StorageDir)
	}

	if len(remaining) != 1 || remaining[0] != "version" {
		t.Errorf("expected remaining args [version], got %v", remaining)
	}
}

func TestFormatBytes(t *testing.T) {
	tests := []struct {
		input    uint64
		expected string
	}{
		{0, "0 B"},
		{500, "500 B"},
		{1024, "1.0 KiB"},
		{1536, "1.5 KiB"},
		{1048576, "1.0 MiB"},
		{1073741824, "1.0 GiB"},
	}

	for _, tc := range tests {
		got := formatBytes(tc.input)
		if got != tc.expected {
			t.Errorf("formatBytes(%d) = %q, want %q", tc.input, got, tc.expected)
		}
	}
}

func newTestApp() *App {
	return newTestAppWithBuffers()
}

// newTestAppWithBuffers creates an App with captured stdout/stderr for testing.
func newTestAppWithBuffers() *App {
	var stdout, stderr bytes.Buffer
	return &App{
		StorageDir: ".goconcur/snapshots",
		Stdout:     &stdout,
		Stderr:     &stderr,
		Version:    "0.1.0-test",
	}
}

func (a *App) stdoutString() string {
	if buf, ok := a.Stdout.(*bytes.Buffer); ok {
		return buf.String()
	}
	return ""
}

func (a *App) stderrString() string {
	if buf, ok := a.Stderr.(*bytes.Buffer); ok {
		return buf.String()
	}
	return ""
}
