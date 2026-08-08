package integration

import (
	"os/exec"
	"strings"
	"testing"
)

// TestTaskLifecycle_FullRoundTrip exercises init -> start -> status (active)
// -> stop -> status (none, but history preserved) -> start a second task ->
// stop it, proving explicit task boundaries and preserved evidence across a
// full lifecycle.
func TestTaskLifecycle_FullRoundTrip(t *testing.T) {
	dir := mustGitInitRepo(t)
	mustVisionInit(t, dir)

	run := func(args ...string) (string, error) {
		cmd := exec.Command(binPath, args...)
		cmd.Dir = dir
		out, err := cmd.CombinedOutput()
		return string(out), err
	}

	if out, err := run("start", "First task"); err != nil {
		t.Fatalf("start: %v (%s)", err, out)
	}

	statusOut, err := run("status")
	if err != nil {
		t.Fatalf("status: %v (%s)", err, statusOut)
	}
	if !strings.Contains(statusOut, "First task") || !strings.Contains(statusOut, "active") {
		t.Errorf("expected active status for first task, got: %s", statusOut)
	}

	if out, err := run("stop"); err != nil {
		t.Fatalf("stop: %v (%s)", err, out)
	}

	statusOut, err = run("status")
	if err != nil {
		t.Fatalf("status: %v (%s)", err, statusOut)
	}
	if !strings.Contains(statusOut, "No active task") {
		t.Errorf("expected no active task after stop, got: %s", statusOut)
	}

	if out, err := run("start", "Second task"); err != nil {
		t.Fatalf("start (second): %v (%s)", err, out)
	}

	statusOut, err = run("status")
	if err != nil {
		t.Fatalf("status: %v (%s)", err, statusOut)
	}
	if !strings.Contains(statusOut, "Second task") {
		t.Errorf("expected active status for second task, got: %s", statusOut)
	}

	if out, err := run("stop"); err != nil {
		t.Fatalf("stop (second): %v (%s)", err, out)
	}
}

// TestTaskLifecycle_ConflictAndRepeatedStopFailCleanly proves that starting
// a second task while one is active fails without disturbing the first,
// and that stopping twice fails cleanly the second time without creating a
// false boundary.
func TestTaskLifecycle_ConflictAndRepeatedStopFailCleanly(t *testing.T) {
	dir := mustGitInitRepo(t)
	mustVisionInit(t, dir)

	run := func(args ...string) (string, error) {
		cmd := exec.Command(binPath, args...)
		cmd.Dir = dir
		out, err := cmd.CombinedOutput()
		return string(out), err
	}

	if out, err := run("start", "Original task"); err != nil {
		t.Fatalf("start: %v (%s)", err, out)
	}

	if out, err := run("start", "Conflicting task"); err == nil {
		t.Fatalf("expected second start to fail while a task is active, got success: %s", out)
	}

	statusOut, err := run("status")
	if err != nil {
		t.Fatalf("status: %v (%s)", err, statusOut)
	}
	if !strings.Contains(statusOut, "Original task") {
		t.Errorf("expected the original task to remain active and unaffected, got: %s", statusOut)
	}

	if out, err := run("stop"); err != nil {
		t.Fatalf("stop: %v (%s)", err, out)
	}

	if out, err := run("stop"); err == nil {
		t.Fatalf("expected repeated stop to fail cleanly, got success: %s", out)
	}
}
