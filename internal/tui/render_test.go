package tui

import (
	"bytes"
	"os"
	"strings"
	"testing"
	"time"
)

func TestFrame_TaskList(t *testing.T) {
	m := NewModel(fixtureTasks())
	joined := strings.Join(Frame(m, false), "\n")
	if !strings.Contains(joined, "task-1") {
		t.Errorf("expected task list frame to contain task-1, got:\n%s", joined)
	}
}

func TestFrame_Timeline(t *testing.T) {
	m := NewModel(fixtureTasks())
	m.Handle(ActionEnter)
	m.SetEvidenceSet(buildFixtureEvidenceSet())
	joined := strings.Join(Frame(m, false), "\n")
	if !strings.Contains(joined, "Events") {
		t.Errorf("expected timeline frame, got:\n%s", joined)
	}
}

func TestFrame_Detail(t *testing.T) {
	m := NewModel(fixtureTasks())
	m.Handle(ActionEnter)
	m.SetEvidenceSet(buildFixtureEvidenceSet())
	m.Handle(ActionEnter) // drill into the first row's detail
	joined := strings.Join(Frame(m, false), "\n")
	if !strings.Contains(joined, "== Event ==") {
		t.Errorf("expected detail frame, got:\n%s", joined)
	}
}

func TestFrame_Quit(t *testing.T) {
	m := NewModel(fixtureTasks())
	m.Handle(ActionQuit)
	joined := strings.Join(Frame(m, false), "\n")
	if joined != "Goodbye." {
		t.Errorf("expected quit frame, got:\n%s", joined)
	}
}

func TestFrame_DetailWithNothingSelectedIsExplicit(t *testing.T) {
	m := &Model{Screen: ScreenDetail}
	joined := strings.Join(Frame(m, false), "\n")
	if !strings.Contains(joined, "Nothing selected.") {
		t.Errorf("expected explicit empty detail state, got:\n%s", joined)
	}
}

func TestWriteFrame_ClearsScreenAndTruncatesToSize(t *testing.T) {
	var buf bytes.Buffer
	lines := []string{"short", "this line is definitely longer than ten columns", "third", "fourth"}
	WriteFrame(&buf, lines, 3, 10)

	out := buf.String()
	if !strings.HasPrefix(out, "\x1b[2J\x1b[H") {
		t.Fatalf("expected leading clear-screen + cursor-home sequence, got: %q", out)
	}
	body := strings.TrimPrefix(out, "\x1b[2J\x1b[H")
	got := strings.Split(strings.TrimRight(body, "\r\n"), "\r\n")

	// rows=3 means at most 2 content lines (rows-1).
	if len(got) != 2 {
		t.Fatalf("expected 2 lines for rows=3, got %d: %v", len(got), got)
	}
	// First line is always reset (no ANSI codes to begin with, but always added).
	if !strings.HasPrefix(got[0], "short") {
		t.Errorf("expected first line unmodified, got %q", got[0])
	}
	// Second line is truncated with ellipsis and ends with reset.
	if !strings.Contains(got[1], "…") {
		t.Errorf("expected second line truncated with ellipsis, got %q", got[1])
	}
}

func TestWriteFrame_DefaultsForNonPositiveSize(t *testing.T) {
	var buf bytes.Buffer
	WriteFrame(&buf, []string{"a", "b"}, 0, 0)
	out := buf.String()
	// Lines now have reset codes appended, so look for "a" and "b" anywhere in the output.
	if !strings.Contains(out, "a") || !strings.Contains(out, "b") {
		t.Fatalf("expected both lines rendered under the default size, got: %q", out)
	}
}

// TestRun_QuitsPromptlyOnQAndNeverBlocksOnANonTerminal drives Run end to
// end through a pipe (never a real terminal, so raw mode is a no-op) with
// no recorded tasks, proving the app loop starts, renders the empty state,
// and returns as soon as 'q' arrives — with a hard timeout guard so a
// regression that makes the loop block on input can never hang the test
// suite.
func TestRun_QuitsPromptlyOnQAndNeverBlocksOnANonTerminal(t *testing.T) {
	inR, inW, err := os.Pipe()
	if err != nil {
		t.Fatalf("os.Pipe: %v", err)
	}
	defer inR.Close()

	var out bytes.Buffer
	opts := RunOptions{
		In:  inR,
		Out: &out,
		Size: func() (int, int) {
			return 24, 80
		},
	}

	done := make(chan error, 1)
	go func() {
		// Deps.DB is intentionally nil: with no recorded tasks, Enter is a
		// no-op (see Model.handleTaskList), so CmdLoadTask, and therefore
		// any database access, can never be reached.
		done <- Run(Deps{}, nil, opts)
	}()

	if _, err := inW.Write([]byte("q")); err != nil {
		t.Fatalf("write 'q': %v", err)
	}
	inW.Close()

	select {
	case err := <-done:
		if err != nil {
			t.Fatalf("Run returned an error: %v", err)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("Run did not return within 5s of receiving 'q'; the app loop is blocking")
	}

	if !strings.Contains(out.String(), "No tasks recorded.") {
		t.Errorf("expected the empty task-list frame to have been rendered, got:\n%s", out.String())
	}
}
