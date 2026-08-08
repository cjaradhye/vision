package pty

import (
	"fmt"
	"io"
	"os"
	"os/exec"
	"syscall"
	"time"

	"github.com/creack/pty"

	"vision/internal/recorder"
)

// Handle is a launched, PTY-attached child process, ready to be driven to
// completion via Run.
type Handle struct {
	// PTY is the PTY master file descriptor; reads/writes to it are the
	// child's terminal I/O.
	PTY *os.File
	// Cmd is the underlying *exec.Cmd for the child process.
	Cmd *exec.Cmd

	closer *closeOnce
}

// Start launches opts.Command as a child process attached to a new PTY,
// with the parent process's environment plus opts.Env appended (so extra
// vars win on conflict), opts.Dir as the working directory, and
// opts.InitialSize as the PTY's starting terminal size.
//
// Start only fails for real launch problems (executable not found,
// PTY allocation failure, etc.); it performs no recording or persistence,
// so it has nothing to fail open around.
func Start(opts Options) (*Handle, error) {
	path, err := exec.LookPath(opts.Command)
	if err != nil {
		return nil, fmt.Errorf("pty: start: %w", err)
	}

	cmd := exec.Command(path, opts.Args...)
	cmd.Dir = opts.Dir
	cmd.Env = append(append([]string{}, os.Environ()...), opts.Env...)

	ws := &pty.Winsize{Rows: opts.InitialSize.Rows, Cols: opts.InitialSize.Cols}
	ptmx, err := pty.StartWithSize(cmd, ws)
	if err != nil {
		return nil, fmt.Errorf("pty: start %q: %w", opts.Command, err)
	}

	h := &Handle{PTY: ptmx, Cmd: cmd}
	h.closer = newCloseOnce(ptmx.Close)
	return h, nil
}

// Resize sets the PTY's terminal size. It is safe to call at any point
// during the session, e.g. in response to a SIGWINCH.
func (h *Handle) Resize(size Size) error {
	return pty.Setsize(h.PTY, &pty.Winsize{Rows: size.Rows, Cols: size.Cols})
}

// Signal delivers sig to the child process. Vision forwards SIGINT/SIGTERM
// here rather than letting them hit Vision's own default disposition, so
// the child observes the signal exactly as it would from a real terminal.
func (h *Handle) Signal(sig os.Signal) error {
	if h.Cmd.Process == nil {
		return nil
	}
	return h.Cmd.Process.Signal(sig)
}

// closePTY closes the PTY master exactly once, regardless of how many
// call sites (deferred cleanup, post-Wait drain) request it.
func (h *Handle) closePTY() error {
	return h.closer.Close()
}

// Run drives one PTY session to completion: it forwards in/out to/from the
// child while recording every byte into transcript, waits for the child to
// exit, and returns the observed Result. transcript may be nil to disable
// capture entirely (recording is always optional from the runner's
// perspective, per Safe Failure).
//
// Run never blocks indefinitely: it waits for the child (via Cmd.Wait),
// then waits for the output forwarding goroutine to observe the PTY
// master's natural EOF and finish draining. If that does not happen within
// a bounded grace period (e.g. a detached grandchild still holding the PTY
// slave open), Run forces the master closed as a last resort so it can
// never hang the caller.
func (h *Handle) Run(in io.Reader, out io.Writer, transcript *recorder.Transcript) *Result {
	started := time.Now().UTC()

	_, outputDone := ForwardAsync(h.PTY, in, out, transcript)

	waitErr := h.Cmd.Wait()

	// The child has exited. The kernel delivers EOF on the PTY master on
	// its own once the last process holding the slave open exits, so wait
	// for the output forwarding goroutine to observe that naturally and
	// finish draining: closing the master ourselves discards any output
	// the child wrote just before exiting that forwardOne has not yet had
	// a chance to read, so it is only ever a last-resort fallback (e.g. a
	// detached grandchild still holding the slave open), never the common
	// path.
	select {
	case <-outputDone:
	case <-time.After(5 * time.Second):
		_ = h.closePTY()
		select {
		case <-outputDone:
		case <-time.After(2 * time.Second):
			// Best-effort drain only: never let a stuck forwarding
			// goroutine hold up reporting the child's already-known exit
			// status.
		}
	}

	ended := time.Now().UTC()

	return &Result{
		ExitCode:  exitCodeFrom(waitErr),
		StartedAt: started,
		EndedAt:   ended,
		Duration:  ended.Sub(started),
	}
}

// exitCodeFrom derives the shell-visible exit code from the error returned
// by exec.Cmd.Wait. A process terminated by a signal is reported as
// 128+signal, the common shell convention, so signal-terminated and
// explicit-exit-code outcomes both fit in one integer.
func exitCodeFrom(waitErr error) int {
	if waitErr == nil {
		return 0
	}
	exitErr, ok := waitErr.(*exec.ExitError)
	if !ok {
		// Not even a process that ran (e.g. I/O error around Wait itself).
		return -1
	}
	if status, ok := exitErr.Sys().(syscall.WaitStatus); ok {
		if status.Signaled() {
			return 128 + int(status.Signal())
		}
		return status.ExitStatus()
	}
	return exitErr.ExitCode()
}
