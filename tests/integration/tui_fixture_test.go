package integration

import (
	"context"
	"os/exec"
	"strings"
	"testing"
	"time"
)

// TestVisionTUI_FixtureLaunchQuitsCleanly launches the real `vision tui`
// binary against a fixture repository with recorded evidence (a task, a
// session, a file change, and a linked commit — see
// setupInspectionFixture), drives it with a piped 'q' keypress, and asserts
// it starts, renders the task list, and exits cleanly without a crash.
//
// A true interactive TUI is hard to drive from an automated test since it
// normally reads from a real terminal; here os.Stdin is a pipe instead
// (never a TTY), which internal/tui.Run treats as a legitimate
// non-interactive input source (raw mode is simply skipped), so 'q' is read
// and mapped to ActionQuit exactly the way it would be interactively. The
// command runs under a bounded context so a regression that makes the app
// loop block on input fails the test instead of hanging the suite.
func TestVisionTUI_FixtureLaunchQuitsCleanly(t *testing.T) {
	dir, taskID := setupInspectionFixture(t)

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	cmd := exec.CommandContext(ctx, binPath, "tui")
	cmd.Dir = dir
	cmd.Stdin = strings.NewReader("q")

	out, err := cmd.CombinedOutput()
	if ctx.Err() == context.DeadlineExceeded {
		t.Fatalf("vision tui did not exit within the timeout; output so far:\n%s", out)
	}
	if err != nil {
		t.Fatalf("vision tui: %v (%s)", err, out)
	}

	got := string(out)
	if !strings.Contains(got, taskID) {
		t.Errorf("expected the task list frame to reference task %s, got:\n%s", taskID, got)
	}
	// The task title is rendered at the end of the row and can be
	// truncated by the default 80-column fallback width used when stdout
	// is a pipe (not a real terminal, as here); truncation itself is
	// correct behavior, so only the untruncated task_id is asserted on.
}

// TestVisionTUI_EmptyRepositoryShowsExplicitEmptyState launches `vision
// tui` against a freshly initialized repository with no recorded tasks and
// asserts it shows the explicit empty state (capabilities/
// 08-read-only-tui.md's Acceptance Scenario 3) rather than crashing or
// rendering a blank/ambiguous screen.
func TestVisionTUI_EmptyRepositoryShowsExplicitEmptyState(t *testing.T) {
	dir := mustGitInitRepo(t)

	initCmd := exec.Command(binPath, "init")
	initCmd.Dir = dir
	if out, err := initCmd.CombinedOutput(); err != nil {
		t.Fatalf("vision init: %v (%s)", err, out)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	cmd := exec.CommandContext(ctx, binPath, "tui")
	cmd.Dir = dir
	cmd.Stdin = strings.NewReader("q")

	out, err := cmd.CombinedOutput()
	if ctx.Err() == context.DeadlineExceeded {
		t.Fatalf("vision tui did not exit within the timeout; output so far:\n%s", out)
	}
	if err != nil {
		t.Fatalf("vision tui: %v (%s)", err, out)
	}
	if !strings.Contains(string(out), "No tasks recorded.") {
		t.Errorf("expected explicit empty state, got:\n%s", out)
	}
}
