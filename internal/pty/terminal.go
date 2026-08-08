package pty

import (
	"os"
	"os/signal"
	"syscall"

	"github.com/creack/pty"
	"golang.org/x/term"
)

// MakeRawIfTerminal puts fd into raw mode for the duration of a PTY
// session, if and only if fd is actually a terminal. Driving `vision run`
// from a pipe (as tests and scripted/CI usage do) is a legitimate
// non-interactive use, so a non-TTY fd is not an error: MakeRawIfTerminal
// simply returns a no-op restore function.
//
// The returned restore function is always safe to call (including via
// defer) and always safe to call more than once.
func MakeRawIfTerminal(fd int) (restore func(), err error) {
	if !term.IsTerminal(fd) {
		return func() {}, nil
	}
	state, err := term.MakeRaw(fd)
	if err != nil {
		return func() {}, err
	}
	restored := false
	return func() {
		if restored {
			return
		}
		restored = true
		_ = term.Restore(fd, state)
	}, nil
}

// GetSize returns the current terminal size for fd, or ok=false if fd is
// not a terminal (e.g. stdin/stdout is a pipe, as in non-interactive use).
func GetSize(fd int) (size Size, ok bool) {
	if !term.IsTerminal(fd) {
		return Size{}, false
	}
	cols, rows, err := term.GetSize(fd)
	if err != nil {
		return Size{}, false
	}
	return Size{Rows: uint16(rows), Cols: uint16(cols)}, true
}

// WatchSignals forwards SIGWINCH (as a PTY resize, sized from
// terminalFd) and SIGINT/SIGTERM (directly to the child) for the
// lifetime of the session, so the child observes signals the same way it
// would from a real terminal instead of Vision's own default disposition
// taking over.
//
// It returns a stop function that must be called (typically via defer)
// once the session ends, which stops watching and lets Go's runtime
// resume default signal handling for this process.
func (h *Handle) WatchSignals(terminalFd int) (stop func()) {
	sigCh := make(chan os.Signal, 8)
	signal.Notify(sigCh, syscall.SIGWINCH, syscall.SIGINT, syscall.SIGTERM)

	done := make(chan struct{})
	go func() {
		for {
			select {
			case sig, ok := <-sigCh:
				if !ok {
					return
				}
				h.handleSignal(sig, terminalFd)
			case <-done:
				return
			}
		}
	}()

	return func() {
		signal.Stop(sigCh)
		close(done)
	}
}

func (h *Handle) handleSignal(sig os.Signal, terminalFd int) {
	switch sig {
	case syscall.SIGWINCH:
		if size, ok := GetSize(terminalFd); ok {
			_ = pty.Setsize(h.PTY, &pty.Winsize{Rows: size.Rows, Cols: size.Cols})
		}
	case syscall.SIGINT, syscall.SIGTERM:
		_ = h.Signal(sig)
	}
}
