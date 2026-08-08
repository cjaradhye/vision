package tui

import (
	"bufio"
	"database/sql"
	"io"
	"os"
	"os/signal"
	"syscall"

	"golang.org/x/term"

	"vision/internal/query"
)

// Deps bundles the read-only query access the app loop uses to load one
// task's evidence on demand. This is the only way Run touches the
// database: every access is an existing internal/query read function
// (query.InspectTask), never a write path.
type Deps struct {
	DB           *sql.DB
	RepositoryID string
}

// RunOptions configures one TUI session's I/O, so tests can drive Run
// against pipes/buffers instead of a real terminal.
type RunOptions struct {
	// In is read one key press at a time (see input.go). It is put into
	// raw mode for the duration of Run if and only if it is backed by a
	// real terminal (term.IsTerminal); a pipe (as tests and non-interactive
	// use provide) is a legitimate input source and is read as-is.
	In *os.File
	// Out receives every rendered frame.
	Out io.Writer
	// Size reports the current (rows, cols) to render into. Callers
	// typically wire this to term.GetSize on Out's fd, falling back to a
	// fixed default when Out is not a terminal (see cmd/vision's `vision
	// tui` wiring).
	Size func() (rows, cols int)
}

// Run drives the interactive read-only TUI loop until the user quits (q,
// Ctrl-C) or the input stream ends (EOF), always restoring the terminal to
// its original mode before returning — including when a panic propagates
// through this call, via defer, per Safe Failure (recording/UI problems
// must never leave the developer's terminal broken). It performs no writes
// of any kind: the only database access is query.InspectTask, invoked in
// response to CmdLoadTask.
func Run(deps Deps, tasks []query.TaskSummary, opts RunOptions) error {
	model := NewModel(tasks)
	reader := bufio.NewReader(opts.In)

	restore := makeRawIfTerminal(opts.In)
	defer restore()

	// Determine if color is supported: stdout is a TTY and NO_COLOR is not set.
	isTerminal := term.IsTerminal(int(os.Stdout.Fd()))
	color := isTerminal && os.Getenv("NO_COLOR") == ""
	render := func() {
		rows, cols := opts.Size()
		WriteFrame(opts.Out, Frame(model, color), rows, cols)
	}
	render()

	resize := make(chan os.Signal, 1)
	signal.Notify(resize, syscall.SIGWINCH)
	defer signal.Stop(resize)

	type keyResult struct {
		action Action
		err    error
	}
	keys := make(chan keyResult)
	go func() {
		for {
			action, err := ReadAction(reader)
			keys <- keyResult{action, err}
			if err != nil {
				return
			}
		}
	}()

	for {
		select {
		case <-resize:
			render()
		case kr := <-keys:
			if kr.err != nil {
				if kr.err == io.EOF {
					return nil
				}
				return kr.err
			}

			switch model.Handle(kr.action) {
			case CmdQuit:
				render()
				return nil
			case CmdLoadTask:
				if taskID := model.SelectedTaskID(); taskID != "" {
					// A load failure (e.g. the task was deleted out from
					// under us) is not fatal: the model simply stays on
					// the task list rather than crashing the TUI.
					if set, err := query.InspectTask(deps.DB, deps.RepositoryID, taskID); err == nil {
						model.SetEvidenceSet(set)
					}
				}
			}
			render()
		}
	}
}

// makeRawIfTerminal puts f into raw mode for the duration of the TUI
// session, if and only if f is actually a terminal — driving the TUI from a
// pipe (as fixture/no-mutation tests do) is a legitimate non-interactive
// use, so a non-TTY fd is not an error. The returned restore function is
// always safe to call, including more than once.
func makeRawIfTerminal(f *os.File) (restore func()) {
	if f == nil || !term.IsTerminal(int(f.Fd())) {
		return func() {}
	}
	state, err := term.MakeRaw(int(f.Fd()))
	if err != nil {
		return func() {}
	}
	restored := false
	return func() {
		if restored {
			return
		}
		restored = true
		_ = term.Restore(int(f.Fd()), state)
	}
}
