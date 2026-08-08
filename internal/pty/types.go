// Package pty launches a child process attached to a real pseudo-terminal,
// forwards terminal bytes/signals/resize between the local terminal and the
// child, and reports the child's exact exit status. See
// specs/001-local-flight-recorder/capabilities/03-pty-runner.md.
//
// Terminal forwarding (this package) is deliberately independent of any
// recording/persistence path: internal/pty never imports internal/storage
// or performs any I/O beyond the terminal/PTY itself, and every capture
// callback is best-effort so a bug in recording can never block or alter
// what the wrapped command observes (Safe Failure, Capture Fidelity).
package pty

import "time"

// Size is a terminal size in character rows and columns.
type Size struct {
	Rows uint16
	Cols uint16
}

// Options configures one PTY-attached child process launch.
type Options struct {
	// Command is the executable to run, resolved via PATH like a shell
	// would (exec.LookPath semantics).
	Command string
	// Args are the arguments passed to Command, not including Command
	// itself (argv[0] is Command).
	Args []string
	// Env holds extra environment variables (KEY=VALUE) appended after the
	// parent's own environment, so they take precedence on conflict.
	Env []string
	// Dir is the child's working directory. Empty means inherit the
	// current process's working directory.
	Dir string
	// InitialSize is the PTY size to set before the child starts. A zero
	// value means an unspecified/default terminal size.
	InitialSize Size
}

// Result reports the observed outcome of a completed PTY session: exactly
// what a caller needs to reproduce a direct run's shell-visible outcome and
// to record command lifecycle events.
type Result struct {
	// ExitCode is the child's exact exit status. For a process terminated
	// by a signal, ExitCode is 128+signal, a common shell convention (see
	// internal/pty/runner.go).
	ExitCode int
	// StartedAt and EndedAt bound the child's observed lifetime.
	StartedAt time.Time
	EndedAt   time.Time
	// Duration is EndedAt.Sub(StartedAt), provided directly so callers
	// never need to recompute it from the two timestamps.
	Duration time.Duration
	// FinalSize is the last terminal size observed during the session, if
	// any resize was observed (or InitialSize otherwise).
	FinalSize Size
}
