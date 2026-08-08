// Package integration contains end-to-end tests that exercise the built
// vision binary.
package integration

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// binPath holds the path to the vision binary built once for all smoke
// tests in this package.
var binPath string

// fixtureBinPath holds the path to the tests/fixtures/interactive-cli
// fixture binary, built once for all PTY-driving integration tests in this
// package (see pty_runner_test.go and pty_failure_isolation_test.go).
var fixtureBinPath string

func TestMain(m *testing.M) {
	dir, err := os.MkdirTemp("", "vision-smoke-*")
	if err != nil {
		panic(err)
	}
	defer os.RemoveAll(dir)

	binPath = filepath.Join(dir, "vision")

	cmd := exec.Command("go", "build", "-o", binPath, "./../../cmd/vision")
	cmd.Dir = mustModuleRoot()
	out, err := cmd.CombinedOutput()
	if err != nil {
		panic("failed to build vision binary: " + err.Error() + "\n" + string(out))
	}

	fixtureBinPath = filepath.Join(dir, "interactive-cli")
	fixtureCmd := exec.Command("go", "build", "-o", fixtureBinPath, "./../../tests/fixtures/interactive-cli")
	fixtureCmd.Dir = mustModuleRoot()
	if out, err := fixtureCmd.CombinedOutput(); err != nil {
		panic("failed to build interactive-cli fixture: " + err.Error() + "\n" + string(out))
	}

	os.Exit(m.Run())
}

// mustModuleRoot returns the repository root so the build command runs with
// the correct working directory regardless of the test invocation location.
func mustModuleRoot() string {
	wd, err := os.Getwd()
	if err != nil {
		panic(err)
	}
	return wd
}

func TestHelpOnNoArgs(t *testing.T) {
	cmd := exec.Command(binPath)
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("expected exit 0 with no args, got error: %v (output: %s)", err, out)
	}
	if !strings.Contains(string(out), "Usage:") {
		t.Errorf("expected usage output, got: %s", out)
	}
}

func TestHelpCommand(t *testing.T) {
	for _, args := range [][]string{{"help"}, {"--help"}, {"-h"}} {
		cmd := exec.Command(binPath, args...)
		out, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("args %v: expected exit 0, got error: %v (output: %s)", args, err, out)
		}
		if !strings.Contains(string(out), "Usage:") {
			t.Errorf("args %v: expected usage output, got: %s", args, out)
		}
	}
}

func TestVersionCommand(t *testing.T) {
	for _, args := range [][]string{{"version"}, {"--version"}} {
		cmd := exec.Command(binPath, args...)
		out, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("args %v: expected exit 0, got error: %v (output: %s)", args, err, out)
		}
		if !strings.Contains(string(out), "vision version") {
			t.Errorf("args %v: expected version output, got: %s", args, out)
		}
	}
}

func TestUnknownCommand(t *testing.T) {
	cmd := exec.Command(binPath, "definitely-not-a-real-command")
	var stderr strings.Builder
	cmd.Stderr = &stderr
	err := cmd.Run()

	exitErr, ok := err.(*exec.ExitError)
	if !ok {
		t.Fatalf("expected a non-zero exit error, got: %v", err)
	}
	if exitErr.ExitCode() == 0 {
		t.Errorf("expected non-zero exit code, got 0")
	}
	if !strings.Contains(stderr.String(), "unknown command") {
		t.Errorf("expected 'unknown command' diagnostic on stderr, got: %s", stderr.String())
	}
}

func TestUnknownCommandIsRejected(t *testing.T) {
	// Every command in the documented CLI surface (init/start/status/stop/
	// run/timeline/inspect/history/search/export/tui/hook) is implemented
	// as of Phase 8 and covered by its own integration tests; this checks
	// that a genuinely unrecognized command still hits the unknown-command
	// path rather than silently doing nothing.
	cmd := exec.Command(binPath, "definitely-not-a-real-command")
	var stderr strings.Builder
	cmd.Stderr = &stderr
	err := cmd.Run()

	exitErr, ok := err.(*exec.ExitError)
	if !ok {
		t.Fatalf("expected a non-zero exit error, got: %v", err)
	}
	if exitErr.ExitCode() == 0 {
		t.Errorf("expected non-zero exit code, got 0")
	}
	if !strings.Contains(stderr.String(), "unknown command") {
		t.Errorf("expected 'unknown command' diagnostic on stderr, got: %s", stderr.String())
	}
}
